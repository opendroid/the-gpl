package web

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/opendroid/the-gpl/drills"
	"github.com/opendroid/the-gpl/modern"
)

// GitHub URL prefixes for a file and a directory on master.
const (
	repoBlob = "https://github.com/opendroid/the-gpl/blob/master/"
	repoTree = "https://github.com/opendroid/the-gpl/tree/master/"
)

// chapterPage is what a chapter page adds to the book chapter: a summary and
// the repo's programs for it. The changes since the book come from modern, the
// drills from drills and the tutor questions from chapterPrompts.
type chapterPage struct {
	Number   int
	Summary  string // our own words; may mark code with backquotes
	Programs []ChapterProgram
}

// ChapterProgram is one program in the repo, as a chapter page lists it.
type ChapterProgram struct {
	Name      string   // a few words
	What      string   // one or two sentences; may mark code with backquotes
	Source    string   // file or directory in the repo, such as "chapter5/crawl.go"
	Exercises []string // the book exercises it solves, such as "5.13"
	Commands  []string // shell commands that run it; each was checked by running it
}

// chapterPages lists the chapters that have a page, in book order. Text is our
// own; never the book's.
var chapterPages = []chapterPage{
	{
		Number:  5,
		Summary: "Chapter 5 is about functions: multiple results, errors returned as values, functions as values you can store and pass, closures, variadic parameters, and `defer`, `panic` and `recover`. Its examples walk an HTML tree, crawl the links of a site and order courses by their prerequisites. Since the book, errors can wrap other errors, functions can take type parameters, each loop iteration gets its own variables, and `range` can loop over a function.",
		Programs: []ChapterProgram{
			{
				Name:      "Links by recursion",
				What:      "`E51FindLinks` collects every link on a page by recursing over a node's children instead of looping over them.",
				Source:    "chapter5/ch5.go",
				Exercises: []string{"5.1"},
			},
			{
				Name:      "Page outline, text and links",
				What:      "Fetches a page and prints its element outline, its text without scripts and styles, or the links, images, scripts and style sheets it refers to.",
				Source:    "chapter5/parse.go",
				Exercises: []string{"5.3", "5.4"},
				Commands: []string{
					"the-gpl parse --type=outline --site=https://the-gpl.com/",
					"the-gpl parse --type=links --site=https://the-gpl.com/modern",
				},
			},
			{
				Name:      "HTML pretty-printer",
				What:      "`E57PrettyPrint` prints a page's HTML one tag, comment or line of text per line, indented by depth, with `<br/>` for elements that take no children. A test parses the output and prints it again to check it gives the same text.",
				Source:    "chapter5/ch5.go",
				Exercises: []string{"5.7"},
				Commands: []string{
					"the-gpl parse --type=pretty --site=https://the-gpl.com/",
				},
			},
			{
				Name:      "Variable expansion",
				What:      "`Expand` replaces each `$name` in a string with what a function you pass returns for `name`.",
				Source:    "chapter5/ch5.go",
				Exercises: []string{"5.9"},
			},
			{
				Name:      "Topological sort",
				What:      "Orders items so each comes after everything it depends on, first with sorted slices and then with maps only.",
				Source:    "chapter5/toposort.go",
				Exercises: []string{"5.10"},
			},
			{
				Name:      "Site crawler",
				What:      "Crawls a site and saves a local copy of each page in the same domain, fetching pages concurrently.",
				Source:    "chapter5/crawl.go",
				Exercises: []string{"5.13"},
			},
			{
				Name:      "Variadic max and min",
				What:      "`MaxInt` and `MinInt` take any number of arguments; `MaxIntOf` and `MinIntOf` require at least one. `MaxOf` and `MinOf` in generics.go do the same for any ordered type.",
				Source:    "chapter5/variadic.go",
				Exercises: []string{"5.15"},
			},
		},
	},
	{
		Number:  8,
		Summary: "Chapter 8 covers goroutines and channels: unbuffered, buffered and one-way channels, pipelines, `select`, and cancelling work by closing a channel. Its examples are small network servers (a clock, an echo server, a chat room), a concurrent web crawler and a parallel disk-usage counter. Since the book, `context` became the standard way to cancel work, `sync.WaitGroup` gained a `Go` method, unused timers no longer need stopping, and Go 1.27 can list goroutines that are blocked for good.",
		Programs: []ChapterProgram{
			{
				Name:   "Clock server",
				What:   "A TCP server that writes the time to each client every second, with one goroutine per connection. Start the service, then the client in a second terminal.",
				Source: "chapter8/clockService.go",
				Commands: []string{
					"the-gpl service --sp=clock:9999",
					"the-gpl client --cp=clock:9999",
				},
			},
			{
				Name:      "Echo server",
				What:      "Each line you type comes back three times, loud, normal and quiet, two seconds apart. Each echo runs in its own goroutine, so a new line can start before the last one fades. Start the service, then the client in a second terminal, and type a line. Ctrl-D ends your input: the service finishes the echoes still running before it closes, and the client prints them, then exits.",
				Source:    "chapter8/reverbService.go",
				Exercises: []string{"8.4"},
				Commands: []string{
					"the-gpl service --sp=reverb:9998",
					"the-gpl client --cp=reverb:9998",
				},
			},
			{
				Name:   "Chat room",
				What:   "One broadcaster goroutine owns the set of clients and relays every message to all of them; the others reach it only through channels. Start the service, then run the client in two or more terminals.",
				Source: "chapter8/chatService.go",
				Commands: []string{
					"the-gpl service --sp=chat:9997",
					"the-gpl client --cp=chat:9997",
				},
			},
			{
				Name:   "Disk usage",
				What:   "Walks a directory tree in parallel, with a cap on how many files are open at once, and adds up the file sizes.",
				Source: "chapter8/du.go",
				Commands: []string{
					"the-gpl du --dir=.",
				},
			},
			{
				Name:   "Search with a deadline",
				What:   "A web handler that gives its upstream call a deadline through `context`, derived from the request, so a client that hangs up cancels the call too.",
				Source: "chapter8/search",
			},
		},
	},
	{
		Number:  9,
		Summary: "Chapter 9 is about sharing memory between goroutines safely: race conditions, `sync.Mutex` and `sync.RWMutex`, memory synchronization, lazy initialization with `sync.Once`, the race detector, a concurrent cache, and how goroutines differ from operating-system threads. Since the book, `sync/atomic` gained typed values along with a revised memory model, `sync.OnceValue` returns the result of a one-time call, and `GOMAXPROCS` follows a container's CPU limit.",
		Programs: []ChapterProgram{
			{
				Name:   "Bank accounts",
				What:   "`SafeBank` guards its balance with a `sync.Mutex`. `RWBank` uses a `sync.RWMutex`, so balance reads can run at the same time.",
				Source: "chapter9/bank.go",
			},
			{
				Name:   "Lazy icons",
				What:   "`Icon.Load` runs its loading function once, on first use, with `sync.Once`. Goroutines that call it at the same time wait for that one load and all get its result.",
				Source: "chapter9/once.go",
			},
			{
				Name:   "Memo cache",
				What:   "`Memo` caches the result of a slow function per key. It holds its lock while it computes, which makes it safe but lets only one call run at a time.",
				Source: "chapter9/memo.go",
			},
		},
	},
}

// chapterPagePath is the URL path of chapter n's page.
func chapterPagePath(n int) string { return "/chapters/" + strconv.Itoa(n) }

// chapterPagesData builds every chapter page once, on first request.
var chapterPagesData = sync.OnceValues(func() (map[int]*ChapterPageData, error) {
	changes, err := modern.Changes()
	if err != nil {
		return nil, fmt.Errorf("modern changes: %w", err)
	}
	ds, err := drills.Load()
	if err != nil {
		return nil, fmt.Errorf("drills: %w", err)
	}
	return buildChapterPages(chapterPages, changes, ds), nil
})

// chapterHandler renders chapter n's page.
func chapterHandler(n int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("chapterHandler", "chapter", n)
		pages, err := chapterPagesData()
		if err != nil {
			slog.Error("chapterHandler", "chapter", n, "err", err)
			http.Error(w, "This page is unavailable.", http.StatusInternalServerError)
			return
		}
		if err := templates.ExecuteTemplate(w, ChapterPage, pages[n]); err != nil {
			slog.Error("chapterHandler", "chapter", n, "err", err)
		}
	}
}

// buildChapterPages joins each page's own content with the chapter's changes
// since the book, its drills and its tutor questions.
func buildChapterPages(pages []chapterPage, changes []modern.Change, ds []drills.Drill) map[int]*ChapterPageData {
	var others []ChapterLink
	for _, p := range pages {
		others = append(others, ChapterLink{Number: p.Number, Title: modern.ChapterTitles[p.Number], Path: chapterPagePath(p.Number)})
	}
	out := make(map[int]*ChapterPageData, len(pages))
	for _, p := range pages {
		data := &ChapterPageData{
			Active:      Chapters.String(),
			Number:      p.Number,
			Title:       modern.ChapterTitles[p.Number],
			SummaryHTML: inlineCode(p.Summary),
			Toolchain:   runtime.Version(),
			Pages:       others,
		}
		for _, c := range changes {
			if c.Chapter == p.Number {
				data.Changes = append(data.Changes, ModernChange{
					Change:     c,
					TitleHTML:  inlineCode(c.Title),
					BeforeHTML: inlineCode(c.Before),
					NowHTML:    inlineCode(c.Now),
				})
			}
		}
		for _, d := range ds {
			if d.Chapter == p.Number {
				data.Drills = append(data.Drills, ChapterDrill{
					Drill:        d,
					QuestionHTML: inlineCode(d.Question),
					AnswerHTML:   inlineCode(d.Answer),
				})
			}
		}
		for _, prog := range p.Programs {
			data.Programs = append(data.Programs, ChapterProgramView{
				ChapterProgram: prog,
				WhatHTML:       inlineCode(prog.What),
				SourceURL:      sourceURL(prog.Source),
			})
		}
		ch := strconv.Itoa(p.Number)
		for _, q := range chapterPrompts[ch] {
			data.Prompts = append(data.Prompts, ChapterPrompt{Label: q.Label, Href: tutorLink(ch, q.Q)})
		}
		data.AskHref = tutorLink(ch, "")
		out[p.Number] = data
	}
	return out
}

// sourceURL is the GitHub URL of a file, or of a directory if p has no extension.
func sourceURL(p string) string {
	if path.Ext(p) == "" {
		return repoTree + p
	}
	return repoBlob + p
}

// tutorLink is the tutor page with chapter selected and, if q is not empty,
// q filled in. The page never sends the question by itself, so following the
// link makes no model call.
func tutorLink(chapter, q string) string {
	v := url.Values{"chapter": {chapter}}
	if q != "" {
		v.Set("q", q)
	}
	// Encode spaces as %20, not +: html/template writes + in an href as &#43;.
	// QueryEscape already turns a literal + into %2B, so every + here is a space.
	return "/ask-page?" + strings.ReplaceAll(v.Encode(), "+", "%20")
}

// chapterCards returns the /chapters cards, linking each chapter with a page to it.
func chapterCards() []ChapterCard {
	pages := map[int]bool{}
	for _, p := range chapterPages {
		pages[p.Number] = true
	}
	cards := make([]ChapterCard, len(bookChapters))
	for i, c := range bookChapters {
		cards[i] = ChapterCard{ChapterEntry: c}
		if pages[c.Number] {
			cards[i].Page = chapterPagePath(c.Number)
		}
	}
	return cards
}
