package web

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendroid/the-gpl/drills"
)

// captureLogs sends slog's default logger to a buffer for the rest of the test.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	orig := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(orig) })
	return &buf
}

// drillDone sends a drill-done request to h, as a page on the-gpl.com would
// unless origin says otherwise.
func drillDone(h http.HandlerFunc, method, query, origin string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "https://the-gpl.com"+drillDonePath+query, nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.7")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rr := httptest.NewRecorder()
	h(rr, req)
	return rr
}

func Test_drillDone_logs(t *testing.T) {
	logs := captureLogs(t)
	rr := drillDone(drillDoneHandler(newDrillLimiter()), http.MethodPost, "?id=loop-variables", "https://the-gpl.com")
	require.Equal(t, http.StatusNoContent, rr.Code)
	assert.Empty(t, rr.Body.String())

	var line map[string]any
	require.NoError(t, json.Unmarshal(logs.Bytes(), &line), logs.String())
	assert.Equal(t, "drill: answer shown", line["msg"])
	assert.Equal(t, "loop-variables", line["drill"])
	assert.Equal(t, float64(5), line["chapter"])
	assert.Len(t, line, 5, "time, level, msg, drill and chapter only: %v", line)
}

func Test_drillDone_refuses(t *testing.T) {
	tests := []struct {
		name, method, query, origin string
		code                        int
	}{
		{"GET", http.MethodGet, "?id=loop-variables", "https://the-gpl.com", http.StatusMethodNotAllowed},
		{"no origin", http.MethodPost, "?id=loop-variables", "", http.StatusForbidden},
		{"other site", http.MethodPost, "?id=loop-variables", "https://example.com", http.StatusForbidden},
		{"null origin", http.MethodPost, "?id=loop-variables", "null", http.StatusForbidden},
		{"no id", http.MethodPost, "", "https://the-gpl.com", http.StatusNotFound},
		{"unknown id", http.MethodPost, "?id=nope", "https://the-gpl.com", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := captureLogs(t)
			rr := drillDone(drillDoneHandler(newDrillLimiter()), tt.method, tt.query, tt.origin)
			assert.Equal(t, tt.code, rr.Code)
			assert.Empty(t, logs.String(), "a refused request is not logged")
		})
	}
	rr := drillDone(drillDoneHandler(newDrillLimiter()), http.MethodGet, "?id=loop-variables", "https://the-gpl.com")
	assert.Equal(t, http.MethodPost, rr.Header().Get("Allow"))
}

func Test_drillDone_limits(t *testing.T) {
	logs := captureLogs(t)
	h := drillDoneHandler(newDrillLimiter())
	for i := range drillClientBurst {
		require.Equal(t, http.StatusNoContent, drillDone(h, http.MethodPost, "?id=error-is", "https://the-gpl.com").Code, "request %d", i)
	}
	assert.Equal(t, http.StatusTooManyRequests, drillDone(h, http.MethodPost, "?id=error-is", "https://the-gpl.com").Code)
	assert.Equal(t, drillClientBurst, strings.Count(logs.String(), `"msg":"drill: answer shown"`), "a refused request is not logged")
}

func Test_drillChapters(t *testing.T) {
	ds, err := drills.Load()
	require.NoError(t, err)
	got := drillChapters()
	require.Len(t, got, len(ds))
	for _, d := range ds {
		assert.Equal(t, d.Chapter, got[d.ID], d.ID)
	}
}

// Test_drillDone_page checks that each drill's answer names its drill for the
// beacon, and that the page sends it.
func Test_drillDone_page(t *testing.T) {
	assert.Contains(t, handlers, drillDonePath)
	withRealTemplates(t)
	ds, err := drills.Load()
	require.NoError(t, err)
	for _, ch := range []int{5, 8, 9} {
		body := serve(t, chapterHandler(ch), chapterPagePath(ch)).Body.String()
		n := 0
		for _, d := range ds {
			if d.Chapter == ch {
				n++
				assert.Contains(t, body, `<details class="cp-answer" data-drill="`+d.ID+`">`)
			}
		}
		require.Positive(t, n)
		assert.Equal(t, n, strings.Count(body, `<details class="cp-answer"`))
		assert.Contains(t, body, `navigator.sendBeacon('`+drillDonePath+`?id=' + encodeURIComponent(d.dataset.drill))`)
	}
	body := serve(t, chapterHandler(1), chapterPagePath(1)).Body.String()
	assert.NotContains(t, body, "sendBeacon", "a chapter with no drills sends nothing")
}

// Test_drillProgress_page: chapters with drills carry the progress line,
// hidden until the script finds working storage, with the chapter's drill
// count; a "done" badge on every drill; and the script that keeps progress in
// localStorage. A chapter with no drills has none of it.
func Test_drillProgress_page(t *testing.T) {
	withRealTemplates(t)
	ds, err := drills.Load()
	require.NoError(t, err)
	for _, ch := range []int{5, 8, 9} {
		n := 0
		for _, d := range ds {
			if d.Chapter == ch {
				n++
			}
		}
		body := serve(t, chapterHandler(ch), chapterPagePath(ch)).Body.String()
		assert.Contains(t, body, `<p class="cp-progress" hidden><span class="cp-progress-count">0</span> of `+strconv.Itoa(n)+` done, kept in this browser only.`)
		assert.Equal(t, n, strings.Count(body, `class="badge badge-tag cp-done-mark">done</span>`), "chapter %d", ch)
		assert.Contains(t, body, `var key = 'gpl-drills-done'`)
		assert.Contains(t, body, `localStorage.setItem(key, JSON.stringify(done))`)
		assert.Contains(t, body, `bar.hidden = false;`)
	}
	body := serve(t, chapterHandler(1), chapterPagePath(1)).Body.String()
	assert.NotContains(t, body, "cp-progress")
	assert.NotContains(t, body, "localStorage")
}
