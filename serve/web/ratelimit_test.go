package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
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

// testLimiter returns a callLimiter with the package limits and a clock the
// test controls through the returned pointer.
func testLimiter() (*callLimiter, *time.Time) {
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

// Test_clientIP: the right-most X-Forwarded-For entry (the one Google's front
// end appends) wins, so a client-supplied prefix cannot change the key;
// RemoteAddr is the fallback.
func Test_clientIP(t *testing.T) {
	tests := []struct {
		name, xff, remote, want string
	}{
		{"xff single", "203.0.113.7", "10.0.0.1:1234", "203.0.113.7"},
		{"spoofed prefix ignored", "198.51.100.77,203.0.113.7", "10.0.0.1:1234", "203.0.113.7"},
		{"spaces trimmed", " 198.51.100.77 , 203.0.113.7 ", "10.0.0.1:1234", "203.0.113.7"},
		{"empty trailing entry skipped", "203.0.113.7, ", "10.0.0.1:1234", "203.0.113.7"},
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
	ca := clients.NewCachingAsker(&limitedAsker{inner: inner, lim: m, budget: clients.NewMemoryDailyBudget(100)}, cache)
	ctx := withClient(context.Background(), "203.0.113.7")

	answer, cached, err := ca.Ask(ctx, "What is a slice?", "4", "")
	assert.NoError(t, err)
	assert.True(t, cached)
	assert.Equal(t, "cached answer", answer)

	_, _, err = ca.Ask(ctx, "What is a map?", "4", "")
	assert.True(t, errors.Is(err, errRateLimited))
	assert.Equal(t, 0, inner.calls, "model never called")
}

// Test_limitedAsker_dailyCap: once the day's budget is spent, misses get
// errDailyCap without reaching the model; a rate-limit refusal does not use
// the budget up.
func Test_limitedAsker_dailyCap(t *testing.T) {
	inner := &fakeAsker{answer: "ok"}
	m, _ := testLimiter()
	a := &limitedAsker{inner: inner, lim: m, budget: clients.NewMemoryDailyBudget(1)}
	ctx := withClient(context.Background(), "203.0.113.7")

	_, err := a.Ask(ctx, "q1", "")
	assert.NoError(t, err)
	_, err = a.Ask(ctx, "q2", "")
	assert.True(t, errors.Is(err, errDailyCap))
	assert.False(t, errors.Is(err, errRateLimited), "daily cap is reported as its own error")
	assert.Equal(t, 1, inner.calls)

	// Rate-limited first: the budget is not touched.
	m2, _ := testLimiter()
	m2.global = rate.NewLimiter(0, 0)
	b := clients.NewMemoryDailyBudget(1)
	a2 := &limitedAsker{inner: inner, lim: m2, budget: b}
	_, err = a2.Ask(ctx, "q3", "")
	assert.True(t, errors.Is(err, errRateLimited))
	ok, _ := b.Take(context.Background())
	assert.True(t, ok, "budget still has its call")
}

// Test_limitedAsker_budgetError: a budget error is returned (and becomes a
// generic 500 in the handler); the model is not called.
func Test_limitedAsker_budgetError(t *testing.T) {
	inner := &fakeAsker{answer: "ok"}
	m, _ := testLimiter()
	a := &limitedAsker{inner: inner, lim: m, budget: errBudget{}}
	_, err := a.Ask(withClient(context.Background(), "x"), "q", "")
	assert.Error(t, err)
	assert.Equal(t, 0, inner.calls)
}

// errBudget is a clients.DailyBudget that always fails.
type errBudget struct{}

func (errBudget) Take(context.Context) (bool, error) { return false, errors.New("boom") }

// Test_secondsUntilUTCMidnight covers mid-day, one second before midnight, a
// non-UTC input zone, and exactly midnight.
func Test_secondsUntilUTCMidnight(t *testing.T) {
	pst := time.FixedZone("PST", -8*3600)
	tests := []struct {
		name string
		now  time.Time
		want int
	}{
		{"noon UTC", time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC), 12 * 3600},
		{"one second left", time.Date(2026, 12, 21, 23, 59, 59, 0, time.UTC), 1},
		{"PST input", time.Date(2026, 12, 21, 15, 0, 0, 0, pst), 1 * 3600}, // 23:00 UTC
		{"exactly midnight", time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC), 24 * 3600},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, secondsUntilUTCMidnight(tt.now))
		})
	}
}

// Test_limitSearches: the bare form is never limited; a client gets
// searchClientBurst searches, then 429 with Retry-After; another client is
// unaffected; and after searchClientEvery the first client may search again.
func Test_limitSearches(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	lim := newSearchLimiter()
	lim.now = func() time.Time { return now }
	served := 0
	h := limitSearches(lim, func(http.ResponseWriter, *http.Request) { served++ })
	get := func(target, client string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Header.Set("X-Forwarded-For", client)
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}

	for range 50 {
		assert.Equal(t, http.StatusOK, get("/search", "198.51.100.1").Code)
		assert.Equal(t, http.StatusOK, get("/search?q=%20", "198.51.100.1").Code)
	}
	for i := range searchClientBurst {
		assert.Equal(t, http.StatusOK, get("/search?q=go", "198.51.100.1").Code, "search %d", i+1)
	}
	rec := get("/search?q=go", "198.51.100.1")
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "6", rec.Header().Get("Retry-After"))
	assert.Equal(t, http.StatusOK, get("/search?q=go", "198.51.100.2").Code, "another client")

	now = now.Add(searchClientEvery)
	assert.Equal(t, http.StatusOK, get("/search?q=go", "198.51.100.1").Code, "after waiting")
	assert.Equal(t, 100+searchClientBurst+2, served)
}

// Test_limitSearches_global: across clients, one instance serves
// searchGlobalBurst searches at once, then refuses.
func Test_limitSearches_global(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	lim := newSearchLimiter()
	lim.now = func() time.Time { return now }
	h := limitSearches(lim, func(http.ResponseWriter, *http.Request) {})
	codes := map[int]int{}
	for i := range searchGlobalBurst + 5 {
		req := httptest.NewRequest(http.MethodGet, "/search?q=go", nil)
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("203.0.113.%d", i)) // a client of its own
		rec := httptest.NewRecorder()
		h(rec, req)
		codes[rec.Code]++
	}
	assert.Equal(t, map[int]int{http.StatusOK: searchGlobalBurst, http.StatusTooManyRequests: 5}, codes)
}
