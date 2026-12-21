# Plan: the-gpl.com as a modern-Go companion to the book

Decided 2026-12-21. This doc records what was decided and why, so later work keeps to the
same scope. Change it through a PR when a decision changes.

## Summary

- **Position:** a companion to *The Go Programming Language* (2015, Go 1.5), updated for
  modern Go. It is not a general Go portal: go.dev, the Go wiki, awesome-go and Golang Weekly
  already cover that, for free.
- **Verdict: VALIDATE.** Ship the `/modern` page first and check for demand, then build drills.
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
| 6 | Upkeep budget of about 3 h/week; MVP = `/modern`, chapter pages for 5, 8 and 9, ~30 drills, time-layout tool | Chapters 5, 8 and 9 changed most since the book | Upkeep budget changes |
| 7 | Web only; Go server-side templates; no single-page app, no mobile app | Discovery is through search; the job is read-and-try | — |
| 8 | No logins; drill progress kept in the browser (localStorage) | No personal data to hold; nothing to sign up for | Users ask for progress sync |
| 9 | Correctness rule: CI runs every drill and the page shows the real output; explanations reviewed before commit; live tutor only for follow-ups, labeled AI | One wrong answer undercuts a "correct, modern Go" site | — |
| 10 | Bring people back through RSS and Go's twice-yearly releases; no email list | No list to maintain, no personal data | — |

### Part 3: Tech

| # | Decision | Why | Revisit when |
|---|---|---|---|
| 11 | "Try it" opens the Go Playground | Never run visitor code on our Cloud Run | — |
| 12 | Analytics: Cloud Run logs, one drill-finished log line, Google Search Console; no cookies | Free, no consent banner | Need funnels |
| 13 | Content as files in the repo, compiled into the binary (`go:embed`); no CMS, no content database | Versioned, reviewed through PRs, fast | — |
| 14 | One Cloud Run service (`the-gpl-book`) | No new moving parts | — |
| 15 | Daily cap of 500 model calls (UTC day), counted in Firestore (`tutor_budget`) | Per-minute limits alone allowed ~28,800 calls/day (≈$164/day worst case on Haiku 4.5). Cloud Run runs up to 20 instances, so an in-memory count would multiply | Traffic needs more; see 16 |
| 16 | Stay on Haiku 4.5 until Haiku 5.5 passes a test on 20 real questions | Haiku 5.5 is ~10× cheaper per token, but it thinks by default and thinking counts against the current 1,024-token output limit, so answers could be cut off | After the test |
| 17 | Per-client key = right-most `X-Forwarded-For` entry | Verified live: the domain mapping appends one real address and keeps what the client sent in front | A load balancer is added |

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
| Claude tutor (Haiku 4.5) | ~$0 | ~$9 | cap binds at 500/day: ≤ $85 |

Assumptions: 8 HTTP requests per visit; 10% of visitors ask 2 questions; half miss the cache;
500 output tokens on average. Worst case per model call is ~$0.0057, from an estimated ~566
input tokens (not counted with the API) and 1,024 max output tokens, at $1/$5 per million
tokens. At 10K daily visitors the cap would refuse some questions; Haiku 5.5 (decision 16)
would allow a higher cap for about the same spend.

## Build order

| Phase | Work | Est. | Status |
|---|---|---|---|
| A | Daily cap in Firestore; right-most client IP | 3 h | This PR |
| A | Haiku 5.5 test on 20 cached questions | | Needs API key and an OK to spend (cents) |
| A | `/modern` page: book vs. now, by chapter and Go release | 6 h | Next |
| A | Search Console, generated sitemap, RSS | 1 h | Next |
| — | **Checkpoint:** 3 weeks after `/modern` ships, check Search Console impressions and replies to one r/golang post. Continue only if people show up. | | |
| B | Drill harness in CI (each drill runs with its own `go.mod`, shown output must match) | 4 h | |
| B | Chapter page template; chapters 5, 8, 9 | 6 h | |
| B | 30 drills (write + review) | 9 h | |
| B | Time-layout tool | 3 h | |
| B | Home page revamp; Playground links | 2 h | |
| C | Drill-finished log line; launch posts | 2 h | |

## Risks

- **Playground links:** creating them from code uses an undocumented `/share` endpoint that has
  broken before ([golang/go#65081](https://golang.org/issue/65081)). Fallback: click Share by hand
  and store the ID in the drill file.
- **Version-dependent drills:** the loop-variable drill needs its own `go.mod`. Verified on Go
  1.27.5: `go 1.21` prints `3 3 3`, `go 1.22` prints `0 1 2`.
- **Build time:** the Dockerfile runs `go test ./...`, so drill tests make image builds slower.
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
