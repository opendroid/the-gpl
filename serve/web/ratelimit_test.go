package web

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"golang.org/x/time/rate"

	"github.com/opendroid/the-gpl/clients"
)

// fakeAsker is a clients.Asker that counts calls and returns a fixed result.
type fakeAsker struct {
	calls  int
	answer string
	err    error
}

func (f *fakeAsker) Ask(_ context.Context, _, _ string) (string, error) {
	f.calls++
	return f.answer, f.err
}

// testLimiter returns a modelLimiter with the package limits and a clock the
// test controls through the returned pointer.
func testLimiter() (*modelLimiter, *time.Time) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	m := newModelLimiter()
	m.now = func() time.Time { return now }
	return m, &now
}

// Test_modelLimiter_perClient: a client gets clientBurst calls, is then refused,
// and earns one more call after clientEvery. Other clients are unaffected.
func Test_modelLimiter_perClient(t *testing.T) {
	m, now := testLimiter()
	for i := 0; i < clientBurst; i++ {
		assert.True(t, m.allow("a"), "call %d within burst", i+1)
	}
	assert.False(t, m.allow("a"), "call past burst is refused")
	assert.True(t, m.allow("b"), "another client has its own bucket")

	*now = now.Add(clientEvery)
	assert.True(t, m.allow("a"), "one token refills after clientEvery")
	assert.False(t, m.allow("a"))
}

// Test_modelLimiter_global: the global bucket refuses calls once globalBurst is
// spent across many clients, and a global refusal does not use up the client's
// own allowance.
func Test_modelLimiter_global(t *testing.T) {
	m, now := testLimiter()
	for i := 0; i < globalBurst; i++ {
		assert.True(t, m.allow(string(rune('A'+i))), "client %d", i)
	}
	assert.False(t, m.allow("fresh"), "global burst spent")

	// "fresh" was refused globally, so its own bucket is still full: once the
	// global bucket refills, it can make clientBurst calls in a row as far as
	// its own limit goes.
	*now = now.Add(time.Duration(clientBurst) * globalEvery)
	for i := 0; i < clientBurst; i++ {
		assert.True(t, m.allow("fresh"), "call %d after global refill", i+1)
	}
}

// Test_modelLimiter_sweep: idle clients are dropped, and the map is reset if it
// is still full after dropping them.
func Test_modelLimiter_sweep(t *testing.T) {
	m, now := testLimiter()
	m.global = rate.NewLimiter(rate.Inf, 0) // isolate per-client behaviour
	assert.True(t, m.allow("idle"))
	*now = now.Add(clientIdleTTL + time.Minute)
	assert.True(t, m.allow("active"))
	_, ok := m.clients["idle"]
	assert.False(t, ok, "idle client swept")
	_, ok = m.clients["active"]
	assert.True(t, ok)

	for i := 0; i < maxTrackedClients; i++ {
		m.clients[string(rune(0x10000+i))] = &clientLimiter{lim: rate.NewLimiter(1, 1), seen: *now}
	}
	assert.True(t, m.allow("new"))
	assert.LessOrEqual(t, len(m.clients), 1, "full map of active clients is reset")
}

// Test_clientIP: the first X-Forwarded-For entry wins; RemoteAddr is the fallback.
func Test_clientIP(t *testing.T) {
	tests := []struct {
		name, xff, remote, want string
	}{
		{"xff single", "203.0.113.7", "10.0.0.1:1234", "203.0.113.7"},
		{"xff chain", " 203.0.113.7 , 10.1.2.3", "10.0.0.1:1234", "203.0.113.7"},
		{"remote addr", "", "198.51.100.2:5678", "198.51.100.2"},
		{"remote addr without port", "", "198.51.100.2", "198.51.100.2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, _ := http.NewRequest("GET", "/ask", nil)
			r.RemoteAddr = tt.remote
			if tt.xff != "" {
				r.Header.Set("X-Forwarded-For", tt.xff)
			}
			assert.Equal(t, tt.want, clientIP(r))
		})
	}
}

// Test_limitedAsker_cacheHitBypassesLimit: with the limiter refusing everything,
// a cached question is still answered and a new one is refused without reaching
// the model.
func Test_limitedAsker_cacheHitBypassesLimit(t *testing.T) {
	inner := &fakeAsker{answer: "fresh answer"}
	m, _ := testLimiter()
	m.global = rate.NewLimiter(0, 0) // refuse every model call
	cache := clients.NewMemoryTutorCache()
	_ = cache.Put(context.Background(), clients.TutorCacheKey("What is a slice?", "4"), "What is a slice?", "4", "cached answer")
	ca := clients.NewCachingAsker(&limitedAsker{inner: inner, lim: m}, cache)
	ctx := withClient(context.Background(), "203.0.113.7")

	answer, cached, err := ca.Ask(ctx, "What is a slice?", "4", "")
	assert.NoError(t, err)
	assert.True(t, cached)
	assert.Equal(t, "cached answer", answer)

	_, _, err = ca.Ask(ctx, "What is a map?", "4", "")
	assert.True(t, errors.Is(err, errRateLimited))
	assert.Equal(t, 0, inner.calls, "model never called")
}
