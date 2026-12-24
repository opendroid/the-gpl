# Plan: the-gpl.com as a modern-Go companion to the book

Decided 2026-12-21. This doc records what was decided and why, so later work keeps to the
same scope. Change it through a PR when a decision changes.

## Summary

- **Position:** a companion to *The Go Programming Language* (2015, Go 1.5), updated for
  modern Go. It is not a general Go portal: go.dev, the Go wiki, awesome-go and Golang Weekly
  already cover that, for free.
- **Verdict: VALIDATE.** Ship the `/modern` page first and check for demand, then build drills.
  On 2026-12-22 the user chose to build phase B without waiting for that check; the
  checkpoint still reads demand.
- **MVP:** about 36 h, which is about 12 weeks at 3 h/week (estimate).
- **Cost:** about $0/month for infrastructure. The tutor is the only variable cost, capped at
  500 model calls a day.

## Decisions

### Part 1: Market

| # | Decision | Why | Revisit when |
|---|---|---|---|
| 1 | Companion to the book, updated for modern Go | The free general portals are entrenched; the gap is "what changed since the book" | Search data shows demand elsewhere |
| 2 | Goal: reputation and community, no revenue target | The biggest Go-only ad channel (Golang Weekly, ~39k subscribers) tops out near $58k/yr | Traffic far exceeds plan |
| 3 | Link out instead of building: general resources, conference list, site directory, learning-site list | Maintenance burden with no edge (go.dev/wiki/Conferences, go.dev/learn, awesome-go) | — |
| 4 | Reshape: quizzes → idiom drills; utilities → Go-specific tools; "notes from Go leaders" → own annotated reading list (later) | Idioms and best practices are the top pain point in the 2025 Go Developer Survey; generic utilities are everywhere; quoting other people's writing risks copyright and implied endorsement | — |
| 5 | Keep the name the-gpl.com | Fits a companion to the book | Scope widens beyond the book |

### Part 2: UX

| # | Decision | Why | Revisit when |
|---|---|---|---|
| 6 | Upkeep budget of about 3 h/week; MVP = `/modern`, chapter pages for 5, 8 and 9, ~30 drills, time-layout tool. On 2026-12-22 the user widened chapter pages to all nine chapters (#129), so no `/chapters` card leaves the site; drills stay on 5, 8 and 9 until the checkpoint shows demand. On 2026-12-23 the user asked for drills on the other six chapters too, before the checkpoint: 10 each, one PR per chapter, each reviewed before it merges, chapter 1 first. On 2026-12-22 the user also asked for a digest: each chapter page opens with 5 to 7 "Key ideas" in our own words, tagged with book sections, never the book's text or section titles (#134) | Chapters 5, 8 and 9 changed most since the book | Upkeep budget changes |
| 7 | Web only; Go server-side templates; no single-page app, no mobile app | Discovery is through search; the job is read-and-try | — |
| 8 | No logins; drill progress kept in the browser (localStorage); built 2026-12-23 (#165) | No personal data to hold; nothing to sign up for | Users ask for progress sync |
| 9 | Correctness rule: CI runs every drill and the page shows the real output; explanations reviewed before commit; live tutor only for follow-ups, labeled AI | One wrong answer undercuts a "correct, modern Go" site | — |
| 10 | Bring people back through RSS and Go's twice-yearly releases; no email list | No list to maintain, no personal data | — |

### Part 3: Tech

| # | Decision | Why | Revisit when |
|---|---|---|---|
| 11 | Drills are static: each shows its checked output, with a copy button; no Run and no Playground links (changed 2026-12-23, #184; was: "Try it" opens the Go Playground) | Never run visitor code on our Cloud Run, and spare the Go project's Playground, as the only golang-dev reply to #154's request suggested. Running drills in the reader's browser instead costs too much: about 29 MB gzipped before a first run, about 340 MB of memory per compile, and 2 of 90 drills print something else (measured on Go 1.27.5, #184). #154, runs through our server, stays a draft | The Playground's operators agree to #154 on golang-dev, or Go in the browser gets much smaller |
| 12 | Analytics: Cloud Run logs, one drill-finished log line, Google Search Console; no cookies | Free, no consent banner | Need funnels |
| 13 | Content as files in the repo, compiled into the binary (`go:embed`); no CMS, no content database | Versioned, reviewed through PRs, fast | — |
| 14 | One Cloud Run service (`the-gpl-book`) | No new moving parts | — |
| 15 | Daily cap of 500 model calls (UTC day), counted in Firestore (`tutor_budget`) | Per-minute limits alone allowed ~28,800 calls/day (≈$164/day worst case on Haiku 4.5). Cloud Run runs up to 20 instances, so an in-memory count would multiply | Traffic needs more; see 16 |
| 16 | Tutor runs Haiku 5.5 at effort low, 4,096 max output tokens (#98) | Test on 10 cached questions (#96): about 5× cheaper per call than Haiku 4.5 ($0.71 vs $3.53 per 1,000 calls) at similar speed; effort medium cut off 4 of 10 answers. Not 10× because Haiku 5.5 counts the same prompt as 43% more tokens and wrote 1.6× longer answers | Answers get cut off, or a cheaper model ships |
| 17 | Per-client key = right-most `X-Forwarded-For` entry | Verified live: the domain mapping appends one real address and keeps what the client sent in front | A load balancer is added |
| 18 | Stay on the latest Go and module versions, and update often: weekly grouped Dependabot PRs for Go modules, GitHub Actions and the Docker base images (#112), on top of Dependabot security updates | The user's rule (2026-12-21). Small weekly updates are cheaper to review than rare large ones, and `go test` before every deploy catches breakage | Weekly PRs take too much of the 3 h/week |

## Deployment facts (checked 2026-12-21)

- Service `the-gpl-book`, region `us-central1`, deployed by Cloud Build on merge to `master`.
  `cloudbuild.yaml` in the repo only builds the image; the deploy step lives in the Cloud Build
  trigger.
- `autoscaling.knative.dev/maxScale: 20`, `containerConcurrency: 80`. There is no
  `cpu-throttling` annotation, which most likely means request-based billing.
- `the-gpl.com` is a Cloud Run domain mapping. There are 0 forwarding rules, so no load
  balancer cost. Risk: a Google forum thread describes domain mappings as preview; if they are
  retired, a load balancer costs about $18.25/month.

## Cost (monthly; computed; assumptions labeled)

| | Pre-launch | 1K daily visitors | 10K daily visitors |
|---|---|---|---|
| Cloud Run | $0 | $0 (0.24M req; 2M free) | ~$0.16 (2.4M req) |
| Firestore | $0 | $0 | $0 (~2K reads/day; 50K free) |
| Logging, Secret Manager | $0 | $0 | $0 (50 GiB logs free) |
| Claude tutor (Haiku 5.5) | ~$0 | ~$2 | cap binds at 500/day: ~$11, ≤ $32 |

Assumptions: 8 HTTP requests per visit; 10% of visitors ask 2 questions; half miss the cache.
A model call costs $0.00071 on average, measured on Haiku 5.5 in #96 (before the prompt asked
for shorter answers). Worst case per call is ~$0.0021: about 807 input tokens (566 estimated on
Haiku 4.5, times the measured 1.43 for Haiku 5.5) and 4,096 max output tokens, at $0.10/$0.50
per million tokens. On Haiku 4.5 these were ~$9/month at 1K visitors and ≤ $85 at the cap. At
10K daily visitors the cap would refuse some questions; the old worst-case spend ($2.84/day)
would now cover about 1,300 calls a day.

## Build order

| Phase | Work | Est. | Status |
|---|---|---|---|
| A | Daily cap in Firestore; right-most client IP | 3 h | Done (#95) |
| A | Haiku 5.5 test on cached questions | 1 h | Done (#96; 10 questions in the cache) |
| A | Switch the tutor to Haiku 5.5 | 1 h | Done (#98) |
| A | Search Console, generated sitemap, RSS | 1 h | Done (#100) |
| A | `/modern` page: book vs. now, by chapter and Go release | 6 h | Done (#104), live 2026-12-21; book section numbers checked against the book 2026-12-22 |
| — | **Checkpoint:** 3 weeks after `/modern` ships, check Search Console impressions and replies to one r/golang post. Continue only if people show up. | | Due about 2027-01-11. On 2026-12-22 the user chose to start the rest of phase B now, so it no longer gates phase B; it still reads demand, which informs phase C's launch posts and later work. The r/golang post went up 2026-12-22. Reddit's site-wide filter held it at first, but it was visible later that day (8.5K views, 31 upvotes and 2 comments in the user's screenshots), so its replies can be read at the checkpoint. An r/sideprojects post is drafted, with no date set |
| B | Drill harness in CI (each drill runs with its own `go.mod`, shown output must match) | 4 h | Done (#106), built before the checkpoint by choice on 2026-12-21; the two sample drills were reviewed 2026-12-22 |
| B | Chapter page template; chapters 5, 8, 9 | 6 h | Done (#117): `/chapters/5`, `/8`, `/9`; each shows 10 drills since #123 |
| B | Pages for chapters 1, 2, 3, 4, 6, 7 | 3 h | Done (#129): summary, `/modern` changes, programs with checked commands, demo links and tutor questions; no drills |
| B | 60 more drills: 10 each for chapters 1, 2, 3, 4, 6 and 7 (write + review) | 18 h | Done (#177), started 2026-12-23 at the user's ask, ahead of the checkpoint. The user reviewed and approved each chapter's, one PR each, on 2026-12-23 (Pacific): chapter 1 (#178), chapter 2 (#179), chapter 3 (#180), chapter 4 (#181), chapter 6 (#182) and chapter 7 (#183). Every chapter now has ten drills, 90 in all |
| B | Key ideas on every chapter page | 3 h | Done (#134): 7 points per chapter, 63 in all; the user approved the format on chapter 8 first |
| B | 30 drills (write + review) | 9 h | Done (#123): 10 each for chapters 5, 8 and 9; two compare with an older go line (`go 1.20`, `go 1.21`). The user reviewed all 30 on 2026-12-23: chapter 5 (#159), chapter 8 (#161) and chapter 9 (#163). The review corrected one answer, atomic-counter's, which had said a racy counter always comes out short |
| B | Time-layout tool | 3 h | Done (#155): `/time-layout` formats and parses a layout with Go's own `time` package and shows the pieces Go reads, checked against `time.Format` by a fuzz test; hints for common mistakes; every token and predefined layout |
| B | Home page revamp; Playground links | 2 h | Home page done (#152): numbers counted from the data, a Start here row, recent updates from the feed. Playground: dropped 2026-12-23; drills stay static (decision 11, #184). #154 (#151) stays a draft |
| C | Drill-finished log line; launch posts | 2 h | Log line done (#157): opening a drill's answer sends one beacon, logged as `drill: answer shown` with the drill and chapter, no IP or cookie. Launch posts drafted 2026-12-23 (Golang Weekly, and a Show HN for `/time-layout`), to post in mid-January after the checkpoint |

## Risks

- **Version-dependent drills:** the loop-variable drill needs its own `go.mod`. Verified on Go
  1.27.5: `go 1.21` prints `3 3 3`, `go 1.22` prints `0 1 2`. Every drill runs under the latest
  Go; a drill lists an older go line only when comparing with it is the point (#105).
- **Build time:** the Dockerfile runs `go test ./...`, so drill tests make image builds slower.
  Measured in #105 with 2 drills (3 runs of `go run`): 0.35 s with a warm build cache, 8.7 s with
  a cold one, which also compiles the standard-library packages the drills import. Measured again
  in #123 by timing `go test -count=1 ./drills` against master's 2 drills: 30 drills (32 runs)
  took 2.3 s against 0.7 s with a warm cache, and 15–17 s against 14–15 s with an empty one,
  which includes building the test binary.
- **Per-instance limits:** the per-minute limits live in each instance's memory (up to 20
  instances). The daily cap is the hard ceiling, and it lives in Firestore.
- **Copyright:** summaries and code in our own words; cite exercises by number; never paste the
  book's text.

## Sources

- [Go Developer Survey 2025](https://go.dev/blog/survey2025)
- [JetBrains: Go trends](https://blog.jetbrains.com/research/2025/04/is-golang-still-growing-go-language-popularity-trends-in-2024/)
- [Cooperpress media kit](https://cooperpress.com/mediakit)
- [Go wiki: Conferences](https://go.dev/wiki/Conferences)
- [Go brand guidelines](https://go.dev/brand)
- [Cloud Run pricing](https://cloud.google.com/run/pricing)
- [Firestore pricing](https://cloud.google.com/firestore/pricing)
- [Cloud Observability pricing](https://cloud.google.com/products/observability/pricing)
- [Cloud Load Balancing pricing](https://cloud.google.com/load-balancing/pricing)
- Claude model prices: Anthropic's published price list as of 2026-11-03
