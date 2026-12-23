# the-gpl — AI Assistant Context

Go learning repository: worked examples and exercises from
["The Go Programming Language"](https://www.gopl.io/) (Donovan & Kernighan).
Live at **https://the-gpl.com** (GCP Cloud Run).

## Module

```
github.com/opendroid/the-gpl   (Go 1.27.5)
```

The `go 1.27.5` line in go.mod is a security floor: earlier 1.27.x releases have
standard-library CVEs that this code reaches (net/http, html/template, crypto/tls,
encoding/json). CI reads its Go version from go.mod. The Dockerfile's `golang:1.27-alpine`
tag floats; if that image is older than 1.27.5, the go command either downloads
1.27.5 (`GOTOOLCHAIN=auto`) or refuses to build (`GOTOOLCHAIN=local`). Do not lower
this line.

## Repository Layout

```
chapter1/          Tutorial — Lissajous, HTTP fetch, maps/arrays/strings, goroutine channels,
│                  Dialogflow bot (chapter1/bot/), Speech-to-Text (chapter1/livecaption/)
chapter2/          Program structure — bit counting (bitsCount/), temperature conversion (tempConv/)
chapter3/          Basic types — Mandelbrot fractal, 3-D surfaces (sinc/egg/valley/square), string utils
chapter4/          Composite types — arrays, slices, maps, structs, JSON/XML, GitHub API client
chapter5/          Functions — HTML traversal, web crawler, topological sort, variadic, closures
chapter6/          Methods — IntSet bit-vector type, pointer vs value receivers
chapter7/          Interfaces — io.Writer counters, temperature flags as flag.Value, CLI
chapter8/          Goroutines & channels — clock/reverb/chat TCP services, concurrent du, web search with a deadline
chapter9/          Concurrency & shared variables — sync.Mutex/RWMutex banks, sync.Once, Memo cache
aitutor/           `tutor` CLI command for the Claude-powered Go tutor
cmd/               Cobra CLI root command and shared plumbing
serve/web/         HTTP handlers, HTML templates (webtpl.go), static file serving,
│                  tutor page data (tutordata.go)
clients/           External API clients — Anthropic, Dialogflow, Wikipedia search, the Go Playground, the Gateway
│                  that aggregates them, and the tutor answer cache (tutorcache.go, tutor.go)
modern/           /modern page data: what changed in Go since the book, with example tests
drills/           Idiom drills and the harness that runs each one under its own go.mod
timelayout/       /time-layout data: splits a Go time layout the way the time package reads it, and finds likely mistakes
mocks/             go.uber.org/mock generated mocks (`go generate ./clients`; mockgen is a go.mod tool)
tools/tutorcompare/ Offline tool: replays cached tutor questions on several models, writes an HTML report
tools/ogimage/     HTML sources of the link-preview images, and render.sh, which renders them with Chrome
public/            Static assets served at /public/css/ and /public/images/
```

## Build & Run

```bash
go build ./...          # build everything
go test ./...           # run all tests
go vet ./...            # static analysis
gofmt -l ./...          # list files needing formatting

# Full lint pass. GOTOOLCHAIN=local is required: golangci-lint refuses to run
# when the Go it was built with is older than the module's go directive, and
# `go run ...@latest` otherwise builds it with the toolchain golangci-lint's own
# go.mod names (currently 1.26.x) rather than this module's 1.27. A system
# golangci-lint built against an older Go fails the same way.
GOTOOLCHAIN=local go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest run ./...

the-gpl server --port=8080   # start web server, from the repo root
GPL_PATH=$HOME/src/the-gpl the-gpl server --port=8080   # or from anywhere
```

## Key Commands (CLI via cobra)

| Command | Package | What it does |
|---|---|---|
| `server` | `serve/web` | HTTP server on `--port` |
| `lissajous` | `chapter1/lissajous` | Generate Lissajous GIF |
| `dup` | `chapter1/dup` | Print lines that occur more than once, in files or stdin |
| `bits` | `chapter2/bitsCount` | Count 1-bits in hex input |
| `temp` / `degrees` | `chapter2/tempConv`, `chapter7` | Temperature unit conversion |
| `mas` | `chapter1/mas` | Maps, arrays, strings examples |
| `parse` | `chapter5` | HTML parse / crawl / pretty-print |
| `du` | `chapter8` | Concurrent disk usage |
| `service` / `client` | `chapter8` | TCP clock / reverb / chat |
| `bot` | `chapter1/bot` | Dialogflow conversational agent |
| `stt` | `chapter1/livecaption` | Google Speech-to-Text from RTP stream |
| `tutor` | `aitutor` | Ask the Claude-powered Go tutor (`--q`, `--chapter`) |

## Architecture

- **Single binary**: `main.go` wires cobra commands from all chapters + the web server.
- **Web server** (`serve/web/`): `Start()` in `web.go` parses the page templates from `public/templates/` (plus the search page, which is built into the binary) in the working directory, or from `$GPL_PATH` when it is set (`serve/web/sitedir.go` changes into that directory, so every relative path the server reads resolves there), then registers all `http.HandleFunc` entries defined in `handlers` map. If it finds no templates it exits with code 1 and prints how to run it from a clone or with `GPL_PATH`; templates are in `webtpl.go`. Nothing reads `public/` before `Start`, so the CLI's other commands run from any directory; `Test_commandsRunOutsideRepo` in `main_test.go` runs them from an empty one, and fails if a package `init` comes to need the repo's files again (#130); page-data types in `pagedata.go`; demo cards in `demodata.go`. The home page's data (`homepage.go`) is counted from the `/modern` changes, the drills, `chapterPages` and `feedItems`, so its numbers and its recent updates can't drift from the pages they describe (`Test_homePage`).
- **Sitemap and feed** (`serve/web/sitemap.go`, `feed.go`): `/sitemap.xml` and `/feed.xml` are built from Go data, not static files. `sitemapPaths` lists the pages search engines should index; `feedItems` is the site's update log for RSS, newest first. When a page ships, add it to `sitemapPaths` and add a `feedItems` entry. Tests fail if either names a path with no handler, or if `feedItems` is out of order. Date a new item with `feedTime`, at about the UTC time you commit it and later than every item already served: the feed's `Last-Modified` is the newest date, and a reader who already has that date gets 304 and never sees an item dated earlier. A time lets two items share a day without a date in the future. If an item's date is still in the future, `Last-Modified` and `lastBuildDate` fall back to the response time, as RFC 9110 requires. Leave the `feedDate` items as they are: a new date changes an item's guid, and readers would see it twice. `robots.txt` names the sitemap. The shared footer links `/feed.xml` on every page; `Test_footerFeedLink` checks each page in `sitemapPaths`. The request inspector (`/post`, `/index`) and the search demo (`/search`) send `X-Robots-Tag: noindex` rather than a robots `Disallow`, which would stop crawlers from seeing the noindex. the-gpl.com is verified in Search Console, and in Bing Webmaster Tools through `/BingSiteAuth.xml` (`public/BingSiteAuth.xml`, served unchanged; removing it ends the verification).
- **Page metadata and link previews** (`serve/web/pagemeta.go`, `public/templates/head.gohtml`): every page in `sitemapPaths`, and the Mandelbrot demos, call `{{template "head" (meta PATH TITLE DESCRIPTION [IMAGE])}}`. The `meta` template func builds a `PageMeta`, and the shared `head` template writes the page's `<title>`, meta description, canonical link, Open Graph tags (`og:title` is the title without the site's name, which `og:site_name` carries) and `twitter:card` (`summary_large_image`) from it, so a page can't have one without the others. A missing field or an unknown image fails the render. Pages that are not indexed (`/post`, `/index`, `/search`) call `head` with nothing and write their own title. `previewImages` lists the pictures: the site's own (`public/images/og/the-gpl.png`) and one for `/time-layout`, each 1200 × 630, rendered from `tools/ogimage/*.html` by `tools/ogimage/render.sh` (Chrome; `CHROME=` names another binary). Their text is checked by hand: the time-layout rows are `timelayout.Sample` formatted with each layout and the tool's own hint, as of Go 1.27.5. Re-render and read them when that text changes. `Test_pageMeta_pages` renders each page and checks one title, the description, the canonical URL (equal to `og:url` and the page's own URL), each tag once, and that the picture exists at the size the tags state. Chapter pages count their description (`ChapterPageData.Description`); the demo handlers take their path, so it isn't inferred.
- **Modern Go page** (`/modern`, `modern/`, `serve/web/modernpage.go`): what changed in Go since the book's Go 1.5, filed under the book's chapters. `modern/changes.go` holds the prose (`Change`, in book section order). The code shown is the source of real `Example`/`Test`/`Fuzz`/`Benchmark` functions in `modern/chNN_test.go`: `modern.go` embeds those files and extracts each declaration named in `Change.Decls`, and an example's `// Output:` becomes the output shown. So `go test` (CI, and the Dockerfile before every build) checks every example on the page. To add a change: write the example in the chapter's test file, add a `Change` naming it, and link `Notes` to an explicit `{#id}` anchor in that release's notes. `modern/modern_test.go` fails on an unused or unknown declaration, an example with no output, a chapter or section out of order, or a malformed field. Prose is our own words; never paste the book's text.
- **Drills** (`drills/`): idiom drills, each a short program with a question and an answer. `drills/data.go` holds the prose. `drills/testdata/<id>/main.go` is the program and `output.txt` its output under the latest Go, which is the toolchain running the tests. A drill whose point is older behavior lists those go lines in `Older`, with an `output-go1.N.txt` for each. The harness (`drills/drills_test.go`, part of `go test ./...`) runs every drill in a temporary module whose `go.mod` names the version, with `GOTOOLCHAIN=local` and `GOWORK=off`, and fails if the output differs from the file. `go test ./drills -update` rewrites the outputs; read them before committing. `drills.Load` returns the embedded programs and outputs, so a page shows exactly what was checked. A Go upgrade needs no data change: the harness reruns every drill and flags any whose output changed. The files sit under `testdata` so build, vet and lint skip code that is only right under an old go line. Chapter pages show each chapter's drills, with the checked outputs and the answer behind a "Show the answer" reveal. Opening an answer reports the drill once per page view, the plan's one drill-finished log line: the page sends `navigator.sendBeacon` to `POST /drill/done?id=<id>` (`serve/web/drilldone.go`), which checks `sameOrigin` (`serve/web/origin.go`), that the id is a drill, and a per-client and per-instance limit, then logs `drill: answer shown` with `drill` and `chapter` (no IP, no cookie) and answers 204; anything refused is not logged. Count them in Logs Explorer with `jsonPayload.msg="drill: answer shown"`, grouped by `jsonPayload.drill` or `jsonPayload.chapter`. Opening an answer also marks the drill done in the browser's `localStorage` (key `gpl-drills-done`, a JSON object of drill ids; nothing is sent to the server): each done drill shows a "done" badge, and the drills section shows how many of the chapter's drills are done, with a button that clears them (plan decision 8, #165). Where JavaScript or storage is unavailable, that line stays hidden; corrupt stored data counts as none done. `Test_drillProgress_page` checks the markup; the behavior was checked in a browser.
- **Code boxes** (`serve/web/highlight.go`, `public/templates/code.gohtml`, styles in `main.css`): all code shown in a box goes through the `codebox` template, which adds a label and a copy button. Drill programs, `/modern` examples and `/time-layout`'s `t.Format` and `time.Parse` lines come from `newCodeBox` (label "go"), which highlights them on the server with `go/scanner` (`highlightGo`; no script or library). Program commands on chapter pages and `/modern`'s shell lines come from `newShellBox` (label "shell"), escaped but not highlighted. The button copies the code's text, which is the source exactly: highlighting only adds `<span class="hl-?">` around escaped tokens, and `Test_highlightGo_roundTrip` and `Test_newShellBox` check every drill, example and command. It stays hidden until the `copycode` script finds the Clipboard API; a page with boxes includes `{{template "copycode"}}`. A first line over 18 columns (`codeBesideMax`, less the extra width of a longer label) puts the label in a strip above the code rather than beside it, so it never covers code on a 320-pixel phone; every drill starts with `package main`. The box's `pre` keeps the class `mc-code`, which the drill scripts look for. The colors (`.hl-*`) all meet WCAG AA on the light box; recheck contrast if you change one. The highlighting is lexical: it can't tell a local type from a variable, and colors `math.MaxInt64` like a type. Two dark blocks remain: the tutor's answers on `/ask-page` and the request inspector's header dump.
- **Chapter pages** (`/chapters/1` to `/chapters/9`; `serve/web/chapterpage.go`, `public/templates/chapter.gohtml`): every chapter in `bookChapters` has one, so no `/chapters` card leaves the site (`Test_chapterCards`). `chapterPages` holds each page's summary (our own words, never the book's), its `KeyIdeas` (5 to 7 of the chapter's main points, each tagged with the book section it comes from and optionally linked to a drill and a `/modern` change on the same page; never the book's text or its section titles; `Test_chapterPages_keyIdeas` checks count, chapter, book order, length and links) and the repo's programs for that chapter, with exercises by number, commands to run them, and `Demo`, a page on this site that shows the program running. An exercise badge must be from the page's own chapter; cite another chapter's exercise in the prose. Leave out a program whose code is known to be wrong until it is fixed. The page adds the chapter's `/modern` changes, its drills and its tutor questions. The questions link to `/ask-page?chapter=N&q=...`, which only fills in the form, so crawlers following them make no model calls. Run every command you list before adding it, and write long flags with two dashes: cobra reads `-sp=...` as the shorthands `-s` and `-p`. To add a chapter page, add a `chapterPage`: the route, the `/chapters` card link and the tests follow from it, but add its path to `sitemapPaths` and a `feedItems` entry by hand.
- **Search demo** (`/search`; `chapter8/search`, `clients/wikisearch.go`): the Go blog's context example. `search.Handler` gives each search a deadline from the `timeout` parameter and runs it through a `Searcher`, an interface `*clients.Gateway` satisfies; with no `q` it shows a form. `Gateway.Search` calls the client from `clients.NewWikiSearch()`, which searches English Wikipedia through the MediaWiki action API (`list=search`, no key) with `http.NewRequestWithContext`, so the deadline stops the request. The page is `chapter8/search/results.gohtml`, embedded as `resultsTemplate`; `loadTemplates` adds it to the site templates with `search.AddTemplate`, so it uses `head`, `navflex` (Demos highlighted) and `footer`. `/demos` has a card for it. A search that times out gets 504, any other failure 502 (the error is logged, not shown). Requests send `User-Agent: the-gpl/1.0 (https://the-gpl.com)`, because Wikimedia's User-Agent policy asks clients to identify themselves. `limitSearches` (`serve/web/ratelimit.go`) limits searches per client and per instance with the same `callLimiter` as `/ask`; only requests with a query count. Queries over 300 characters are refused before any call. Tests pass a fake `Searcher`, use `MockWikiSearcher`, or point the client at a local server, so none reach Wikipedia. It replaced Google's AJAX search API, which Google shut down (#143), and became a page of the site in #149.
- **Drill runs** (`/play/run`; `serve/web/playrun.go`, `clients/playground.go`): each drill on a chapter page has Run, Edit and Reset; drills that compare Go versions add a picker. Edit shows the program as plain text, since the server's colors can't follow edits; Reset puts back the highlighted code. The page posts the program, as the reader left it, to `/play/run`, and the server sends it to the Go Playground's `/compile` through `siteGateway` (the same `Gateway` as `/search`, built in `web.go`) with the site's User-Agent. The program runs on the Playground, never on Cloud Run. A browser can't set its User-Agent, and the Playground's About text asks other sites for one and for a word with the Go team on golang-dev first; that is why the call goes through our server (#151). `clients.PlaySource` adds a `go.mod` in the Playground's txtar form when the reader picks an older go line; with none, the Playground's own Go and `go.mod` apply. The handler takes only same-origin JSON posts (`sameOrigin`, `serve/web/origin.go`: `Origin` must name the request's host), programs up to `clients.PlayMaxBytes` (16 KB), and go lines a drill lists in `Older`. Results are cached per instance (512 entries; a Playground timeout is not cached), and only calls that reach the Playground count against the limits: per client and per instance with `callLimiter`, and `dailyPlayRuns` (1,000) per UTC day across all instances in Firestore collection `play_budget` (`clients.NewPlayBudget`, the tutor's budget code with its own collection). Unlike the tutor's budget, it never falls back to memory once `GOOGLE_CLOUD_PROJECT` is set: if Firestore can't count a run (within `playBudgetTimeout`, 5 s), the run is refused with 503, because 20 instances each counting 1,000 would send the Playground up to 20,000 runs a day (the user's decision, 2026-12-23). Over a limit, runs get 429 with `Retry-After`; a Playground timeout 504, any other failure 502 (logged, not shown). Without JavaScript the controls stay hidden. Tests use a fake `Runner`, `MockGoPlayground` or a local server, so none reach the Playground.
- **Time layout tool** (`/time-layout`; `timelayout/`, `serve/web/timelayoutpage.go`, `public/templates/timelayout.gohtml`): a GET form with a layout and an optional value. It shows what the layout prints for `timelayout.Sample` (a time that differs from the reference time in every field) and for now in UTC, the pieces Go reads from it, hints, and `time.Parse` of the value; below that, every token and every predefined layout, each linking back with `?layout=`. `timelayout.Split` follows the rules of the time package's unexported `nextStdChunk`; `FuzzSplit` checks that the pieces, formatted one by one, print exactly what `time.Format` prints for the whole layout. `go test` runs it on its seeds (every predefined layout and a list of tricky ones), so a Go release that reads one of those differently fails CI; `go test ./timelayout -run '^$' -fuzz FuzzSplit` searches further (2.4 million layouts in a minute, none differed, on Go 1.27.5). `Hints` reports only what it finds in the pieces: letters other languages use (`YYYY`, `MM`, `AM`), a lone `Z`, digits outside the reference time, a part used more than once, and a 12- or 24-hour clock that disagrees with `PM`. Layouts and values over `timelayout.MaxRunes` (100) characters, or not UTF-8, get 400. A URL with a query gets `X-Robots-Tag: noindex`, and the page names `/time-layout` as canonical. `/demos` has a card for it, and the footer links it.
- **Theme**: `public/css/redesign/` is the only theme (light, JetBrains Mono + Helvetica), linked from `head.gohtml`. The previous dark theme (`public/css/initial/`) was removed; recover it from git history if ever needed.
- **Cloud Run**: service `the-gpl-book` in `us-central1`, built from `Dockerfile` and deployed by a Cloud Build trigger on merge to `master` (`cloudbuild.yaml` only builds the image). It scales to **up to 20 instances** (`maxScale: 20`, concurrency 80, checked 2026-12-21), so in-memory state such as the `/ask` rate limiters is per instance. State shared across instances lives in Firestore: the tutor answer cache and the daily model-call budget (see below). `the-gpl.com` is a Cloud Run domain mapping, with no load balancer.
- **Dependency updates**: `.github/dependabot.yml` opens one grouped PR a week (Monday 06:00 Pacific) each for Go modules, GitHub Actions and the Dockerfile's base images. Dependabot security updates are on in the repo settings. These PRs come without an issue; merge them once CI and the Cloud Build check pass, after reading the changelog of anything the tutor depends on (`anthropic-sdk-go`, the `cloud.google.com/go` modules). Dependabot may not raise the `go` line for a new Go release; do that in its own PR, and never lower it.
- **Product plan**: `docs/plan/companion-site.md` records the 2026-12-21 decisions (scope, MVP, costs, build order). Keep new site work within it, or change the plan through a PR.
- **External APIs**: Dialogflow and Speech-to-Text require `GOOGLE_APPLICATION_CREDENTIALS` to point to a GCP service-account JSON file. Never commit credentials.

## AI Tutor

The tutor answers Go questions via Claude, at `/ask-page` (UI, which calls `/ask`) and
`the-gpl tutor` (CLI). Both callers share one cache and one caching implementation, so
a question answered on the site is free from the CLI and vice versa.

```
askHandler (serve/web/web.go)  ─┐
                                ├─► clients.CachingAsker ─► clients.TutorCache
tutor CLI (aitutor/cli.go)     ─┘         │                  (Firestore | memory)
                                          └─► [limitedAsker, web only] ─► clients.LazyGateway ─► Gateway.Ask ─► Claude
```

- **`clients.CachingAsker`** (`clients/tutor.go`) is the only place caching happens.
  It wraps any `Asker` — an interface `*Gateway` already satisfies, so `Gateway`
  itself knows nothing about caching. `Ask` returns `(answer, cached, error)`.
- **Cache key** is `sha256(chapter + "\n" + normalized question)`, where the question
  is lower-cased with whitespace collapsed. The **chapter id** ("8", or "" for none)
  scopes the key; the **chapter context** prose sent to the model is deliberately
  *not* in the key, so reworded descriptions do not invalidate entries. Matching is
  exact by design — near-duplicate questions miss.
- **`clients.LazyGateway`** defers creating the Anthropic client until a cache miss
  actually needs it, so cache hits are served even when the API key is unavailable.
  Do not hoist client creation above the cache lookup.
- **Backends** (`clients/tutorcache.go`): Firestore (collection `tutor_cache`) when
  `GOOGLE_CLOUD_PROJECT` is set and reachable, otherwise an in-memory map that lives
  only as long as the process. `NewTutorCache` **probes** the database before
  reporting `firestore`, because `firestore.NewClient` never contacts the server and
  would otherwise report success against a project with no database at all.
- **Limits on `/ask`** (`serve/web/ratelimit.go`): questions over 500 characters and
  chapters not in `bookChapters` get 400. Model calls only (cache misses) are limited.
  `limitedAsker` is an `Asker` decorator between `CachingAsker` and the gateway, so cache hits
  are never limited and the `Asker` seam is unchanged. The CLI is not limited.
  - **Per minute, per instance:** per client (burst 5, then 1 per 12 s) and per instance
    (burst 20, then 1 per 3 s). A refusal gets 429 with `Retry-After: 60`.
  - **Per day, across all instances:** `dailyModelCalls` (500) per UTC day, counted in Firestore
    collection `tutor_budget` (one doc per day, updated in a transaction) by
    `clients.NewDailyBudget`. This is the hard ceiling on spend. Once it is spent, misses get 429
    with `Retry-After` set to the seconds until 00:00 UTC. If Firestore fails, the count falls
    back to memory for that call.
  - **Client key** is the **right-most** `X-Forwarded-For` entry. On the domain mapping,
    Google appends exactly one entry (the real address) after whatever the client sent
    (verified live 2026-12-21 via `/post`). A load balancer in front would break this.
- **Errors**: `/ask` logs the full error but returns only a generic message to the browser.
- **Cache failures are never fatal**: a failed `Get` is treated as a miss, a failed
  `Put` is logged and the answer still returned.
- **Chapter data** (`serve/web/tutordata.go`): `bookChapters` is the single source of
  truth for the nine chapters, used by both `/chapters` and the tutor's chapter
  context. `chapterPrompts` drives the suggestion chips, marshalled into the page as
  `AskPageData.PromptsJSON`.
- **Model** (`clients/anthropic.go`): `TutorMessageParams` is the one place the request is
  built: `TutorModel` (Haiku 5.5) with adaptive thinking at `TutorEffort` (low), capped at
  `TutorMaxTokens` (4096, thinking included). It replaced Haiku 4.5 after the comparison in
  #96 (#98): about 5x cheaper per call at similar speed; effort medium cut off 4 of 10 answers.
  - `AnswerText` joins the text blocks. With thinking on, the first block is a thinking
    block, so never read `Content[0]` alone.
  - A `refusal` stop is an error. A `max_tokens` stop returns the partial answer with a
    note plus `ErrTruncated`; `CachingAsker` returns it but never caches it.
  - Haiku 5.5 rejects non-default `temperature`/`top_p`/`top_k`; Haiku 4.5 rejects `effort`.
  - `prompt.md` asks for about 400–500 words, because Haiku 5.5's answers ran 1.6x longer
    than Haiku 4.5's, which drives both cost and cut-offs.
- **Model comparison** (`tools/tutorcompare`): replays the newest `tutor_cache` questions
  on production (`TutorMessageParams`) and on Haiku 4.5 as it ran before #98, and writes
  answers, stop reasons, tokens, latency and cost side by side to `tutor-compare.html`.
  It sends exactly what the site sends, through `clients.TutorSystemPrompt`,
  `clients.TutorUserContent` and `web.ChapterContext`. Run it before changing the model,
  effort, `TutorMaxTokens` or `prompt.md`, from the repo root with your own key:
  `env -u GOOGLE_APPLICATION_CREDENTIALS go run ./tools/tutorcompare --n 20`. A model with
  no entry in its `listPrices` fails its tests.

### Local development: the ADC gotcha

`GOOGLE_APPLICATION_CREDENTIALS` is exported locally so the Dialogflow bot and
Speech-to-Text work, but it also selects the Application Default Credentials used
by *every* Google client in the process — including the tutor's Firestore and
Secret Manager clients. If that service account lacks `roles/datastore.user` and
`roles/secretmanager.secretAccessor` (the Dialogflow/STT account has no reason to
hold either), the tutor quietly degrades to the in-process cache and the
`ANTHROPIC_API_KEY` environment variable. Answers stay correct, so the only
symptom is that every local run misses the cache and pays for an API call.

The signature is two WARN lines at startup:

```
"tutor cache: firestore unreachable, falling back to memory"  err=...PermissionDenied
"anthropic key: Secret Manager read failed, trying environment"  err=...denied
```

Either grant that service account the two roles, or bypass the key file so ADC
falls back to user credentials:

```bash
env -u GOOGLE_APPLICATION_CREDENTIALS GOOGLE_CLOUD_PROJECT=the-gpl \
  go run . tutor --chapter 4 --q "What is a nil map?"
```

### Diagnosing the tutor from logs

Both external dependencies report which source they resolved to, so a misconfiguration
is visible while the site still works rather than only when a fallback is removed:

| Log message | Meaning |
|---|---|
| `askHandler: tutor cache initialised` + `backend=firestore` | Probed and writable — answers persist |
| ...same with `backend=memory` | No/unreachable Firestore; cache is per-process only |
| `tutor cache: hit` | Served without a model call |
| `anthropic: answered` + `model`, `stop`, `in`, `out`, `thinking` | One model call and its token counts, for cost per call |
| `tutor: answer cut off, returned but not cached` | An answer hit `TutorMaxTokens`; shown with a note, not cached |
| `askHandler: tutor budget initialised` + `backend=firestore` | Daily cap counted across all instances |
| ...same with `backend=memory` | Daily cap counted per instance only (no/unreachable Firestore) |
| `askHandler: model call rate-limited` | A miss was refused with 429 (per-client or per-instance limit) |
| `askHandler: daily model-call cap reached` | Today's budget is spent; misses get 429 until 00:00 UTC |
| `tutor budget: primary failed, using in-memory budget` | A Firestore budget transaction failed for that call |
| `playRun: ran` + `go`, `bytes`, `built`, `status`, `ms` | One drill run on the Go Playground |
| `playRun: cache hit` | A drill run served from the instance's cache, without a Playground call |
| `playRun: budget initialised` + `backend` | Where drill runs are counted: `firestore` (`play_budget`); `firestore-unreachable` or `unavailable` (runs refused until Firestore answers, or until restart); `memory` (no project set, as in local runs) |
| `playRun: budget unreachable, run refused` | Firestore could not count a drill run, so it got 503 and never reached the Playground |
| `playRun: rate-limited` / `playRun: daily cap reached` | A run was refused with 429 |
| `playRun: playground error` / `playRun: playground timed out` | The Playground failed (502) or was too slow (504) |
| `anthropic key: read from Secret Manager` | Key came from `ANTHROPIC_API_KEY` secret |
| `anthropic key: read from environment` | Secret Manager unavailable; env fallback in use |

Firestore needs `roles/datastore.user` and Secret Manager `roles/secretmanager.secretAccessor`
on the Cloud Run runtime service account.

## Environment Variables

| Variable | Required for |
|---|---|
| `GOOGLE_APPLICATION_CREDENTIALS` | Dialogflow bot, Speech-to-Text |
| `ANTHROPIC_API_KEY` | AI tutor — local dev, and the fallback if Secret Manager is unavailable |
| `GPL_PATH` | `the-gpl server` started outside the repo root: the root of a clone, the directory that holds `public/`. Unset on Cloud Run, which starts the server in the image root |
| `GOOGLE_CLOUD_PROJECT` | AI tutor — when set, the key is read from Secret Manager and the answer cache uses Firestore. Set automatically on Cloud Run |

## Coding Conventions

- Standard Go: `gofmt`-formatted, GoDoc comments on all exported symbols.
- Errors wrapped with `%w` (not string concatenation).
- Structured logging via `log/slog` (initialized in `main.go`); do not add new `log.Printf` calls.
- Tests use `github.com/stretchr/testify`; mocks via `go.uber.org/mock` (regenerate with `go generate ./clients`, which runs `go tool mockgen`).
- Exercise functions named with chapter+number prefix, e.g. `E51FindLinks` = Exercise 5.1.

## Do NOT Change

- `GOOGLE_APPLICATION_CREDENTIALS` handling — credentials must stay out of source.
- The cobra command wiring in `main.go` — add new commands there following the existing pattern.
- `public/` static assets — images are referenced by the HTML templates; paths are hardcoded.
- The tutor cache-key inputs (`TutorCacheKey`) — changing normalization or what the key
  covers invalidates every cached answer in Firestore.
- The `Asker` seam between `CachingAsker` and `Gateway` — folding the cache into
  `Gateway` was considered and rejected; it would key on chapter prose instead of the
  chapter id and force a cache-hit flag onto the Dialogflow side of `Gateway`.
- The `GOTOOLCHAIN=local` prefix on the lint command — without it golangci-lint is
  built with its own go.mod's older toolchain and refuses to lint this module.
  The CI lint step sets the same variable for the same reason.
