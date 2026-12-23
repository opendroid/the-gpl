package web

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/opendroid/the-gpl/drills"
	"github.com/opendroid/the-gpl/modern"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_chapterHandler renders every chapter page with the real templates and
// checks it shows all of the chapter's changes, drills, programs and tutor
// questions.
func Test_chapterHandler(t *testing.T) {
	withRealTemplates(t)
	changes, err := modern.Changes()
	require.NoError(t, err)
	ds, err := drills.Load()
	require.NoError(t, err)

	for _, p := range chapterPages {
		path := chapterPagePath(p.Number)
		t.Run(path, func(t *testing.T) {
			rr := serve(t, chapterHandler(p.Number), path)
			require.Equal(t, http.StatusOK, rr.Code)
			body := rr.Body.String()

			assert.Contains(t, body, "<h1>"+modern.ChapterTitles[p.Number]+"</h1>")
			assert.Contains(t, body, `class="nav-pill active" href="/chapters"`)

			n := 0
			for _, c := range changes {
				if c.Chapter == p.Number {
					n++
					assert.Contains(t, body, `href="/modern#`+c.ID+`"`)
				}
			}
			assert.Positive(t, n, "a chapter page with no changes since the book")
			assert.Equal(t, n, strings.Count(body, `class="cp-change" id="change-`))

			assert.Equal(t, len(p.KeyIdeas) > 0, strings.Contains(body, `<a href="#ideas">Key ideas`), "the Key ideas link shows only with key ideas")
			assert.Equal(t, len(p.KeyIdeas), strings.Count(body, `<li class="cp-idea">`))
			for _, k := range p.KeyIdeas {
				assert.Contains(t, body, `title="Book section">§`+k.Section+`</span>`)
				if k.Drill != "" {
					assert.Contains(t, body, `<a href="#drill-`+k.Drill+`">Drill: `)
				}
				if k.Change != "" {
					assert.Contains(t, body, `<a href="#change-`+k.Change+`">Since the book: `)
					assert.Contains(t, body, `id="change-`+k.Change+`"`)
				}
			}

			drillsHere, picks := 0, 0
			for _, d := range ds {
				if d.Chapter != p.Number {
					assert.NotContains(t, body, `id="drill-`+d.ID+`"`)
					continue
				}
				drillsHere++
				assert.Contains(t, body, `id="drill-`+d.ID+`"`)
				for _, r := range d.Runs {
					assert.Contains(t, body, template.HTMLEscapeString(r.Output), "drill %s output under go %s", d.ID, r.Go)
					if !r.Latest {
						assert.Contains(t, body, `<option value="`+r.Go+`">go `+r.Go+`</option>`, "drill %s can run under go %s", d.ID, r.Go)
					}
				}
				if len(d.Older) > 0 {
					picks++
				}
			}
			// Every drill has Run, Edit and Reset; drills that compare Go
			// versions let the reader pick one; the script posts to /play/run.
			assert.Equal(t, drillsHere, strings.Count(body, `<div class="cp-run" hidden>`))
			assert.Equal(t, picks, strings.Count(body, `<select class="cp-run-pick"`))
			assert.Equal(t, drillsHere > 0, strings.Contains(body, `fetch('`+playRunPath+`'`))

			commands := false
			for _, prog := range p.Programs {
				assert.Contains(t, body, `href="`+sourceURL(prog.Source)+`"`)
				for _, c := range prog.Commands {
					commands = true
					assert.Contains(t, body, template.HTMLEscapeString(c))
				}
				if prog.Demo != "" {
					assert.Contains(t, body, `href="`+prog.Demo+`">See it running on this site</a>`, prog.Name)
				}
			}
			assert.Equal(t, commands, strings.Contains(body, "go install github.com/opendroid/the-gpl@latest"),
				"the install note shows only on a page with commands")
			ch := strconv.Itoa(p.Number)
			assert.Contains(t, body, `href="`+chapterURL(p.Number)+`"`)
			assert.Contains(t, body, "<code>go test ./chapter"+ch+"/...</code>")
			for _, q := range chapterPrompts[ch] {
				assert.Contains(t, body, `href="`+template.HTMLEscapeString(tutorLink(ch, q.Q))+`"`)
			}
			assert.Contains(t, body, `href="/ask-page?chapter=`+ch+`"`)
			assert.Contains(t, body, `aria-current="page"`)
		})
	}
}

// Test_chapterPages_routes checks that each chapter page is served at its path
// and that a chapter without a page is a 404, not the home page.
func Test_chapterPages_routes(t *testing.T) {
	withRealTemplates(t)
	mux := http.NewServeMux()
	for k, v := range handlers {
		mux.HandleFunc(k, v)
	}
	for _, p := range chapterPages {
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest("GET", chapterPagePath(p.Number), nil))
		assert.Equal(t, http.StatusOK, rr.Code, chapterPagePath(p.Number))
	}
	for _, path := range []string{"/chapters/0", "/chapters/10", "/chapters/x", "/chapters/5/extra"} {
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest("GET", path, nil))
		assert.Equal(t, http.StatusNotFound, rr.Code, path)
	}
}

// singleDashFlag matches a multi-letter flag written with one dash, such as
// -sp=clock:9999, which cobra reads as the shorthand flags -s and -p.
var singleDashFlag = regexp.MustCompile(`(^|\s)-[A-Za-z]{2,}`)

// Test_chapterPages_data checks the hand-written content: chapters in book
// order with a summary, sources that exist, and well-formed exercises and commands.
func Test_chapterPages_data(t *testing.T) {
	book := map[int]bool{}
	for _, c := range bookChapters {
		book[c.Number] = true
	}
	exercise := regexp.MustCompile(`^\d+\.\d+$`)
	last := 0
	for _, p := range chapterPages {
		assert.True(t, book[p.Number], "chapter %d is not in bookChapters", p.Number)
		assert.Greater(t, p.Number, last, "chapter pages must be in book order, without repeats")
		last = p.Number
		assert.NotEmpty(t, p.Summary, "chapter %d", p.Number)
		assert.NotEmpty(t, p.Programs, "chapter %d", p.Number)
		assert.Contains(t, chapterPrompts, strconv.Itoa(p.Number), "chapter %d has no tutor questions", p.Number)
		for _, prog := range p.Programs {
			assert.NotEmpty(t, prog.Name)
			assert.NotEmpty(t, prog.What, prog.Name)
			_, err := os.Stat("../../" + prog.Source)
			assert.NoError(t, err, "%s: source %s", prog.Name, prog.Source)
			for _, e := range prog.Exercises {
				assert.Regexp(t, exercise, e, prog.Name)
				assert.True(t, strings.HasPrefix(e, strconv.Itoa(p.Number)+"."), "%s: exercise %s is not in chapter %d", prog.Name, e, p.Number)
			}
			for _, c := range prog.Commands {
				assert.NotRegexp(t, singleDashFlag, c, "%s: use --flag for a long flag", prog.Name)
			}
			if prog.Demo != "" {
				_, ok := handlers[prog.Demo]
				assert.True(t, ok, "%s: demo %s has no handler", prog.Name, prog.Demo)
			}
		}
	}
}

func Test_buildChapterPages(t *testing.T) {
	pages := buildChapterPages(
		[]chapterPage{
			{Number: 5, Summary: "Uses `defer`.", KeyIdeas: []KeyIdea{
				{Section: "5.1", Text: "Use `x`.", Drill: "x", Change: "c"},
				{Section: "5.2", Text: "Plain.", Drill: "y", Change: "d"}, // not in chapter 5
			}},
			{Number: 8, Summary: "S"},
		},
		[]modern.Change{{ID: "a", Chapter: 5}, {ID: "b", Chapter: 8}, {ID: "c", Chapter: 5}, {ID: "d", Chapter: 9}},
		[]drills.Drill{{ID: "x", Chapter: 5, Question: "Why `x`?"}, {ID: "y", Chapter: 9}},
	)
	require.Len(t, pages, 2)
	p := pages[5]
	assert.Equal(t, "Functions", p.Title)
	assert.Equal(t, template.HTML("Uses <code>defer</code>."), p.SummaryHTML)
	require.Len(t, p.Changes, 2)
	assert.Equal(t, "a", p.Changes[0].ID, "book order kept")
	assert.Equal(t, "c", p.Changes[1].ID)
	require.Len(t, p.Drills, 1)
	assert.Equal(t, template.HTML("Why <code>x</code>?"), p.Drills[0].QuestionHTML)
	assert.Equal(t, []ChapterLink{
		{Number: 5, Title: "Functions", Path: "/chapters/5"},
		{Number: 8, Title: "Goroutines and Channels", Path: "/chapters/8"},
	}, p.Pages)
	assert.Empty(t, pages[8].Drills)
	assert.Equal(t, "/ask-page?chapter=8", pages[8].AskHref)
	assert.Equal(t, "https://github.com/opendroid/the-gpl/tree/master/chapter5", p.SourceURL)
	require.Len(t, p.KeyIdeas, 2)
	assert.Equal(t, "5.1", p.KeyIdeas[0].Section)
	assert.Equal(t, template.HTML("Use <code>x</code>."), p.KeyIdeas[0].TextHTML)
	require.NotNil(t, p.KeyIdeas[0].Drill)
	assert.Equal(t, "x", p.KeyIdeas[0].Drill.ID)
	require.NotNil(t, p.KeyIdeas[0].Change)
	assert.Equal(t, "c", p.KeyIdeas[0].Change.ID)
	assert.Nil(t, p.KeyIdeas[1].Drill, "a drill from another chapter is not linked")
	assert.Nil(t, p.KeyIdeas[1].Change, "a change from another chapter is not linked")
	assert.Empty(t, pages[8].KeyIdeas)
	assert.False(t, p.HasCommands)
}

func Test_buildChapterPages_hasCommands(t *testing.T) {
	pages := buildChapterPages([]chapterPage{
		{Number: 1, Programs: []ChapterProgram{{Name: "a"}, {Name: "b", Commands: []string{"the-gpl b"}}}},
		{Number: 2, Programs: []ChapterProgram{{Name: "c"}}},
	}, nil, nil)
	assert.True(t, pages[1].HasCommands)
	assert.False(t, pages[2].HasCommands)
}

// Test_chapterCards checks that every chapter has a page, so no /chapters
// card sends a reader off the site.
// keySection matches a book section such as "8.4" or "8.4.1".
var keySection = regexp.MustCompile(`^\d+\.\d+(\.\d+)?$`)

// sectionLess reports whether book section a comes before section b.
func sectionLess(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, _ := strconv.Atoi(as[i])
		y, _ := strconv.Atoi(bs[i])
		if x != y {
			return x < y
		}
	}
	return len(as) < len(bs)
}

func Test_sectionLess(t *testing.T) {
	assert.True(t, sectionLess("8.4", "8.4.1"))
	assert.True(t, sectionLess("8.4.4", "8.5"))
	assert.True(t, sectionLess("8.9", "8.10"), "numeric, not text, order")
	assert.False(t, sectionLess("8.5", "8.5"))
	assert.False(t, sectionLess("8.10", "8.9"))
}

// Test_chapterPages_keyIdeas checks the hand-written key ideas: 5 to 7 on every page,
// sections from the page's own chapter in book order, short text, and links to
// drills and changes that are on the page.
func Test_chapterPages_keyIdeas(t *testing.T) {
	changes, err := modern.Changes()
	require.NoError(t, err)
	ds, err := drills.Load()
	require.NoError(t, err)
	changeChapter := map[string]int{}
	for _, c := range changes {
		changeChapter[c.ID] = c.Chapter
	}
	drillChapter := map[string]int{}
	for _, d := range ds {
		drillChapter[d.ID] = d.Chapter
	}

	for _, p := range chapterPages {
		assert.GreaterOrEqual(t, len(p.KeyIdeas), 5, "chapter %d", p.Number)
		assert.LessOrEqual(t, len(p.KeyIdeas), 7, "chapter %d", p.Number)
		last := ""
		for _, k := range p.KeyIdeas {
			assert.Regexp(t, keySection, k.Section)
			assert.True(t, strings.HasPrefix(k.Section, strconv.Itoa(p.Number)+"."), "§%s is not in chapter %d", k.Section, p.Number)
			assert.False(t, sectionLess(k.Section, last), "chapter %d: §%s comes after §%s; keep book order", p.Number, k.Section, last)
			last = k.Section
			assert.True(t, strings.HasSuffix(k.Text, "."), "§%s: end with a full stop", k.Section)
			assert.LessOrEqual(t, utf8.RuneCountInString(k.Text), 300, "§%s: keep a key idea short", k.Section)
			assert.NotContains(t, k.Text, "  ", "§%s", k.Section)
			if k.Drill != "" {
				assert.Equal(t, p.Number, drillChapter[k.Drill], "§%s: drill %q is not in chapter %d", k.Section, k.Drill, p.Number)
			}
			if k.Change != "" {
				assert.Equal(t, p.Number, changeChapter[k.Change], "§%s: change %q is not in chapter %d", k.Section, k.Change, p.Number)
			}
		}
	}
}

func Test_chapterCards(t *testing.T) {
	cards := chapterCards()
	require.Len(t, cards, len(bookChapters))
	for _, c := range cards {
		assert.Equal(t, chapterPagePath(c.Number), c.Page, "chapter %d has no page", c.Number)
	}
}

func Test_chaptersHandler_linksPages(t *testing.T) {
	withRealTemplates(t)
	body := serve(t, chaptersHandler, "/chapters").Body.String()
	for _, c := range bookChapters {
		assert.Contains(t, body, `<a class="chapter-card" href="/chapters/`+strconv.Itoa(c.Number)+`">`)
	}
	assert.NotContains(t, body, `<a class="chapter-card" href="https://`)
}

func Test_tutorLink(t *testing.T) {
	assert.Equal(t, "/ask-page?chapter=8", tutorLink("8", ""))
	assert.Equal(t, "/ask-page?chapter=5&q=Is%20a%20%26%20b%2Bc%20%3C%20d%3F", tutorLink("5", "Is a & b+c < d?"))
}

func Test_sourceURL(t *testing.T) {
	assert.Equal(t, "https://github.com/opendroid/the-gpl/blob/master/chapter9/memo.go", sourceURL("chapter9/memo.go"))
	assert.Equal(t, "https://github.com/opendroid/the-gpl/tree/master/chapter8/search", sourceURL("chapter8/search"))
}

// Test_askPage_readsLinkParams checks that the tutor page fills in the chapter
// and question a chapter page links with, and never sends on load.
func Test_askPage_readsLinkParams(t *testing.T) {
	data, err := os.ReadFile(askTemplate)
	require.NoError(t, err)
	page := string(data)
	assert.Contains(t, page, `params.get('chapter')`)
	assert.Contains(t, page, `params.get('q')`)
	assert.Contains(t, page, `onsubmit="return sendQuestion()"`)
	assert.Equal(t, 2, strings.Count(page, "sendQuestion("), "sendQuestion is defined once and called only on submit")
}

// Test_chapterPages_inSitemap checks every chapter page is listed for search engines.
func Test_chapterPages_inSitemap(t *testing.T) {
	for _, p := range chapterPages {
		assert.Contains(t, sitemapPaths, chapterPagePath(p.Number))
	}
}
