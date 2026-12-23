package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"golang.org/x/time/rate"

	"github.com/opendroid/the-gpl/clients"
	clientsMock "github.com/opendroid/the-gpl/mocks/clients"
)

// withTutorState swaps the package-level tutor for one backed by gw and cache,
// and restores it on cleanup.
func withTutorState(t *testing.T, gw *clients.Gateway, cache clients.TutorCache) {
	t.Helper()
	orig := tutor
	tutor = clients.NewCachingAsker(gw, cache)
	t.Cleanup(func() { tutor = orig })
}

// askResp is the decoded /ask body used in tests.
type askResp struct {
	Answer string `json:"answer"`
	Error  string `json:"error"`
	Cached bool   `json:"cached"`
}

// Test_askHandler_cacheHit: a pre-seeded exact match is served from cache and the
// model is never called.
func Test_askHandler_cacheHit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockClient := clientsMock.NewMockAnthropicClient(ctrl)
	mockClient.EXPECT().Ask(gomock.Any(), gomock.Any(), gomock.Any()).Times(0) // must not be called

	cache := clients.NewMemoryTutorCache()
	key := clients.TutorCacheKey("What is a goroutine?", "1")
	_ = cache.Put(context.Background(), key, "What is a goroutine?", "1", "A goroutine is a lightweight thread.")
	withTutorState(t, clients.NewGateway(nil, mockClient, nil, nil), cache)

	rr := serve(t, askHandler, "/ask?q=What+is+a+goroutine%3F&chapter=1")
	assert.Equal(t, 200, rr.Code)

	var resp askResp
	assert.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.Equal(t, "A goroutine is a lightweight thread.", resp.Answer)
	assert.True(t, resp.Cached)
}

// Test_askHandler_missStores: a miss calls the model once, returns cached:false,
// and stores the answer under the normalized key.
func Test_askHandler_missStores(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockClient := clientsMock.NewMockAnthropicClient(ctrl)
	mockClient.EXPECT().
		Ask(gomock.Any(), gomock.Any(), gomock.Any()).
		Return("Channels let goroutines communicate.", nil).
		Times(1)

	cache := clients.NewMemoryTutorCache()
	withTutorState(t, clients.NewGateway(nil, mockClient, nil, nil), cache)

	rr := serve(t, askHandler, "/ask?q=What+is+a+channel%3F&chapter=8")
	assert.Equal(t, 200, rr.Code)

	var resp askResp
	assert.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.Equal(t, "Channels let goroutines communicate.", resp.Answer)
	assert.False(t, resp.Cached)

	// Stored under the normalized key for next time.
	got, found, err := cache.Get(context.Background(), clients.TutorCacheKey("What is a channel?", "8"))
	assert.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "Channels let goroutines communicate.", got)
}

// Test_askHandler_missingQuery: no q → 400 with an error body.
func Test_askHandler_missingQuery(t *testing.T) {
	withTutorState(t, clients.NewGateway(nil, nil, nil, nil), clients.NewMemoryTutorCache())
	rr := serve(t, askHandler, "/ask")
	assert.Equal(t, 400, rr.Code)

	var resp askResp
	assert.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp.Error)
}

// Test_askHandler_tooLong: a question over maxQuestionRunes → 400, model not called.
func Test_askHandler_tooLong(t *testing.T) {
	inner := &fakeAsker{answer: "unused"}
	withAsker(t, inner, newModelLimiter())
	long := strings.Repeat("é", maxQuestionRunes+1) // multi-byte: counts runes, not bytes
	rr := serve(t, askHandler, "/ask?q="+url.QueryEscape(long))
	assert.Equal(t, 400, rr.Code)
	assert.Equal(t, 0, inner.calls)

	ok := strings.Repeat("é", maxQuestionRunes)
	rr = serve(t, askHandler, "/ask?q="+url.QueryEscape(ok))
	assert.Equal(t, 200, rr.Code, "exactly maxQuestionRunes is accepted")
}

// Test_askHandler_unknownChapter: a chapter outside bookChapters → 400.
func Test_askHandler_unknownChapter(t *testing.T) {
	inner := &fakeAsker{answer: "unused"}
	withAsker(t, inner, newModelLimiter())
	for _, ch := range []string{"0", "10", "abc", "4 "} {
		rr := serve(t, askHandler, "/ask?q=hi&chapter="+url.QueryEscape(ch))
		assert.Equal(t, 400, rr.Code, "chapter %q", ch)
	}
	assert.Equal(t, 0, inner.calls)

	rr := serve(t, askHandler, "/ask?q=hi&chapter=4")
	assert.Equal(t, 200, rr.Code, "chapter 4 is valid")
}

// Test_askHandler_rateLimited: a refused model call → 429 with Retry-After.
func Test_askHandler_rateLimited(t *testing.T) {
	inner := &fakeAsker{answer: "unused"}
	m := newModelLimiter()
	m.global = rate.NewLimiter(0, 0) // refuse every model call
	withAsker(t, inner, m)

	rr := serve(t, askHandler, "/ask?q=What+is+a+map%3F")
	assert.Equal(t, 429, rr.Code)
	assert.Equal(t, "60", rr.Header().Get("Retry-After"))
	var resp askResp
	assert.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp.Error)
	assert.Equal(t, 0, inner.calls)
}

// Test_askHandler_internalErrorHidden: the client gets a generic message, not
// the underlying error text.
func Test_askHandler_internalErrorHidden(t *testing.T) {
	inner := &fakeAsker{err: errors.New("secret manager: permission denied on projects/the-gpl")}
	withAsker(t, inner, newModelLimiter())

	rr := serve(t, askHandler, "/ask?q=What+is+a+map%3F")
	assert.Equal(t, 500, rr.Code)
	var resp askResp
	assert.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp.Error)
	assert.NotContains(t, resp.Error, "secret")
	assert.NotContains(t, resp.Error, "projects/")
}

// withAsker swaps the package-level tutor for one that sends misses through
// limitedAsker (with a roomy daily budget) to inner, with an empty in-memory cache.
func withAsker(t *testing.T, inner clients.Asker, m *callLimiter) {
	t.Helper()
	withAskerBudget(t, inner, m, clients.NewMemoryDailyBudget(100))
}

// withAskerBudget is withAsker with an explicit daily budget.
func withAskerBudget(t *testing.T, inner clients.Asker, m *callLimiter, b clients.DailyBudget) {
	t.Helper()
	orig := tutor
	tutor = clients.NewCachingAsker(&limitedAsker{inner: inner, lim: m, budget: b}, clients.NewMemoryTutorCache())
	t.Cleanup(func() { tutor = orig })
}

// Test_askHandler_dailyCap: once the day's budget is spent → 429, Retry-After
// counting down to 00:00 UTC, and a message saying cached answers still work.
func Test_askHandler_dailyCap(t *testing.T) {
	inner := &fakeAsker{answer: "first answer"}
	withAskerBudget(t, inner, newModelLimiter(), clients.NewMemoryDailyBudget(1))

	rr := serve(t, askHandler, "/ask?q=What+is+a+map%3F")
	assert.Equal(t, 200, rr.Code)

	rr = serve(t, askHandler, "/ask?q=What+is+a+slice%3F")
	assert.Equal(t, 429, rr.Code)
	secs, err := strconv.Atoi(rr.Header().Get("Retry-After"))
	assert.NoError(t, err)
	assert.True(t, secs >= 1 && secs <= 86400, "Retry-After %d within a day", secs)
	var resp askResp
	assert.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.Contains(t, resp.Error, "00:00 UTC")

	rr = serve(t, askHandler, "/ask?q=What+is+a+map%3F")
	assert.Equal(t, 200, rr.Code, "the cached answer is still served after the cap")
	assert.Equal(t, 1, inner.calls)
}
