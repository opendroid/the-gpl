package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// WikiMaxQueryRunes is the longest query WikiSearcher.Search sends. Wikipedia's
// search refuses much longer queries; this limit is ours, and keeps well inside its.
const WikiMaxQueryRunes = 300

// siteUserAgent names the-gpl.com to the services it calls. Wikimedia's
// User-Agent policy asks every client to identify itself with a way to reach
// its operator, and the Go Playground asks other sites for a unique one.
const siteUserAgent = "the-gpl/1.0 (https://the-gpl.com)"

// wikiSearchURL is English Wikipedia's MediaWiki action API endpoint.
const wikiSearchURL = "https://en.wikipedia.org/w/api.php"

// WikiResult is one Wikipedia article a search found.
type WikiResult struct {
	Title string // the article's title
	URL   string // the article's address on English Wikipedia
}

// WikiSearcher searches English Wikipedia. Generate the mock interface for this.
//
//go:generate go tool mockgen -destination=../mocks/clients/mock_wikisearch.go -package=mocks -source=wikisearch.go WikiSearcher
type WikiSearcher interface {
	// Search returns up to 10 articles that match query, best match first.
	// It stops when ctx is done, and then returns an error wrapping ctx.Err().
	Search(ctx context.Context, query string) ([]WikiResult, error)
}

// wikiSearch is the real WikiSearcher, backed by the MediaWiki action API.
type wikiSearch struct {
	client   *http.Client
	endpoint string
}

// NewWikiSearch returns a WikiSearcher that calls English Wikipedia's MediaWiki
// action API (list=search). It needs no key. The searches have no time limit of
// their own: give each one a context with a deadline.
func NewWikiSearch() WikiSearcher {
	return newWikiSearch(&http.Client{}, wikiSearchURL)
}

// newWikiSearch returns a WikiSearcher that sends its requests to endpoint, so
// tests can use a local server.
func newWikiSearch(client *http.Client, endpoint string) *wikiSearch {
	return &wikiSearch{client: client, endpoint: endpoint}
}

// Search implements WikiSearcher. The request carries ctx, so the transport
// stops it, even mid-reply, when the deadline passes or the caller goes away.
func (s *wikiSearch) Search(ctx context.Context, query string) ([]WikiResult, error) {
	if query == "" {
		return nil, errors.New("wikipedia: empty query")
	}
	if n := len([]rune(query)); n > WikiMaxQueryRunes {
		return nil, fmt.Errorf("wikipedia: query is %d characters, over %d", n, WikiMaxQueryRunes)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("wikipedia: %w", err)
	}
	req.URL.RawQuery = url.Values{
		"action":        {"query"},
		"list":          {"search"},
		"srsearch":      {query},
		"srlimit":       {"10"},
		"format":        {"json"},
		"formatversion": {"2"},
	}.Encode()
	req.Header.Set("User-Agent", siteUserAgent)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, wikiErr(ctx, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wikipedia: %s", resp.Status)
	}
	// MediaWiki reports a bad request with status 200 and an "error" object.
	var data struct {
		Error *struct {
			Code string `json:"code"`
			Info string `json:"info"`
		} `json:"error"`
		Query struct {
			Search []struct {
				Title string `json:"title"`
			} `json:"search"`
		} `json:"query"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, wikiErr(ctx, fmt.Errorf("reading the reply: %w", err))
	}
	if data.Error != nil {
		return nil, fmt.Errorf("wikipedia: %s: %s", data.Error.Code, data.Error.Info)
	}
	results := make([]WikiResult, 0, len(data.Query.Search))
	for _, r := range data.Query.Search {
		results = append(results, WikiResult{Title: r.Title, URL: WikiArticleURL(r.Title)})
	}
	return results, nil
}

// wikiErr wraps err for Search. When ctx is done, the transport's error is that
// context ending, said its own way, so it returns ctx.Err() instead: callers can
// then tell a deadline (context.DeadlineExceeded) from a failure.
func wikiErr(ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("wikipedia: %w", ctxErr)
	}
	return fmt.Errorf("wikipedia: %w", err)
}

// WikiArticleURL returns the address of the English Wikipedia article titled
// title. Spaces become underscores, as in Wikipedia's own links, and characters
// that can't appear in a URL path, such as "?" and "#", are escaped.
func WikiArticleURL(title string) string {
	u := url.URL{Scheme: "https", Host: "en.wikipedia.org", Path: "/wiki/" + strings.ReplaceAll(title, " ", "_")}
	return u.String()
}
