package clients

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeMessages serves one canned Messages API response and keeps the last
// request body it received.
type fakeMessages struct {
	status   int
	response string
	lastBody map[string]any
}

func (f *fakeMessages) client(t *testing.T) *anthropicClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		f.lastBody = nil
		_ = json.Unmarshal(raw, &f.lastBody)
		w.Header().Set("Content-Type", "application/json")
		if f.status != 0 {
			w.WriteHeader(f.status)
		}
		_, _ = io.WriteString(w, f.response)
	}))
	t.Cleanup(srv.Close)
	return &anthropicClient{client: sdk.NewClient(
		option.WithBaseURL(srv.URL), option.WithAPIKey("test"), option.WithMaxRetries(0))}
}

// message builds a Messages API response with the given stop reason and
// content blocks (JSON objects).
func message(stop string, blocks ...string) string {
	return `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
		"content":[` + strings.Join(blocks, ",") + `],
		"stop_reason":"` + stop + `",
		"usage":{"input_tokens":583,"output_tokens":1200,"output_tokens_details":{"thinking_tokens":300}}}`
}

const (
	thinkingBlock = `{"type":"thinking","thinking":"","signature":"sig"}`
	textBlock     = `{"type":"text","text":"A nil map has no buckets."}`
)

// Test_anthropicClient_requestShape pins what the tutor sends: Haiku 5.5 with
// adaptive thinking at effort low, a 4,096-token limit, the system prompt and
// the user content.
func Test_anthropicClient_requestShape(t *testing.T) {
	f := &fakeMessages{response: message("end_turn", thinkingBlock, textBlock)}
	_, err := f.client(t).Ask(context.Background(), "system prompt", "user content")
	require.NoError(t, err)

	b := f.lastBody
	assert.Equal(t, "claude-haiku-5-5", b["model"])
	assert.EqualValues(t, 4096, b["max_tokens"])
	assert.Equal(t, map[string]any{"type": "adaptive"}, b["thinking"])
	assert.Equal(t, map[string]any{"effort": "low"}, b["output_config"])
	assert.Equal(t, []any{map[string]any{"type": "text", "text": "system prompt"}}, b["system"])
	assert.Contains(t, toJSON(t, b["messages"]), `"text":"user content"`)
	assert.NotContains(t, b, "temperature", "Haiku 5.5 rejects non-default sampling settings")
}

// Test_anthropicClient_answerAfterThinking checks that a thinking block ahead of
// the text does not hide the answer, the bug Content[0].Text had.
func Test_anthropicClient_answerAfterThinking(t *testing.T) {
	f := &fakeMessages{response: message("end_turn", thinkingBlock, textBlock)}
	got, err := f.client(t).Ask(context.Background(), "s", "u")
	require.NoError(t, err)
	assert.Equal(t, "A nil map has no buckets.", got)
}

// Test_anthropicClient_truncated checks a cut-off answer comes back with the
// note appended and an error wrapping ErrTruncated.
func Test_anthropicClient_truncated(t *testing.T) {
	f := &fakeMessages{response: message("max_tokens", thinkingBlock, textBlock)}
	got, err := f.client(t).Ask(context.Background(), "s", "u")
	assert.ErrorIs(t, err, ErrTruncated)
	assert.Equal(t, "A nil map has no buckets."+truncatedNote, got)
}

// Test_anthropicClient_truncatedWhileThinking checks a cut-off before any
// answer text is an error with no answer.
func Test_anthropicClient_truncatedWhileThinking(t *testing.T) {
	f := &fakeMessages{response: message("max_tokens", thinkingBlock)}
	got, err := f.client(t).Ask(context.Background(), "s", "u")
	assert.ErrorIs(t, err, ErrTruncated)
	assert.Empty(t, got)
}

func Test_anthropicClient_refusal(t *testing.T) {
	f := &fakeMessages{response: message("refusal")}
	got, err := f.client(t).Ask(context.Background(), "s", "u")
	assert.ErrorIs(t, err, errRefused)
	assert.Empty(t, got)
}

func Test_anthropicClient_emptyAnswer(t *testing.T) {
	f := &fakeMessages{response: message("end_turn", thinkingBlock)}
	got, err := f.client(t).Ask(context.Background(), "s", "u")
	assert.Error(t, err)
	assert.False(t, errors.Is(err, ErrTruncated))
	assert.Empty(t, got)
}

func Test_anthropicClient_apiError(t *testing.T) {
	f := &fakeMessages{
		status:   http.StatusBadRequest,
		response: `{"type":"error","error":{"type":"invalid_request_error","message":"bad"}}`,
	}
	got, err := f.client(t).Ask(context.Background(), "s", "u")
	assert.ErrorContains(t, err, "claude API error")
	assert.Empty(t, got)
}

// TestAnswerText joins every text block and skips the rest.
func TestAnswerText(t *testing.T) {
	var msg sdk.Message
	require.NoError(t, json.Unmarshal([]byte(message("end_turn",
		thinkingBlock, `{"type":"text","text":"A nil map "}`, `{"type":"text","text":"has no buckets."}`)), &msg))
	assert.Equal(t, "A nil map has no buckets.", AnswerText(&msg))
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}
