//go:build integration

package syncdispatch

import (
	"context"
	"testing"
)

// TestObservationDailyCatchup uses the real publisher, restricted SQL and synthetic provider.
func TestObservationDailyCatchup(t *testing.T) {
	owner, db, binding := dispatchSetup(t)
	body := relay(t, db, binding)
	runner, _, calls := realRunner(t, db, "")
	worker := connect(t, db, "synthetic_sync")
	defer worker.Close(context.Background())
	consumer, err := NewConsumer(&lossPool{conn: worker}, runner)
	if err != nil {
		t.Fatal(err)
	}
	if err = consumer.Handle(context.Background(), body); err != nil {
		t.Fatal(err)
	}
	stream := value(t, owner, "SELECT stream_id::text FROM integration.sync_stream")
	catchup := func() string {
		return call(t, db, "synthetic_publisher", "SELECT integration.observation_catchup($1,$2)::text", binding, stream)
	}
	health := func() map[string]any {
		return object(t, call(t, db, "synthetic_publisher", "SELECT integration.observation_health($1,$2)::text", binding, stream))
	}
	if object(t, catchup())["scheduled_count"] != float64(0) || health()["status"] != "healthy" {
		t.Fatal("recent completion rescheduled")
	}
	exec(t, owner, "UPDATE integration.sync_stream SET last_completed_at=clock_timestamp()-interval '25 hours'")
	if object(t, catchup())["scheduled_count"] != float64(1) || object(t, catchup())["scheduled_count"] != float64(0) {
		t.Fatal("daily demand was lost or duplicated")
	}
	if value(t, owner, "SELECT (requested_generation-completed_generation)::text FROM integration.sync_stream") != "1" || *calls != 1 {
		t.Fatal("catchup performed acquisition or duplicate demand")
	}
	if err = consumer.Handle(context.Background(), relay(t, db, binding)); err != nil {
		t.Fatal(err)
	}
	if value(t, owner, "SELECT count(*)::text FROM banking.source_observation") != "1" || *calls != 2 {
		t.Fatal("catchup duplicated source identities")
	}
	exec(t, owner, "UPDATE integration.sync_stream SET last_completed_at=clock_timestamp()-interval '27 hours'")
	if health()["status"] != "stale" {
		t.Fatal("stale completion hidden")
	}
	exec(t, owner, "UPDATE integration.sync_stream SET state='paused',stream_revision=stream_revision+1,fence=fence+1")
	if health()["status"] != "paused" || object(t, catchup())["scheduled_count"] != float64(0) {
		t.Fatal("paused stream scheduled")
	}
	exec(t, owner, "UPDATE integration.sync_stream SET state='active',stream_revision=stream_revision+1,fence=fence+1")
	exec(t, owner, "UPDATE integration.sync_item SET consent_expires_at=clock_timestamp()-interval '1 minute',generation=generation+1")
	if health()["status"] != "expired" || object(t, catchup())["scheduled_count"] != float64(0) {
		t.Fatal("expired stream scheduled")
	}
	exec(t, owner, "UPDATE integration.sync_item SET consent_expires_at=clock_timestamp()+interval '1 hour',generation=generation+1")
	exec(t, owner, "UPDATE banking.source_permission SET revoked_at=clock_timestamp() WHERE principal_id=$1", reader)
	if health()["status"] != "blocked" || object(t, catchup())["scheduled_count"] != float64(0) {
		t.Fatal("revoked stream scheduled")
	}
	for _, login := range []string{"synthetic_runtime", "synthetic_sync"} {
		_, e := invoke(t, db, login, "SELECT integration.observation_health($1,$2)::text", binding, stream)
		requireCode(t, e, "42501")
	}
	_, e := invoke(t, db, "synthetic_publisher", "SELECT integration.observation_health($1,$2)::text", binding, other)
	requireCode(t, e, "P2901")
	h := health()
	if len(h) != 5 {
		t.Fatal("health projection leaked additional data")
	}
}
