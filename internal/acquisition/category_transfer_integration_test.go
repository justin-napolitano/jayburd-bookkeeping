//go:build integration

package acquisition

import (
	"context"
	"testing"
	"time"

	"github.com/justin-napolitano/jayburd-bookkeeping/db/migrations"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/transfer"
)

// TestCategory56Transfer composes the actual restricted acquisition and transfer SQL,
// including a metadata-only correction after a v1 consumer has already checkpointed.
func TestCategory56Transfer(t *testing.T) {
	owner, db, stream := setup(t)
	down, err := migrations.Files.ReadFile("000056_provider_category_transfer.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, err := migrations.Files.ReadFile("000056_provider_category_transfer.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	// Start capture on schema55, then qualify migration56 seeding already retained
	// evidence without modifying any previously accepted financial transfer record.
	exec(t, owner, string(down))
	scope := Scope{entity, book, stream["stream_id"].(string)}
	first := true
	r, _, _ := category48Runner(t, db, "", func(FetchRequest) []byte {
		if first {
			return category48Page(`{"primary":"FOOD_AND_DRINK","detailed":"FOOD_AND_DRINK_COFFEE","confidence_level":"HIGH","version":"v2"}`, "C1", false)
		}
		return category48Page(`{"primary":"TRAVEL","detailed":"TRAVEL_LODGING","confidence_level":"UNKNOWN","version":"v9"}`, "C2", true)
	})
	if _, err := r.Run(context.Background(), scope, claimID); err != nil {
		t.Fatal(err)
	}
	financial := value(t, owner, "SELECT jsonb_agg(to_jsonb(t) ORDER BY sequence)::text FROM banking.transfer_change t WHERE kind='transaction'")
	exec(t, owner, string(up))
	api := connect(t, db, "synthetic_runtime")
	defer api.Close(context.Background())
	s := &transfer.Service{DB: api}
	const grantID = "00000000-0000-4000-8000-000000000096"
	const subject = "100000000000000000001"
	const email = "category-worker@synthetic-project.iam.gserviceaccount.com"
	if _, err := s.Authorize(context.Background(), transfer.Request{Actor: actor, Entity: entity, Book: book, Body: raw(map[string]any{
		"grant_id": grantID, "source_account_id": sourceID, "workload_subject": subject, "workload_email": email,
		"expires_at": time.Now().UTC().Add(time.Hour).Truncate(time.Second).Format(time.RFC3339),
	})}); err != nil {
		t.Fatal(err)
	}
	request := func(profile, mode string, cursor any) transfer.Request {
		var start, end any
		if mode == "inventory" {
			start, end = "2090-01-01", "2090-01-31" // Deliberately outside the financial source date.
		}
		return transfer.Request{Subject: subject, Email: email, Entity: entity, Book: book, Body: raw(map[string]any{
			"profile": profile, "grant_id": grantID, "mode": mode, "starts_on": start, "through_date": end, "cursor": cursor, "limit": 100,
		})}
	}
	query := func(profile, mode string, cursor any) map[string]any {
		t.Helper()
		body, err := s.Query(context.Background(), request(profile, mode, cursor))
		if err != nil {
			t.Fatal(err)
		}
		return object(t, string(body))
	}
	v1, v2 := query("analytics-transfer-v1", "changes", nil), query("analytics-transfer-v2", "changes", nil)
	counts := func(page map[string]any) (int, int) {
		financial, categories := 0, 0
		for _, entry := range page["records"].([]any) {
			row := entry.(map[string]any)
			switch row["kind"] {
			case "transaction":
				financial++
			case "provider_category":
				categories++
			}
		}
		return financial, categories
	}
	if f, c := counts(v1); f != 1 || c != 0 {
		t.Fatal("v1 compatibility lost")
	}
	if f, c := counts(v2); f != 1 || c != 1 {
		t.Fatal("v2 evidence missing")
	}
	call(t, db, "synthetic_sync", "SELECT integration.request_sync($1,$2,$3,'category-transfer')::text", entity, book, scope.StreamID)
	first = false
	if out, err := r.Run(context.Background(), scope, "00000000-0000-4000-8000-000000000097"); err != nil || out.ChangedCount != "0" {
		t.Fatal("category-only correction became financial", err)
	}
	legacy := query("analytics-transfer-v1", "changes", v1["checkpoint"])
	if len(legacy["records"].([]any)) != 0 || legacy["through"] == v1["through"] {
		t.Fatal("v1 must skip metadata while safely advancing its head")
	}
	delta := query("analytics-transfer-v2", "changes", v2["checkpoint"])
	if f, c := counts(delta); f != 0 || c != 1 {
		t.Fatal("metadata correction omitted from delta")
	}
	row := delta["records"].([]any)[0].(map[string]any)
	payload := row["payload"].(map[string]any)
	category := payload["personal_finance_category"].(map[string]any)
	if row["record_id"] != payload["observation_id"].(string)+":pfc:2" || payload["observation_revision"] != "1" || category["version"] != "v9" || category["unavailable_reason"] != "unsupported_version" || category["confidence"] != "UNKNOWN" {
		t.Fatal("independent category identity/provenance lost")
	}
	if f, c := counts(query("analytics-transfer-v2", "inventory", nil)); f != 0 || c != 2 {
		t.Fatal("outside-window metadata lost at inventory handover")
	}
	for _, pair := range []struct {
		profile string
		cursor  any
	}{{"analytics-transfer-v1", v2["checkpoint"]}, {"analytics-transfer-v2", v1["checkpoint"]}} {
		if _, err := s.Query(context.Background(), request(pair.profile, "changes", pair.cursor)); err == nil {
			t.Fatal("cross-profile cursor accepted")
		}
	}
	if financial != value(t, owner, "SELECT jsonb_agg(to_jsonb(t) ORDER BY sequence)::text FROM banking.transfer_change t WHERE kind='transaction'") || value(t, owner, "SELECT count(*)::text FROM ledger.journal_entry") != "0" || value(t, owner, "SELECT count(*)::text FROM banking.collection_automatic_decision") != "0" {
		t.Fatal("evidence capture changed financial facts or applied classifications")
	}
	// Direct tables/helper access remains unavailable through actual runtime credentials.
	for _, sql := range []string{"SELECT * FROM banking.provider_category_revision", "SELECT banking.transfer_category_payload(NULL::banking.provider_category_revision)"} {
		if _, err := api.Exec(context.Background(), sql); err == nil {
			t.Fatal("runtime received direct provider evidence access")
		}
	}
	if _, err := owner.Exec(context.Background(), string(down)); err == nil {
		t.Fatal("rollback discarded already published category evidence")
	}
	exec(t, owner, "ROLLBACK")
	if value(t, owner, "SELECT count(*)::text FROM banking.transfer_change WHERE kind='provider_category'") != "2" {
		t.Fatal("failed rollback damaged immutable category evidence")
	}
	exec(t, owner, "UPDATE banking.source_permission SET revoked_at=clock_timestamp() WHERE principal_id=$1 AND capability='read'", actor)
	if _, err := s.Query(context.Background(), request("analytics-transfer-v2", "changes", delta["checkpoint"])); err == nil {
		t.Fatal("retained category page survived source revocation")
	}
}
