package web

import (
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_cacheControl checks that the static files, the sitemap and the feed send
// a valid Cache-Control. The values are spelled out, not built from the
// constants, so a broken format fails here.
func Test_cacheControl(t *testing.T) {
	// fileHandler paths are relative to the repo root, where Cloud Run runs.
	t.Chdir("../..")
	tests := []struct{ path, want string }{
		{robotsTxt, "public, max-age=3600"},
		{llmsTxt, "public, max-age=3600"},
		{bingSiteAuth, "public, max-age=3600"},
		{sitemapXML, "public, max-age=3600"},
		{feedXML, "public, max-age=3600"},
		{favicon, "public, max-age=604800"},
		{favicon16, "public, max-age=604800"},
		{favicon32, "public, max-age=604800"},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			h, ok := handlers[tc.path]
			if !assert.True(t, ok, "no handler for %s", tc.path) {
				return
			}
			rec := get(t, h, http.MethodGet, tc.path, nil)
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tc.want, rec.Header().Get("Cache-Control"))
		})
	}
}

// Test_bingSiteAuth checks /BingSiteAuth.xml serves the file Bing gave us,
// byte for byte, as XML: Bing compares it to the file it issued.
func Test_bingSiteAuth(t *testing.T) {
	t.Chdir("../..")
	want, err := os.ReadFile("public/BingSiteAuth.xml")
	require.NoError(t, err)
	assert.Contains(t, string(want), "<user>")
	rec := get(t, handlers[bingSiteAuth], http.MethodGet, bingSiteAuth, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "text/xml; charset=utf-8", rec.Header().Get("Content-Type"))
	assert.Equal(t, string(want), rec.Body.String())
}
