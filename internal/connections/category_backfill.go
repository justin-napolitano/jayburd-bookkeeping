package connections

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/justin-napolitano/jayburd-bookkeeping/internal/ingestion/plaid"
)

// historyCategory binds minimized metadata to the normalized source identity and provider page digest.
type historyCategory struct {
	plaid.Transaction
	Category   plaid.PersonalFinanceCategory `json:"category"`
	PageIndex  int                           `json:"page_index"`
	PageSHA256 string                        `json:"page_sha256"`
}

// scanCategoryHistory validates the same bounded pages as coverage and preserves category evidence.
func scanCategoryHistory(fetch func(int) ([]byte, error), expected plaid.Expected, item string, window CoverageRequest) ([]historyCategory, []byte, error) {
	evidence := map[string]historyCategory{}
	rows, err := scanHistory(fetch, expected, item, window, func(row plaid.Transaction, hash string, index int) error {
		category, err := plaid.TransactionCategory(row)
		if err != nil {
			return err
		}
		evidence[row.TransactionID] = historyCategory{row, category, index, hash}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	result := make([]historyCategory, 0, len(rows))
	categories := make([]plaid.PersonalFinanceCategory, 0, len(rows))
	for _, row := range rows {
		item := evidence[row.TransactionID]
		result = append(result, item)
		categories = append(categories, item.Category)
	}
	projection, err := json.Marshal([]any{json.RawMessage(coverageProjection(rows)), categories})
	return result, projection, err
}

// publishCategoryHistory compares successive complete cached reads before one fenced publication.
func (s *Service) publishCategoryHistory(ctx context.Context, scope Scope, id string, window CoverageRequest, c coverageContext, fetch func(int) ([]byte, error), expected plaid.Expected, item string) (json.RawMessage, error) {
	first, projection, err := scanCategoryHistory(fetch, expected, item, window)
	if err != nil {
		return s.coverageFailure(ctx, scope, id, window, err)
	}
	_, repeat, err := scanCategoryHistory(fetch, expected, item, window)
	if err != nil {
		return s.coverageFailure(ctx, scope, id, window, err)
	}
	if !bytes.Equal(projection, repeat) {
		return s.coverageState(ctx, scope, id, window, "provider_changed")
	}
	raw, err := json.Marshal(first)
	if err != nil || len(raw) > 2<<20 {
		return s.coverageState(ctx, scope, id, window, "limit_exceeded")
	}
	if s.ready(scope) != nil {
		return nil, failed("temporarily_unavailable")
	}
	return s.repo.call(ctx, "publish_category_history", scope.Actor, scope.Entity, scope.Book, id, window.StartDate, window.EndDate, string(c.Pins), string(raw))
}
