package google

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/opendroid/the-gpl/chapter8/search/userip"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testUserIP is a documentation address (RFC 5737), never a real client.
const testUserIP = "203.0.113.7"

// useServer points Search at srv for the rest of the test.
func useServer(t *testing.T, srv *httptest.Server) {
	t.Helper()
	old := searchURL
	searchURL = srv.URL + "/ajax/services/search/web?v=1.0"
	t.Cleanup(func() { searchURL = old })
}

// captureLogs sends slog's default logger to a buffer, at every level, for the
// rest of the test. Search's handler runs on httpDo's goroutine, but httpDo
// waits for it, so the buffer is safe to read once Search returns.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

// userCtx returns a context carrying testUserIP, as search.Query builds it.
func userCtx(ctx context.Context) context.Context {
	return userip.NewContext(ctx, net.ParseIP(testUserIP))
}

func TestSearchParsesResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "golang", r.URL.Query().Get("q"))
		assert.Equal(t, testUserIP, r.URL.Query().Get("userip"))
		_, _ = w.Write([]byte(`{"responseData":{"results":[
			{"titleNoFormatting":"The Go Programming Language","url":"https://go.dev/"},
			{"titleNoFormatting":"gopl.io","url":"https://www.gopl.io/"}]}}`))
	}))
	defer srv.Close()
	useServer(t, srv)

	results, err := Search(userCtx(context.Background()), "golang")

	require.NoError(t, err)
	assert.Equal(t, Results{
		{Title: "The Go Programming Language", URL: "https://go.dev/"},
		{Title: "gopl.io", URL: "https://www.gopl.io/"},
	}, results)
}

// TestSearchDecodeErrorLog covers #85 part 1: a malformed body (the retired
// endpoint now serves HTML) is logged with the error and the query, and
// without the end user's IP address.
func TestSearchDecodeErrorLog(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html>gone</html>`))
	}))
	defer srv.Close()
	useServer(t, srv)
	logs := captureLogs(t)

	_, err := Search(userCtx(context.Background()), "golang")

	require.Error(t, err)
	out := logs.String()
	assert.Contains(t, out, `"level":"ERROR"`)
	assert.Contains(t, out, `"msg":"Search error"`)
	assert.Contains(t, out, `"query":"golang"`)
	assert.Contains(t, out, `"err":"invalid character '<'`)
	assert.NotContains(t, out, testUserIP)
}

// TestSearchCancelMidBodyNotLoggedAsError covers #85 part 2: a deadline or
// cancel that lands while the body is being decoded is expected, so it must
// not produce an Error-level log.
func TestSearchCancelMidBodyNotLoggedAsError(t *testing.T) {
	tests := []struct {
		name string
		ctx  func(sent <-chan struct{}) (context.Context, context.CancelFunc)
		want error
	}{
		{
			name: "deadline",
			ctx: func(<-chan struct{}) (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 200*time.Millisecond)
			},
			want: context.DeadlineExceeded,
		},
		{
			name: "cancel",
			ctx: func(sent <-chan struct{}) (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				go func() {
					<-sent
					// Give Search time to get the headers and block in Decode.
					time.Sleep(100 * time.Millisecond)
					cancel()
				}()
				return ctx, cancel
			},
			want: context.Canceled,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sent := make(chan struct{})
			// Send headers and the start of the body, then stall until the
			// client goes away, so Search is mid-Decode when ctx ends.
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"responseData":{"results":[`))
				w.(http.Flusher).Flush()
				close(sent)
				select {
				case <-r.Context().Done():
				case <-time.After(5 * time.Second):
				}
			}))
			defer srv.Close()
			useServer(t, srv)
			logs := captureLogs(t)
			ctx, cancel := tt.ctx(sent)
			defer cancel()

			_, err := Search(userCtx(ctx), "golang")

			assert.ErrorIs(t, err, tt.want)
			assert.NotContains(t, logs.String(), `"level":"ERROR"`)
		})
	}
}
