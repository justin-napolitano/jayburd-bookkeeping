package workerruntime

import (
	"context"
	"errors"
	"testing"

	"github.com/justin-napolitano/jayburd-bookkeeping/internal/observer"
)

type tickerStub struct {
	calls int
	err   error
}

func (t *tickerStub) Tick(context.Context) (observer.TickResult, error) {
	t.calls++
	return observer.TickResult{}, t.err
}

type relayStub struct {
	calls int
	err   error
}

func (r *relayStub) Tick(context.Context) error { r.calls++; return r.err }

// TestTransferRelayDoesNotBlockBanking proves failure isolation and expiry fencing.
func TestTransferRelayDoesNotBlockBanking(t *testing.T) {
	bank, relay := &tickerStub{}, &relayStub{err: errors.New("synthetic unavailable")}
	ticker := transferTicker{bank: bank, transfer: relay, allowed: func() bool { return true }}
	if _, e := ticker.Tick(context.Background()); e != nil || bank.calls != 1 || relay.calls != 1 {
		t.Fatal("transfer error changed bank result")
	}
	ticker.allowed = func() bool { return false }
	if _, e := ticker.Tick(context.Background()); e != nil || bank.calls != 2 || relay.calls != 1 {
		t.Fatal("expired worker relayed source metadata")
	}
}

// TestTransferConfigurationIsExplicit keeps legacy workers and consumers inert.
func TestTransferConfigurationIsExplicit(t *testing.T) {
	c := config("publisher")
	c.TransferTopic = "projects/synthetic-project/topics/transfer-events"
	if c.Validate() != nil {
		t.Fatal("valid explicit publisher rejected")
	}
	c.PublisherPolicy = "shared-v1"
	if c.Validate() == nil {
		t.Fatal("unbounded shared transfer selection accepted")
	}
	c = config("consumer")
	c.TransferTopic = "projects/synthetic-project/topics/transfer-events"
	if c.Validate() == nil {
		t.Fatal("consumer acquired transfer publisher authority")
	}
}
