package syncdispatch

import (
	"context"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/acquisition"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/observer"
	"log/slog"
	"os"
	"time"
)

// observationHealth is a closed operational projection, never financial source data or diagnostics.
type observationHealth struct {
	Status        string `json:"status"`
	Queued        bool   `json:"queued"`
	CompletionAge int64  `json:"completion_age_seconds"`
	QueueAge      int64  `json:"queue_age_seconds"`
	Quarantined   int    `json:"quarantined_count"`
}

var observationLog = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// NewObservationPublisher pins the single already-enrolled stream; SQL rechecks scope and authority on every tick.
func NewObservationPublisher(db acquisition.Beginner, binding, stream string, end time.Time, t observer.Transport) (*Publisher, error) {
	if !validID(stream) || end.IsZero() || end.After(time.Now().Add(60*24*time.Hour)) {
		return nil, failure("invalid_request", false)
	}
	p, e := NewPublisher(db, binding, t)
	if e != nil {
		return nil, e
	}
	p.observationStream = stream
	p.observationUntil = end
	p.reportHealth = emitObservationHealth
	return p, nil
}

// emitObservationHealth serializes only validated fixed metadata, with no caller strings or identifiers.
func emitObservationHealth(h observationHealth) {
	observationLog.Info("acquisition observation health", "event", "jayburd_observation_health", "status", h.Status, "queued", h.Queued, "completion_age_seconds", h.CompletionAge, "queue_age_seconds", h.QueueAge, "quarantined_count", h.Quarantined)
}

// observationCatchup commits only an idempotent bounded scheduling signal; no provider I/O occurs in SQL.
func (p *Publisher) observationCatchup(ctx context.Context) error {
	raw, e := p.sql.call(ctx, "SELECT integration.observation_catchup($1,$2)", p.binding, p.observationStream)
	if e != nil {
		return e
	}
	var out struct {
		Count int `json:"scheduled_count"`
	}
	if metadata(raw, &out) != nil || out.Count < 0 || out.Count > 1 {
		return failure("invalid_metadata", false)
	}
	return nil
}

// observationHealth reports only after a confirmed, currently authorized SQL read.
func (p *Publisher) observationHealth(ctx context.Context) error {
	raw, e := p.sql.call(ctx, "SELECT integration.observation_health($1,$2)", p.binding, p.observationStream)
	if e != nil {
		return e
	}
	var h observationHealth
	if metadata(raw, &h) != nil || !oneOf(h.Status, "healthy", "paused", "expired", "blocked", "quarantined", "backlog", "stale") || h.CompletionAge < 0 || h.QueueAge < 0 || h.Quarantined < 0 || h.Quarantined > 1 {
		return failure("invalid_metadata", false)
	}
	p.reportHealth(h)
	return nil
}
