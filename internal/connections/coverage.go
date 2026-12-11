package connections

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/justin-napolitano/jayburd-bookkeeping/internal/ingestion/plaid"
)

// CoverageRequest is an explicit bounded read, never a source-approval or cursor command.
type CoverageRequest struct {
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	VerifyProvider bool   `json:"verify_provider"`
}

// CoverageCredentialReader authorizes the current original owner/stream pins without an acquisition lease.
type CoverageCredentialReader interface {
	ReadCoverage(context.Context, string, string, string, json.RawMessage, CredentialReference) (StoredCredential, error)
}

// coverageContext is private routing metadata: only Public is eligible for client serialization.
type coverageContext struct {
	Pins           json.RawMessage `json:"pins"`
	CanCompare     bool            `json:"can_compare"`
	AccountID      string          `json:"account_id"`
	AccountType    string          `json:"account_type"`
	AccountSubtype string          `json:"account_subtype"`
	Currencies     []struct {
		Code  string  `json:"code"`
		ID    string  `json:"version_id"`
		Minor int     `json:"minor_unit"`
		From  string  `json:"valid_from"`
		To    *string `json:"valid_to"`
	} `json:"currency_versions"`
	Public json.RawMessage `json:"public"`
}

// validCoverageDates pins inclusive original date labels; UTC chooses the CLI's default window only.
func validCoverageDates(r CoverageRequest) bool {
	a, e := time.Parse("2006-01-02", r.StartDate)
	b, f := time.Parse("2006-01-02", r.EndDate)
	today := time.Now().UTC().Truncate(24 * time.Hour)
	return e == nil && f == nil && a.Format("2006-01-02") == r.StartDate && b.Format("2006-01-02") == r.EndDate && !a.After(b) && b.Sub(a) < 90*24*time.Hour && !b.After(today) && !a.Before(today.AddDate(0, 0, -730))
}

// coverageContext rereads current authorization in a short SQL transaction before external I/O.
func (s *Service) coverageContext(ctx context.Context, scope Scope, id string, r CoverageRequest) (coverageContext, error) {
	var c coverageContext
	raw, e := s.repo.call(ctx, "connection_coverage_context", scope.Actor, scope.Entity, scope.Book, id, r.StartDate, r.EndDate)
	if e != nil {
		return c, e
	}
	if json.Unmarshal(raw, &c) != nil || len(c.Pins) == 0 || len(c.Public) == 0 || !opaqueRE.MatchString(c.AccountID) || len(c.Currencies) == 0 || len(c.Currencies) > 32 {
		return c, failed("invalid_request")
	}
	return c, nil
}

// coverageState exposes only a fixed comparison state, after obtaining a currently authorized summary.
func (s *Service) coverageState(ctx context.Context, scope Scope, id string, r CoverageRequest, state string) (json.RawMessage, error) {
	c, e := s.coverageContext(ctx, scope, id, r)
	if e != nil {
		return nil, e
	}
	var out map[string]json.RawMessage
	if json.Unmarshal(c.Public, &out) != nil {
		return nil, failed("temporarily_unavailable")
	}
	out["provider_comparison"], _ = json.Marshal(map[string]any{"state": state, "pagination_complete": false, "stable_repeat": false})
	return json.Marshal(out)
}

// Coverage compares two complete provider scans to a pinned SQL projection without changing source state.
func (s *Service) Coverage(parent context.Context, scope Scope, id string, r CoverageRequest) (json.RawMessage, error) {
	return s.readHistory(parent, scope, id, r, false)
}

// BackfillCategories attaches stable provider evidence to current stored revisions.
func (s *Service) BackfillCategories(parent context.Context, scope Scope, id string, r CoverageRequest) (json.RawMessage, error) {
	r.VerifyProvider = true
	return s.readHistory(parent, scope, id, r, true)
}

// readHistory reuses the same owner, consent, account and generation checks for both operations.
func (s *Service) readHistory(parent context.Context, scope Scope, id string, r CoverageRequest, categories bool) (json.RawMessage, error) {
	if e := s.readReady(scope); e != nil {
		return nil, e
	}
	if !validID(id) || !validCoverageDates(r) {
		return nil, failed("invalid_request")
	}
	ctx, cancel := context.WithTimeout(parent, 12*time.Second)
	defer cancel()
	c, e := s.coverageContext(ctx, scope, id, r)
	if e != nil {
		return nil, e
	}
	if !r.VerifyProvider {
		return c.Public, nil
	}
	if !c.CanCompare {
		return s.coverageState(ctx, scope, id, r, "not_ready")
	}
	if s.ready(scope) != nil {
		return s.coverageState(ctx, scope, id, r, "runtime_unavailable")
	}
	provider, ok := s.provider.(interface {
		CoveragePage(context.Context, Secret, string, string, string, int) ([]byte, error)
	})
	var read func(context.Context, Secret, string, string, string, int) ([]byte, error)
	if ok {
		read = provider.CoveragePage
	}
	if categories {
		history, supported := s.provider.(interface {
			CategoryHistoryPage(context.Context, Secret, string, string, string, int) ([]byte, error)
		})
		ok = supported
		if supported {
			read = history.CategoryHistoryPage
		}
	}
	reader, hasReader := s.secretStore(scope).(CoverageCredentialReader)
	if !ok || !hasReader {
		return s.coverageState(ctx, scope, id, r, "provider_unavailable")
	}
	var pin struct {
		Ref         string `json:"credential_ref"`
		Version     string `json:"credential_version"`
		Item        string `json:"item_id"`
		Environment string `json:"environment"`
	}
	environment := s.environment
	if environment == "" {
		environment = "sandbox"
	}
	if json.Unmarshal(c.Pins, &pin) != nil || !validID(pin.Ref) || !validRevision(pin.Version) || !opaqueRE.MatchString(pin.Item) || pin.Environment != environment {
		return nil, failed("temporarily_unavailable")
	}
	ref := CredentialReference{pin.Ref, pin.Version, pin.Item, pin.Environment}
	credential, e := reader.ReadCoverage(ctx, id, r.StartDate, r.EndDate, c.Pins, ref)
	if e != nil || !matches(credential, ref) {
		return s.coverageState(ctx, scope, id, r, "provider_unavailable")
	}
	expected := plaid.Expected{AccountID: c.AccountID, AccountType: c.AccountType, AccountSubtype: c.AccountSubtype}
	for _, v := range c.Currencies {
		expected.Currencies = append(expected.Currencies, plaid.Currency{Code: v.Code, VersionID: v.ID, MinorUnit: v.Minor, ValidFrom: v.From, ValidTo: value(v.To)})
	}
	page := func(offset int) ([]byte, error) {
		fresh, e := s.coverageContext(ctx, scope, id, r)
		if e != nil {
			return nil, e
		}
		if !fresh.CanCompare || !bytes.Equal(fresh.Pins, c.Pins) {
			return nil, failed("stale_connection")
		}
		if s.ready(scope) != nil {
			return nil, failed("temporarily_unavailable")
		}
		if e := s.authorizeProvider(ctx, scope); e != nil {
			return nil, e
		}
		return read(ctx, credential.Token, c.AccountID, r.StartDate, r.EndDate, offset)
	}
	if categories {
		return s.publishCategoryHistory(ctx, scope, id, r, c, page, expected, pin.Item)
	}
	first, e := scanCoverage(page, expected, pin.Item, r)
	if e != nil {
		return s.coverageFailure(ctx, scope, id, r, e)
	}
	second, e := scanCoverage(page, expected, pin.Item, r)
	if e != nil {
		return s.coverageFailure(ctx, scope, id, r, e)
	}
	if !bytes.Equal(coverageProjection(first), coverageProjection(second)) {
		return s.coverageState(ctx, scope, id, r, "provider_changed")
	}
	raw, e := json.Marshal(first)
	if e != nil || len(raw) > 2<<20 {
		return s.coverageState(ctx, scope, id, r, "limit_exceeded")
	}
	return s.repo.call(ctx, "compare_connection_coverage", scope.Actor, scope.Entity, scope.Book, id, r.StartDate, r.EndDate, string(c.Pins), string(raw))
}

// coverageFailure never returns upstream diagnostics or converts stale/revoked authority into successful evidence.
func (s *Service) coverageFailure(ctx context.Context, scope Scope, id string, r CoverageRequest, e error) (json.RawMessage, error) {
	var f *Failure
	if errors.As(e, &f) && f.Code == "stale_connection" {
		return nil, e
	}
	state := "provider_unavailable"
	if errors.As(e, &f) && f.Code == "coverage_limit" {
		state = "limit_exceeded"
	}
	return s.coverageState(ctx, scope, id, r, state)
}

// scanCoverage normalizes cached provider values through the existing exact ingestion decoder.
func scanCoverage(fetch func(int) ([]byte, error), expected plaid.Expected, item string, r CoverageRequest) ([]plaid.Transaction, error) {
	return scanHistory(fetch, expected, item, r, nil)
}

// scanHistory provides the approved response digest to category evidence collection.
func scanHistory(fetch func(int) ([]byte, error), expected plaid.Expected, item string, r CoverageRequest, retain func(plaid.Transaction, string, int) error) ([]plaid.Transaction, error) {
	rows := []plaid.Transaction{}
	seen := map[string]bool{}
	total := -1
	bytesRead := 0
	for offset := 0; offset <= 500; offset += 500 {
		raw, e := fetch(offset)
		if e != nil {
			return nil, e
		}
		bytesRead += len(raw)
		if bytesRead > 2<<20 || !validResponseJSON(raw) {
			return nil, failed("coverage_limit")
		}
		var reply struct {
			Total        *int              `json:"total_transactions"`
			Transactions []json.RawMessage `json:"transactions"`
			Accounts     []struct {
				ID      string  `json:"account_id"`
				Type    string  `json:"type"`
				Subtype *string `json:"subtype"`
			} `json:"accounts"`
			Item struct {
				ID string `json:"item_id"`
			} `json:"item"`
			Request string `json:"request_id"`
		}
		if json.Unmarshal(raw, &reply) != nil || reply.Total == nil || *reply.Total < 0 || reply.Item.ID != item || len(reply.Transactions) > 500 {
			return nil, failed("invalid_request")
		}
		if *reply.Total > 1000 {
			return nil, failed("coverage_limit")
		}
		if total < 0 {
			total = *reply.Total
		}
		if total != *reply.Total || offset+len(reply.Transactions) > total {
			return nil, failed("invalid_request")
		}
		accounts := []map[string]any{}
		for _, a := range reply.Accounts {
			if a.ID == expected.AccountID {
				accounts = append(accounts, map[string]any{"account_id": a.ID, "type": a.Type, "subtype": a.Subtype})
			}
		}
		if len(accounts) != 1 {
			return nil, failed("invalid_request")
		}
		envelope, _ := json.Marshal(map[string]any{"accounts": accounts, "added": reply.Transactions, "modified": []any{}, "removed": []any{}, "next_cursor": "coverage", "has_more": false, "request_id": reply.Request, "transactions_update_status": "HISTORICAL_UPDATE_COMPLETE"})
		decoded, e := plaid.DecodePage(envelope, expected)
		if e != nil {
			return nil, failed("invalid_request")
		}
		hash := ""
		if retain != nil {
			digest := sha256.Sum256(raw)
			hash = hex.EncodeToString(digest[:])
		}
		for _, t := range decoded.Added {
			if seen[t.TransactionID] || t.Date < r.StartDate || t.Date > r.EndDate {
				return nil, failed("invalid_request")
			}
			if retain != nil {
				if err := retain(t, hash, offset/500); err != nil {
					return nil, err
				}
			}
			seen[t.TransactionID] = true
			rows = append(rows, t)
		}
		if len(rows) == total {
			sort.Slice(rows, func(i, j int) bool { return rows[i].TransactionID < rows[j].TransactionID })
			return rows, nil
		}
		if len(reply.Transactions) != 500 {
			return nil, failed("invalid_request")
		}
	}
	return nil, failed("coverage_limit")
}

// coverageProjection compares only the independently documented core fields, ignoring order and number lexemes.
func coverageProjection(rows []plaid.Transaction) []byte {
	values := make([][]any, 0, len(rows))
	for _, r := range rows {
		values = append(values, []any{r.TransactionID, r.AccountID, r.Pending, r.PendingTransactionID, r.Date, r.CurrencyVersionID, r.Amount, r.Direction})
	}
	raw, _ := json.Marshal(values)
	return raw
}
