//go:build integration

package connectionstate

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"os"
	"sync"
	"testing"
	"time"
)

const renewalSQL = "SELECT integration.renew_source_approval($1,$2,$3,$4,$5,$6)::text"

// renewalFixture retains an independently fixed USD50 import, then expires only local fixture permission.
func renewalFixture(t *testing.T) (string, map[string]any, map[string]any, string) {
	t.Helper()
	c, db, _, stream := productionConnected(t)
	t.Cleanup(func() { c.Close(context.Background()) })
	publishProduction(t, db, stream)
	exec(t, c, "UPDATE integration.sync_item SET consent_expires_at='2000-01-01T00:00:00Z',generation=generation+1 WHERE entity_id=$1 AND book_id=$2", entity, book)
	status := object(t, call(t, db, productionAPI, "SELECT integration.connection_stream_status($1,$2,$3,$4)::text", actor, entity, book, stream["stream_id"]))
	body := map[string]any{"expected_item_generation": status["item_generation"], "expected_binding_revision": status["binding_revision"], "expected_stream_revision": status["stream_revision"], "expires_at": time.Now().UTC().Add(time.Hour).Truncate(time.Second).Format(time.RFC3339), "resume": true}
	before := value(t, c, "SELECT jsonb_build_object('cursor',t.cursor_value,'credential_ref',i.credential_ref,'credential_version',i.credential_version,'source',t.source_account_id,'account',t.account_id)::text FROM integration.sync_stream t JOIN integration.sync_item i USING(entity_id,book_id,sync_item_id) WHERE t.stream_id=$1", stream["stream_id"])
	return db, stream, body, before
}

func renewalCode(t *testing.T, e error, code string) {
	t.Helper()
	var p *pgconn.PgError
	if !errors.As(e, &p) || p.Code != code {
		t.Fatalf("expected %s, got %v", code, e)
	}
}

// TestSourceApprovalRenewal proves expired local permission can renew without changing imported evidence or credentials.
func TestSourceApprovalRenewal(t *testing.T) {
	db, stream, body, before := renewalFixture(t)
	c := connect(t, db, "synthetic_operator")
	defer c.Close(context.Background())
	exec(t, c, "SET ROLE bookkeeping_owner")
	body["expires_at"] = time.Now().UTC().Add(60 * 24 * time.Hour).Truncate(time.Second).Format(time.RFC3339)
	first := call(t, db, productionAPI, renewalSQL, actor, entity, book, stream["stream_id"], "renew-once", raw(body))
	if again := call(t, db, productionAPI, renewalSQL, actor, entity, book, stream["stream_id"], "renew-once", raw(body)); again != first {
		t.Fatal("lost-reply replay changed approval")
	}
	after := value(t, c, "SELECT jsonb_build_object('cursor',t.cursor_value,'credential_ref',i.credential_ref,'credential_version',i.credential_version,'source',t.source_account_id,'account',t.account_id)::text FROM integration.sync_stream t JOIN integration.sync_item i USING(entity_id,book_id,sync_item_id) WHERE t.stream_id=$1", stream["stream_id"])
	if before != after {
		t.Fatal("renewal changed source/cursor/credential identity")
	}
	for q, want := range map[string]string{
		"SELECT count(*)::text FROM integration.source_approval":                                              "1",
		"SELECT count(*)::text FROM integration.connection_receipt WHERE operation='source_approval_renewal'": "1",
		"SELECT count(*)::text FROM banking.source_observation":                                               "1",
		"SELECT count(*)::text FROM ledger.journal_entry":                                                     "0",
		"SELECT count(*)::text FROM integration.outbox_message WHERE event_type='journal.posted'":             "0",
		"SELECT (requested_generation-completed_generation)::text FROM integration.sync_stream":               "1",
	} {
		if value(t, c, q) != want {
			t.Fatal("independent renewal invariant failed", q)
		}
	}
	body["resume"] = false
	_, e := invoke(t, db, productionAPI, renewalSQL, actor, entity, book, stream["stream_id"], "renew-once", raw(body))
	renewalCode(t, e, "P2802")
	_, e = invoke(t, db, productionAPI, "SELECT count(*)::text FROM integration.source_approval")
	renewalCode(t, e, "42501")
	if _, e = c.Exec(context.Background(), "DELETE FROM integration.source_approval"); e == nil {
		t.Fatal("approval evidence mutable")
	}
}

// TestSourceApprovalConcurrentReplay commits exactly one approval/demand for two simultaneous identical requests.
func TestSourceApprovalConcurrentReplay(t *testing.T) {
	db, stream, body, _ := renewalFixture(t)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	results := make(chan string, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, e := invoke(t, db, productionAPI, renewalSQL, actor, entity, book, stream["stream_id"], "concurrent-renew", raw(body))
			errs <- e
			results <- v
		}()
	}
	wg.Wait()
	for range 2 {
		if e := <-errs; e != nil {
			t.Fatal(e)
		}
	}
	a, b := <-results, <-results
	if a != b {
		t.Fatal("concurrent renewal receipts diverged")
	}
	c := connect(t, db, "synthetic_operator")
	defer c.Close(context.Background())
	exec(t, c, "SET ROLE bookkeeping_owner")
	if value(t, c, "SELECT count(*)::text FROM integration.source_approval") != "1" {
		t.Fatal("duplicate approval")
	}
}

// TestSourceApprovalDenials proves renewal is current original-owner authority, not a generic resurrection command.
func TestSourceApprovalDenials(t *testing.T) {
	for _, which := range []string{"stale", "too_long", "past", "disabled_principal", "revoked_connect", "revoked_source", "disabled_sync_worker", "disconnected", "bank_reauth", "foreign_owner"} {
		t.Run(which, func(t *testing.T) {
			db, stream, body, _ := renewalFixture(t)
			c := connect(t, db, "synthetic_operator")
			defer c.Close(context.Background())
			exec(t, c, "SET ROLE bookkeeping_owner")
			subject := actor
			code := "P2801"
			switch which {
			case "stale":
				body["expected_stream_revision"] = "99"
				code = "P2803"
			case "too_long":
				body["expires_at"] = time.Now().UTC().Add(61 * 24 * time.Hour).Truncate(time.Second).Format(time.RFC3339)
				code = "P2800"
			case "past":
				body["expires_at"] = "2000-01-01T00:00:00Z"
				code = "P2800"
			case "disabled_principal":
				exec(t, c, "UPDATE ledger.principal SET disabled_at=clock_timestamp() WHERE principal_id=$1", actor)
				code = "P2701"
			case "revoked_connect":
				exec(t, c, "DELETE FROM ledger.membership WHERE entity_id=$1 AND principal_id=$2 AND permission='connect'", entity, actor)
				code = "P2701"
			case "revoked_source":
				exec(t, c, "UPDATE banking.source_permission SET revoked_at=clock_timestamp() WHERE principal_id=$1 AND capability='import'", actor)
				code = "P2701"
			case "disabled_sync_worker":
				exec(t, c, "UPDATE ledger.principal SET disabled_at=clock_timestamp() WHERE principal_id=(SELECT service_principal FROM integration.sync_stream WHERE stream_id=$1)", stream["stream_id"])
				code = "P2701"
			case "disconnected":
				exec(t, c, "UPDATE integration.sync_stream SET state='disconnected',fence=fence+1 WHERE stream_id=$1", stream["stream_id"])
			case "bank_reauth":
				exec(t, c, "UPDATE integration.sync_item SET state='reauthorization_required',generation=generation+1 WHERE entity_id=$1 AND book_id=$2", entity, book)
			case "foreign_owner":
				subject = other
				code = "P2701"
			}
			_, e := invoke(t, db, productionAPI, renewalSQL, subject, entity, book, stream["stream_id"], "denied-renew", raw(body))
			renewalCode(t, e, code)
			if value(t, c, "SELECT count(*)::text FROM integration.source_approval") != "0" {
				t.Fatal("denial wrote approval")
			}
		})
	}
}

// TestSourceApprovalWithoutResume preserves a paused stream and emits no acquisition demand.
func TestSourceApprovalWithoutResume(t *testing.T) {
	db, stream, body, _ := renewalFixture(t)
	c := connect(t, db, "synthetic_operator")
	defer c.Close(context.Background())
	exec(t, c, "SET ROLE bookkeeping_owner")
	exec(t, c, "UPDATE integration.sync_stream SET state='paused',stream_revision=stream_revision+1,fence=fence+1 WHERE stream_id=$1", stream["stream_id"])
	status := object(t, call(t, db, productionAPI, "SELECT integration.connection_stream_status($1,$2,$3,$4)::text", actor, entity, book, stream["stream_id"]))
	body["expected_stream_revision"] = status["stream_revision"]
	body["resume"] = false
	before := value(t, c, "SELECT jsonb_build_array(state,stream_revision,requested_generation,completed_generation)::text FROM integration.sync_stream WHERE stream_id=$1", stream["stream_id"])
	call(t, db, productionAPI, renewalSQL, actor, entity, book, stream["stream_id"], "renew-paused", raw(body))
	after := value(t, c, "SELECT jsonb_build_array(state,stream_revision,requested_generation,completed_generation)::text FROM integration.sync_stream WHERE stream_id=$1", stream["stream_id"])
	if before != after {
		t.Fatal("renew without resume changed state/revision/demand")
	}
}

// TestSourceApprovalMultiStreamDenied requires a separate sibling-wide approval design.
func TestSourceApprovalMultiStreamDenied(t *testing.T) {
	c, db, _, result := connected(t)
	defer c.Close(context.Background())
	stream := result["streams"].([]any)[0].(map[string]any)
	exec(t, c, "UPDATE integration.sync_item SET consent_expires_at='2000-01-01T00:00:00Z',generation=generation+1 WHERE entity_id=$1 AND book_id=$2", entity, book)
	status := object(t, call(t, db, "synthetic_runtime", "SELECT integration.connection_stream_status($1,$2,$3,$4)::text", actor, entity, book, stream["stream_id"]))
	body := map[string]any{"expected_item_generation": status["item_generation"], "expected_binding_revision": status["binding_revision"], "expected_stream_revision": status["stream_revision"], "expires_at": time.Now().UTC().Add(time.Hour).Truncate(time.Second).Format(time.RFC3339), "resume": true}
	_, e := invoke(t, db, "synthetic_runtime", renewalSQL, actor, entity, book, stream["stream_id"], "multi-denied", raw(body))
	renewalCode(t, e, "P2801")
	if value(t, c, "SELECT count(*)::text FROM integration.source_approval") != "0" {
		t.Fatal("sibling approval expanded")
	}
}

// TestSourceApprovalRollbackAndRevokedReplay preserves approvals and denies replay after connect revocation.
func TestSourceApprovalRollbackAndRevokedReplay(t *testing.T) {
	db, stream, body, _ := renewalFixture(t)
	call(t, db, productionAPI, renewalSQL, actor, entity, book, stream["stream_id"], "durable-renew", raw(body))
	c := connect(t, db, "synthetic_operator")
	defer c.Close(context.Background())
	exec(t, c, "SET ROLE bookkeeping_owner")
	exec(t, c, "DELETE FROM ledger.membership WHERE entity_id=$1 AND principal_id=$2 AND permission='connect'", entity, actor)
	_, e := invoke(t, db, productionAPI, renewalSQL, actor, entity, book, stream["stream_id"], "durable-renew", raw(body))
	renewalCode(t, e, "P2701")
	down, e := os.ReadFile("/proof/migrations/000050_source_approval.down.sql")
	if e != nil {
		t.Fatal(e)
	}
	_, e = c.Exec(context.Background(), string(down))
	renewalCode(t, e, "P2804")
	_, _ = c.Exec(context.Background(), "ROLLBACK")
	if value(t, c, "SELECT count(*)::text FROM integration.source_approval") != "1" {
		t.Fatal("rollback lost approval")
	}
}
