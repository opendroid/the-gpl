package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// withRealTemplates loads the real templates, as Start does (the running server
// uses public/templates/*.gohtml relative to the repo root; tests run from
// serve/web/, so reach up two levels). It restores the empty set on cleanup.
// Parsing the real glob here also means a template syntax error or {{define}}
// collision fails CI instead of stopping the server at startup.
func withRealTemplates(t *testing.T) {
	t.Helper()
	orig := templates
	if err := loadTemplates("../../" + templatesGlob); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { templates = orig })
}

// Test_loadTemplates checks that a glob with no files is an error that leaves
// the current templates in place, and that pages render once the real ones load.
func Test_loadTemplates(t *testing.T) {
	orig := templates
	t.Cleanup(func() { templates = orig })

	err := loadTemplates(t.TempDir() + "/*.gohtml")
	if err == nil || !strings.Contains(err.Error(), "parse templates") {
		t.Fatalf("loadTemplates with no files: err = %v, want a parse error", err)
	}
	if templates != orig {
		t.Fatal("a failed loadTemplates replaced the templates")
	}
	if body := serve(t, aboutHandler, "/about").Body.String(); body != "" {
		t.Errorf("before loading: /about wrote %d bytes, want none", len(body))
	}
	if err := loadTemplates("../../" + templatesGlob); err != nil {
		t.Fatal(err)
	}
	if body := serve(t, aboutHandler, "/about").Body.String(); !strings.Contains(body, "<html") {
		t.Errorf("after loading: /about is not a page: %.80q", body)
	}
}

// serve runs a handler against a GET request for path and returns the recorder.
func serve(t *testing.T, h http.HandlerFunc, path string) *httptest.ResponseRecorder {
	t.Helper()
	req, err := http.NewRequest("GET", path, nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

// Test_rootHandler tests the server
//
//	Example: https://blog.questionable.services/article/testing-http-handlers-go/
//	go test -v -run Test_rootHandler
func Test_rootHandler(t *testing.T) {
	// Test root
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Declare a recorder
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(testHandler)
	handler.ServeHTTP(rr, req)
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("rootHandler: received status: %v expected: %v",
			status, http.StatusOK)
	}

	// Check the response body is what we expect.
	expected := "Hello from server\n"
	if rr.Body.String() != expected {
		t.Errorf("rootHandler: received body: %v expected: %v",
			rr.Body.String(), expected)
	}
}

// Test_incrHandler
//
//	go test -v -run Test_rootHandler
func Test_incrHandler(t *testing.T) {
	// Test incr
	req, err := http.NewRequest("GET", "/incr", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Declare a recorder
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(incrHandler)
	handler.ServeHTTP(rr, req)
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("incrHandler: received status: %v expected: %v", status, http.StatusOK)
	}

	// Check the response body is what we expect.
	expected := "URL: \"/incr\"\n"
	if rr.Body.String() != expected {
		t.Errorf("incrHandler: received body: %v expected: %v", rr.Body.String(), expected)
	}
}

// Test_homeHandler renders the landing page at "/" and 404s unknown paths.
func Test_homeHandler(t *testing.T) {
	withRealTemplates(t)

	rr := serve(t, homeHandler, "/")
	if rr.Code != http.StatusOK {
		t.Fatalf("homeHandler /: status %d, want %d", rr.Code, http.StatusOK)
	}
	body := rr.Body.String()
	for _, want := range []string{"The Go Programming Language", "/demos", "/chapters"} {
		if !strings.Contains(body, want) {
			t.Errorf("homeHandler /: body missing %q", want)
		}
	}

	// Unknown path must 404 (the "/" catch-all guard).
	rr = serve(t, homeHandler, "/nope")
	if rr.Code != http.StatusNotFound {
		t.Errorf("homeHandler /nope: status %d, want %d", rr.Code, http.StatusNotFound)
	}
}

// Test_demosHandler renders the /demos gallery with the demo cards and Post card.
func Test_demosHandler(t *testing.T) {
	withRealTemplates(t)
	rr := serve(t, demosHandler, "/demos")
	if rr.Code != http.StatusOK {
		t.Fatalf("demosHandler: status %d, want %d", rr.Code, http.StatusOK)
	}
	body := rr.Body.String()
	for _, want := range []string{"Demos", "Lissajous", "/lis", "Post Data"} {
		if !strings.Contains(body, want) {
			t.Errorf("demosHandler: body missing %q", want)
		}
	}
}

// Test_chaptersHandler renders /chapters with GitHub source links.
func Test_chaptersHandler(t *testing.T) {
	withRealTemplates(t)
	rr := serve(t, chaptersHandler, "/chapters")
	if rr.Code != http.StatusOK {
		t.Fatalf("chaptersHandler: status %d, want %d", rr.Code, http.StatusOK)
	}
	body := rr.Body.String()
	for _, want := range []string{"Chapters", "Tutorial", `href="/chapters/1"`} {
		if !strings.Contains(body, want) {
			t.Errorf("chaptersHandler: body missing %q", want)
		}
	}
}

// Test_postPage renders the request inspector at /post with the real form contract.
func Test_postPage(t *testing.T) {
	withRealTemplates(t)
	rr := serve(t, indexHandler, "/post")
	if rr.Code != http.StatusOK {
		t.Fatalf("indexHandler /post: status %d, want %d", rr.Code, http.StatusOK)
	}
	body := rr.Body.String()
	for _, want := range []string{`name="value1"`, `name="value2"`, `action="/post"`} {
		if !strings.Contains(body, want) {
			t.Errorf("indexHandler /post: body missing %q", want)
		}
	}
}

// Test_demoDetail renders a demo-detail page via imageHandler and checks that the
// demoMeta (tag, params) is injected.
func Test_demoDetail(t *testing.T) {
	withRealTemplates(t)
	h := imageHandler(lisPath.String(), Lis.String(), LisImageHanding, lisImagePath)
	rr := serve(t, h, "/lis")
	if rr.Code != http.StatusOK {
		t.Fatalf("imageHandler /lis: status %d, want %d", rr.Code, http.StatusOK)
	}
	body := rr.Body.String()
	for _, want := range []string{LisImageHanding, "ch.1 · GIF", "cycles", "all demos", lisImagePath} {
		if !strings.Contains(body, want) {
			t.Errorf("imageHandler /lis: body missing %q", want)
		}
	}
}

// Test_searchPage checks that /search is a page of the site (#149): it renders
// with the real head, navigation and footer, highlights Demos, links a
// stylesheet that exists, and is linked from /demos. A request with no query
// shows only the form, so the test makes no search.
func Test_searchPage(t *testing.T) {
	withRealTemplates(t)
	rr := httptest.NewRecorder()
	handlers["/search"](rr, httptest.NewRequest(http.MethodGet, "/search", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("/search: status %d, want 200", rr.Code)
	}
	body := rr.Body.String()
	for _, want := range []string{
		`<link rel="stylesheet" href="/public/css/redesign/main.css">`,      // head
		`<a class="nav-pill active" href="/demos">Demos</a>`,                // navflex
		`<a href="` + feedXML + `" type="application/rss+xml">RSS feed</a>`, // footer
		`<link rel="stylesheet" href="/public/css/redesign/search.css">`,
		`<form class="search-form" action="/search" method="get" role="search">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/search does not contain %s", want)
		}
	}
	if _, err := os.Stat("../../public/css/redesign/search.css"); err != nil {
		t.Errorf("search stylesheet: %v", err)
	}

	rr = httptest.NewRecorder()
	handlers["/demos"](rr, httptest.NewRequest(http.MethodGet, "/demos", nil))
	if !strings.Contains(rr.Body.String(), `<a class="demo-card" href="/search">`) {
		t.Error("/demos has no card for /search")
	}
}
