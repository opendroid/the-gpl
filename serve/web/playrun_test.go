package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/opendroid/the-gpl/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runFunc is a Runner made from a function.
type runFunc func(ctx context.Context, src string) (clients.PlayResult, error)

func (f runFunc) Run(ctx context.Context, src string) (clients.PlayResult, error) { return f(ctx, src) }

// countingRunner records the sources it is given and returns res.
func countingRunner(res clients.PlayResult) (Runner, *[]string) {
	var got []string
	return runFunc(func(_ context.Context, src string) (clients.PlayResult, error) {
		got = append(got, src)
		return res, nil
	}), &got
}

// testPlayRun returns a handler with generous limits, a budget of daily runs,
// and go lines "" and "1.21".
func testPlayRun(r Runner, daily int) *playRun {
	budget := clients.NewMemoryDailyBudget(daily)
	p := newPlayRun(r, newCallLimiter(time.Millisecond, 100, time.Millisecond, 100),
		func() clients.DailyBudget { return budget })
	p.goLines = func() map[string]bool { return map[string]bool{"": true, "1.21": true} }
	return p
}

// postRun sends body to h as a same-origin JSON post; edit may change the
// request first.
func postRun(t *testing.T, h http.Handler, body any, edit func(*http.Request)) (*httptest.ResponseRecorder, playRunResponse) {
	t.Helper()
	var buf bytes.Buffer
	if s, ok := body.(string); ok {
		buf.WriteString(s)
	} else {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(http.MethodPost, playRunPath, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+req.Host)
	if edit != nil {
		edit(req)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var resp playRunResponse
	if rec.Body.Len() > 0 {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp), rec.Body.String())
	}
	return rec, resp
}

const helloDrill = "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"hi\") }\n"

// Test_playRun_runs: a drill goes to the runner as sent, consecutive output on
// one stream is joined, and a second identical run is served from the cache.
func Test_playRun_runs(t *testing.T) {
	runner, got := countingRunner(clients.PlayResult{
		Events: []clients.PlayEvent{
			{Message: "a\n", Kind: "stdout"},
			{Message: "b\n", Kind: "stdout", Delay: time.Second},
			{Message: "boom\n", Kind: "stderr"},
		},
		Status: 2,
	})
	h := testPlayRun(runner, 10)

	rec, resp := postRun(t, h, playRunRequest{Code: helloDrill}, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	assert.Equal(t, []string{helloDrill}, *got)
	assert.Equal(t, playRunResponse{
		Output: []playRunOutput{{Text: "a\nb\n", Kind: "stdout"}, {Text: "boom\n", Kind: "stderr"}},
		Status: 2,
	}, resp)

	rec, resp = postRun(t, h, playRunRequest{Code: helloDrill}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, resp.Cached)
	assert.Len(t, *got, 1, "the cached run does not reach the Playground")

	_, resp = postRun(t, h, playRunRequest{Code: helloDrill, Go: "1.21"}, nil)
	assert.False(t, resp.Cached, "a different go line is a different run")
	require.Len(t, *got, 2)
	assert.Equal(t, clients.PlaySource(helloDrill, "1.21"), (*got)[1], "the go line goes in a go.mod")
}

// Test_playRun_buildErrors: build errors reach the page, and are cached like
// any result; a Playground timeout is shown but not cached.
func Test_playRun_buildErrors(t *testing.T) {
	runner, got := countingRunner(clients.PlayResult{Errors: "./prog.go:1:1: expected 'package'\n"})
	h := testPlayRun(runner, 10)
	_, resp := postRun(t, h, playRunRequest{Code: "oops"}, nil)
	assert.Equal(t, "./prog.go:1:1: expected 'package'\n", resp.Errors)
	_, resp = postRun(t, h, playRunRequest{Code: "oops"}, nil)
	assert.True(t, resp.Cached)
	assert.Len(t, *got, 1)

	runner, got = countingRunner(clients.PlayResult{Errors: "timeout running program"})
	h = testPlayRun(runner, 10)
	postRun(t, h, playRunRequest{Code: helloDrill}, nil)
	_, resp = postRun(t, h, playRunRequest{Code: helloDrill}, nil)
	assert.False(t, resp.Cached)
	assert.Len(t, *got, 2, "a timeout may not recur, so it is tried again")
}

// Test_playRun_refuses: requests that are not same-origin JSON posts of a
// program the site will run are refused before the runner is called.
func Test_playRun_refuses(t *testing.T) {
	runner, got := countingRunner(clients.PlayResult{})
	h := testPlayRun(runner, 10)
	ok := playRunRequest{Code: helloDrill}
	cases := []struct {
		name   string
		body   any
		edit   func(*http.Request)
		status int
	}{
		{"GET", ok, func(r *http.Request) { r.Method = http.MethodGet }, http.StatusMethodNotAllowed},
		{"no Origin", ok, func(r *http.Request) { r.Header.Del("Origin") }, http.StatusForbidden},
		{"other site", ok, func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }, http.StatusForbidden},
		{"same host, odd scheme", ok, func(r *http.Request) { r.Header.Set("Origin", "ftp://"+r.Host) }, http.StatusForbidden},
		{"null Origin", ok, func(r *http.Request) { r.Header.Set("Origin", "null") }, http.StatusForbidden},
		{"form post", ok, func(r *http.Request) { r.Header.Set("Content-Type", "application/x-www-form-urlencoded") }, http.StatusUnsupportedMediaType},
		{"not JSON", "{", nil, http.StatusBadRequest},
		{"no code", playRunRequest{Code: " \n"}, nil, http.StatusBadRequest},
		{"too long", playRunRequest{Code: strings.Repeat("x", clients.PlayMaxBytes+1)}, nil, http.StatusRequestEntityTooLarge},
		{"body too long", `{"code":"` + strings.Repeat("x", maxPlayRequest) + `"}`, nil, http.StatusRequestEntityTooLarge},
		{"unknown go line", playRunRequest{Code: helloDrill, Go: "1.4"}, nil, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec, resp := postRun(t, h, tc.body, tc.edit)
			assert.Equal(t, tc.status, rec.Code)
			assert.NotEmpty(t, resp.Error)
		})
	}
	assert.Equal(t, http.MethodPost, func() string {
		rec, _ := postRun(t, h, ok, func(r *http.Request) { r.Method = http.MethodGet })
		return rec.Header().Get("Allow")
	}())
	assert.Empty(t, *got)

	rec, _ := postRun(t, h, ok, func(r *http.Request) { r.Header.Set("Content-Type", "application/json; charset=utf-8") })
	assert.Equal(t, http.StatusOK, rec.Code, "a charset is fine")
}

// Test_playRun_limits: past the per-client limit, and past the daily budget,
// runs get 429 with Retry-After; cached runs are still served.
func Test_playRun_limits(t *testing.T) {
	runner, got := countingRunner(clients.PlayResult{})
	h := testPlayRun(runner, 10)
	h.lim = newCallLimiter(time.Hour, 1, time.Millisecond, 100)
	postRun(t, h, playRunRequest{Code: helloDrill}, nil)
	rec, resp := postRun(t, h, playRunRequest{Code: helloDrill + "//2"}, nil)
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "60", rec.Header().Get("Retry-After"))
	assert.Contains(t, resp.Error, "Too many runs")
	assert.Len(t, *got, 1, "the refused run does not reach the Playground")
	rec, resp = postRun(t, h, playRunRequest{Code: helloDrill}, nil)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, resp.Cached, "a cached run is served past the limit")

	runner, got = countingRunner(clients.PlayResult{})
	h = testPlayRun(runner, 1)
	h.now = func() time.Time { return time.Date(2026, 12, 22, 23, 0, 0, 0, time.UTC) }
	postRun(t, h, playRunRequest{Code: helloDrill}, nil)
	rec, resp = postRun(t, h, playRunRequest{Code: helloDrill + "//2"}, nil)
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "3600", rec.Header().Get("Retry-After"), "an hour to 00:00 UTC")
	assert.Contains(t, resp.Error, "today's runs")
	assert.Len(t, *got, 1)
}

// budgetFunc is a DailyBudget made from a function.
type budgetFunc func(ctx context.Context) (bool, error)

func (f budgetFunc) Take(ctx context.Context) (bool, error) { return f(ctx) }

// Test_playRun_budgetDown: when the shared count of runs can't be read, the
// run is refused with 503 and never reaches the Playground; it is not counted
// per instance instead. The count is asked for with a deadline, so a database
// that hangs refuses the run quickly.
func Test_playRun_budgetDown(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	runner, got := countingRunner(clients.PlayResult{})
	h := testPlayRun(runner, 10)
	var deadline time.Duration
	down := budgetFunc(func(ctx context.Context) (bool, error) {
		if d, ok := ctx.Deadline(); ok {
			deadline = time.Until(d)
		}
		return false, errors.New("firestore budget: unavailable")
	})
	h.budget = func() clients.DailyBudget { return down }

	rec, resp := postRun(t, h, playRunRequest{Code: helloDrill}, nil)
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Contains(t, resp.Error, "Runs are unavailable")
	assert.NotContains(t, resp.Error, "firestore", "the cause is logged, not shown")
	assert.Empty(t, *got, "the refused run does not reach the Playground")
	assert.Contains(t, logs.String(), "budget unreachable, run refused")
	assert.Positive(t, deadline, "the count is asked for with a deadline")
	assert.LessOrEqual(t, deadline, playBudgetTimeout)
}

// Test_playRun_upstream: a slow Playground is a 504 and a failing one a 502;
// the error is logged, not shown.
func Test_playRun_upstream(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	slow := runFunc(func(context.Context, string) (clients.PlayResult, error) {
		return clients.PlayResult{}, context.DeadlineExceeded
	})
	rec, resp := postRun(t, testPlayRun(slow, 10), playRunRequest{Code: helloDrill}, nil)
	assert.Equal(t, http.StatusGatewayTimeout, rec.Code)
	assert.Contains(t, resp.Error, "did not answer in time")

	broken := runFunc(func(context.Context, string) (clients.PlayResult, error) {
		return clients.PlayResult{}, errors.New("playground: 500 Internal Server Error")
	})
	rec, resp = postRun(t, testPlayRun(broken, 10), playRunRequest{Code: helloDrill}, nil)
	assert.Equal(t, http.StatusBadGateway, rec.Code)
	assert.NotContains(t, resp.Error, "500")
	assert.Contains(t, logs.String(), "playground: 500 Internal Server Error")
}

// Test_playRun_deadline: the runner gets a context with a deadline.
func Test_playRun_deadline(t *testing.T) {
	var deadline time.Time
	r := runFunc(func(ctx context.Context, _ string) (clients.PlayResult, error) {
		deadline, _ = ctx.Deadline()
		return clients.PlayResult{}, nil
	})
	postRun(t, testPlayRun(r, 10), playRunRequest{Code: helloDrill}, nil)
	assert.WithinDuration(t, time.Now().Add(playRunTimeout), deadline, 5*time.Second)
}

// Test_drillGoLines: the go lines a reader may pick are "" and every older
// line a drill is checked under.
func Test_drillGoLines(t *testing.T) {
	lines := drillGoLines()
	assert.True(t, lines[""])
	assert.True(t, lines["1.21"], "the loop-variable drill compares with go 1.21")
	assert.False(t, lines["1.4"])
}

// Test_playCache: a full cache drops an entry to make room, and replacing a
// key does not.
func Test_playCache(t *testing.T) {
	c := newPlayCache(2)
	c.put("a", playRunResponse{Status: 1})
	c.put("b", playRunResponse{Status: 2})
	c.put("b", playRunResponse{Status: 3})
	assert.Len(t, c.m, 2)
	v, ok := c.get("b")
	assert.True(t, ok)
	assert.Equal(t, 3, v.Status)
	c.put("c", playRunResponse{})
	assert.Len(t, c.m, 2)
	_, ok = c.get("c")
	assert.True(t, ok)
}
