package server

import (
	"context"
	"encoding/json"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/connections"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type renewalStub struct {
	connectionStub
	input       connections.SourceApproval
	key, stream string
}

func (s *renewalStub) RenewApproval(_ context.Context, scope connections.Scope, stream, key string, in connections.SourceApproval) (json.RawMessage, error) {
	s.input = in
	s.key = key
	s.stream = stream
	return s.record(scope, "renew")
}

// TestSourceApprovalAPI authenticates the actor and rejects malformed/unauthorized requests before renewal.
func TestSourceApprovalAPI(t *testing.T) {
	body := `{"expected_item_generation":"9007199254740993","expected_binding_revision":"2","expected_stream_revision":"3","expires_at":"2026-12-10T00:00:00Z","resume":true}`
	for _, tc := range []struct {
		name, body, key, auth string
		want                  int
	}{
		{"current-owner", body, "same-key", "Bearer synthetic", 200},
		{"no-auth", body, "same-key", "", 401},
		{"wrong-auth", body, "same-key", "Bearer unknown", 401},
		{"missing-key", body, "", "Bearer synthetic", 400},
		{"caller-actor", strings.TrimSuffix(body, "}") + `,"actor_id":"` + connectionActor + `"}`, "same-key", "Bearer synthetic", 400},
		{"missing-resume", strings.Replace(body, `,"resume":true`, "", 1), "same-key", "Bearer synthetic", 400},
		{"null-resume", strings.Replace(body, `"resume":true`, `"resume":null`, 1), "same-key", "Bearer synthetic", 400},
		{"duplicate-key", strings.TrimSuffix(body, "}") + `,"resume":false}`, "same-key", "Bearer synthetic", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ops := &renewalStub{}
			mux := http.NewServeMux()
			mountConnections(mux, connectionAuth{}, ops)
			r := httptest.NewRequest("POST", connectionBase+"/connections/streams/"+connectionAttempt+"/renew-approval", strings.NewReader(tc.body))
			r.Header.Set("Content-Type", "application/json")
			if tc.key != "" {
				r.Header.Set("Idempotency-Key", tc.key)
			}
			if tc.auth != "" {
				r.Header.Set("Authorization", tc.auth)
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("want %d got %d", tc.want, w.Code)
			}
			if tc.want == 200 {
				if ops.calls != 1 || ops.scope.Actor != connectionActor || ops.input.ExpectedItemGeneration != "9007199254740993" || ops.key != "same-key" || !ops.input.Resume {
					t.Fatal("actor/pins changed")
				}
			} else if ops.calls != 0 {
				t.Fatal("denied request reached operation")
			}
		})
	}
}

// TestSourceApprovalAbsentComposition never substitutes a privileged backend when renewal isn't enabled.
func TestSourceApprovalAbsentComposition(t *testing.T) {
	mux := http.NewServeMux()
	mountConnections(mux, connectionAuth{}, &connectionStub{})
	r := httptest.NewRequest("POST", connectionBase+"/connections/streams/"+connectionAttempt+"/renew-approval", strings.NewReader(`{"expected_item_generation":"1","expected_binding_revision":"1","expected_stream_revision":"1","expires_at":"2026-12-10T00:00:00Z","resume":false}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer synthetic")
	r.Header.Set("Idempotency-Key", "same-key")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != 503 {
		t.Fatal("missing renewal composition accepted", w.Code)
	}
}
