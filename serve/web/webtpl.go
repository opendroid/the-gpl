package web

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/opendroid/the-gpl/chapter8/search"
)

// templatesGlob names the page templates, relative to the directory the server
// runs in. On Cloud Run that is the image root, where the Dockerfile copies public/.
const templatesGlob = "public/templates/*.gohtml"

// templates holds the parsed page templates. It stays empty until Start calls
// loadTemplates, so the CLI's other commands, which never render a page, run
// from any directory (#130). Rendering a page from the empty set fails, and the
// handler logs the error.
var templates = template.New("")

// templateFuncs are the functions the site's templates may call.
var templateFuncs = template.FuncMap{
	"meta": pageMeta,
}

// loadTemplates parses the templates matching glob, adds the search page, which
// is built into the binary and uses their head, navigation and footer, and makes
// them the ones the handlers render. On error it leaves the current templates in
// place.
func loadTemplates(glob string) error {
	t, err := template.New("site").Funcs(templateFuncs).ParseGlob(glob)
	if err != nil {
		return fmt.Errorf("parse templates %s: %w", glob, err)
	}
	if err := search.AddTemplate(t); err != nil {
		return err
	}
	templates = t
	return nil
}

// Process the "index" pattern. It also processes data by GET method sent to post page,
//
//	curl -X POST localhost:8080/post --data 'q="Hello Mr 	Rob Pike"&c="K&R"&cpp="Bjarne Stroustrup"'
//		POST /post HTTP/1.1
//		Header[Content-Length]: [31]
//		Header[Content-Type]: [application/x-www-form-urlencoded]
//		Header[User-Agent]: [curl/7.64.1]
//		Header[Accept]: [*/*]
//		HOST: localhost:8080, Remote: [::1]:63738
//		Form[q]: ["Github"]
//		Form[r]: ["Opendroid"]
//		Form[s]: [Gpl]
func indexHandler(w http.ResponseWriter, r *http.Request) {
	slog.Info("indexHandler.")
	// This page echoes the request back, so keep it out of search results. A
	// Disallow in robots.txt would stop crawlers from ever seeing this header.
	w.Header().Set("X-Robots-Tag", "noindex")
	header := map[string]string{}                                  // data needed to show to the user
	if path, err := url.PathUnescape(r.URL.String()); err != nil { // unescape path
		header["URL"] = fmt.Sprintf("%s %s %s: %v\n", r.Method, r.URL, r.Proto, err)
	} else {
		header["URL"] = fmt.Sprintf("%s %s %s\n", r.Method, path, r.Proto)
	}
	header["Host"] = r.Host
	header["RemoteAddr"] = r.RemoteAddr
	// Save header keys
	for k, values := range r.Header {
		v := strings.Join(values, ",")
		if hv, ok := header[k]; ok { // If key data already exists append it
			header[k] = hv + ";" + header[k]
		} else {
			header[k] = v
		}
	}

	// Parse form first, reduces scope of 'err'
	if err := r.ParseForm(); err != nil {
		slog.Error("indexHandler: form parse error", "err", err)
		return
	}
	for k, values := range r.Form {
		v := strings.Join(values, ",")
		if hv, ok := header[k]; ok { // If key data already exists append it followed by ;
			header[k] = hv + ";" + header[k]
		} else {
			header[k] = v
		}
	}

	// Execute the template
	data := IndexPageData{Active: Post.String(), Data: header}
	if err := templates.ExecuteTemplate(w, IndexPage, &data); err != nil {
		slog.Error("indexHandler", "err", err)
	}
}

// homeHandler renders the landing page at "/". Because net/http's "/" pattern
// is a catch-all, this also guards unknown paths: anything other than "/" gets
// a 404 instead of silently rendering the home page.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	slog.Info("homeHandler.")
	data, err := homePage()
	if err != nil {
		slog.Error("homeHandler", "err", err)
		http.Error(w, "This page is unavailable.", http.StatusInternalServerError)
		return
	}
	if err := templates.ExecuteTemplate(w, HomePage, data); err != nil {
		slog.Error("homeHandler", "err", err)
	}
}

// demosHandler renders the /demos gallery of interactive demos.
func demosHandler(w http.ResponseWriter, _ *http.Request) {
	slog.Info("demosHandler.")
	data := DemosPageData{Active: Demos.String(), Demos: demoCards}
	if err := templates.ExecuteTemplate(w, DemosPage, &data); err != nil {
		slog.Error("demosHandler", "err", err)
	}
}

// aboutHandler parses about templates and presents to use
func aboutHandler(w http.ResponseWriter, _ *http.Request) {
	slog.Info("aboutHandler.")
	if err := templates.ExecuteTemplate(w, AboutPage, &AboutPageData{Active: About.String(), Data: socialCards}); err != nil {
		slog.Error("aboutHandler", "err", err)
	}
}

// imageHandler injects image template data in LisMandelPage. path is the
// page's own path, which it names as canonical.
func imageHandler(path, activePage, heading, imagePath string) http.HandlerFunc {
	meta := demoMeta[activePage]
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("imageHandler", "path", r.URL.Path)
		if err := templates.ExecuteTemplate(w, LisMandelPage,
			&ImagesPageData{
				Path:        path,
				Active:      activePage,
				ImageName:   imagePath,
				Heading:     heading,
				Tag:         meta.Tag,
				Description: meta.Description,
				Format:      meta.Format,
				Params:      meta.Params,
			}); err != nil {
			slog.Error("imageHandler", "path", imagePath, "err", err)
		}
	}
}

// surfaceHandler injects surface template data in SurfacesPage. path is the
// page's own path, which it names as canonical.
func surfaceHandler(path, activePage, heading, svgPage string) http.HandlerFunc {
	meta := demoMeta[activePage]
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("surfaceHandler", "path", r.URL.Path)
		// Execute the Surface template with appropriate data
		if err := templates.ExecuteTemplate(w, SurfacesPage, &SVGPageData{
			Path:         path,
			Active:       activePage,
			SVGImageName: svgPage,
			Heading:      heading,
			Tag:          meta.Tag,
			Description:  meta.Description,
			Format:       meta.Format,
			Params:       meta.Params,
		}); err != nil {
			slog.Error("surfaceHandler", "err", err)
		}
	}
}

// gzipSVG encodes the SVG w/ gzip is User Agent accepts it
func gzipSVG(handler func(writer io.Writer)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Send these headers:
		// https://developer.mozilla.org/en-US/docs/Web/SVG/Tutorial/Getting_Started
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Vary", "Accept-Encoding")
		// gzip encode SVG if user agent accepts it
		ae := r.Header.Get("Accept-Encoding")
		if strings.Contains(ae, "gzip") {
			slog.Info("gzipSVG: gzip", "ae", ae)
			w.Header().Set("Content-Encoding", "gzip")
			gz := gzip.NewWriter(w)
			handler(gz)
			if err := gz.Close(); err != nil {
				slog.Error("gzipSVG: gzip error", "err", err)
			}
			return
		}
		slog.Info("gzipSVG: UA does not accept gzip", "path", r.URL.Path, "accepts", ae)
		handler(w)
	}
}

// chapterURL returns the GitHub source directory for a chapter number.
func chapterURL(n int) string {
	return fmt.Sprintf("https://github.com/opendroid/the-gpl/tree/master/chapter%d", n)
}

// chaptersHandler renders the /chapters page listing all book chapters.
func chaptersHandler(w http.ResponseWriter, _ *http.Request) {
	slog.Info("chaptersHandler.")
	data := ChaptersPageData{
		Active:   Chapters.String(),
		Chapters: chapterCards(),
	}
	if err := templates.ExecuteTemplate(w, ChaptersPage, &data); err != nil {
		slog.Error("chaptersHandler", "err", err)
	}
}

// askPageHandler renders the AI tutor chat UI at /ask-page, injecting the
// chapter-based suggested questions as JSON.
func askPageHandler(w http.ResponseWriter, _ *http.Request) {
	slog.Info("askPageHandler.")
	promptsJSON, err := json.Marshal(chapterPrompts)
	if err != nil {
		slog.Error("askPageHandler: marshal prompts", "err", err)
		promptsJSON = []byte("{}")
	}
	data := AskPageData{Active: Ask.String(), PromptsJSON: template.JS(promptsJSON)}
	if err := templates.ExecuteTemplate(w, AskPage, &data); err != nil {
		slog.Error("askPageHandler", "err", err)
	}
}

// How long browsers and caches may reuse a response.
const (
	// maxAgeSiteFiles suits files that change when a page ships: robots.txt,
	// llms.txt, the sitemap and the feed. Google reads robots.txt's max-age
	// when it decides how long to cache the file.
	maxAgeSiteFiles = time.Hour
	// maxAgeIcons suits the favicons. Their URLs carry no version, so a changed
	// icon reaches returning visitors only when this runs out.
	maxAgeIcons = 7 * 24 * time.Hour
)

// setCacheControl lets browsers and shared caches reuse the response for maxAge.
func setCacheControl(w http.ResponseWriter, maxAge time.Duration) {
	w.Header().Set("Cache-Control", "public, max-age="+strconv.Itoa(int(maxAge.Seconds())))
}

// fileHandler serves one static file from /public, cacheable for maxAge.
func fileHandler(filename string, maxAge time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		setCacheControl(w, maxAge)
		http.ServeFile(w, r, filename)
		slog.Info("fileHandler", "filename", filename)
	}
}
