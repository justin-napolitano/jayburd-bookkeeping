package connections

import (
	"bytes"
	"strings"
	"testing"
)

// TestCategoryHistoryProjection detects category corrections even when money is unchanged.
func TestCategoryHistoryProjection(t *testing.T) {
	window := CoverageRequest{StartDate: "2026-01-01", EndDate: "2026-01-03"}
	snapshot := func(primary string) ([]historyCategory, []byte, error) {
		row := strings.TrimSuffix(coverageRow("TxnA", "12.50"), "}")
		payload := coverageFixture(1, row+`,"personal_finance_category":{"primary":"`+primary+`","detailed":"TRAVEL_LODGING","version":"v2","confidence_level":"HIGH"}}`)
		return scanCategoryHistory(func(int) ([]byte, error) { return payload, nil }, coverageExpected(), "ItemA", window)
	}
	first, a, err := snapshot("TRAVEL")
	if err != nil || len(first) != 1 || first[0].Category.Primary == nil || *first[0].Category.Primary != "TRAVEL" || len(first[0].PageSHA256) != 64 {
		t.Fatal("missing provider evidence", err)
	}
	_, b, err := snapshot("FOOD_AND_DRINK")
	if err != nil || bytes.Equal(a, b) {
		t.Fatal("category correction was missed", err)
	}
}
