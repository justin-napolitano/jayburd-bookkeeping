package connections

import (
	"context"
	"encoding/json"
	"time"
)

// SourceApproval renews local owner permission; it never renews a bank credential.
type SourceApproval struct {
	ExpectedItemGeneration  string `json:"expected_item_generation"`
	ExpectedBindingRevision string `json:"expected_binding_revision"`
	ExpectedStreamRevision  string `json:"expected_stream_revision"`
	ExpiresAt               string `json:"expires_at"`
	Resume                  bool   `json:"resume"`
}

// RenewApproval uses current SQL authority even when provider enrollment is expired.
// SQL owns finite duration, current pins, original ownership and receipt replay.
func (s *Service) RenewApproval(ctx context.Context, scope Scope, stream, key string, input SourceApproval) (json.RawMessage, error) {
	if err := s.readReady(scope); err != nil {
		return nil, err
	}
	expiry, err := time.Parse(time.RFC3339, input.ExpiresAt)
	if !validID(stream) || !keyRE.MatchString(key) || !validRevision(input.ExpectedItemGeneration) || !validRevision(input.ExpectedBindingRevision) || !validRevision(input.ExpectedStreamRevision) || err != nil || expiry.UTC().Format(time.RFC3339) != input.ExpiresAt {
		return nil, failed("invalid_request")
	}
	return s.repo.call(ctx, "renew_source_approval", scope.Actor, scope.Entity, scope.Book, stream, key, jsonText(input))
}
