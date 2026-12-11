//go:build integration

package acquisition

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/justin-napolitano/jayburd-bookkeeping/internal/ingestion/plaid"
)

// TestCategoryHistoryPublication proves exact matches, duplicate retries and source cursor preservation.
func TestCategoryHistoryPublication(t *testing.T) {
	root, db, stream := setup(t)
	id := stream["stream_id"].(string)
	exec(t, root, "INSERT INTO ledger.membership VALUES($1,$2,'connect',NULL)", entity, actor)
	exec(t, root, "INSERT INTO integration.connection_worker VALUES($1,$2,$3,'synthetic_sync',true,1)", entity, book, reader)
	exec(t, root, "INSERT INTO banking.source_permission VALUES($1,$2,$3,$4,'bind',NULL)", entity, book, sourceID, actor)
	scope := Scope{entity, book, id}
	fixture := category48Page(`{"primary":"TRAVEL","detailed":"TRAVEL_LODGING","confidence_level":"HIGH","version":"v2"}`, "C1", false)
	runner, _, _ := category48Runner(t, db, "", func(FetchRequest) []byte { return fixture })
	runner.categories = false
	runner.repo.(*SQLRepository).Categories = false
	if _, err := runner.Run(context.Background(), scope, claimID); err != nil {
		t.Fatal(err)
	}
	contextSQL := "SELECT integration.connection_coverage_context($1,$2,$3,$4,'2026-01-01','2026-01-03')::text"
	authority := object(t, call(t, db, "synthetic_runtime", contextSQL, actor, entity, book, id))
	if authority["can_compare"] != true {
		t.Fatal("fixture is not ready for history comparison")
	}
	expected := plaid.Expected{AccountID: "Account-A", AccountType: "depository", Currencies: []plaid.Currency{{Code: "USD", VersionID: currency, MinorUnit: 2, ValidFrom: "2000-01-01"}}}
	parsed, meta, err := plaid.DecodePageWithCategories(fixture, expected)
	if err != nil {
		t.Fatal(err)
	}
	var row map[string]any
	if err = json.Unmarshal([]byte(raw(parsed.Added[0])), &row); err != nil {
		t.Fatal(err)
	}
	row["category"] = meta.Attributions[0].Category
	row["page_index"] = 0
	row["page_sha256"] = strings.Repeat("a", 64)
	publishSQL := "SELECT integration.publish_category_history($1,$2,$3,$4,'2026-01-01','2026-01-03',$5,$6)::text"
	publish := func() map[string]any {
		return object(t, call(t, db, "synthetic_runtime", publishSQL, actor, entity, book, id, raw(authority["pins"]), raw([]any{row})))
	}
	originalAmount := row["amount"]
	row["amount"] = "0.2"
	row["amount_lexeme"] = "0.20"
	if got := publish(); got["matched_count"] != float64(0) || got["inserted_count"] != float64(0) {
		t.Fatal("mismatched amount accepted")
	}
	row["amount"] = originalAmount
	row["amount_lexeme"] = parsed.Added[0].AmountLexeme
	if got := publish(); got["inserted_count"] != float64(1) {
		t.Fatal("matched category was not published")
	}
	if got := publish(); got["inserted_count"] != float64(0) || got["matched_with_category"] != float64(1) {
		t.Fatal("retry was not idempotent")
	}
	for query, want := range map[string]string{
		"SELECT count(*)::text FROM integration.category_history_artifact":                                                    "1",
		"SELECT count(*)::text FROM banking.observation_revision":                                                             "1",
		"SELECT count(*)::text FROM ledger.journal_entry":                                                                     "0",
		"SELECT cursor_value FROM integration.sync_stream":                                                                    "C1",
		"SELECT payload->'personal_finance_category'->>'primary' FROM banking.transfer_change WHERE kind='provider_category'": "TRAVEL",
	} {
		if got := value(t, root, query); got != want {
			t.Fatal("history publication invariant failed", query)
		}
	}
	_, err = invoke(t, db, "synthetic_runtime", publishSQL, actor, entity, book, id, `{}`, raw([]any{row}))
	requireCode(t, err, "P2803")
}
