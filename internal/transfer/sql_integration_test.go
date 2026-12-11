//go:build integration

package transfer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

var proof = flag.Bool("transfer-proof", false, "run only inside the isolated synthetic PostgreSQL container")

const actor = "00000000-0000-4000-8000-000000000001"
const entity = "00000000-0000-4000-8000-000000000002"
const book = "00000000-0000-4000-8000-000000000003"
const source = "00000000-0000-4000-8000-000000000004"
const currency = "00000000-0000-4000-8000-000000000005"
const namespace = "00000000-0000-4000-8000-000000000006"
const grant = "00000000-0000-4000-8000-000000000007"
const workload = "100000000000000000001"
const workloadEmail = "transfer-worker@synthetic-project.iam.gserviceaccount.com"

// connection has a fixed disposable loopback target; inherited DSNs are never consulted.
func connection(t *testing.T, db, user string) *pgx.Conn {
	t.Helper()
	c, e := pgx.Connect(context.Background(), fmt.Sprintf("host=127.0.0.1 port=5432 dbname=%s user=%s password='' sslmode=disable connect_timeout=3", db, user))
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func execute(t *testing.T, c *pgx.Conn, q string, args ...any) {
	t.Helper()
	if _, e := c.Exec(context.Background(), q, args...); e != nil {
		t.Fatal(e)
	}
}
func encoded(v any) string { b, _ := json.Marshal(v); return string(b) }

// fixture creates independent synthetic business facts, never an auth emulator in product composition.
func fixture(t *testing.T) (*pgx.Conn, *Service, string) {
	t.Helper()
	if !*proof {
		t.Skip("use scripts/test-analytics-transfer.sh")
	}
	root := connection(t, "postgres", "postgres")
	db := "transfer_" + strings.ToLower(t.Name()) + fmt.Sprintf("_%08d", time.Now().UnixNano()%100000000)
	execute(t, root, "CREATE DATABASE "+pgx.Identifier{db}.Sanitize()+" TEMPLATE transfer_template")
	root.Close(context.Background())
	c := connection(t, db, "postgres")
	api := connection(t, db, "transfer_api")
	t.Cleanup(func() { api.Close(context.Background()); c.Close(context.Background()) })
	execute(t, c, `INSERT INTO ledger.principal(principal_id,issuer,subject) VALUES($1,'synthetic','owner')`, actor)
	execute(t, c, `INSERT INTO ledger.entity(entity_id,name,kind) VALUES($1,'Fixture','personal')`, entity)
	execute(t, c, `INSERT INTO ledger.book(entity_id,book_id,name) VALUES($1,$2,'Fixture book')`, entity, book)
	execute(t, c, `INSERT INTO ledger.membership VALUES($1,$2,'read',NULL),($1,$2,'import',NULL)`, entity, actor)
	execute(t, c, `INSERT INTO reference.currency VALUES($1,'USD','840',2,'2000-01-01',NULL,'synthetic-only')`, currency)
	execute(t, c, `INSERT INTO ledger.account VALUES($1,$2,'00000000-0000-4000-8000-000000000011','1000','Fixture bank','asset','debit',true,'2000-01-01',NULL)`, entity, book)
	execute(t, c, `INSERT INTO banking.source_account(entity_id,book_id,source_account_id,ledger_account_id,currency_version_id,binding_date,binding_evidence_ref,created_by)
 VALUES($1,$2,$3,'00000000-0000-4000-8000-000000000011',$4,'2026-01-01','00000000-0000-4000-8000-000000000012',$5)`, entity, book, source, currency, actor)
	execute(t, c, `INSERT INTO banking.source_permission VALUES($1,$2,$3,$4,'read',NULL),($1,$2,$3,$4,'import',NULL)`, entity, book, source, actor)
	execute(t, c, `INSERT INTO banking.source_namespace(entity_id,book_id,namespace_id,source_account_id,profile,overlap_review_required,created_by,provider,environment,item_id,provider_account_id)
 VALUES($1,$2,$3,$4,'jayburd-plaid-transactions/1',false,$5,'plaid','sandbox','fixture-item','fixture-bank-account')`, entity, book, namespace, source, actor)
	return c, &Service{DB: api}, db
}

// writeRevision preserves the real source FK/immutability triggers in a caller-owned transaction.
func writeRevision(t *testing.T, tx pgx.Tx, id string, n int, state, date, amount string) {
	t.Helper()
	ctx := context.Background()
	if n == 1 {
		_, e := tx.Exec(ctx, `INSERT INTO banking.source_observation(entity_id,book_id,observation_id,source_account_id,namespace_id,external_entry_id) VALUES($1,$2,$3,$4,$5,$3::uuid::text)`, entity, book, id, source, namespace)
		if e != nil {
			t.Fatal(e)
		}
	}
	var previous any
	if n > 1 {
		previous = n - 1
	}
	_, e := tx.Exec(ctx, `INSERT INTO banking.observation_revision(entity_id,book_id,observation_id,revision,source_state,booked_date,currency_version_id,direction,amount_lexeme,amount,description,canonical_fields,previous_revision,adapter_profile,provider_amount_lexeme,provider_fields)
 VALUES($1,$2,$3,$4,$5,$6,$7,'outflow',$8::text,$8::text::numeric,'Synthetic fixture','{}',$9,'jayburd-plaid-transactions/1',$8::text,'{"merchant_name":"Fixture Shop"}')`, entity, book, id, n, state, date, currency, amount, previous)
	if e != nil {
		t.Fatal(e)
	}
	if n > 1 {
		if _, e = tx.Exec(ctx, `UPDATE banking.source_observation SET current_revision=$4 WHERE entity_id=$1 AND book_id=$2 AND observation_id=$3`, entity, book, id, n); e != nil {
			t.Fatal(e)
		}
	}
}
func insertRevision(t *testing.T, c *pgx.Conn, id string, n int, state, date, amount string) {
	t.Helper()
	tx, e := c.Begin(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback(context.Background())
	writeRevision(t, tx, id, n, state, date, amount)
	if e = tx.Commit(context.Background()); e != nil {
		t.Fatal(e)
	}
}
func authorize(t *testing.T, s *Service) {
	t.Helper()
	body := map[string]string{"grant_id": grant, "source_account_id": source, "workload_subject": workload, "workload_email": workloadEmail, "expires_at": time.Now().UTC().Add(time.Hour).Truncate(time.Second).Format(time.RFC3339)}
	if _, e := s.Authorize(context.Background(), Request{Actor: actor, Entity: entity, Book: book, Body: encoded(body)}); e != nil {
		t.Fatal(e)
	}
}

type page struct {
	Through string `json:"through"`
	Records []struct {
		Sequence string         `json:"sequence"`
		Kind     string         `json:"kind"`
		ID       string         `json:"record_id"`
		Payload  map[string]any `json:"payload"`
	} `json:"records"`
	Next       *string `json:"next_cursor"`
	Checkpoint *string `json:"checkpoint"`
}

func query(t *testing.T, s *Service, mode string, cursor any, limit int) page {
	t.Helper()
	var start, end any
	if mode == "inventory" {
		start, end = "2026-01-01", "2026-01-31"
	}
	raw, e := s.Query(context.Background(), Request{Subject: workload, Email: workloadEmail, Entity: entity, Book: book, Body: encoded(map[string]any{"profile": "analytics-transfer-v1", "grant_id": grant, "mode": mode, "starts_on": start, "through_date": end, "cursor": cursor, "limit": limit})})
	if e != nil {
		t.Fatal(e)
	}
	var p page
	if e = json.Unmarshal(raw, &p); e != nil {
		t.Fatal(e)
	}
	return p
}

// TestPinnedBackfillAndLifecycleDelta proves concurrent updates/removals/date movement survive the handover.
func TestPinnedBackfillAndLifecycleDelta(t *testing.T) {
	c, s, _ := fixture(t)
	a, b, d := "00000000-0000-4000-8000-000000000101", "00000000-0000-4000-8000-000000000102", "00000000-0000-4000-8000-000000000103"
	insertRevision(t, c, a, 1, "pending", "2026-01-05", "12.50")
	insertRevision(t, c, b, 1, "booked", "2026-01-06", "25.01")
	authorize(t, s)
	p := query(t, s, "inventory", nil, 1)
	pin := p.Through
	insertRevision(t, c, a, 2, "booked", "2025-10-01", "12.51")
	insertRevision(t, c, b, 2, "removed", "2026-01-06", "25.01")
	insertRevision(t, c, d, 1, "booked", "2026-01-07", "99999999999999999999999999999.123456789")
	seen := map[string]map[string]any{}
	for {
		if p.Through != pin {
			t.Fatal("inventory watermark moved")
		}
		for _, r := range p.Records {
			if r.Kind == "transaction" {
				seen[r.ID] = r.Payload
			}
		}
		if p.Next == nil {
			break
		}
		p = query(t, s, "inventory", *p.Next, 1)
	}
	if len(seen) != 2 || seen[a+":1"]["source_state"] != "pending" || seen[b+":1"]["amount"] != "25.010000000" || p.Checkpoint == nil {
		t.Fatal("backfill source grain/precision failed")
	}
	p = query(t, s, "changes", *p.Checkpoint, 100)
	if len(p.Records) != 3 || p.Checkpoint == nil {
		t.Fatal("delta gap")
	}
	if p.Records[0].Payload["booked_date"] != "2025-10-01" || p.Records[1].Payload["source_state"] != "removed" || p.Records[2].Payload["amount"] != "99999999999999999999999999999.123456789" {
		t.Fatal("lifecycle/precision mapping lost")
	}
	empty := query(t, s, "changes", *p.Checkpoint, 100)
	if len(empty.Records) != 0 || empty.Checkpoint == nil {
		t.Fatal("empty catchup failed")
	}
	var journals int
	if e := c.QueryRow(context.Background(), "SELECT count(*) FROM ledger.journal_entry").Scan(&journals); e != nil || journals != 0 {
		t.Fatal("transfer created accounting effects")
	}
}

// TestRevokedWorkloadAndForeignScope never treats a saved cursor as authorization.
func TestRevokedWorkloadAndForeignScope(t *testing.T) {
	_, s, _ := fixture(t)
	authorize(t, s)
	p := query(t, s, "inventory", nil, 1)
	_, e := s.Revoke(context.Background(), Request{Actor: actor, Entity: entity, Book: book, Grant: grant})
	if e != nil {
		t.Fatal(e)
	}
	for _, r := range []Request{{Subject: workload, Email: workloadEmail, Entity: entity, Book: book}, {Subject: "100000000000000000999", Email: workloadEmail, Entity: entity, Book: book}, {Subject: workload, Email: workloadEmail, Entity: entity, Book: entity}} {
		r.Body = encoded(map[string]any{"profile": "analytics-transfer-v1", "grant_id": grant, "mode": "changes", "starts_on": nil, "through_date": nil, "cursor": p.Next, "limit": 100})
		if _, e = s.Query(context.Background(), r); e == nil {
			t.Fatal("revoked/foreign grant accepted")
		}
	}
}

// TestRollbackLeavesNoCursorOrNotification proves head allocation is transactional, not a sequence reservation.
func TestRollbackLeavesNoCursorOrNotification(t *testing.T) {
	c, s, _ := fixture(t)
	authorize(t, s)
	before := query(t, s, "changes", nil, 100)
	tx, e := c.Begin(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	writeRevision(t, tx, "00000000-0000-4000-8000-000000000104", 1, "booked", "2026-01-05", "1.00")
	tx.Rollback(context.Background())
	after := query(t, s, "changes", *before.Checkpoint, 100)
	if after.Through != before.Through || len(after.Records) != 0 {
		t.Fatal("rolled back revision advanced source head")
	}
}

// TestRestrictedTransferPrivileges audits actual application/publisher roles, not owner mocks.
func TestRestrictedTransferPrivileges(t *testing.T) {
	c, _, db := fixture(t)
	for _, user := range []string{"transfer_api", "transfer_publisher", "transfer_consumer"} {
		conn := connection(t, db, user)
		for _, table := range []string{"transfer_head", "transfer_change", "transfer_grant"} {
			if _, e := conn.Exec(context.Background(), "SELECT * FROM banking."+table); e == nil {
				t.Fatal("direct transfer table access granted")
			}
		}
		conn.Close(context.Background())
	}
	var exposed bool
	if e := c.QueryRow(context.Background(), `SELECT has_function_privilege('transfer_api','banking.transfer_append(uuid,uuid,uuid,text,uuid,bigint,jsonb)','EXECUTE')`).Scan(&exposed); e != nil || exposed {
		t.Fatal("source writer exposed to API")
	}
}

type tokenStub struct{}

func (tokenStub) AccessToken(context.Context) (string, error) { return "synthetic-workload-token", nil }

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestOutboxRetryAndConcurrentHead proves publication uncertainty cannot acknowledge a newer change.
func TestOutboxRetryAndConcurrentHead(t *testing.T) {
	c, s, db := fixture(t)
	authorize(t, s)
	binding := "00000000-0000-4000-8000-000000000031"
	deliveryBinding(t, c, binding)
	pubDB := connection(t, db, "transfer_publisher")
	defer pubDB.Close(context.Background())
	var ids []string
	calls := 0
	transport := transportFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "pubsub.googleapis.com" || r.Header.Get("Authorization") != "Bearer synthetic-workload-token" {
			t.Fatal("transport boundary")
		}
		var wire struct {
			Messages []struct {
				Data string `json:"data"`
			} `json:"messages"`
		}
		if json.NewDecoder(r.Body).Decode(&wire) != nil || len(wire.Messages) != 1 {
			t.Fatal("publish envelope")
		}
		raw, _ := base64.StdEncoding.DecodeString(wire.Messages[0].Data)
		var event map[string]any
		if json.Unmarshal(raw, &event) != nil {
			t.Fatal("event JSON")
		}
		ids = append(ids, event["id"].(string))
		if strings.Contains(string(raw), "amount") || event["specversion"] != "1.0" {
			t.Fatal("financial payload in wakeup")
		}
		if calls == 1 {
			return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader(`private diagnostic`)), Header: http.Header{}}, nil
		}
		if calls == 2 {
			insertRevision(t, c, "00000000-0000-4000-8000-000000000105", 1, "booked", "2026-01-05", "1.00")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"messageIds":["synthetic-publish"]}`)), Header: http.Header{}}, nil
	})
	p, e := NewPublisher(pubDB, binding, "projects/synthetic-project/topics/transfer-events", tokenStub{}, transport)
	if e != nil {
		t.Fatal(e)
	}
	if p.Tick(context.Background()) == nil {
		t.Fatal("failed publication acknowledged")
	}
	if e = p.Tick(context.Background()); e != nil {
		t.Fatal(e)
	}
	if e = p.Tick(context.Background()); e != nil {
		t.Fatal(e)
	}
	if e = p.Tick(context.Background()); e != nil {
		t.Fatal(e)
	}
	if calls != 3 || ids[0] != ids[1] || ids[1] == ids[2] {
		t.Fatal("replay identity or concurrent notification lost")
	}
}

// deliveryBinding matches the real acquisition publisher's enrolled authority;
// a journal observer binding is deliberately absent from this fixture.
func deliveryBinding(t *testing.T, c *pgx.Conn, binding string) {
	t.Helper()
	execute(t, c, `INSERT INTO integration.connection_worker(entity_id,book_id,service_principal,worker_login,enabled,revision) VALUES($1,$2,$3,'transfer_sync',true,1)`, entity, book, actor)
	execute(t, c, `INSERT INTO integration.sync_delivery_binding(binding_id,entity_id,book_id,service_principal,publisher_login,worker_login,enabled) VALUES($1,$2,$3,$4,'transfer_publisher','transfer_sync',true)`, binding, entity, book, actor)
}

// TestRelayAuthority proves the composed delivery mandate stays current at each
// metadata read and acknowledgement, without enabling legacy observer authority.
func TestRelayAuthority(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"disabled", `UPDATE integration.sync_delivery_binding SET enabled=false,binding_revision=binding_revision+1`},
		{"worker", `UPDATE integration.connection_worker SET enabled=false,revision=revision+1`},
		{"read", `UPDATE ledger.membership SET revoked_at=clock_timestamp() WHERE permission='read'`},
		{"import", `UPDATE ledger.membership SET revoked_at=clock_timestamp() WHERE permission='import'`},
		{"principal", `UPDATE ledger.principal SET disabled_at=clock_timestamp()`},
		{"book", `UPDATE ledger.book SET disabled_at=clock_timestamp()`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, s, db := fixture(t)
			authorize(t, s)
			binding := "00000000-0000-4000-8000-000000000031"
			deliveryBinding(t, c, binding)
			pubDB := connection(t, db, "transfer_publisher")
			defer pubDB.Close(context.Background())
			service := &Service{DB: pubDB}
			if _, err := service.call(context.Background(), "SELECT banking.transfer_notifications($1)", binding); err != nil {
				t.Fatal("current delivery mandate rejected", err)
			}
			execute(t, c, tc.mutation)
			if _, err := service.call(context.Background(), "SELECT banking.transfer_notifications($1)", binding); err == nil {
				t.Fatal("revoked delivery mandate read accepted")
			}
			if _, err := service.call(context.Background(), "SELECT jsonb_build_object('acknowledged',true) FROM banking.ack_transfer_notification($1,$2,1)", binding, source); err == nil {
				t.Fatal("revoked delivery mandate acknowledgement accepted")
			}
		})
	}
	t.Run("login", func(t *testing.T) {
		c, s, db := fixture(t)
		authorize(t, s)
		binding := "00000000-0000-4000-8000-000000000031"
		deliveryBinding(t, c, binding)
		pubDB := connection(t, db, "transfer_otherpublisher")
		defer pubDB.Close(context.Background())
		service := &Service{DB: pubDB}
		if _, err := service.call(context.Background(), "SELECT banking.transfer_notifications($1)", binding); err == nil {
			t.Fatal("foreign publisher read accepted")
		}
		if _, err := service.call(context.Background(), "SELECT jsonb_build_object('acknowledged',true) FROM banking.ack_transfer_notification($1,$2,1)", binding, source); err == nil {
			t.Fatal("foreign publisher acknowledgement accepted")
		}
	})
	t.Run("observer", func(t *testing.T) {
		c, s, db := fixture(t)
		authorize(t, s)
		binding := "00000000-0000-4000-8000-000000000031"
		execute(t, c, `INSERT INTO integration.observer_binding(binding_id,entity_id,book_id,principal_id,publisher_login,consumer_login) VALUES($1,$2,$3,$4,'transfer_publisher','transfer_consumer')`, binding, entity, book, actor)
		pubDB := connection(t, db, "transfer_publisher")
		defer pubDB.Close(context.Background())
		service := &Service{DB: pubDB}
		if _, err := service.call(context.Background(), "SELECT banking.transfer_notifications($1)", binding); err == nil {
			t.Fatal("journal observer binding authorized acquisition relay")
		}
	})
}

// TestCommittedSourceOrdering proves a second source transaction cannot commit past a locked earlier head.
func TestCommittedSourceOrdering(t *testing.T) {
	c, _, db := fixture(t)
	first, e := c.Begin(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer first.Rollback(context.Background())
	writeRevision(t, first, "00000000-0000-4000-8000-000000000106", 1, "booked", "2026-01-05", "1.00")
	other := connection(t, db, "postgres")
	defer other.Close(context.Background())
	second, e := other.Begin(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer second.Rollback(context.Background())
	// A bounded contender tries the same head update without changing accounting or bypassing the capture trigger.
	_, e = second.Exec(context.Background(), "SET LOCAL lock_timeout='100ms'")
	if e != nil {
		t.Fatal(e)
	}
	_, e = second.Exec(context.Background(), `UPDATE banking.transfer_head SET sequence=sequence+1 WHERE entity_id=$1 AND book_id=$2 AND source_account_id=$3`, entity, book, source)
	if e == nil {
		t.Fatal("later head advanced past uncommitted earlier source")
	}
	second.Rollback(context.Background())
	if e = first.Commit(context.Background()); e != nil {
		t.Fatal(e)
	}
	insertRevision(t, other, "00000000-0000-4000-8000-000000000107", 1, "booked", "2026-01-06", "2.00")
	var seqs string
	if e = other.QueryRow(context.Background(), `SELECT string_agg(sequence::text,',' ORDER BY sequence) FROM banking.transfer_change WHERE kind='transaction'`).Scan(&seqs); e != nil || seqs != "2,3" {
		t.Fatal("committed change order is not gap-free")
	}
}
