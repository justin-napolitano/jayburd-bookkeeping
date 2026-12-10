package syncdispatch

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/justin-napolitano/jayburd-bookkeeping/internal/observer"
)

// TestObservationEndSuppressesAllWork proves the deadline precedes SQL and queue access.
func TestObservationEndSuppressesAllWork(t *testing.T) {
	db := &fakeDB{answer: func(string, []any) []byte { t.Fatal("SQL after observation end"); return nil }}
	p, err := NewObservationPublisher(db, testID, testID, time.Now().Add(-time.Second), transportFunc(func(context.Context, observer.Task) (observer.EnqueueResult, error) {
		t.Fatal("queue after observation end")
		return "", nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	reports := 0
	p.reportHealth = func(h observationHealth) {
		reports++
		if h.Status != "ended" {
			t.Fatal(h)
		}
	}
	if _, err = p.Tick(context.Background()); err != nil || reports != 1 || db.begins != 0 {
		t.Fatalf("end: %v reports=%d SQL=%d", err, reports, db.begins)
	}
}

// TestObservationConfirmedHealthAndUnknownCommit forbids heartbeats from unconfirmed operations.
func TestObservationConfirmedHealthAndUnknownCommit(t *testing.T) {
	for _, fault := range []string{"", "observation_catchup", "observation_health"} {
		t.Run(fault, func(t *testing.T) {
			var queries []string
			db := &fakeDB{faultQuery: fault}
			if fault != "" {
				db.commitErr = errors.New("sensitive-unconfirmed-result")
			}
			db.answer = func(q string, a []any) []byte {
				queries = append(queries, q)
				if strings.Contains(q, "observation_") {
					if len(a) != 2 || a[0] != testID || a[1] != testID {
						t.Fatal("unpinned scope")
					}
					if strings.Contains(q, "catchup") {
						return []byte(`{"scheduled_count":1}`)
					}
					return []byte(`{"status":"healthy","queued":true,"completion_age_seconds":86400,"queue_age_seconds":0,"quarantined_count":0}`)
				}
				return fixtureAnswer(q, a)
			}
			p, err := NewObservationPublisher(db, testID, testID, time.Now().Add(time.Hour), transportFunc(func(context.Context, observer.Task) (observer.EnqueueResult, error) {
				if db.active != 0 {
					t.Fatal("queue inside transaction")
				}
				return observer.Accepted, nil
			}))
			if err != nil {
				t.Fatal(err)
			}
			reports := 0
			p.reportHealth = func(h observationHealth) {
				reports++
				if db.active != 0 || h.Status != "healthy" {
					t.Fatal("unconfirmed health")
				}
			}
			_, err = p.Tick(context.Background())
			if len(queries) == 0 || !strings.Contains(queries[0], "observation_catchup") {
				t.Fatal("catchup must precede discovery")
			}
			if fault == "" {
				if err != nil || reports != 1 {
					t.Fatalf("health: %v/%d", err, reports)
				}
			} else if err == nil || reports != 0 || strings.Contains(err.Error(), "sensitive") {
				t.Fatalf("uncertain health escaped: %v/%d", err, reports)
			}
		})
	}
}

// TestObservationRejectsInvalidHealthAndDeadline rejects open metadata and unbounded operation.
func TestObservationRejectsInvalidHealthAndDeadline(t *testing.T) {
	for _, body := range []string{`{"status":"provider-secret"}`, `{"status":"healthy","queue_age_seconds":-1}`, `{"status":"healthy","quarantined_count":2}`, `{"status":"healthy","financial_rows":[]}`} {
		db := &fakeDB{answer: func(string, []any) []byte { return []byte(body) }}
		p, _ := NewObservationPublisher(db, testID, testID, time.Now().Add(time.Hour), transportFunc(func(context.Context, observer.Task) (observer.EnqueueResult, error) { return observer.Accepted, nil }))
		p.reportHealth = func(observationHealth) { t.Fatal("invalid health published") }
		if err := p.observationHealth(context.Background()); err == nil {
			t.Fatal("invalid metadata accepted")
		}
	}
	db := &fakeDB{answer: fixtureAnswer}
	if _, err := NewObservationPublisher(db, testID, testID, time.Now().Add(61*24*time.Hour), transportFunc(func(context.Context, observer.Task) (observer.EnqueueResult, error) { return observer.Accepted, nil })); err == nil {
		t.Fatal("unbounded observation accepted")
	}
}
