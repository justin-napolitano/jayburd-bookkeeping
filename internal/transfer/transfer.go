// Package transfer serves scoped source facts, never bank acquisition or accounting mutations.
package transfer

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/ledger"
)

// Request separates verified workload/owner identity from untrusted selectors.
type Request struct {
	Actor, Subject, Email, Entity, Book, Grant, Body string
}

// Operations exposes only the reviewed transfer entrypoints.
type Operations interface {
	Authorize(context.Context, Request) (json.RawMessage, error)
	Revoke(context.Context, Request) (json.RawMessage, error)
	Query(context.Context, Request) (json.RawMessage, error)
}

// Service calls capability-restricted SQL; callers own its pool lifecycle.
type Service struct{ DB ledger.Beginner }

// Authorize creates or replays one exact owner-bound source grant.
func (s *Service) Authorize(ctx context.Context, r Request) (json.RawMessage, error) {
	return s.call(ctx, "SELECT banking.authorize_transfer($1,$2,$3,$4)", r.Actor, r.Entity, r.Book, r.Body)
}

// Revoke allows the current active creator to terminate their own saved grant.
func (s *Service) Revoke(ctx context.Context, r Request) (json.RawMessage, error) {
	return s.call(ctx, "SELECT banking.revoke_transfer($1,$2,$3,$4)", r.Actor, r.Entity, r.Book, r.Grant)
}

// Query uses independently verified service identity; request JSON cannot choose an actor.
func (s *Service) Query(ctx context.Context, r Request) (json.RawMessage, error) {
	return s.call(ctx, "SELECT banking.query_transfer($1,$2,$3,$4,$5)", r.Subject, r.Email, r.Entity, r.Book, r.Body)
}

// failure suppresses SQL/request contents and distinguishes expired authorization from retryable reads.
func failure(err error) error {
	var p *pgconn.PgError
	if errors.As(err, &p) {
		switch p.Code {
		case "P7T00", "P2100", "P2700", "22P02", "22007", "22008", "22003":
			return &ledger.Failure{Status: 400, Code: "invalid_transfer"}
		case "P7T01", "P2401", "P2101", "P2102":
			return &ledger.Failure{Status: 404, Code: "transfer_denied"}
		case "P7T02", "P7T03":
			return &ledger.Failure{Status: 409, Code: "transfer_conflict"}
		}
	}
	return &ledger.Failure{Status: 503, Code: "temporarily_unavailable"}
}

// call retries only confirmed transaction rollbacks. Unknown owner mutation outcomes retain the same grant ID.
func (s *Service) call(parent context.Context, sql string, args ...any) (json.RawMessage, error) {
	if s == nil || s.DB == nil {
		return nil, failure(nil)
	}
	ctx, cancel := context.WithTimeout(parent, 6*time.Second)
	defer cancel()
	for attempt := 0; attempt < 3; attempt++ {
		body, err := s.attempt(ctx, sql, args...)
		if err == nil {
			return body, nil
		}
		var p *pgconn.PgError
		if !errors.As(err, &p) || (p.Code != "40001" && p.Code != "40P01") {
			return nil, failure(err)
		}
	}
	return nil, failure(nil)
}

// attempt publishes no result before commit and bounds both SQL and independent cleanup.
func (s *Service) attempt(ctx context.Context, sql string, args ...any) (json.RawMessage, error) {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return nil, err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()
	if _, err = tx.Exec(ctx, "SET LOCAL statement_timeout='5s'; SET LOCAL lock_timeout='1s'"); err != nil {
		return nil, err
	}
	var body []byte
	if err = tx.QueryRow(ctx, sql, args...).Scan(&body); err != nil {
		return nil, err
	}
	if len(body) == 0 || len(body) > 2<<20 || !json.Valid(body) {
		return nil, failure(nil)
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return json.RawMessage(body), nil
}
