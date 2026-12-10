//go:build integration

package acquisition

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"
)

// TestPendingReferenceCatchup preserves booked facts when a referenced transient parent was not retained.
func TestPendingReferenceCatchup(t *testing.T) {
	for _, kind := range []string{"missing", "nonpending"} {
		t.Run(kind, func(t *testing.T) {
			owner, db, stream := setup(t)
			s := Scope{entity, book, stream["stream_id"].(string)}
			parent := "Unseen-Pending"
			if kind == "nonpending" {
				parent = "Base-A"
			}
			booked := lifecycleRow("Booked-A", "12.50", "2026-01-04", false, &parent)
			pages := [][]byte{
				lifecyclePage("C1", false, []json.RawMessage{lifecycleRow("Base-A", "1.00", "2026-01-02", false, nil)}, nil, nil),
				lifecyclePage("C2", false, []json.RawMessage{booked}, nil, nil),
			}
			if kind == "missing" {
				pages = append(pages, lifecyclePage("C3", false, []json.RawMessage{lifecycleRow(parent, "10.00", "2026-01-03", true, nil)}, []json.RawMessage{booked}, nil))
			}
			pages = append(pages, lifecyclePage("C4", false, []json.RawMessage{lifecycleRow("Contradictory-B", "8.00", "2026-01-05", false, &parent)}, nil, nil))
			n := 0
			runner, _, calls := realRunner(t, db, "", func(w http.ResponseWriter, r *http.Request) {
				providerRequest(t, r)
				if n >= len(pages) {
					t.Error("unexpected provider request")
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				_, _ = w.Write(pages[n])
				n++
			})
			if _, err := runner.Run(context.Background(), s, claimID); err != nil {
				t.Fatal(err)
			}
			call(t, db, "synthetic_sync", "SELECT integration.request_sync($1,$2,$3,'catchup')::text", entity, book, s.StreamID)
			second := "00000000-0000-4000-8000-000000000085"
			if out, err := runner.Run(context.Background(), s, second); err != nil || out.Status != "completed" || out.ChangedCount != "1" {
				t.Fatal("valid catch-up was lost to unresolved parent", out, err)
			}
			if _, err := runner.Run(context.Background(), s, second); err != nil || *calls != 2 {
				t.Fatal("committed replay refetched", err)
			}
			wantResolution := "missing_pending"
			if kind == "nonpending" {
				wantResolution = "nonpending_parent"
			}
			for query, want := range map[string]string{
				"SELECT cursor_value FROM integration.sync_stream":                       "C2",
				"SELECT count(*)::text FROM banking.source_observation":                  "2",
				"SELECT count(*)::text FROM banking.provider_pending_link":               "0",
				"SELECT resolution_at_recording FROM banking.provider_pending_reference": wantResolution,
				"SELECT count(*)::text FROM ledger.journal_entry":                        "0",
				`SELECT trim_scale(q.amount)::text||'|'||q.provider_amount_lexeme||'|'||q.booked_date::text||'|'||q.source_state||'|'||r.state FROM banking.source_observation o JOIN banking.observation_revision q USING(entity_id,book_id,observation_id) JOIN banking.review_assignment a USING(entity_id,book_id,observation_id) JOIN banking.review_item r USING(entity_id,book_id,review_id) WHERE o.external_entry_id='Booked-A'`: "12.5|12.50|2026-01-04|booked|correction_hold",
			} {
				if value(t, owner, query) != want {
					t.Fatal("independent catch-up invariant failed", query)
				}
			}
			_, err := invoke(t, db, "synthetic_sync", "SELECT count(*)::text FROM banking.provider_pending_reference")
			requireCode(t, err, "42501")
			if _, err := owner.Exec(context.Background(), "DELETE FROM banking.provider_pending_reference"); err == nil {
				t.Fatal("reference evidence deleted")
			}
			down, err := os.ReadFile("/proof/migrations/000051_pending_reference.down.sql")
			if err != nil {
				t.Fatal(err)
			}
			_, err = owner.Exec(context.Background(), string(down))
			requireCode(t, err, "P2602")
			exec(t, owner, "ROLLBACK")
			cursor, observations := "C2", "2"
			if kind == "missing" {
				call(t, db, "synthetic_sync", "SELECT integration.request_sync($1,$2,$3,'late-parent')::text", entity, book, s.StreamID)
				if _, err := runner.Run(context.Background(), s, "00000000-0000-4000-8000-000000000086"); err != nil {
					t.Fatal("late actual parent failed", err)
				}
				if value(t, owner, "SELECT count(*)::text FROM banking.provider_pending_link") != "1" || value(t, owner, "SELECT resolution_at_recording FROM banking.provider_pending_reference") != "missing_pending" {
					t.Fatal("late resolution rewrote historical evidence")
				}
				cursor, observations = "C3", "3"
			}
			call(t, db, "synthetic_sync", "SELECT integration.request_sync($1,$2,$3,'contradictory')::text", entity, book, s.StreamID)
			if _, err := runner.Run(context.Background(), s, "00000000-0000-4000-8000-000000000087"); err == nil {
				t.Fatal("reused parent accepted")
			}
			if value(t, owner, "SELECT cursor_value FROM integration.sync_stream") != cursor || value(t, owner, "SELECT count(*)::text FROM banking.source_observation") != observations || value(t, owner, "SELECT count(*)::text FROM banking.provider_pending_reference") != "1" {
				t.Fatal("contradiction partially published")
			}
		})
	}
}
