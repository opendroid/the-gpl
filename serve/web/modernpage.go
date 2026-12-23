package web

import (
	"cmp"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/opendroid/the-gpl/modern"
)

// modernPage is built once, on the first request for /modern.
var modernPage = sync.OnceValues(func() (*ModernPageData, error) {
	changes, err := modern.Changes()
	if err != nil {
		return nil, fmt.Errorf("modern changes: %w", err)
	}
	return buildModernPage(changes), nil
})

// modernHandler renders /modern: what changed in Go since the book, by chapter.
func modernHandler(w http.ResponseWriter, _ *http.Request) {
	slog.Info("modernHandler.")
	data, err := modernPage()
	if err != nil {
		slog.Error("modernHandler", "err", err)
		http.Error(w, "This page is unavailable.", http.StatusInternalServerError)
		return
	}
	if err := templates.ExecuteTemplate(w, ModernPage, data); err != nil {
		slog.Error("modernHandler", "err", err)
	}
}

// buildModernPage groups changes, already in book order, by chapter and by release.
func buildModernPage(changes []modern.Change) *ModernPageData {
	data := &ModernPageData{
		Active:    Modern.String(),
		BookGo:    modern.BookGo,
		Count:     len(changes),
		Toolchain: runtime.Version(),
	}
	byGo := map[string][]ModernChange{}
	latest := goMinor(modern.BookGo)
	for _, c := range changes {
		mc := ModernChange{
			Change:     c,
			TitleHTML:  inlineCode(c.Title),
			BeforeHTML: inlineCode(c.Before),
			NowHTML:    inlineCode(c.Now),
		}
		if c.Code != "" {
			mc.Box = newCodeBox(c.Code)
		}
		if c.Shell != "" {
			mc.ShellBox = newShellBox(c.Shell)
		}
		if n := len(data.Chapters); n == 0 || data.Chapters[n-1].Number != c.Chapter {
			data.Chapters = append(data.Chapters, ModernChapter{
				Number: c.Chapter,
				Title:  modern.ChapterTitles[c.Chapter],
				Source: modernSourceURL(c.Chapter),
			})
		}
		ch := &data.Chapters[len(data.Chapters)-1]
		ch.Changes = append(ch.Changes, mc)
		byGo[c.Go] = append(byGo[c.Go], mc)
		latest = max(latest, goMinor(c.Go))
	}
	for v, cs := range byGo {
		data.ByRelease = append(data.ByRelease, ModernRelease{Go: v, Notes: "https://go.dev/doc/go" + v, Changes: cs})
	}
	slices.SortFunc(data.ByRelease, func(a, b ModernRelease) int {
		return cmp.Compare(goMinor(b.Go), goMinor(a.Go))
	})
	data.LatestGo = "1." + strconv.Itoa(latest)
	data.Releases = latest - goMinor(modern.BookGo)
	return data
}

// modernSourceURL is the GitHub URL of the file holding chapter n's examples.
func modernSourceURL(n int) string {
	return fmt.Sprintf("https://github.com/opendroid/the-gpl/blob/master/modern/ch%02d_test.go", n)
}

// goMinor returns the minor number of a Go release such as "1.22", or 0 if v
// is not of that form.
func goMinor(v string) int {
	rest, ok := strings.CutPrefix(v, "1.")
	if !ok {
		return 0
	}
	n, err := strconv.Atoi(rest)
	if err != nil {
		return 0
	}
	return n
}

// inlineCode escapes s for HTML and sets each `backquoted` span in <code>.
func inlineCode(s string) template.HTML {
	var b strings.Builder
	for i, part := range strings.Split(s, "`") {
		part = template.HTMLEscapeString(part)
		if i%2 == 1 {
			part = "<code>" + part + "</code>"
		}
		b.WriteString(part)
	}
	return template.HTML(b.String()) // safe: every part was escaped above
}
