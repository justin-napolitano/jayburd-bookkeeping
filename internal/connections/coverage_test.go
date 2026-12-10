package connections

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/ingestion/plaid"
	"io"
	"net/http"
	"strings"
	"testing"
)

// coverageFixture returns fictional wire data, never a captured provider payload.
func coverageFixture(total int, rows string) []byte {
	return []byte(fmt.Sprintf(`{"total_transactions":%d,"transactions":[%s],"accounts":[{"account_id":"AccountA","type":"depository","subtype":"checking"}],"item":{"item_id":"ItemA"},"request_id":"FictionalRequest"}`, total, rows))
}
func coverageRow(id, amount string) string {
	return fmt.Sprintf(`{"account_id":"AccountA","transaction_id":%q,"amount":%s,"iso_currency_code":"USD","unofficial_currency_code":null,"date":"2026-01-02","pending":false,"pending_transaction_id":null,"name":"Synthetic"}`, id, amount)
}
func coverageExpected() plaid.Expected {
	return plaid.Expected{AccountID: "AccountA", AccountType: "depository", AccountSubtype: "checking", Currencies: []plaid.Currency{{Code: "USD", VersionID: refID, MinorUnit: 2, ValidFrom: "2000-01-01"}}}
}

// TestCoverageScanExactAndClosed proves pagination cannot silently truncate, alias or round a transaction.
func TestCoverageScanExactAndClosed(t *testing.T) {
	r := CoverageRequest{StartDate: "2026-01-01", EndDate: "2026-01-03"}
	scan := func(raw []byte) ([]plaid.Transaction, error) {
		return scanCoverage(func(int) ([]byte, error) { return raw, nil }, coverageExpected(), "ItemA", r)
	}
	a, err := scan(coverageFixture(1, coverageRow("TxnA", "9007199254740993.01")))
	if err != nil || a[0].Amount != "9007199254740993.01" {
		t.Fatal("lost exact value", err)
	}
	x, _ := scan(coverageFixture(1, coverageRow("TxnA", "12.50")))
	y, _ := scan(coverageFixture(1, coverageRow("TxnA", "1.25e1")))
	if !bytes.Equal(coverageProjection(x), coverageProjection(y)) {
		t.Fatal("lexical differences treated as money changes")
	}
	bad := [][]byte{coverageFixture(2, coverageRow("TxnA", "1")), coverageFixture(1001, ""), coverageFixture(2, coverageRow("TxnA", "1")+","+coverageRow("TxnA", "1")), bytes.ReplaceAll(coverageFixture(1, coverageRow("TxnA", "1")), []byte("ItemA"), []byte("ForeignItem")), bytes.ReplaceAll(coverageFixture(1, coverageRow("TxnA", "1")), []byte(`"account_id":"AccountA","transaction_id"`), []byte(`"account_id":"Foreign","transaction_id"`)), coverageFixture(1, coverageRow("TxnA", "1e101"))}
	for _, raw := range bad {
		if _, e := scan(raw); e == nil {
			t.Fatal("accepted incomplete/foreign/invalid data")
		}
	}
	rows := make([]string, 500)
	for i := range rows {
		rows[i] = coverageRow(fmt.Sprint("Txn", i), "1")
	}
	calls := 0
	got, err := scanCoverage(func(offset int) ([]byte, error) {
		calls++
		if offset == 0 {
			return coverageFixture(501, strings.Join(rows, ",")), nil
		}
		return coverageFixture(501, coverageRow("Last", "1")), nil
	}, coverageExpected(), "ItemA", r)
	if err != nil || len(got) != 501 || calls != 2 {
		t.Fatal("pagination", err, calls)
	}
}

// TestCoverageHTTPPins checks the fixed explicit read, limits and separation from sync/refresh capability.
func TestCoverageHTTPPins(t *testing.T) {
	calls := 0
	p, e := NewHTTPProvider(config(), roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != "https://sandbox.plaid.com/transactions/get" || r.Method != "POST" || r.Header.Get("Plaid-Version") != "2020-09-14" {
			t.Fatal("wrong capability")
		}
		b, _ := io.ReadAll(r.Body)
		var v map[string]any
		if json.Unmarshal(b, &v) != nil {
			t.Fatal("body")
		}
		o := v["options"].(map[string]any)
		if o["count"] != float64(500) || o["offset"] != float64(0) || o["account_ids"].([]any)[0] != "AccountA" || v["days_requested"] != nil || v["start_date"] != "2026-01-01" || v["access_token"] != "fictional-access" {
			t.Fatal("wrong scope")
		}
		return response(200, string(coverageFixture(0, ""))), nil
	}))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = p.CoveragePage(context.Background(), NewSecret("fictional-access"), "AccountA", "2026-01-01", "2026-01-03", 0); e != nil || calls != 1 {
		t.Fatal("read", e)
	}
	if _, e = p.CoveragePage(context.Background(), NewSecret("fictional-access"), "AccountA", "2026-01-01", "2026-01-03", 1); e == nil || calls != 1 {
		t.Fatal("invalid offset sent")
	}
}

// coverageRepo returns private synthetic routing and records whether SQL comparison was reached.
type coverageRepo struct{ reads, compares, staleAt int }

func (r *coverageRepo) call(_ context.Context, op string, _ ...any) (json.RawMessage, error) {
	if op == "compare_connection_coverage" {
		r.compares++
		return encode(map[string]any{"provider_comparison": map[string]any{"state": "matched"}, "bank_history_guaranteed": false}), nil
	}
	if op != "connection_coverage_context" {
		panic("unexpected operation")
	}
	r.reads++
	gen := "1"
	if r.staleAt > 0 && r.reads >= r.staleAt {
		gen = "2"
	}
	return encode(map[string]any{"pins": map[string]any{"credential_ref": refID, "credential_version": "1", "item_id": "ItemA", "environment": "sandbox", "item_generation": gen}, "can_compare": true, "account_id": "AccountA", "account_type": "depository", "account_subtype": "checking", "currency_versions": []any{map[string]any{"code": "USD", "version_id": refID, "minor_unit": 2, "valid_from": "2000-01-01", "valid_to": nil}}, "public": map[string]any{"profile": "sync-coverage-v1", "bank_history_guaranteed": false}}), nil
}

// coverageProvider injects two independently selected snapshots without performing any network work.
type coverageProvider struct {
	*fakeProvider
	scans  int
	change bool
}

func (p *coverageProvider) CoveragePage(context.Context, Secret, string, string, string, int) ([]byte, error) {
	p.scans++
	amount := "12.50"
	if p.change && p.scans == 2 {
		amount = "13"
	}
	return coverageFixture(1, coverageRow("TxnA", amount)), nil
}

type coverageSecrets struct{ *memorySecrets }

func (s *coverageSecrets) ReadCoverage(ctx context.Context, _, _, _ string, _ json.RawMessage, r CredentialReference) (StoredCredential, error) {
	return s.Read(ctx, r)
}

// TestCoverageServiceSnapshotFences proves default reads are offline and unstable/stale snapshots cannot match.
func TestCoverageServiceSnapshotFences(t *testing.T) {
	for _, mode := range []string{"default", "match", "change", "stale", "expired"} {
		t.Run(mode, func(t *testing.T) {
			r := &coverageRepo{}
			p := &coverageProvider{fakeProvider: &fakeProvider{}, change: mode == "change"}
			ref := CredentialReference{refID, "1", "ItemA", "sandbox"}
			secrets := &coverageSecrets{&memorySecrets{values: map[CredentialReference]Secret{ref: NewSecret("fictional-access")}}}
			s := &Service{repo: r, provider: p, secrets: secrets}
			if mode == "stale" {
				r.staleAt = 2
			}
			if mode == "expired" {
				s.providerApproved = func() bool { return false }
			}
			raw, e := s.Coverage(context.Background(), scope, attemptID, CoverageRequest{"2026-01-01", "2026-01-03", mode != "default"})
			if mode == "stale" {
				if e == nil || r.compares != 0 || p.scans != 0 {
					t.Fatal("stale source compared")
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if mode == "match" {
				if r.compares != 1 || p.scans != 2 || !bytes.Contains(raw, []byte(`"matched"`)) {
					t.Fatal("comparison not proved")
				}
			} else if r.compares != 0 {
				t.Fatal("unverified SQL comparison")
			}
			if mode == "default" && (p.scans != 0 || secrets.reads != 0) {
				t.Fatal("default read used bank capability")
			}
			if mode == "change" && !bytes.Contains(raw, []byte(`"provider_changed"`)) {
				t.Fatal("changed snapshot matched")
			}
			if mode == "expired" && (p.scans != 0 || secrets.reads != 0) {
				t.Fatal("expired runtime used capability")
			}
		})
	}
}
