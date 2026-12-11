package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/justin-napolitano/jayburd-bookkeeping/internal/autopost"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/collectionactivation"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/collectionlabels"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/collectiononboarding"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/collectionread"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/ledger"
)

// Dependencies holds already composed adapters; no request can switch providers.
type Dependencies struct {
	Auth          ledger.Authenticator
	Operations    ledger.Operations
	Connections   ConnectionOperations
	Collection    collectionread.Reader
	Labels        collectionlabels.Operations
	Automation    collectionlabels.AutomationOperations
	Automatic     AutomaticRunner
	Accounting    autopost.Operations
	SourcePosting AutomaticRunner
	Onboarding    collectiononboarding.Operations
	Activation    *collectionactivation.Service
	Transfer      http.Handler
	Ready         func(context.Context) error
	Close         func()
}

// AutomaticRunner owns only the bounded classifier loop, not interactive acknowledgement.
type AutomaticRunner interface{ Run(context.Context) }

// Server owns bounded HTTP lifecycle and distinguishes liveness from dependency readiness.
type Server struct {
	HTTP          *http.Server
	closing       atomic.Bool
	close         func()
	automatic     AutomaticRunner
	sourcePosting AutomaticRunner
}

// New mounts accounting only when managed adapters exist. Health-only is never ready.
func New(c Config, d Dependencies) (*Server, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	s := &Server{close: d.Close}
	if c.AutomaticAccountingEnabled && d.Accounting == nil {
		return nil, errConfiguration
	}
	if c.AutomaticSourcePosting {
		if d.Accounting == nil || d.SourcePosting == nil {
			return nil, errConfiguration
		}
		s.sourcePosting = d.SourcePosting
	}
	if c.AutomaticCategories {
		if d.Automation == nil || d.Automatic == nil {
			return nil, errConfiguration
		}
		s.automatic = d.Automatic
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"alive"}`))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		if c.Mode != "managed" || s.closing.Load() || d.Ready == nil {
			w.WriteHeader(503)
			_, _ = w.Write([]byte(`{"status":"not_ready"}`))
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if d.Ready(ctx) != nil {
			w.WriteHeader(503)
			_, _ = w.Write([]byte(`{"status":"not_ready"}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
	if c.Mode == "managed" {
		if d.Auth == nil || d.Operations == nil || d.Ready == nil {
			return nil, errConfiguration
		}
		application := http.NewServeMux()
		application.Handle("/v1/", ledger.Handler(d.Auth, d.Operations))
		if c.TransferAudience != "" {
			if d.Transfer == nil {
				return nil, errConfiguration
			}
			application.Handle("/v1/entities/{entity}/books/{book}/transaction-transfers/", d.Transfer)
		}
		if c.AutomaticAccountingEnabled {
			accounting := autopost.Handler(d.Auth, d.Accounting, c.AutomaticSourcePosting)
			application.Handle("/v1/entities/{entity}/books/{book}/automatic-accounting", accounting)
			application.Handle("/v1/entities/{entity}/books/{book}/automatic-accounting/status", accounting)
		}
		if c.CollectionEnabled {
			if d.Collection == nil || d.Labels == nil {
				return nil, errConfiguration
			}
			collection := collectionread.Handler(d.Auth, d.Collection)
			application.Handle("/v1/collection", collection)
			application.Handle("/v1/collections/", collection)
			// The source reader keeps its own closed routes; label commands use a
			// separately reviewed adapter under the same explicit feature gate.
			labels := collectionlabels.Handler(d.Auth, d.Labels)
			for _, suffix := range []string{"taxonomy", "review/query", "labels/preview", "label-commands", "label-commands/pending", "label-commands/{command}/execute", "label-commands/{command}/cancel", "label-commands/{command}/acknowledge"} {
				application.Handle("/v1/collections/{workspace}/"+suffix, labels)
				application.Handle("/v2/collections/{workspace}/"+suffix, labels)
				application.Handle("/v3/collections/{workspace}/"+suffix, labels)
			}
			application.Handle("/v1/collection-recovery", labels)
			application.Handle("/v1/collection-recovery/clear", labels)
			application.Handle("/v3/collections/{workspace}/review/detail", labels)
			if c.AutomaticCategories {
				application.Handle("/v1/collections/{workspace}/automation", collectionlabels.AutomationHandler(d.Auth, d.Automation))
			}
			// Self-service setup is scoped to the existing Sandbox private feature.
			if onboardingEnabled(c) && d.Onboarding != nil {
				onboarding := collectiononboarding.Handler(d.Auth, d.Onboarding)
				application.Handle("/v1/collection-onboarding", onboarding)
				application.Handle("/v1/collection-onboarding/", onboarding)
			}
			if c.CollectionActivationPlanFile != "" {
				if d.Activation == nil {
					return nil, errConfiguration
				}
				application.Handle("/v1/collection-activation/adopt", collectionactivation.Handler(d.Auth, d.Activation))
			}
		}
		if d.Connections != nil {
			mountConnections(application, d.Auth, d.Connections)
		}
		h, err := ledger.BrowserBoundary(c.Origin, application)
		if err != nil {
			return nil, errConfiguration
		}
		mux.Handle("/v1/", h)
		mux.Handle("/v2/", h)
		mux.Handle("/v3/", h)
	}
	// Concurrency bounds cap authenticated provider work and queued database pressure.
	slots := make(chan struct{}, 32)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if len(r.RequestURI) > 4096 {
			writeProblem(w, 414, "request_too_large")
			return
		}
		if s.closing.Load() {
			writeProblem(w, 503, "temporarily_unavailable")
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			w.Header().Set("Retry-After", "1")
			writeProblem(w, 503, "temporarily_unavailable")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		mux.ServeHTTP(w, r)
	})
	s.HTTP = &http.Server{Addr: c.Listen, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 32 << 10, ErrorLog: log.New(io.Discard, "", 0)}
	return s, nil
}

// newRequestID supplies server-owned audit/correlation identity, never a caller-selected actor or receipt key.
func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("request identifier unavailable")
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// writeProblem exposes only a stable RFC9457 failure and server-generated correlation ID.
func writeProblem(w http.ResponseWriter, status int, code string) {
	id := newRequestID()
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	if status == 503 {
		w.Header().Set("Retry-After", "1")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"type": "https://bookkeeping.example.invalid/problems/" + code, "title": http.StatusText(status), "status": status, "code": code, "request_id": id})
}

// Run drains requests on owner cancellation, then closes the pool; failures are redacted.
func (s *Server) Run(ctx context.Context) error {
	stopAutomatic := s.startAutomatic(ctx)
	stopped := make(chan struct{})
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		select {
		case <-ctx.Done():
			s.closing.Store(true)
			shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if s.HTTP.Shutdown(shutdown) != nil {
				_ = s.HTTP.Close()
			}
		case <-stopped:
		}
	}()
	err := s.HTTP.ListenAndServe()
	close(stopped)
	<-drained
	s.closing.Store(true)
	stopAutomatic()
	if s.close != nil {
		s.close()
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return errors.New("server stopped")
	}
	return nil
}

// startAutomatic cancels and drains both independently gated engines before pool closure.
func (s *Server) startAutomatic(parent context.Context) func() {
	ctx, cancel := context.WithCancel(parent)
	var running sync.WaitGroup
	for _, runner := range []AutomaticRunner{s.automatic, s.sourcePosting} {
		if runner == nil {
			continue
		}
		running.Add(1)
		go func() { defer running.Done(); runner.Run(ctx) }()
	}
	return func() { cancel(); running.Wait() }
}
