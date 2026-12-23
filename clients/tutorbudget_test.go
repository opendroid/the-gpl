package clients

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestMemoryBudget_LimitAndDayRollover: the budget allows limit calls per UTC
// day, refuses the next, and starts again on the next UTC day.
func TestMemoryBudget_LimitAndDayRollover(t *testing.T) {
	now := time.Date(2026, 12, 21, 23, 59, 0, 0, time.UTC)
	b := &memoryBudget{limit: 2, now: func() time.Time { return now }}
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		ok, err := b.Take(ctx)
		assert.NoError(t, err)
		assert.True(t, ok, "call %d within budget", i+1)
	}
	ok, _ := b.Take(ctx)
	assert.False(t, ok, "budget spent")

	now = now.Add(2 * time.Minute) // 00:01 UTC next day
	ok, _ = b.Take(ctx)
	assert.True(t, ok, "new UTC day, new budget")
}

// TestMemoryBudget_UTCDayBoundary: the day key is UTC, whatever the local zone.
func TestMemoryBudget_UTCDayBoundary(t *testing.T) {
	pst := time.FixedZone("PST", -8*3600)
	// 17:00 PST on Dec 21 is 01:00 UTC on Dec 22.
	assert.Equal(t, "2026-12-22", utcDay(time.Date(2026, 12, 21, 17, 0, 0, 0, pst)))
}

// failingBudget always errors, standing in for an unreachable database.
type failingBudget struct{ calls int }

func (f *failingBudget) Take(context.Context) (bool, error) {
	f.calls++
	return false, errors.New("firestore: unavailable")
}

// TestFallbackBudget_UsesLocalOnError: a failing primary does not stop the
// tutor, and the local budget still caps calls.
func TestFallbackBudget_UsesLocalOnError(t *testing.T) {
	primary := &failingBudget{}
	b := &fallbackBudget{name: "tutor budget", primary: primary, fallback: NewMemoryDailyBudget(1)}
	ctx := context.Background()

	ok, err := b.Take(ctx)
	assert.NoError(t, err)
	assert.True(t, ok)
	ok, err = b.Take(ctx)
	assert.NoError(t, err)
	assert.False(t, ok, "local budget still enforces the limit")
	assert.Equal(t, 2, primary.calls, "primary is tried every time, so recovery is picked up")
}

// TestNewDailyBudget_DefaultsToMemory mirrors NewTutorCache: no project, no Firestore.
func TestNewDailyBudget_DefaultsToMemory(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_PROJECT", "")
	_, backend := NewDailyBudget(context.Background(), 10)
	assert.Equal(t, "memory", backend)
}

// TestNewDailyBudget_UnreachableFallsBackToMemory: a project without a usable
// database is reported as "memory", not "firestore".
func TestNewDailyBudget_UnreachableFallsBackToMemory(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_PROJECT", "the-gpl-no-such-project-8f3a1c")
	_, backend := NewDailyBudget(context.Background(), 10)
	assert.Equal(t, "memory", backend)
}

// TestNewPlayBudget_DefaultsToMemory: the Playground budget is built the same
// way, and caps runs at its limit.
func TestNewPlayBudget_DefaultsToMemory(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_PROJECT", "")
	b, backend := NewPlayBudget(context.Background(), 1)
	assert.Equal(t, "memory", backend)
	ok, err := b.Take(context.Background())
	assert.NoError(t, err)
	assert.True(t, ok)
	ok, _ = b.Take(context.Background())
	assert.False(t, ok, "the second run of the day is over a limit of 1")
}

// TestNewPlayBudget_UnreachableRefuses: with a project set but no usable
// database, the Playground budget refuses runs with an error instead of
// counting them in memory, as the tutor's budget does.
func TestNewPlayBudget_UnreachableRefuses(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_PROJECT", "the-gpl-no-such-project-8f3a1c")
	b, backend := NewPlayBudget(context.Background(), 10)
	assert.NotEqual(t, "memory", backend)
	assert.NotEqual(t, "firestore", backend, "an unreachable database is not reported as usable")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for i := range 3 {
		ok, err := b.Take(ctx)
		assert.Error(t, err, "run %d", i+1)
		assert.False(t, ok, "run %d is refused", i+1)
	}
}

// TestRefusingBudget: every call is refused with the stored error.
func TestRefusingBudget(t *testing.T) {
	want := errors.New("no database")
	ok, err := refusingBudget{err: want}.Take(context.Background())
	assert.False(t, ok)
	assert.ErrorIs(t, err, want)
}
