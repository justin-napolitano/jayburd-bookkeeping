package ownercli

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestIPv4TLSRecovery reaches a synthetic IPv4 server while retaining certificate and redirect checks.
func TestIPv4TLSRecovery(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || net.ParseIP(host).To4() == nil {
			t.Error("request did not use IPv4")
		}
		if r.URL.Path == "/api/auth-config" {
			reply(w, publicConfig{"synthetic-api-key", "jayburd-bookkeeping-dev.firebaseapp.com", "jayburd-bookkeeping-dev"})
			return
		}
		http.Redirect(w, r, "/api/auth-config", http.StatusFound)
	}))
	defer s.Close()
	c, err := New("production", filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	c.base = s.URL
	tr := ipv4Transport()
	defer tr.CloseIdleConnections()
	c.http.Transport = tr
	if _, _, err := c.exchange(context.Background(), "GET", s.URL+"/api/auth-config", "", "", "", nil); err == nil {
		t.Fatal("untrusted TLS certificate accepted")
	}
	tr.TLSClientConfig = s.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	prompted := false
	stop := fmt.Errorf("stop before synthetic password entry")
	err = c.Login(context.Background(), "owner@example.invalid", func(string) (string, error) {
		prompted = true
		return "", stop
	})
	if !prompted || err != ErrSession {
		t.Fatalf("verified IPv4 configuration did not reach prompt: %v", err)
	}
	if _, code, err := c.exchange(context.Background(), "GET", s.URL+"/redirect", "", "", "", nil); err == nil || code != http.StatusFound {
		t.Fatal("IPv4 transport followed redirect")
	}
}

// TestLoginSetupErrorNeverPrompts distinguishes bootstrap failure without exposing response text.
func TestLoginSetupErrorNeverPrompts(t *testing.T) {
	c, _ := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprint(w, password)
	})
	err := c.Login(context.Background(), "owner@example.invalid", func(string) (string, error) {
		t.Fatal("prompted after failed public configuration")
		return "", nil
	})
	if err != ErrLoginSetup || strings.Contains(err.Error(), password) {
		t.Fatal("missing safe setup diagnostic")
	}
}

const entity = "00000000-0000-4000-8000-000000000001"
const book = "00000000-0000-4000-8000-000000000002"
const stream = "00000000-0000-4000-8000-000000000003"
const password = "synthetic-secret-password"
const refresh = "synthetic-secret-refresh"

var token = syntheticToken("synthetic-owner")

func syntheticToken(subject string) string {
	b, _ := json.Marshal(map[string]any{"iss": "https://securetoken.google.com/jayburd-bookkeeping-dev", "aud": "jayburd-bookkeeping-dev", "sub": subject, "firebase": map[string]string{"sign_in_second_factor": "totp"}})
	return "synthetic." + base64.RawURLEncoding.EncodeToString(b) + ".signature"
}

func fixtureClient(t *testing.T, handler http.HandlerFunc) (*Client, func()) {
	t.Helper()
	c, e := New("production", filepath.Join(t.TempDir(), "state"))
	if e != nil {
		t.Fatal(e)
	}
	c.base = "https://synthetic.invalid"
	c.identity = c.base
	c.secure = c.base
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Result(), nil
	})
	return c, func() {}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func authHandler(w http.ResponseWriter, r *http.Request) bool {
	switch r.URL.Path {
	case "/api/auth-config":
		reply(w, publicConfig{"synthetic-api-key", "jayburd-bookkeeping-dev.firebaseapp.com", "jayburd-bookkeeping-dev"})
	case "/v1/accounts:signInWithPassword":
		var v map[string]any
		_ = json.NewDecoder(r.Body).Decode(&v)
		if v["password"] != password || v["email"] != "owner@example.invalid" {
			w.WriteHeader(400)
			return true
		}
		reply(w, map[string]any{"mfaPendingCredential": "synthetic-pending", "mfaInfo": []any{map[string]any{"mfaEnrollmentId": "synthetic-factor", "totpInfo": map[string]any{}}}})
	case "/v2/accounts/mfaSignIn:finalize":
		var v struct {
			Pending    string `json:"mfaPendingCredential"`
			Enrollment string `json:"mfaEnrollmentId"`
			TOTP       struct {
				Code string `json:"verificationCode"`
			} `json:"totpVerificationInfo"`
		}
		if json.NewDecoder(r.Body).Decode(&v) != nil || v.Pending != "synthetic-pending" || v.Enrollment != "synthetic-factor" || v.TOTP.Code != "123456" {
			w.WriteHeader(400)
			return true
		}
		reply(w, map[string]string{"idToken": token, "refreshToken": refresh})
	case "/v1/token":
		reply(w, map[string]string{"id_token": token, "refresh_token": refresh})
	case "/v1/workspace":
		if r.Header.Get("Authorization") != "Bearer "+token {
			w.WriteHeader(401)
		} else {
			reply(w, map[string]any{"entities": []any{}})
		}
	default:
		return false
	}
	return true
}
func syntheticPrompt(label string) (string, error) {
	if label == "Password: " {
		return password, nil
	}
	return "123456", nil
}

// TestManagedLoginAndSession proves password/TOTP, private persistence, refresh and explicit local logout.
func TestManagedLoginAndSession(t *testing.T) {
	c, _ := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !authHandler(w, r) {
			t.Error("unexpected route")
			w.WriteHeader(404)
		}
	})
	var out, diag bytes.Buffer
	if e := runWithClient(context.Background(), c, []string{"auth", "login", "--email", "owner@example.invalid"}, &out, &diag, syntheticPrompt); e != nil {
		t.Fatal(e)
	}
	for _, secret := range []string{password, refresh, token, "123456"} {
		if strings.Contains(out.String()+diag.String(), secret) {
			t.Fatal("credential exposed")
		}
	}
	info, e := os.Stat(c.file("session"))
	if e != nil || info.Mode().Perm() != 0600 {
		t.Fatal("session permissions")
	}
	stored, e := os.ReadFile(c.file("session"))
	if e != nil || bytes.Contains(stored, []byte(password)) || bytes.Contains(stored, []byte(token)) {
		t.Fatal("non-refresh secret persisted")
	}
	c.token = ""
	if _, e = c.API(context.Background(), "GET", "/v1/workspace", "", nil); e != nil {
		t.Fatal("refresh failed", e)
	}
	if e = c.Logout(); e != nil {
		t.Fatal(e)
	}
	if _, e = c.API(context.Background(), "GET", "/v1/workspace", "", nil); e != ErrSession {
		t.Fatal("logout retained access")
	}
}

// TestLoginDeniesIncompleteOrUnenrolledIdentity never persists a first-factor-only or rejected API identity.
func TestLoginDeniesIncompleteOrUnenrolledIdentity(t *testing.T) {
	for _, which := range []string{"no-mfa", "rejected-principal", "oversized", "redirect"} {
		t.Run(which, func(t *testing.T) {
			c, _ := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/accounts:signInWithPassword" && which == "no-mfa" {
					reply(w, map[string]string{"idToken": token, "refreshToken": refresh})
					return
				}
				if r.URL.Path == "/v1/workspace" && which == "rejected-principal" {
					w.WriteHeader(401)
					fmt.Fprint(w, password)
					return
				}
				if r.URL.Path == "/api/auth-config" && which == "oversized" {
					fmt.Fprint(w, strings.Repeat("x", (2<<20)+1))
					return
				}
				if r.URL.Path == "/api/auth-config" && which == "redirect" {
					w.Header().Set("Location", "https://example.invalid/credential-target")
					w.WriteHeader(302)
					return
				}
				if !authHandler(w, r) {
					t.Fatal("unexpected route")
				}
			})
			if e := c.Login(context.Background(), "owner@example.invalid", syntheticPrompt); e == nil {
				t.Fatal("invalid login accepted")
			}
			if _, e := os.Stat(c.file("session")); !os.IsNotExist(e) {
				t.Fatal("invalid session persisted")
			}
		})
	}
}

// TestLostMutationReplyReplaysSavedRequest uses an independently counted synthetic committed effect.
func TestLostMutationReplyReplaysSavedRequest(t *testing.T) {
	var first []byte
	posts, reads, effects := 0, 0, 0
	c, _ := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		if authHandler(w, r) {
			return
		}
		if strings.HasSuffix(r.URL.Path, "/status") {
			reads++
			reply(w, map[string]string{"item_generation": "9007199254740993", "binding_revision": "2", "stream_revision": "3"})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/renew-approval") {
			posts++
			var body json.RawMessage
			if json.NewDecoder(r.Body).Decode(&body) != nil {
				t.Fatal("body")
			}
			if r.Header.Get("Idempotency-Key") != "same-request" {
				t.Fatal("key changed")
			}
			if posts == 1 {
				first = append([]byte(nil), body...)
				effects++
				w.WriteHeader(503)
				fmt.Fprint(w, password)
				return
			}
			if !bytes.Equal(first, body) {
				t.Fatal("retry changed request")
			}
			reply(w, map[string]any{"queued": true})
			return
		}
		w.WriteHeader(404)
	})
	if e := c.writePrivate("session", session{c.profile, publicConfig{"synthetic-api-key", "jayburd-bookkeeping-dev.firebaseapp.com", "jayburd-bookkeeping-dev"}, refresh, "synthetic-owner"}); e != nil {
		t.Fatal(e)
	}
	args := []string{"sync", "resume", "--entity", entity, "--book", book, "--stream", stream, "--authorize-for", "60d", "--request-id", "same-request"}
	var out, diag bytes.Buffer
	if e := runWithClient(context.Background(), c, args, &out, &diag, nil); e == nil {
		t.Fatal("lost response accepted")
	}
	if strings.Contains(diag.String(), password) || !strings.Contains(diag.String(), "same-request") {
		t.Fatal("unsafe/missing recovery diagnostic")
	}
	// Simulate a new process: token and object state are not reused, only private durable files.
	c.token = ""
	if e := runWithClient(context.Background(), c, args, &out, &diag, nil); e != nil {
		t.Fatal(e)
	}
	if posts != 2 || reads != 1 || effects != 1 {
		t.Fatalf("effects/posts/status: %d/%d/%d", effects, posts, reads)
	}
	changed := append([]string(nil), args...)
	changed[9] = "1h"
	if e := runWithClient(context.Background(), c, changed, &out, &diag, nil); e == nil || posts != 2 {
		t.Fatal("changed intent reused key")
	}
	var body map[string]any
	_ = json.Unmarshal(first, &body)
	if body["expected_item_generation"] != "9007199254740993" || body["resume"] != true {
		t.Fatal("pins or explicit resume changed")
	}
}

// TestConcurrentRequestReservation prevents two bodies from overwriting the durable first request.
func TestConcurrentRequestReservation(t *testing.T) {
	c, e := New("production", filepath.Join(t.TempDir(), "state"))
	if e != nil {
		t.Fatal(e)
	}
	plans := []mutation{{c.profile, "/v1/a", "resume:7d:", json.RawMessage(`{"pin":"first"}`), "synthetic-owner"}, {c.profile, "/v1/a", "resume:7d:", json.RawMessage(`{"pin":"second"}`), "synthetic-owner"}}
	got := make(chan mutation, 2)
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, p := range plans {
		wg.Add(1)
		go func(p mutation) {
			defer wg.Done()
			m, e := c.saveMutation("request-concurrent", p)
			got <- m
			errs <- e
		}(p)
	}
	wg.Wait()
	for range plans {
		if e := <-errs; e != nil {
			t.Fatal(e)
		}
	}
	a, b := <-got, <-got
	if !bytes.Equal(a.Body, b.Body) {
		t.Fatal("concurrent saved work diverged")
	}
}

// TestSavedRequestRejectsDifferentOwner prevents replay into another actor's idempotency scope.
func TestSavedRequestRejectsDifferentOwner(t *testing.T) {
	posts := 0
	c, _ := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && strings.Contains(r.URL.Path, "/connections/") {
			posts++
		}
		if !authHandler(w, r) {
			w.WriteHeader(404)
		}
	})
	if err := c.Login(context.Background(), "owner@example.invalid", syntheticPrompt); err != nil {
		t.Fatal(err)
	}
	plan := mutation{c.profile, streamPath(selectedScope{entity, book, stream}) + "/operations", "request::", json.RawMessage(`{"action":"request"}`), "another-owner"}
	if _, err := c.saveMutation("request-owner-test", plan); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	err := runWithClient(context.Background(), c, []string{"sync", "request", "--entity", entity, "--book", book, "--stream", stream, "--request-id", "owner-test"}, &out, &diag, nil)
	if err == nil || posts != 0 {
		t.Fatal("cross-owner request sent")
	}
}

// TestRefreshRejectsChangedSubject never sends a refreshed identity for another owner to the API.
func TestRefreshRejectsChangedSubject(t *testing.T) {
	apiCalls := 0
	c, _ := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/token" {
			reply(w, map[string]string{"id_token": syntheticToken("another-owner"), "refresh_token": refresh})
			return
		}
		apiCalls++
		w.WriteHeader(500)
	})
	if err := c.writePrivate("session", session{c.profile, publicConfig{"synthetic-api-key", "jayburd-bookkeeping-dev.firebaseapp.com", "jayburd-bookkeeping-dev"}, refresh, "synthetic-owner"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.API(context.Background(), "GET", "/v1/workspace", "", nil); err != ErrSession || apiCalls != 0 {
		t.Fatal("changed refresh subject accepted")
	}
}

// TestScopeAndLocalStateBounds prevents path/credential forwarding and loose session permissions.
func TestScopeAndLocalStateBounds(t *testing.T) {
	c, _ := New("production", filepath.Join(t.TempDir(), "state"))
	for _, p := range []string{"https://example.invalid/v1/workspace", "//example.invalid/v1/workspace", "/v1/workspace?token=x", "/v1/a#x"} {
		if _, e := c.API(context.Background(), "GET", p, "", nil); e == nil {
			t.Fatal("invalid API path accepted")
		}
	}
	if _, e := New("corporate", t.TempDir()); e == nil {
		t.Fatal("unknown profile accepted")
	}
	if e := c.writePrivate("session", session{c.profile, publicConfig{}, refresh, "synthetic-owner"}); e != nil {
		t.Fatal(e)
	}
	if os.Chmod(c.file("session"), 0644) != nil {
		t.Fatal("chmod")
	}
	var s session
	if c.readPrivate("session", &s) == nil {
		t.Fatal("loose secret permissions accepted")
	}
}

// TestCoverageCLIExplicitRead proves canonical dates, scoped POST bytes, and no mutation identity or provider work by default.
func TestCoverageCLIExplicitRead(t *testing.T) {
	for _, verify := range []bool{false, true} {
		t.Run(fmt.Sprint(verify), func(t *testing.T) {
			calls := 0
			c, _ := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
				if authHandler(w, r) {
					return
				}
				calls++
				if r.URL.Path != streamPath(selectedScope{entity, book, stream})+"/coverage" || r.Method != "POST" || r.Header.Get("Idempotency-Key") != "" {
					t.Fatal("wrong coverage request")
				}
				var v map[string]any
				if json.NewDecoder(r.Body).Decode(&v) != nil || len(v) != 3 || v["start_date"] != "2026-01-01" || v["end_date"] != "2026-03-01" || v["verify_provider"] != verify {
					t.Fatal("wrong window", v)
				}
				reply(w, map[string]any{"profile": "sync-coverage-v1"})
			})
			if e := c.Login(context.Background(), "owner@example.invalid", syntheticPrompt); e != nil {
				t.Fatal(e)
			}
			args := []string{"sync", "coverage", "--entity", entity, "--book", book, "--stream", stream, "--days", "60", "--through", "2026-03-01"}
			if verify {
				args = append(args, "--verify-provider")
			}
			var out, diag bytes.Buffer
			if e := runWithClient(context.Background(), c, args, &out, &diag, nil); e != nil || calls != 1 || !strings.Contains(out.String(), "sync-coverage-v1") {
				t.Fatal("coverage", e, out.String())
			}
			for _, bad := range [][]string{{"sync", "status", "--verify-provider=false"}, {"sync", "coverage", "--days", "91"}, {"sync", "coverage", "--through", "2099-01-01"}, {"sync", "coverage", "--request-id", "mutation"}} {
				bad = append(bad, "--entity", entity, "--book", book, "--stream", stream)
				if e := runWithClient(context.Background(), c, bad, &out, &diag, nil); e == nil {
					t.Fatal("invalid read accepted")
				}
			}
			if calls != 1 {
				t.Fatal("invalid flags sent API requests")
			}
		})
	}
}

// TestReadFailureAndOuterDeadline models a platform timeout without exposing its diagnostic body or retrying a read.
func TestReadFailureAndOuterDeadline(t *testing.T) {
	for _, status := range []int{504, 503, 401} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			calls := 0
			c, _ := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
				if authHandler(w, r) {
					return
				}
				calls++
				deadline, ok := r.Context().Deadline()
				if !ok || time.Until(deadline) <= 45*time.Second || time.Until(deadline) > 61*time.Second {
					t.Fatal("client deadline cannot outlive the gateway cold-start budget")
				}
				w.WriteHeader(status)
				fmt.Fprint(w, password+" private SQL/provider detail")
			})
			if e := c.Login(context.Background(), "owner@example.invalid", syntheticPrompt); e != nil {
				t.Fatal(e)
			}
			_, e := c.API(context.Background(), "POST", streamPath(selectedScope{entity, book, stream})+"/coverage", "", json.RawMessage(`{}`))
			if e == nil || calls != 1 {
				t.Fatal("failed read retried or accepted")
			}
			if status == 401 {
				if e != ErrSession {
					t.Fatal("identity recovery changed")
				}
				return
			}
			if !errors.Is(e, ErrRequest) || !strings.Contains(e.Error(), fmt.Sprint(status)) || strings.Contains(e.Error(), "request ID") || strings.Contains(e.Error(), password) || strings.Contains(e.Error(), "SQL") {
				t.Fatal("unsafe or mutation-style read advice", e)
			}
		})
	}
}

// TestCategoryBackfillCLI separates a successful zero-change replay from an uncompleted scan.
func TestCategoryBackfillCLI(t *testing.T) {
	for _, completed := range []bool{true, false} {
		t.Run(fmt.Sprint(completed), func(t *testing.T) {
			c, _ := fixtureClient(t, func(w http.ResponseWriter, r *http.Request) {
				if authHandler(w, r) {
					return
				}
				var body map[string]any
				if r.Method != "POST" || r.URL.Path != streamPath(selectedScope{entity, book, stream})+"/category-backfill" || json.NewDecoder(r.Body).Decode(&body) != nil || body["verify_provider"] != true || body["start_date"] != "2026-01-01" || body["end_date"] != "2026-03-01" {
					t.Fatal("incorrect backfill request")
				}
				if completed {
					reply(w, map[string]any{"profile": "plaid-category-history-v1", "inserted_count": 0})
					return
				}
				reply(w, map[string]any{"profile": "sync-coverage-v1", "provider_comparison": map[string]any{"state": "provider_changed"}})
			})
			if err := c.Login(context.Background(), "owner@example.invalid", syntheticPrompt); err != nil {
				t.Fatal(err)
			}
			var out, diag bytes.Buffer
			err := runWithClient(context.Background(), c, []string{"sync", "category-backfill", "--entity", entity, "--book", book, "--stream", stream, "--through", "2026-03-01"}, &out, &diag, nil)
			if (err == nil) != completed || out.Len() == 0 {
				t.Fatal("incorrect exit or receipt", err)
			}
		})
	}
}
