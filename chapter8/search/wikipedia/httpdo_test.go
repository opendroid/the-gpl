package wikipedia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cancelledRequest returns a request whose context is already cancelled. The
// HTTP transport refuses such a request before dialing, so these tests need
// no network.
func cancelledRequest(t *testing.T) (context.Context, *http.Request) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req, err := http.NewRequest(http.MethodGet, "http://search.invalid/", nil)
	require.NoError(t, err)
	return ctx, req
}

// TestHTTPDoKeepsResultWhenFSucceedsAfterCancel covers the race in #84: ctx is
// done, but f still finishes successfully. httpDo must return f's nil, not
// ctx.Err(). f pauses before returning so that, when httpDo waits, ctx.Done is
// the only ready case; whichever case wins, the right answer is nil.
func TestHTTPDoKeepsResultWhenFSucceedsAfterCancel(t *testing.T) {
	ctx, req := cancelledRequest(t)
	f := func(*http.Response, error) error {
		time.Sleep(50 * time.Millisecond)
		return nil
	}

	assert.NoError(t, httpDo(ctx, req, f))
}

// TestHTTPDoReportsCancelWhenFFails checks the other side: when ctx is done
// and f fails, the caller learns the request was cancelled.
func TestHTTPDoReportsCancelWhenFFails(t *testing.T) {
	ctx, req := cancelledRequest(t)
	fReturned := false
	f := func(_ *http.Response, err error) error {
		time.Sleep(50 * time.Millisecond)
		fReturned = true
		return fmt.Errorf("f: %w", err) // err is the transport's cancellation error
	}

	err := httpDo(ctx, req, f)

	assert.ErrorIs(t, err, context.Canceled)
	assert.True(t, fReturned, "httpDo must wait for f before returning")
}

// TestHTTPDoReturnsFsResult checks the uncancelled path against a local
// server: httpDo returns exactly what f returns.
func TestHTTPDoReturnsFsResult(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	errFromF := errors.New("from f")
	for name, want := range map[string]error{"nil": nil, "error": errFromF} {
		t.Run(name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
			require.NoError(t, err)
			got := httpDo(context.Background(), req, func(resp *http.Response, err error) error {
				require.NoError(t, err)
				_ = resp.Body.Close()
				return want
			})
			assert.Equal(t, want, got)
		})
	}
}
