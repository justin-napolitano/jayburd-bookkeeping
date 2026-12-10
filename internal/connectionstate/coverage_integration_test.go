//go:build integration

package connectionstate

import (
	"context"
	"strings"
	"testing"
)

const coverageSQL = "SELECT integration.connection_coverage_context($1,$2,$3,$4,$5,$6)::text"
const compareCoverageSQL = "SELECT integration.compare_connection_coverage($1,$2,$3,$4,$5,$6,$7,$8)::text"

// TestCoverageEvidence uses real restricted logins and an independently fixed USD50 source fact.
func TestCoverageEvidence(t *testing.T) {
	c, db, _, stream := productionConnected(t)
	defer c.Close(context.Background())
	publishProduction(t, db, stream)
	args := []any{actor, entity, book, stream["stream_id"], "2026-01-01", "2026-01-03"}
	ctx := object(t, call(t, db, productionAPI, coverageSQL, args...))
	pub := ctx["public"].(map[string]any)
	stored := pub["stored"].(map[string]any)
	if stored["transaction_count"] != "1" || stored["booked_count"] != "1" || stored["pending_count"] != "0" || stored["duplicate_identity_count"] != "0" || stored["first_date"] != "2026-01-02" || ctx["can_compare"] != true {
		t.Fatalf("wrong aggregate: %v", pub)
	}
	if strings.Contains(raw(pub), "credential") || strings.Contains(raw(pub), "TxnA") || strings.Contains(raw(pub), "AccountA") {
		t.Fatal("private comparison context escaped")
	}
	pins := raw(ctx["pins"])
	page := object(t, productionPage())
	rows := page["added"].([]any)
	before := value(t, c, "SELECT jsonb_build_object('cursor',cursor_value,'requested',requested_generation,'completed',completed_generation)::text FROM integration.sync_stream")
	check := func(want, body string) {
		t.Helper()
		a := append(append([]any{}, args...), pins, body)
		got := object(t, call(t, db, productionAPI, compareCoverageSQL, a...))
		if got["provider_comparison"].(map[string]any)["state"] != want || got["bank_history_guaranteed"] != false {
			t.Fatal("wrong comparison", got)
		}
	}
	check("matched", raw(rows))
	rows[0].(map[string]any)["amount_lexeme"] = "5e1"
	check("matched", raw(rows))
	check("different", "[]")
	rows[0].(map[string]any)["amount"] = "51"
	rows[0].(map[string]any)["amount_lexeme"] = "51"
	check("different", raw(rows))
	rows[0].(map[string]any)["transaction_id"] = "MissingTxn"
	check("different", raw(rows))
	_, err := invoke(t, db, productionAPI, compareCoverageSQL, append(append([]any{}, args...), pins, raw([]any{rows[0], rows[0]}))...)
	requireCode(t, err, "P2800")
	if before != value(t, c, "SELECT jsonb_build_object('cursor',cursor_value,'requested',requested_generation,'completed',completed_generation)::text FROM integration.sync_stream") || value(t, c, "SELECT count(*)::text FROM banking.source_observation") != "1" || value(t, c, "SELECT count(*)::text FROM ledger.journal_entry") != "0" {
		t.Fatal("coverage changed acquisition/source/journal state")
	}
	_, err = invoke(t, db, productionAPI, "SELECT count(*)::text FROM banking.source_observation")
	requireCode(t, err, "42501")
	// A changed generation invalidates the comparison rather than returning a match from stale pins.
	exec(t, c, "UPDATE integration.sync_item SET generation=generation+1 WHERE entity_id=$1", entity)
	_, err = invoke(t, db, productionAPI, compareCoverageSQL, append(append([]any{}, args...), pins, "[]")...)
	requireCode(t, err, "P2803")
	// Revocation applies to aggregate reads too.
	exec(t, c, "UPDATE banking.source_permission SET revoked_at=clock_timestamp() WHERE principal_id=$1 AND capability='read'", actor)
	_, err = invoke(t, db, productionAPI, coverageSQL, args...)
	if err == nil {
		t.Fatal("revoked source returned counts")
	}
}

// TestCoverageWindowAndIdentityDenials proves malformed dates and foreign actors cannot disclose evidence.
func TestCoverageWindowAndIdentityDenials(t *testing.T) {
	c, db, _, stream := productionConnected(t)
	defer c.Close(context.Background())
	publishProduction(t, db, stream)
	for _, args := range [][]any{{actor, entity, book, stream["stream_id"], "2026-01-03", "2026-01-01"}, {actor, entity, book, stream["stream_id"], "2026-01-01", "2026-06-01"}, {other, entity, book, stream["stream_id"], "2026-01-01", "2026-01-03"}} {
		if _, err := invoke(t, db, productionAPI, coverageSQL, args...); err == nil {
			t.Fatal("invalid scope/window accepted")
		}
	}
}
