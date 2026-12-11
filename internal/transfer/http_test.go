package transfer

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/justin-napolitano/jayburd-bookkeeping/internal/observer"
)

type authStub struct{ calls int }

func (a *authStub) Authenticate(context.Context, string) (string, error) {
	a.calls++
	return "00000000-0000-4000-8000-000000000001", nil
}

type verifyStub struct {
	claims observer.VerifiedToken
	err    error
	calls  int
}

func (v *verifyStub) Verify(context.Context, string, string) (observer.VerifiedToken, error) {
	v.calls++
	return v.claims, v.err
}

type opsStub struct {
	calls   int
	request Request
}

func (o *opsStub) Authorize(_ context.Context, r Request) (json.RawMessage, error) {
	o.calls++
	o.request = r
	return json.RawMessage(`{"granted":true}`), nil
}
func (o *opsStub) Revoke(_ context.Context, r Request) (json.RawMessage, error) {
	o.calls++
	o.request = r
	return json.RawMessage(`{"revoked":true}`), nil
}
func (o *opsStub) Query(_ context.Context, r Request) (json.RawMessage, error) {
	o.calls++
	o.request = r
	return json.RawMessage(`{"records":[]}`), nil
}

const audience = "https://jayburd-api.example.com"
const route = "/v1/entities/00000000-0000-4000-8000-000000000002/books/00000000-0000-4000-8000-000000000003/transaction-transfers"

func claims() observer.VerifiedToken {
	n := time.Now().Unix()
	return observer.VerifiedToken{Issuer: "https://accounts.google.com", Audience: audience, Subject: "100000000000000000001", Email: "transfer-worker@synthetic-project.iam.gserviceaccount.com", EmailVerified: true, IssuedAt: n - 10, Expires: n + 300}
}

// TestWorkloadIdentityNeverBecomesOwner proves machine reads do not use the human authenticator.
func TestWorkloadIdentityNeverBecomesOwner(t *testing.T) {
	a, v, o := &authStub{}, &verifyStub{claims: claims()}, &opsStub{}
	h, err := Handler(a, v, audience, o)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", route+"/query", strings.NewReader(`{"actor":"untrusted"}`))
	r.Header.Set("Authorization", "Bearer synthetic")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || a.calls != 0 || o.calls != 1 || o.request.Actor != "" || o.request.Subject != v.claims.Subject || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("identity boundary failed")
	}
}

// TestForgedOrExpiredWorkloadsCannotRead covers every signed identity policy field before SQL.
func TestForgedOrExpiredWorkloadsCannotRead(t *testing.T) {
	for _, change := range []func(*observer.VerifiedToken){func(c *observer.VerifiedToken) { c.Issuer = "untrusted" }, func(c *observer.VerifiedToken) { c.Audience = "https://other.example" }, func(c *observer.VerifiedToken) { c.EmailVerified = false }, func(c *observer.VerifiedToken) { c.Email = "owner@example.com" }, func(c *observer.VerifiedToken) { c.Subject = "caller-selected-actor" }, func(c *observer.VerifiedToken) { c.Expires = 1 }, func(c *observer.VerifiedToken) { c.IssuedAt = time.Now().Unix() + 60 }} {
		c := claims()
		change(&c)
		v, o := &verifyStub{claims: c}, &opsStub{}
		h, _ := Handler(&authStub{}, v, audience, o)
		r := httptest.NewRequest("POST", route+"/query", strings.NewReader(`{}`))
		r.Header.Set("Authorization", "Bearer synthetic")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 401 || o.calls != 0 {
			t.Fatal("invalid workload accepted")
		}
	}
}

// TestTransferTransportRejectsAmbiguity prevents private selectors and credentials from drifting into alternate transports.
func TestTransferTransportRejectsAmbiguity(t *testing.T) {
	for _, kind := range []string{"query_string", "duplicate_auth", "duplicate_type", "encoding", "command_key", "serverless_header", "wrong_type", "force_query"} {
		t.Run(kind, func(t *testing.T) {
			o := &opsStub{}
			h, _ := Handler(&authStub{}, &verifyStub{claims: claims()}, audience, o)
			r := httptest.NewRequest("POST", route+"/query", strings.NewReader(`{}`))
			r.Header.Set("Authorization", "Bearer synthetic")
			r.Header.Set("Content-Type", "application/json")
			switch kind {
			case "query_string":
				r.URL.RawQuery = "cursor=private"
			case "duplicate_auth":
				r.Header.Add("Authorization", "Bearer second")
			case "duplicate_type":
				r.Header.Add("Content-Type", "application/json")
			case "encoding":
				r.Header.Set("Content-Encoding", "gzip")
			case "command_key":
				r.Header.Set("Idempotency-Key", "unexpected")
			case "serverless_header":
				r.Header.Set("X-Serverless-Authorization", "Bearer other")
			case "wrong_type":
				r.Header.Set("Content-Type", "text/plain")
			case "force_query":
				r.URL.ForceQuery = true
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code < 400 || o.calls != 0 {
				t.Fatal("ambiguous transfer accepted")
			}
		})
	}
}

// TestGrantUsesVerifiedOwner keeps administrative delegation out of the machine verifier.
func TestGrantUsesVerifiedOwner(t *testing.T) {
	a, v, o := &authStub{}, &verifyStub{err: errors.New("private verifier detail")}, &opsStub{}
	h, _ := Handler(a, v, audience, o)
	r := httptest.NewRequest("POST", route+"/grants", strings.NewReader(`{}`))
	r.Header.Set("Authorization", "Bearer synthetic-owner")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || a.calls != 1 || v.calls != 0 || o.request.Actor == "" || o.request.Subject != "" {
		t.Fatal("owner delegation authentication failed")
	}
}
