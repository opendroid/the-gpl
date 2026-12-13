package search

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRequestTimeout(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want time.Duration
	}{
		{"missing", "", defaultTimeout},
		{"unparsable", "soon", defaultTimeout},
		{"zero", "0s", defaultTimeout},
		{"negative", "-2s", defaultTimeout},
		{"valid", "3s", 3 * time.Second},
		{"at cap", "30s", maxTimeout},
		{"above cap", "1h", maxTimeout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, requestTimeout(tt.in))
		})
	}
}

// TestQueryHonoursRequestContext checks that the upstream call is tied to the
// incoming request. With the request's context already cancelled, as when the
// client has hung up, Query must fail fast with context.Canceled; the HTTP
// transport returns that before dialing, so the test needs no network.
func TestQueryHonoursRequestContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/search?q=golang", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	start := time.Now()
	Query(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Contains(t, rec.Body.String(), context.Canceled.Error())
	assert.Less(t, time.Since(start), time.Second)
}
