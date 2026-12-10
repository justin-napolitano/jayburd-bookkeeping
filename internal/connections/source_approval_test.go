package connections

import (
	"context"
	"encoding/json"
	"testing"
)

// TestSourceApprovalTransport preserves exact pins and replayable past deadlines; SQL owns current authority.
func TestSourceApprovalTransport(t *testing.T) {
	r := &operationRepo{}
	s := &Service{repo: r}
	in := SourceApproval{"9007199254740993", "2", "3", "2026-01-01T00:00:00Z", true}
	if _, e := s.RenewApproval(context.Background(), scope, attemptID, "renew", in); e != nil {
		t.Fatal(e)
	}
	var wire SourceApproval
	if r.op != "renew_source_approval" || json.Unmarshal([]byte(r.args[5].(string)), &wire) != nil || wire != in {
		t.Fatal("approval identity changed")
	}
	for _, bad := range []SourceApproval{{"01", "2", "3", in.ExpiresAt, true}, {"1", "2", "3", "2026-01-01T00:00:00+00:00", true}, {"1", "2", "3", "2026-01-01T00:00:00.5Z", true}} {
		before := r.calls
		if _, e := s.RenewApproval(context.Background(), scope, attemptID, "renew", bad); e == nil || r.calls != before {
			t.Fatal("invalid renewal reached SQL")
		}
	}
}
