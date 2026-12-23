package clients

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Budget collections hold one document per UTC day, keyed "2006-01-02",
// counting the calls made that day across every instance.
const (
	// tutorBudgetCollection counts the tutor's model calls.
	tutorBudgetCollection = "tutor_budget"
	// playBudgetCollection counts the drills' runs on the Go Playground.
	playBudgetCollection = "play_budget"
)

// DailyBudget caps the number of calls to an upstream service per UTC day. It
// is the hard ceiling on what the site asks of a model or of the Go Playground:
// per-minute rate limits smooth traffic, but only a daily count bounds what a
// slow, steady stream of new requests can add up to.
type DailyBudget interface {
	// Take reserves one call for the current UTC day. It reports false when
	// today's budget is already spent; the call must then not be made.
	Take(ctx context.Context) (bool, error)
}

// utcDay returns the budget-period key for t.
func utcDay(t time.Time) string { return t.UTC().Format("2006-01-02") }

// memoryBudget counts calls in process memory. It resets when the process
// restarts and counts each instance separately, so it is exact only for a
// single long-lived instance. It backs local runs and stands in for Firestore
// when the database is unreachable.
type memoryBudget struct {
	mu    sync.Mutex
	limit int
	day   string
	used  int
	now   func() time.Time
}

// NewMemoryDailyBudget returns an in-process DailyBudget allowing limit calls
// per UTC day.
func NewMemoryDailyBudget(limit int) DailyBudget {
	return &memoryBudget{limit: limit, now: time.Now}
}

// Take implements DailyBudget.
func (b *memoryBudget) Take(context.Context) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if day := utcDay(b.now()); day != b.day {
		b.day, b.used = day, 0
	}
	if b.used >= b.limit {
		return false, nil
	}
	b.used++
	return true, nil
}

// firestoreBudget counts calls in Firestore, so the limit holds across every
// Cloud Run instance and across restarts and deploys.
type firestoreBudget struct {
	client     *firestore.Client
	collection string
	limit      int
	now        func() time.Time
}

// tutorBudgetDoc is the stored document shape, in every budget collection.
type tutorBudgetDoc struct {
	Calls     int64     `firestore:"calls"`
	UpdatedAt time.Time `firestore:"updatedAt,serverTimestamp"`
}

// Take implements DailyBudget with a transaction, so concurrent instances
// cannot both take the last call.
func (b *firestoreBudget) Take(ctx context.Context) (bool, error) {
	ref := b.client.Collection(b.collection).Doc(utcDay(b.now()))
	var allowed bool
	err := b.client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		allowed = false // the function may be retried; decide afresh each attempt
		var d tutorBudgetDoc
		snap, err := tx.Get(ref)
		switch {
		case status.Code(err) == codes.NotFound:
			// first call of the day
		case err != nil:
			return err
		default:
			if err := snap.DataTo(&d); err != nil {
				return fmt.Errorf("decode: %w", err)
			}
		}
		if d.Calls >= int64(b.limit) {
			return nil
		}
		allowed = true
		return tx.Set(ref, tutorBudgetDoc{Calls: d.Calls + 1})
	})
	if err != nil {
		return false, fmt.Errorf("firestore budget: %w", err)
	}
	return allowed, nil
}

// fallbackBudget uses primary and, when primary errors, falls back to a local
// budget, so a database outage neither stops the service nor removes the cap.
// name, such as "tutor budget", starts its log messages.
type fallbackBudget struct {
	name     string
	primary  DailyBudget
	fallback DailyBudget
}

// Take implements DailyBudget.
func (b *fallbackBudget) Take(ctx context.Context) (bool, error) {
	ok, err := b.primary.Take(ctx)
	if err == nil {
		return ok, nil
	}
	slog.Error(b.name+": primary failed, using in-memory budget", "err", err)
	return b.fallback.Take(ctx)
}

// refusingBudget refuses every call with err. It stands in for a budget whose
// database can't be used, where calls must not be made uncounted.
type refusingBudget struct{ err error }

// Take implements DailyBudget.
func (b refusingBudget) Take(context.Context) (bool, error) { return false, b.err }

// NewDailyBudget returns a Firestore-backed DailyBudget allowing limit model
// calls per UTC day when GOOGLE_CLOUD_PROJECT is set and the database is
// reachable, otherwise an in-memory one. As with NewTutorCache, the database is
// probed first, and the second return value names the backend ("firestore" or
// "memory") for logging. The Firestore budget falls back to memory per call if
// the database later fails.
func NewDailyBudget(ctx context.Context, limit int) (DailyBudget, string) {
	return newDailyBudget(ctx, "tutor budget", tutorBudgetCollection, limit)
}

// NewPlayBudget returns the daily budget for the drills' runs on the Go
// Playground, counted in its own collection. Unlike NewDailyBudget it never
// falls back to memory once GOOGLE_CLOUD_PROJECT is set: with up to 20
// instances each counting its own limit, an outage would multiply the runs the
// site can send to a service that isn't ours. So when Firestore can't be used,
// Take returns an error and the run is refused. Without a project, as in local
// runs, the count is kept in memory. The backends are "firestore",
// "firestore-unreachable" (the probe failed; runs are refused until the
// database answers), "unavailable" (no client; every run is refused) and
// "memory".
func NewPlayBudget(ctx context.Context, limit int) (DailyBudget, string) {
	const name = "play budget"
	project := os.Getenv(tutorProjectEnv)
	if project == "" {
		return NewMemoryDailyBudget(limit), "memory"
	}
	client, err := firestore.NewClient(ctx, project)
	if err != nil {
		slog.Error(name+": firestore client unavailable, refusing every run", "err", err)
		return refusingBudget{err: fmt.Errorf("%s: firestore client: %w", name, err)}, "unavailable"
	}
	b := &firestoreBudget{client: client, collection: playBudgetCollection, limit: limit, now: time.Now}
	if err := probeFirestore(ctx, client); err != nil {
		slog.Error(name+": firestore unreachable, refusing runs until it answers", "err", err)
		return b, "firestore-unreachable"
	}
	return b, "firestore"
}

// newDailyBudget returns a budget counted in collection, logging as name, that
// falls back to memory when Firestore can't be used.
func newDailyBudget(ctx context.Context, name, collection string, limit int) (DailyBudget, string) {
	project := os.Getenv(tutorProjectEnv)
	if project == "" {
		return NewMemoryDailyBudget(limit), "memory"
	}
	client, err := firestore.NewClient(ctx, project)
	if err != nil {
		slog.Warn(name+": firestore client unavailable, falling back to memory", "err", err)
		return NewMemoryDailyBudget(limit), "memory"
	}
	if err := probeFirestore(ctx, client); err != nil {
		slog.Warn(name+": firestore unreachable, falling back to memory", "err", err)
		_ = client.Close()
		return NewMemoryDailyBudget(limit), "memory"
	}
	return &fallbackBudget{
		name:     name,
		primary:  &firestoreBudget{client: client, collection: collection, limit: limit, now: time.Now},
		fallback: NewMemoryDailyBudget(limit),
	}, "firestore"
}
