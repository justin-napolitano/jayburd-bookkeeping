package transfer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/justin-napolitano/jayburd-bookkeeping/internal/ledger"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/observer"
)

var uuid = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var subject = regexp.MustCompile(`^[0-9]{10,30}$`)
var email = regexp.MustCompile(`^[a-z][a-z0-9-]{4,62}@[a-z][a-z0-9-]{4,62}\.iam\.gserviceaccount\.com$`)

// ValidAudience accepts only an explicit HTTPS origin, never an ambient or request-selected verifier audience.
func ValidAudience(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && !strings.Contains(raw, "#") && u.RawPath == ""
}

// Handler mounts owner-control routes and a separately authenticated workload read route.
func Handler(auth ledger.Authenticator, verifier observer.TokenVerifier, audience string, ops Operations) (http.Handler, error) {
	if auth == nil || verifier == nil || ops == nil || !ValidAudience(audience) {
		return nil, errors.New("transfer_configuration_rejected")
	}
	mux := http.NewServeMux()
	base := "/v1/entities/{entity}/books/{book}/transaction-transfers"
	mux.HandleFunc("POST "+base+"/grants", endpoint(auth, verifier, audience, ops, "authorize"))
	mux.HandleFunc("POST "+base+"/grants/{grant}/revoke", endpoint(auth, verifier, audience, ops, "revoke"))
	mux.HandleFunc("POST "+base+"/query", endpoint(auth, verifier, audience, ops, "query"))
	return mux, nil
}

// problem has a closed, payload-free error envelope; no upstream errors are returned.
func problem(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/problem+json")
	if status == 401 {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	if status == 503 {
		w.Header().Set("Retry-After", "1")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"type": "https://bookkeeping.example.invalid/problems/" + code, "status": status, "code": code})
}

// endpoint authenticates before reading private selectors and never accepts owner identity from the workload body.
func endpoint(auth ledger.Authenticator, verifier observer.TokenVerifier, audience string, ops Operations, action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		values := r.Header.Values("Authorization")
		if len(values) != 1 || !strings.HasPrefix(values[0], "Bearer ") || len(values[0]) > 16384 || action == "query" && len(r.Header.Values("X-Serverless-Authorization")) != 0 {
			problem(w, 401, "unauthenticated")
			return
		}
		token := strings.TrimPrefix(values[0], "Bearer ")
		if token == "" || strings.ContainsAny(token, " \r\n\t,") {
			problem(w, 401, "unauthenticated")
			return
		}
		request := Request{Entity: r.PathValue("entity"), Book: r.PathValue("book"), Grant: r.PathValue("grant")}
		if action == "query" {
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			claims, err := verifier.Verify(ctx, token, audience)
			deadlineErr := ctx.Err()
			cancel()
			now := time.Now().Unix()
			if err != nil || deadlineErr != nil || claims.Issuer != "https://accounts.google.com" || claims.Audience != audience || !claims.EmailVerified || !subject.MatchString(claims.Subject) || !email.MatchString(claims.Email) || claims.IssuedAt <= 0 || claims.IssuedAt > now || claims.Expires <= now || claims.Expires <= claims.IssuedAt || claims.Expires-claims.IssuedAt > 3600 {
				problem(w, 401, "unauthenticated")
				return
			}
			request.Subject, request.Email = claims.Subject, claims.Email
		} else {
			actor, err := auth.Authenticate(r.Context(), token)
			if err != nil || actor == "" {
				problem(w, 401, "unauthenticated")
				return
			}
			request.Actor = actor
		}
		if !uuid.MatchString(request.Entity) || !uuid.MatchString(request.Book) || action == "revoke" && !uuid.MatchString(request.Grant) || r.URL.RawQuery != "" || r.URL.ForceQuery || len(r.Header.Values("Idempotency-Key")) != 0 || len(r.Header.Values("Content-Encoding")) != 0 || len(r.Header.Values("Content-Type")) != 1 || r.Header.Get("Content-Type") != "application/json" {
			problem(w, 400, "invalid_transfer")
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
		if err != nil || !utf8.Valid(body) {
			problem(w, 400, "invalid_transfer")
			return
		}
		if action == "revoke" && string(body) != "{}" {
			problem(w, 400, "invalid_transfer")
			return
		}
		request.Body = string(body)
		var result json.RawMessage
		switch action {
		case "authorize":
			result, err = ops.Authorize(r.Context(), request)
		case "revoke":
			result, err = ops.Revoke(r.Context(), request)
		default:
			result, err = ops.Query(r.Context(), request)
		}
		if err != nil {
			var f *ledger.Failure
			if errors.As(err, &f) {
				problem(w, f.Status, f.Code)
			} else {
				problem(w, 503, "temporarily_unavailable")
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(result)
	}
}
