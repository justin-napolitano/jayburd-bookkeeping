package ownercli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type transferTransport func(*http.Request) (*http.Response, error)

func (f transferTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestTransferGrantReplaySavesBeforeSend proves a lost response cannot silently enroll a different workload grant.
func TestTransferGrantReplaySavesBeforeSend(t *testing.T) {
	c, e := New("production", t.TempDir()+"/state")
	if e != nil {
		t.Fatal(e)
	}
	c.token, c.subject, c.tokenUntil = "synthetic-owner-token", "synthetic-owner", time.Now().Add(time.Hour)
	id := "00000000-0000-4000-8000-000000000003"
	args := []string{"authorize", "--entity", "00000000-0000-4000-8000-000000000001", "--book", "00000000-0000-4000-8000-000000000002", "--source", "00000000-0000-4000-8000-000000000004", "--grant-id", id, "--workload-email", "transfer-worker@synthetic-project.iam.gserviceaccount.com", "--workload-subject", "100000000000000000001", "--until", "2027-01-01T00:00:00Z"}
	var sent [][]byte
	c.http = &http.Client{Transport: transferTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "jayburd-prod-web-9088794002.us-central1.run.app" || r.Header.Get("Authorization") != "Bearer synthetic-owner-token" || r.Header.Get("Idempotency-Key") != "" {
			t.Fatal("grant credential destination/replay transport")
		}
		if _, e := os.Stat(c.file("transfer-authorize-" + id)); e != nil {
			t.Fatal("mutation sent before saved identity")
		}
		body, _ := io.ReadAll(r.Body)
		sent = append(sent, body)
		if len(sent) == 1 {
			return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader(`private provider diagnostic`)), Header: http.Header{}}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"grant_id":"synthetic","revoked":false}`)), Header: http.Header{}}, nil
	})}
	var out, diagnostics bytes.Buffer
	if c.transfer(context.Background(), args, &out, &diagnostics) == nil {
		t.Fatal("lost response treated as grant success")
	}
	if !strings.Contains(diagnostics.String(), id) || strings.Contains(diagnostics.String(), "private provider") {
		t.Fatal("unsafe recovery diagnostic")
	}
	if e = c.transfer(context.Background(), args, &out, &diagnostics); e != nil {
		t.Fatal(e)
	}
	if len(sent) != 2 || !bytes.Equal(sent[0], sent[1]) {
		t.Fatal("grant replay body changed")
	}
	var body map[string]any
	if json.Unmarshal(sent[0], &body) != nil || body["grant_id"] != id {
		t.Fatal("grant ID not persisted")
	}
	args[len(args)-1] = "2027-01-02T00:00:00Z"
	if c.transfer(context.Background(), args, &out, &diagnostics) == nil || len(sent) != 2 {
		t.Fatal("changed grant under saved ID was transmitted")
	}
}
