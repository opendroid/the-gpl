// Package web serves a sample web server that hosts URLS to
//
//	serve various programs in The-GPL book. It is also invokes from the
//	docker command line to be served on Google Cloud.
//	logger prints log messages to standard output, whereas fmt.Printf outputs to
//	http.ResponseWriter
package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/opendroid/the-gpl/chapter1/lissajous"
	"github.com/opendroid/the-gpl/chapter3"
	"github.com/opendroid/the-gpl/chapter8/search"
	"github.com/opendroid/the-gpl/clients"
)

// Local file variables
// mutex provides safe read and write for counter variable
var mutex sync.Mutex
var counter int

// siteGateway makes the site's calls to Wikipedia, for /search, and to the Go
// Playground, for the drills' Run buttons. Its clients only make requests
// when a page needs them, so creating it here touches no network.
var siteGateway = clients.NewGateway(nil, nil, clients.NewWikiSearch(), clients.NewPlayground())

// tutor answers /ask questions, serving exact-match repeats from a cache. It is
// built on first use and guarded by tutorMu, since handlers run concurrently.
// Tests substitute it directly.
var (
	tutorMu sync.Mutex
	tutor   *clients.CachingAsker
)

// tutorAsker returns the shared tutor, creating it on first call. The cache is
// Firestore-backed when GOOGLE_CLOUD_PROJECT is set and in-memory otherwise, and
// is given context.Background so its client outlives the request that built it.
// The model client behind LazyGateway is deferred further still, so cache hits
// are served even when no API key is available. Model calls (cache misses only)
// pass through limitedAsker, which enforces per-client and global rate limits
// and the daily budget.
func tutorAsker() *clients.CachingAsker {
	tutorMu.Lock()
	defer tutorMu.Unlock()
	if tutor == nil {
		cache, backend := clients.NewTutorCache(context.Background())
		slog.Info("askHandler: tutor cache initialised", "backend", backend)
		budget, budgetBackend := clients.NewDailyBudget(context.Background(), dailyModelCalls)
		slog.Info("askHandler: tutor budget initialised", "backend", budgetBackend, "dailyModelCalls", dailyModelCalls)
		limited := &limitedAsker{inner: clients.NewLazyGateway(), lim: newModelLimiter(), budget: budget}
		tutor = clients.NewCachingAsker(limited, cache)
	}
	return tutor
}

// handlers stores URLS to HandlerFunc
var handlers = map[string]func(http.ResponseWriter, *http.Request){
	"/":                  homeHandler,  // 	"/" - landing page (also 404-guards unknown paths)
	"/post":              indexHandler, // request inspector (was reached via "/" catch-all)
	"/demos":             demosHandler,
	"/test":              testHandler,
	"/lisimage.gif":      lissajous.Figure,
	"/mandelimage.png":   chapter3.MBGraphHandler,
	"/mandelbwimage.png": chapter3.MBGraphBWHandler,
	"/search":            limitSearches(newSearchLimiter(), search.Handler(siteGateway, func() *template.Template { return templates })),
	"/who":               gitInfoHandler,
	"/index":             indexHandler, // template pages
	"/about":             aboutHandler,
}

// init sets up handlers map
func init() {
	counter := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		_, _ = fmt.Fprintf(w, "Counter: %d", counter)
		mutex.Unlock()
	})
	handlers["/counter"] = counter // "/incr" - increments a page counter, protected by mutex
	// Serve SVGs templates
	handlers[sincPath.String()] = surfaceHandler(sincPath.String(), Sinc.String(), SincSurfaceHeading, sincSVGImagePath)
	handlers[sqPath.String()] = surfaceHandler(sqPath.String(), Square.String(), SquareSurfaceHeading, sqSVGImagePath)
	handlers[eggPath.String()] = surfaceHandler(eggPath.String(), Egg.String(), EggSurfaceHeading, eggSVGImagePath)
	handlers[valleyPath.String()] = surfaceHandler(valleyPath.String(), Valley.String(), ValleySurfaceHeading, valleySVGImagePath)
	// Serve dynamic image templates
	handlers[lisPath.String()] = imageHandler(lisPath.String(), Lis.String(), LisImageHanding, lisImagePath)
	handlers[mandelPath.String()] = imageHandler(mandelPath.String(), Mandel.String(), MandelImageHanding, mandelImagePath)
	handlers[mandelBWPath.String()] = imageHandler(mandelBWPath.String(), MandelBW.String(), MandelBWImageHanding, mandelBWImagePath)
	// Serve dynamic SVG Images
	handlers[valleySVGImagePath] = gzipSVG(chapter3.ValleyHandlerSVG)
	handlers[sincSVGImagePath] = gzipSVG(chapter3.SincSVG)
	handlers[eggSVGImagePath] = gzipSVG(chapter3.EggHandlerSVG)
	handlers[sqSVGImagePath] = gzipSVG(chapter3.SquaresHandlerSVG)

	// Content pages
	handlers["/chapters"] = chaptersHandler
	for _, p := range chapterPages {
		handlers[chapterPagePath(p.Number)] = chapterHandler(p.Number)
	}
	handlers["/modern"] = modernHandler
	handlers[timeLayoutPath] = timeLayoutHandler(time.Now)
	handlers[drillDonePath] = drillDoneHandler(newDrillLimiter())
	handlers["/ask-page"] = askPageHandler

	// AI tutor
	handlers["/ask"] = askHandler

	// Drill runs, on the Go Playground
	handlers[playRunPath] = newPlayRun(siteGateway, newPlayLimiter(), playBudget).ServeHTTP

	// SEO and AI crawler related
	handlers[llmsTxt] = fileHandler("public/llms.txt", maxAgeSiteFiles)
	handlers[robotsTxt] = fileHandler("public/robots.txt", maxAgeSiteFiles)
	handlers[bingSiteAuth] = fileHandler("public/BingSiteAuth.xml", maxAgeSiteFiles)
	handlers[sitemapXML] = sitemapHandler
	handlers[feedXML] = feedHandler
	handlers[favicon] = fileHandler("public/images/icons/favicon-16x16.png", maxAgeIcons)
	handlers[favicon16] = fileHandler("public/images/icons/favicon-16x16.png", maxAgeIcons)
	handlers[favicon32] = fileHandler("public/images/icons/favicon-32x32.png", maxAgeIcons)
}

// Start a server that hosts pages:
//
//		/ - root page
//		/lis - Lissajous graph handler
//	 /egg - shows an egg on a page
//		/incr - increments a page counter, protected by mutex
//		/counter - shows value of counter, protected by mutex
func Start(port int) error {
	// Find the site's files and parse the templates here rather than in init,
	// so that commands other than server do not need public/ in the working
	// directory (#130).
	if err := enterSiteDir(); err != nil {
		return err
	}
	// Add handlers to default mux
	for k, v := range handlers {
		http.HandleFunc(k, v)
	}
	// Serve CSS and JS files
	css := http.FileServer(http.Dir("public/css"))
	images := http.FileServer(http.Dir("public/images"))
	http.Handle("/public/css/", http.StripPrefix("/public/css", css))
	http.Handle("/public/images/", http.StripPrefix("/public/images", images))
	address := fmt.Sprintf(":%d", port)
	return http.ListenAndServe(address, nil)
}

// incrHandler adds one to counter in a lock
func incrHandler(w http.ResponseWriter, r *http.Request) {
	slog.Info("incrHandler.")
	mutex.Lock()
	counter++
	mutex.Unlock()
	_, _ = fmt.Fprintf(w, "URL: %q\n", r.URL.Path)
}

// gitInfoHandler write a JSON response to client
func gitInfoHandler(w http.ResponseWriter, _ *http.Request) {
	slog.Info("gitInfoHandler.")
	data := struct{ Username, Profile, Repo, LinkedIn string }{
		Username: "opendroid",
		Profile:  "https://github.com/opendroid",
		Repo:     "https://github.com/opendroid/the-gpl.git",
		LinkedIn: "https://www.linkedin.com/in/ajaythakur/",
	}
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		slog.Error("gitInfoHandler: err", "err", err)
	}
}

// testHandler is to try unit test
func testHandler(w http.ResponseWriter, _ *http.Request) {
	_, _ = fmt.Fprintln(w, "Hello from server")
}

// askResponse is the JSON body returned by /ask.
type askResponse struct {
	Answer string `json:"answer,omitempty"`
	Error  string `json:"error,omitempty"`
	Cached bool   `json:"cached"`
}

// askHandler answers a Go tutor question via Claude. Exact-match repeats
// (same normalized question + chapter) are served from the tutor cache without
// calling the model. The selected chapter is passed to the model as context.
//
// Questions longer than maxQuestionRunes and unknown chapters are rejected with
// 400. Model calls are rate-limited and capped per UTC day (see ratelimit.go);
// a refused call returns 429 with Retry-After. Internal errors are logged in
// full but reported to the client only as a generic message.
//
// GET /ask?q=<question>&chapter=<N>
// Returns JSON: {"answer": "...", "cached": bool}  or  {"error": "..."}
func askHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	q := r.URL.Query().Get("q")
	if strings.TrimSpace(q) == "" {
		writeAskError(w, http.StatusBadRequest, "q parameter is required")
		return
	}
	if utf8.RuneCountInString(q) > maxQuestionRunes {
		writeAskError(w, http.StatusBadRequest,
			fmt.Sprintf("question is too long: keep it under %d characters", maxQuestionRunes))
		return
	}
	chapter := r.URL.Query().Get("chapter")
	if !validChapter(chapter) {
		writeAskError(w, http.StatusBadRequest, "unknown chapter")
		return
	}

	ctx := withClient(r.Context(), clientIP(r))
	answer, cached, err := tutorAsker().Ask(ctx, q, chapter, ChapterContext(chapter))
	switch {
	case errors.Is(err, errDailyCap):
		slog.Warn("askHandler: daily model-call cap reached", "dailyModelCalls", dailyModelCalls)
		w.Header().Set("Retry-After", strconv.Itoa(secondsUntilUTCMidnight(time.Now())))
		writeAskError(w, http.StatusTooManyRequests,
			"The tutor has reached today's limit for new questions. Questions it has answered before still work. New ones open again at 00:00 UTC.")
		return
	case errors.Is(err, errRateLimited):
		slog.Warn("askHandler: model call rate-limited", "chapter", chapter)
		w.Header().Set("Retry-After", "60")
		writeAskError(w, http.StatusTooManyRequests,
			"The tutor is busy right now. Please try again in a minute.")
		return
	case err != nil:
		slog.Error("askHandler: tutor error", "err", err)
		writeAskError(w, http.StatusInternalServerError,
			"The tutor could not answer right now. Please try again later.")
		return
	}
	_ = json.NewEncoder(w).Encode(askResponse{Answer: answer, Cached: cached})
}

// secondsUntilUTCMidnight returns the whole seconds from now to the next 00:00
// UTC, at least 1, for the Retry-After header once the daily budget is spent.
func secondsUntilUTCMidnight(now time.Time) int {
	now = now.UTC()
	next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
	return max(1, int(math.Ceil(next.Sub(now).Seconds())))
}

// writeAskError writes status and a JSON error body for /ask.
func writeAskError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(askResponse{Error: msg})
}

// validChapter reports whether chapter is "" (no chapter) or the number of a
// chapter in bookChapters. The chapter scopes the cache key, so accepting any
// value would let a caller mint unlimited cache entries.
func validChapter(chapter string) bool {
	if chapter == "" {
		return true
	}
	for _, c := range bookChapters {
		if strconv.Itoa(c.Number) == chapter {
			return true
		}
	}
	return false
}
