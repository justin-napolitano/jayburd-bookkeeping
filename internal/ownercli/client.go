// Package ownercli is the owner-facing HTTPS client. It never has database authority.
package ownercli

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var ErrSession = errors.New("session unavailable; run jayburd auth login")
var ErrLoginSetup = errors.New("login setup unavailable before password entry; check connectivity or retry with --ipv4 before auth")
var ErrRequest = errors.New("request unavailable")

// readFailure exposes only an HTTP status; read retries never invent a mutation identity.
type readFailure struct{ status int }

func (e readFailure) Error() string {
	if e.status == 0 {
		return "read unavailable; check connectivity and retry this command"
	}
	return fmt.Sprintf("read unavailable (HTTP %d); retry this command", e.status)
}

func (readFailure) Unwrap() error { return ErrRequest }

var identifier = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var requestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,96}$`)

// Client fixes provider endpoints independently from task and API response data.
type Client struct {
	profile, base, identity, secure, dir string
	http                                 *http.Client
	token                                string
	subject                              string
	tokenUntil                           time.Time
}

type publicConfig struct {
	APIKey     string `json:"apiKey"`
	AuthDomain string `json:"authDomain"`
	ProjectID  string `json:"projectId"`
}
type session struct {
	Profile string       `json:"profile"`
	Config  publicConfig `json:"config"`
	Refresh string       `json:"refreshToken"`
	Subject string       `json:"subject"`
}

// ipv4Transport preserves default proxy/TLS policy while selecting IPv4 for this client only.
func ipv4Transport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	d := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	t.DialContext = func(ctx context.Context, _ string, address string) (net.Conn, error) {
		return d.DialContext(ctx, "tcp4", address)
	}
	return t
}

// New selects only the deployed Production/Sandbox API gateway, never an arbitrary credential destination.
func New(profile, dir string) (*Client, error) {
	var base string
	switch profile {
	case "production":
		base = "https://jayburd-prod-web-9088794002.us-central1.run.app"
	case "sandbox":
		base = "https://jayburd-dev-web-9088794002.us-central1.run.app"
	default:
		return nil, errors.New("profile must be production or sandbox")
	}
	if dir == "" {
		p, e := os.UserConfigDir()
		if e != nil {
			return nil, ErrSession
		}
		dir = filepath.Join(p, "jayburd")
	}
	// The gateway's45s platform budget includes cold startup; the client must outlive it.
	return &Client{profile: profile, base: base, identity: "https://identitytoolkit.googleapis.com", secure: "https://securetoken.googleapis.com", dir: dir, http: &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// exchange bounds all provider/API bodies and returns fixed diagnostics, never provider text or URLs.
func (c *Client) exchange(ctx context.Context, method, target, content, token, key string, body []byte) ([]byte, int, error) {
	req, e := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if e != nil {
		return nil, 0, ErrRequest
	}
	req.Header.Set("Accept", "application/json")
	if content != "" {
		req.Header.Set("Content-Type", content)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Origin", c.base)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, e := c.http.Do(req)
	if e != nil {
		return nil, 0, ErrRequest
	}
	defer resp.Body.Close()
	b, e := io.ReadAll(io.LimitReader(resp.Body, (2<<20)+1))
	if e != nil || len(b) > 2<<20 {
		return nil, resp.StatusCode, ErrRequest
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode, ErrRequest
	}
	if !json.Valid(b) {
		return nil, resp.StatusCode, ErrRequest
	}
	return b, resp.StatusCode, nil
}

func (c *Client) privateDir() error {
	if e := os.MkdirAll(c.dir, 0700); e != nil {
		return ErrSession
	}
	s, e := os.Lstat(c.dir)
	if e != nil || !s.IsDir() || s.Mode()&os.ModeSymlink != 0 || s.Mode().Perm()&0077 != 0 {
		return ErrSession
	}
	return nil
}
func (c *Client) file(name string) string { return filepath.Join(c.dir, c.profile+"-"+name+".json") }

// writePrivate publishes complete owner-only state atomically, never following a destination symlink.
func (c *Client) writePrivate(name string, v any) error {
	if e := c.privateDir(); e != nil {
		return e
	}
	b, e := json.Marshal(v)
	if e != nil {
		return ErrSession
	}
	f, e := os.CreateTemp(c.dir, ".jayburd-")
	if e != nil {
		return ErrSession
	}
	p := f.Name()
	defer os.Remove(p)
	if f.Chmod(0600) != nil {
		f.Close()
		return ErrSession
	}
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		return ErrSession
	}
	if os.Rename(p, c.file(name)) != nil {
		return ErrSession
	}
	d, e := os.Open(c.dir)
	if e != nil {
		return ErrSession
	}
	defer d.Close()
	if d.Sync() != nil {
		return ErrSession
	}
	return nil
}
func (c *Client) readPrivate(name string, out any) error {
	if e := c.privateDir(); e != nil {
		return e
	}
	p := c.file(name)
	s, e := os.Lstat(p)
	if e != nil || !s.Mode().IsRegular() || s.Mode().Perm()&0077 != 0 || s.Size() > 65536 {
		return ErrSession
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return ErrSession
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil || d.Decode(new(any)) != io.EOF {
		return ErrSession
	}
	return nil
}

func validConfig(cfg publicConfig) bool {
	return cfg.ProjectID == "jayburd-bookkeeping-dev" && cfg.AuthDomain == cfg.ProjectID+".firebaseapp.com" && regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`).MatchString(cfg.APIKey)
}

// Login uses managed password/TOTP authentication; prompt is supplied by the terminal or synthetic tests.
func (c *Client) Login(ctx context.Context, email string, prompt func(string) (string, error)) error {
	b, _, e := c.exchange(ctx, "GET", c.base+"/api/auth-config", "", "", "", nil)
	if e != nil {
		return ErrLoginSetup
	}
	var cfg publicConfig
	if json.Unmarshal(b, &cfg) != nil || !validConfig(cfg) {
		return ErrLoginSetup
	}
	password, e := prompt("Password: ")
	if e != nil || password == "" || len(password) > 1024 || len(email) > 254 {
		return ErrSession
	}
	body, _ := json.Marshal(map[string]any{"email": email, "password": password, "returnSecureToken": true})
	b, _, e = c.exchange(ctx, "POST", c.identity+"/v1/accounts:signInWithPassword?key="+url.QueryEscape(cfg.APIKey), "application/json", "", "", body)
	password = ""
	clear(body)
	if e != nil {
		return ErrSession
	}
	var first struct {
		Pending string `json:"mfaPendingCredential"`
		Factors []struct {
			ID   string          `json:"mfaEnrollmentId"`
			TOTP json.RawMessage `json:"totpInfo"`
		} `json:"mfaInfo"`
	}
	if json.Unmarshal(b, &first) != nil || first.Pending == "" || len(first.Pending) > 16384 {
		return ErrSession
	}
	clear(b)
	factor := ""
	for _, f := range first.Factors {
		if len(f.TOTP) > 0 && string(f.TOTP) != "null" {
			if factor != "" {
				return errors.New("multiple TOTP factors; use the existing account recovery flow")
			}
			factor = f.ID
		}
	}
	if factor == "" {
		return ErrSession
	}
	otp, e := prompt("Authenticator code: ")
	if e != nil || !regexp.MustCompile(`^[0-9]{6}$`).MatchString(otp) {
		return ErrSession
	}
	body, _ = json.Marshal(map[string]any{"mfaPendingCredential": first.Pending, "mfaEnrollmentId": factor, "totpVerificationInfo": map[string]string{"verificationCode": otp}})
	b, _, e = c.exchange(ctx, "POST", c.identity+"/v2/accounts/mfaSignIn:finalize?key="+url.QueryEscape(cfg.APIKey), "application/json", "", "", body)
	otp = ""
	first.Pending = ""
	clear(body)
	if e != nil {
		return ErrSession
	}
	var final struct {
		ID      string `json:"idToken"`
		Refresh string `json:"refreshToken"`
	}
	if json.Unmarshal(b, &final) != nil || final.ID == "" || final.Refresh == "" || len(final.ID) > 8192 || len(final.Refresh) > 16384 {
		return ErrSession
	}
	clear(b)
	// The real API verifies revocation, issuer/subject, TOTP and current enrollment before persistence.
	_, _, e = c.exchange(ctx, "GET", c.base+"/v1/workspace", "", final.ID, "", nil)
	if e != nil {
		return ErrSession
	}
	subject, err := tokenSubject(final.ID)
	if err != nil {
		return ErrSession
	}
	if e = c.writePrivate("session", session{c.profile, cfg, final.Refresh, subject}); e != nil {
		return e
	}
	c.subject = subject
	c.token = final.ID
	c.tokenUntil = time.Now().Add(time.Minute)
	return nil
}

func (c *Client) access(ctx context.Context) (string, error) {
	if c.token != "" && time.Now().Before(c.tokenUntil) {
		return c.token, nil
	}
	var s session
	if c.readPrivate("session", &s) != nil || s.Profile != c.profile || !validConfig(s.Config) || s.Refresh == "" || s.Subject == "" {
		return "", ErrSession
	}
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {s.Refresh}}
	b, _, e := c.exchange(ctx, "POST", c.secure+"/v1/token?key="+url.QueryEscape(s.Config.APIKey), "application/x-www-form-urlencoded", "", "", []byte(form.Encode()))
	if e != nil {
		return "", ErrSession
	}
	var r struct {
		ID      string `json:"id_token"`
		Refresh string `json:"refresh_token"`
		Project string `json:"project_id"`
	}
	if json.Unmarshal(b, &r) != nil || r.ID == "" || r.Refresh == "" || len(r.ID) > 8192 || len(r.Refresh) > 16384 {
		return "", ErrSession
	}
	clear(b)
	subject, err := tokenSubject(r.ID)
	if err != nil || subject != s.Subject {
		return "", ErrSession
	}
	c.subject = subject
	s.Refresh = r.Refresh
	if c.writePrivate("session", s) != nil {
		return "", ErrSession
	}
	c.token = r.ID
	c.tokenUntil = time.Now().Add(time.Minute)
	return c.token, nil
}

// Logout removes this profile's local credential without revoking unrelated browser sessions.
func (c *Client) Logout() error {
	if c.privateDir() != nil {
		return ErrSession
	}
	e := os.Remove(c.file("session"))
	if e != nil && !os.IsNotExist(e) {
		return ErrSession
	}
	c.token = ""
	c.subject = ""
	return nil
}

// API uses only canonical relative routes and the current owner's token. No mutation retry is invented.
func (c *Client) API(ctx context.Context, method, path, key string, body []byte) (json.RawMessage, error) {
	u, e := url.Parse(path)
	if e != nil || u.IsAbs() || u.Host != "" || u.RawQuery != "" || u.Fragment != "" || u.RawPath != "" || len(path) < 4 || path[:4] != "/v1/" {
		return nil, ErrRequest
	}
	token, e := c.access(ctx)
	if e != nil {
		return nil, e
	}
	content := ""
	if method == "POST" {
		content = "application/json"
	}
	b, status, e := c.exchange(ctx, method, c.base+path, content, token, key, body)
	if e != nil {
		if status == 401 {
			return nil, ErrSession
		}
		if key == "" {
			return nil, readFailure{status}
		}
		return nil, ErrRequest
	}
	return b, nil
}

// tokenSubject pins saved work to the same provider subject after API-verified login.
// Decoding is not authentication; every API request still verifies signature/revocation/MFA server-side.
func tokenSubject(raw string) (string, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return "", ErrSession
	}
	payload, e := base64.RawURLEncoding.DecodeString(parts[1])
	if e != nil || len(payload) > 16384 {
		return "", ErrSession
	}
	var claims struct {
		Issuer   string `json:"iss"`
		Audience string `json:"aud"`
		Subject  string `json:"sub"`
		Firebase struct {
			Factor string `json:"sign_in_second_factor"`
		} `json:"firebase"`
	}
	if json.Unmarshal(payload, &claims) != nil || claims.Issuer != "https://securetoken.google.com/jayburd-bookkeeping-dev" || claims.Audience != "jayburd-bookkeeping-dev" || claims.Subject == "" || len(claims.Subject) > 128 || strings.ContainsAny(claims.Subject, " \r\n\t") || claims.Firebase.Factor != "totp" {
		return "", ErrSession
	}
	return claims.Subject, nil
}
