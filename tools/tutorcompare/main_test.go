package main

// Importing serve/web parses public/templates/*.gohtml relative to the working
// directory, and `go test` runs here, so public/templates/dummy.gohtml exists
// only to let these tests start (the same arrangement as serve/web's tests).

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	sdk "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_answerText_skipsThinking checks that a thinking block ahead of the text,
// as Haiku 5.5 returns with thinking on, does not hide the answer.
func Test_answerText_skipsThinking(t *testing.T) {
	var msg sdk.Message
	require.NoError(t, json.Unmarshal([]byte(`{
		"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-haiku-5-5",
		"content": [
			{"type": "thinking", "thinking": "", "signature": "sig"},
			{"type": "text", "text": "A nil map "},
			{"type": "text", "text": "has no buckets."}
		],
		"stop_reason": "end_turn",
		"usage": {"input_tokens": 10, "output_tokens": 20}
	}`), &msg))
	assert.Equal(t, "A nil map has no buckets.", answerText(&msg))
}

func Test_arm_cost(t *testing.T) {
	a := arm{InPerM: 1.00, OutPerM: 5.00}
	assert.InDelta(t, 0.006, a.cost(1000, 1000), 1e-12)
	b := arm{InPerM: 0.10, OutPerM: 0.50}
	assert.InDelta(t, 0.0006, b.cost(1000, 1000), 1e-12)
}

// Test_worstCase checks the pre-run bound against a hand-computed value for
// the arms as configured.
func Test_worstCase(t *testing.T) {
	var per float64
	for _, a := range arms {
		per += float64(boundInputTokens)*a.InPerM/1e6 + float64(a.MaxTokens)*a.OutPerM/1e6
	}
	assert.InDelta(t, 20*per, worstCase(20), 1e-12)
	assert.Greater(t, worstCase(1), 0.0)
}

func Test_summarize(t *testing.T) {
	two := []arm{{Name: "a"}, {Name: "b"}}
	rows := []row{
		{Results: []result{
			{Stop: "end_turn", In: 100, Out: 200, Thinking: 0, Latency: 2 * time.Second, Cost: 0.01},
			{Stop: "max_tokens", In: 100, Out: 2048, Thinking: 1500, Latency: 4 * time.Second, Cost: 0.002},
		}},
		{Results: []result{
			{Stop: "end_turn", In: 300, Out: 400, Latency: 4 * time.Second, Cost: 0.03},
			{Err: "boom"},
		}},
		{Results: []result{
			{Stop: "refusal", In: 200, Out: 0, Latency: time.Second, Cost: 0.0002},
			{Stop: "end_turn", In: 100, Out: 100, Latency: 2 * time.Second, Cost: 0.0001},
		}},
	}
	got := summarize(two, rows)
	require.Len(t, got, 2)

	a := got[0]
	assert.Equal(t, 3, a.OK)
	assert.Equal(t, 0, a.Errors)
	assert.Equal(t, 1, a.Refusals)
	assert.Equal(t, 0, a.MaxTokens)
	assert.Equal(t, 7*time.Second/3, a.MeanLatency)
	assert.Equal(t, 4*time.Second, a.MaxLatency)
	assert.Equal(t, int64(200), a.MeanIn)
	assert.Equal(t, int64(200), a.MeanOut)
	assert.InDelta(t, 0.0402, a.TotalCost, 1e-12)
	assert.InDelta(t, 0.0402/3*1000, a.PerThousand, 1e-9)

	b := got[1]
	assert.Equal(t, 2, b.OK)
	assert.Equal(t, 1, b.Errors)
	assert.Equal(t, 1, b.MaxTokens)
	assert.Equal(t, int64(750), b.MeanThinking)
	assert.InDelta(t, 0.0021, b.TotalCost, 1e-12)
}

// Test_summarize_allFailed checks that an arm with no successful call reports
// zeros instead of dividing by zero.
func Test_summarize_allFailed(t *testing.T) {
	got := summarize([]arm{{Name: "a"}}, []row{{Results: []result{{Err: "x"}}}})
	assert.Equal(t, 1, got[0].Errors)
	assert.Zero(t, got[0].MeanLatency)
	assert.Zero(t, got[0].PerThousand)
}

// Test_writeReport_escapes checks that questions and answers, which come from
// users and the model, are escaped and that warnings and errors are shown.
func Test_writeReport_escapes(t *testing.T) {
	r := report{
		When:    "2026-12-21 18:00 UTC",
		Project: "p",
		Arms:    arms[:2],
		Rows: []row{{
			N:        1,
			Question: `<script>alert("q")</script>`,
			Chapter:  "4",
			Results: []result{
				{Answer: "<b>bold</b>", Stop: "end_turn", In: 1, Out: 2, Latency: time.Second, Cost: 0.00001},
				{Stop: "max_tokens", Answer: "cut", Thinking: 5},
			},
		}},
	}
	r.Summaries = summarize(r.Arms, r.Rows)

	var buf bytes.Buffer
	require.NoError(t, writeReport(&buf, r))
	html := buf.String()
	assert.NotContains(t, html, "<script>alert")
	assert.Contains(t, html, "&lt;script&gt;")
	assert.NotContains(t, html, "<b>bold</b>")
	assert.Contains(t, html, `<span class="warn">max_tokens</span>`)
	assert.Contains(t, html, "(5 thinking)")
	assert.Contains(t, html, "Haiku 4.5 (production)")
	assert.True(t, strings.HasPrefix(html, "<!DOCTYPE html>"))
}

// Test_printSummary checks the text table has a header and one line per arm.
func Test_printSummary(t *testing.T) {
	var buf bytes.Buffer
	printSummary(&buf, []armSummary{{Name: "a", OK: 1, TotalCost: 0.5, PerThousand: 500}})
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	require.Len(t, lines, 2)
	assert.Contains(t, lines[0], "Per 1,000 calls")
	assert.Contains(t, lines[1], "$500.00")
}

// Test_ask_requestShape sends every arm to a fake Messages endpoint and checks
// the request each one makes: Haiku 4.5 must get neither thinking nor effort
// (it rejects effort), and each Haiku 5.5 arm must get adaptive thinking and its
// effort. It also checks the response is read into the result.
func Test_ask_requestShape(t *testing.T) {
	var mu sync.Mutex
	bodies := map[string]map[string]any{} // effort ("" for none) -> request body
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		effort := ""
		if oc, ok := body["output_config"].(map[string]any); ok {
			effort, _ = oc["effort"].(string)
		}
		mu.Lock()
		bodies[effort] = body
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"msg_1","type":"message","role":"assistant","model":"m",
			"content":[{"type":"thinking","thinking":"","signature":"s"},{"type":"text","text":"answer"}],
			"stop_reason":"end_turn",
			"usage":{"input_tokens":1000,"output_tokens":1000,"output_tokens_details":{"thinking_tokens":300}}}`)
	}))
	defer srv.Close()
	client := sdk.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("test"), option.WithMaxRetries(0))

	for _, a := range arms {
		r := ask(context.Background(), client, a, "system", "user")
		require.Empty(t, r.Err, a.Name)
		assert.Equal(t, "answer", r.Answer, a.Name)
		assert.Equal(t, "end_turn", r.Stop, a.Name)
		assert.Equal(t, int64(1000), r.In, a.Name)
		assert.Equal(t, int64(300), r.Thinking, a.Name)
		assert.InDelta(t, a.cost(1000, 1000), r.Cost, 1e-12, a.Name)
	}

	require.Len(t, bodies, len(arms), "one distinct request per arm")
	h45 := bodies[""]
	assert.Equal(t, "claude-haiku-4-5", h45["model"])
	assert.EqualValues(t, 1024, h45["max_tokens"])
	assert.NotContains(t, h45, "thinking")
	assert.NotContains(t, h45, "output_config")
	for _, effort := range []string{"low", "medium"} {
		b := bodies[effort]
		require.NotNil(t, b, effort)
		assert.Equal(t, "claude-haiku-5-5", b["model"], effort)
		assert.Equal(t, map[string]any{"type": "adaptive"}, b["thinking"], effort)
		assert.EqualValues(t, 2048, b["max_tokens"], effort)
	}
}

// Test_ask_errorKept checks that an API error is recorded in the result rather
// than ending the run.
func Test_ask_errorKept(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"type":"error","error":{"type":"invalid_request_error","message":"bad"}}`)
	}))
	defer srv.Close()
	client := sdk.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("test"), option.WithMaxRetries(0))

	r := ask(context.Background(), client, arms[0], "system", "user")
	assert.Contains(t, r.Err, "400")
	assert.Empty(t, r.Answer)
	assert.Zero(t, r.Cost)
}
