package workerruntime

import (
	"context"
	"log"

	"github.com/justin-napolitano/jayburd-bookkeeping/internal/observer"
)

// transferTicker reuses the existing publisher trigger; transfer failure never blocks bank acquisition.
type transferTicker struct {
	bank     observer.Ticker
	transfer interface{ Tick(context.Context) error }
	allowed  func() bool
}

// Tick runs the independent committed relay even after an unrelated bank dispatch error.
func (t transferTicker) Tick(ctx context.Context) (observer.TickResult, error) {
	result, err := t.bank.Tick(ctx)
	if t.allowed() != true {
		return result, err
	}
	if t.transfer.Tick(ctx) != nil {
		log.Print(`{"component":"analytics_transfer_publisher","state":"retry_pending"}`)
	}
	return result, err
}
