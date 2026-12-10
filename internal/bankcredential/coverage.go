package bankcredential

import (
	"context"
	"encoding/json"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/connections"
)

// ReadCoverage unwraps only an original-owner stream reference after current scoped SQL/key authorization.
func (s *scopedStore) ReadCoverage(ctx context.Context, stream, first, last string, pins json.RawMessage, r connections.CredentialReference) (connections.StoredCredential, error) {
	if !validID(stream) || s.authorizeReference(ctx, r) != nil {
		return connections.StoredCredential{}, ErrUnavailable
	}
	raw, e := call(ctx, s.parent.db, "SELECT integration.coverage_bank_credential($1,$2,$3,$4,$5,$6,$7)::text", s.scope.Actor, s.scope.Entity, s.scope.Book, stream, first, last, string(pins))
	var out struct {
		Envelope *Envelope `json:"envelope"`
	}
	if e != nil || json.Unmarshal(raw, &out) != nil || out.Envelope == nil || s.bankEnvelope(out.Envelope) != nil {
		return connections.StoredCredential{}, ErrUnavailable
	}
	token, e := Open(ctx, s.parent.wrapper, Binding{s.scope.Entity, s.scope.Book, r}, *out.Envelope)
	if e != nil {
		return connections.StoredCredential{}, e
	}
	return connections.StoredCredential{Reference: r, Token: token}, nil
}
