package web

import (
	"html/template"

	"github.com/opendroid/the-gpl/drills"
	"github.com/opendroid/the-gpl/modern"
)

// Active defines current active page, one of enums
type Active string

const (
	// Post is index page
	Post Active = "post"
	// Lis page draws Lissajous images
	Lis Active = "lis"
	// Mandel page draws Mandelbrot fractals images
	Mandel Active = "mandel"
	// MandelBW page draws Mandelbrot fractals black and white images
	MandelBW Active = "mandelbw"
	// Sinc drawn on a 3D surface
	Sinc Active = "sinc"
	// Egg drawn on a 3D surface
	Egg Active = "egg"
	// Valley drawn on a 3D surface
	Valley Active = "valley"
	// Square drawn on a 3D surface
	Square Active = "sq"
	// About page
	About Active = "about"
	// Chapters lists all book chapters
	Chapters Active = "chapters"
	// Ask is the AI tutor chat page
	Ask Active = "ask"
	// Home is the landing page
	Home Active = "home"
	// Demos lists the interactive demos
	Demos Active = "demos"
	// Modern lists what changed in Go since the book
	Modern Active = "modern"
	// TimeLayout formats, parses and explains Go time layouts
	TimeLayout Active = "timelayout"
)

// IndexPageData contains Active Page name and Data for the index page
type IndexPageData struct {
	Active string
	Data   map[string]string
}

// AboutPageData contains Active Page name and Data for the index page
type AboutPageData struct {
	Active string
	Data   []SocialCard
}

// DemoParam is one display-only parameter row on a demo-detail page.
// The demo endpoints accept no query params, so these describe the fixed
// server-side render settings.
type DemoParam struct {
	Name string
	Note string
}

// ImagesPageData defines data for templates
type ImagesPageData struct {
	Path                       string // the page's own path, such as "/lis"
	Active, ImageName, Heading string
	Tag, Description, Format   string
	Params                     []DemoParam
}

// ImagePath lists URL paths  for SVG surfaces
type ImagePath string

const (
	lisPath            ImagePath = "/lis"
	mandelPath         ImagePath = "/mandel" // Computed PNG image paths
	mandelBWPath       ImagePath = "/mandelbw"
	lisImagePath       string    = "/lisimage.gif"
	mandelImagePath    string    = "/mandelimage.png"
	mandelBWImagePath  string    = "/mandelbwimage.png"
	valleySVGImagePath string    = "/valleySVG.svg" // Computed SVG image paths
	sqSVGImagePath     string    = "/sqSVG.svg"
	sincSVGImagePath   string    = "/sincSVG.svg"
	eggSVGImagePath    string    = "/eggSVG.svg"
	llmsTxt            string    = "/llms.txt"
	robotsTxt          string    = "/robots.txt"
	bingSiteAuth       string    = "/BingSiteAuth.xml" // Bing Webmaster Tools site verification
	sitemapXML         string    = "/sitemap.xml"
	feedXML            string    = "/feed.xml"
	favicon16          string    = "/public/images/icons/favicon-16x16.png"
	favicon32          string    = "/public/images/icons/favicon-32x32.png"
	favicon            string    = "/favicon.ico"
)

// SVGPageData contains Active Page name and Data for the index page
type SVGPageData struct {
	Path         string // the page's own path, such as "/sinc"
	Active       string
	SVGImageName string
	Heading      string
	Tag          string
	Description  string
	Format       string
	Params       []DemoParam
}

// Stat is one headline number shown on the home page.
type Stat struct {
	Num   string
	Label string
}

// DemoCard is one card in the home demos strip and the /demos gallery.
type DemoCard struct {
	Name    string
	Path    string // page route, e.g. "/lis"
	Route   string // badge text, e.g. "/lis"
	Tag     string // e.g. "ch.1 · GIF"
	Short   string
	Preview string // asset URL for the card thumbnail; empty renders stripes only
}

// HomePageData is the template data for the landing page at "/".
type HomePageData struct {
	Active  string
	Stats   []Stat
	Updates []FeedItem // the newest site updates, newest first
	Demos   []DemoCard
}

// DemosPageData is the template data for the /demos gallery.
type DemosPageData struct {
	Active string
	Demos  []DemoCard
}

// SVGSurfacePath lists URL paths  for SVG surfaces
type SVGSurfacePath string

const (
	sincPath   SVGSurfacePath = "/sinc"
	sqPath     SVGSurfacePath = "/sq"
	eggPath    SVGSurfacePath = "/egg"
	valleyPath SVGSurfacePath = "/valley"
)

// ChapterEntry holds metadata for one book chapter shown on /chapters.
type ChapterEntry struct {
	Number      int
	Title       string
	Description string
	Path        string
}

// ChapterCard is one chapter on /chapters. Page is the chapter's page on this
// site, or "" if it has none and the card links to its source on GitHub.
type ChapterCard struct {
	ChapterEntry
	Page string
}

// ChaptersPageData is the template data for /chapters.
type ChaptersPageData struct {
	Active   string
	Chapters []ChapterCard
}

// ChapterDrill is a drill as a chapter page shows it, with its prose escaped
// and each `backquoted` span set as code.
type ChapterDrill struct {
	drills.Drill
	QuestionHTML, AnswerHTML template.HTML
	Box                      CodeBox // Code, highlighted
}

// KeyIdeaView is a key idea as a chapter page shows it, with its text escaped
// and each `backquoted` span set as code. Drill and Change point into the
// page's own drills and changes, or are nil.
type KeyIdeaView struct {
	Section  string
	TextHTML template.HTML
	Drill    *ChapterDrill
	Change   *ModernChange
}

// ChapterProgramView is a repo program as a chapter page shows it.
type ChapterProgramView struct {
	ChapterProgram
	WhatHTML  template.HTML
	SourceURL string  // GitHub URL of Source
	Shell     CodeBox // Commands, one per line; zero when there are none
}

// ChapterPrompt is a suggested tutor question, linking to the tutor page with
// the chapter selected and the question filled in.
type ChapterPrompt struct {
	Label string
	Href  string
}

// ChapterLink points to one chapter page.
type ChapterLink struct {
	Number int
	Title  string
	Path   string
}

// ChapterPageData is the template data for a chapter page, /chapters/N.
type ChapterPageData struct {
	Active      string
	Number      int
	Title       string
	SummaryHTML template.HTML
	KeyIdeas    []KeyIdeaView
	Changes     []ModernChange // the chapter's changes since the book, in book order
	Drills      []ChapterDrill
	Programs    []ChapterProgramView
	Prompts     []ChapterPrompt
	AskHref     string        // the tutor page with this chapter selected
	Toolchain   string        // the Go that built and tested this binary, e.g. "go1.27.5"
	Pages       []ChapterLink // every chapter page, this one included
	SourceURL   string        // GitHub URL of the chapter's folder
	HasCommands bool          // some program lists commands to run
}

// AskPageData is the template data for /ask-page. PromptsJSON is the marshaled
// chapterPrompts map, injected into the page for the chapter-based suggestions.
type AskPageData struct {
	Active      string
	PromptsJSON template.JS
}

// ModernChange is one change as /modern shows it. The HTML fields hold the
// prose fields escaped, with each `backquoted` span set as code.
type ModernChange struct {
	modern.Change
	TitleHTML, BeforeHTML, NowHTML template.HTML
	Box                            CodeBox // Code, highlighted; zero when there is none
	ShellBox                       CodeBox // Shell; zero when there is none
}

// ModernChapter is one book chapter on /modern and the changes filed under it.
type ModernChapter struct {
	Number  int
	Title   string
	Source  string // GitHub URL of the file holding the chapter's examples
	Changes []ModernChange
}

// ModernRelease is one Go release in the by-release index on /modern.
type ModernRelease struct {
	Go      string
	Notes   string // URL of the release notes
	Changes []ModernChange
}

// ModernPageData is the template data for /modern.
type ModernPageData struct {
	Active    string
	BookGo    string // the Go release the book covers
	LatestGo  string // the newest Go release with a change on the page
	Releases  int    // number of releases after BookGo, up to LatestGo
	Count     int    // number of changes on the page
	Toolchain string // the Go that built and tested this binary, e.g. "go1.27.5"
	Chapters  []ModernChapter
	ByRelease []ModernRelease // newest release first
}

// TimeLayoutPageData is the template data for /time-layout.
type TimeLayoutPageData struct {
	Active    string
	Layout    string // the layout typed, or the default
	Value     string // a value to parse with the layout, or ""
	MaxRunes  int    // the longest layout or value accepted
	Message   string // why nothing is shown: refused input, or no layout
	Reference string // the sample time, in the order of the reference time
	Shown     bool   // the layout was explained

	SampleOut string  // the layout formatted at the sample time
	NowOut    string  // the layout formatted now, in UTC
	Code      string  // the layout as a Go string literal
	Named     string  // the time package constant equal to the layout, such as "time.RFC3339"
	FormatBox CodeBox // t.Format(Code), with Named in a comment
	ParseBox  CodeBox // time.Parse(Code, Value); zero when there is no value
	Pieces    []TimeLayoutPiece
	Hints     []template.HTML // notes on likely mistakes, with code set in <code>

	Parsed    string // what time.Parse returned, in the order of the reference time
	ParsedRFC string // the same time in RFC 3339
	ParseErr  string // time.Parse's error

	Groups     []TimeLayoutGroup // every token, by what it stands for
	Predefined []TimeLayoutNamed // the time package's layout constants
}

// TimeLayoutPiece is one part of a layout and what it prints for the sample
// time, with each space shown as ␣.
type TimeLayoutPiece struct {
	Text    string // as written in the layout
	Kind    string // what it stands for, or "" for text printed as it is
	Meaning string // how it is written
	Out     string // what it prints for the sample time
}

// TimeLayoutGroup lists the tokens that stand for one part of a time.
type TimeLayoutGroup struct {
	Kind   string
	Tokens []TimeLayoutToken
}

// TimeLayoutToken is one token and what it prints for the sample time.
type TimeLayoutToken struct {
	Text, Meaning, Out string
}

// TimeLayoutNamed is one of the time package's layout constants and what it
// prints for the sample time.
type TimeLayoutNamed struct {
	Name, Layout, Out string
}

// Template names and Page headings
const (
	// IndexPage entry point go HTML page
	IndexPage = "index.gohtml"
	// AboutPage shows about page
	AboutPage = "about.gohtml"
	// ChaptersPage lists all book chapters
	ChaptersPage = "chapters.gohtml"
	// ChapterPage shows one chapter: changes since the book, drills, programs
	ChapterPage = "chapter.gohtml"
	// AskPage shows the AI tutor chat UI
	AskPage = "ask.gohtml"
	// HomePage is the landing page
	HomePage = "home.gohtml"
	// DemosPage lists the interactive demos
	DemosPage = "demos.gohtml"
	// ModernPage lists what changed in Go since the book
	ModernPage = "modern.gohtml"
	// TimeLayoutPage formats, parses and explains Go time layouts
	TimeLayoutPage = "timelayout.gohtml"
	// LisMandelPage shows Lissajous and Mandelbrot images
	LisMandelPage = "lismandel.gohtml"
	// SurfacesPage shows computed SVG images
	SurfacesPage = "surfaces.gohtml"

	// LisImageHanding image page Headings
	LisImageHanding = "Lissajous Surface"
	// MandelImageHanding Page Headings
	MandelImageHanding = "Mandelbrot Fractal Color"
	// MandelBWImageHanding Page Headings
	MandelBWImageHanding = "Mandelbrot Fractal in Black and White"

	// EggSurfaceHeading for egg surface page
	EggSurfaceHeading = "An Egg Surface"
	// SincSurfaceHeading for sinc page
	SincSurfaceHeading = "A Sinc Function"
	// ValleySurfaceHeading for valley surface page
	ValleySurfaceHeading = "A Valley"
	// SquareSurfaceHeading for square surface page
	SquareSurfaceHeading = "Squares"
)

// String convert Active page name to a valid string compared in template
func (s Active) String() string {
	return string(s)
}

// String converts SVGSurfacePath to string
func (s SVGSurfacePath) String() string {
	return string(s)
}

// String converts ImagePath to string
func (s ImagePath) String() string {
	return string(s)
}
