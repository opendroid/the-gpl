# Chapter 8 — Goroutines and Channels

Examples from Chapter 8 of *The Go Programming Language*, covering the communicating
sequential processes (CSP) model: goroutines, channels, `select`, and cancellation.
The chapter's page on the site, [the-gpl.com/chapters/8](https://the-gpl.com/chapters/8),
has a summary, key ideas, drills and what changed in Go since the book.

## CLI Commands

```bash
# Services (start a server)
the-gpl service --sp=clock:9999     # TCP clock — broadcasts current time every second
the-gpl service --sp=reverb:9998    # TCP reverb — echoes back in SHOUT then fade
the-gpl service --sp=chat:9997      # TCP broadcast chat room
the-gpl service --sp=ftp:9996       # A toy command server (not real FTP)

# Clients (connect to a server)
the-gpl client --cp=clock:9999
the-gpl client --cp=reverb:9998
the-gpl client --cp=chat:9997       # run in two or more terminals to chat

# The client exits when the service closes the connection. Ctrl-D ends your
# input; the client still prints the replies on their way, then exits.

# Disk usage
the-gpl du --dir=$HOME              # concurrent recursive disk usage
the-gpl du --dir=. --v              # also prints a running total every second
```

## Services

### Clock Server / Client

```go
go chapter8.ClockServer(9999)  // sends "15:04:05\n" every second
chapter8.Client("localhost:9999", os.Stdin, os.Stdout) // prints received lines
```

Demonstrates: `net.Listen`, `Accept`, a goroutine per connection, and `time.Sleep` between writes.

### Reverb Server / Client

```go
go chapter8.ReverbServer(9998)
chapter8.Client("localhost:9998", os.Stdin, os.Stdout)
```

Echoes each line back three times, with a pause between them: in upper case, capitalised, then
in lower case. Each echo runs in its own goroutine, so echoes of lines sent quickly overlap. When the client's input ends,
`Client` closes only its sending side (Exercise 8.3), and the server waits for the
echoes still running before it closes the connection (Exercise 8.4).

### Chat Service

```go
go chapter8.ChatService(9997)
chapter8.Client("localhost:9997", os.Stdin, os.Stdout) // one per person
```

Multi-user broadcast chat. Each connection has a reader and a writer goroutine, and
one broadcaster goroutine relays messages to all of them through channels:

```go
var (
    entering = make(chan client)
    leaving  = make(chan client)
    messages = make(chan string)
)
```

Demonstrates: fan-in/fan-out channel patterns, `select`.

### FTP Server

```go
go chapter8.FTPServer(9996)
```

Not a real FTP server: it reads one command per line with
`bufio.Scanner` and answers `ls` (or `dir`), `pwd`, `help` and `bye` (or `close`).

## Concurrent Disk Usage (`DU`)

```go
size := chapter8.DU("/home/user", true) // prints the total, and with true a running total every second
```

Walks a directory tree with a goroutine for each directory. A counting semaphore lets at most
`chapter8.MaxGoRoutines` (512) of them read a directory at the same time, so the program stays
under the open-file limit. The walkers send file sizes down one channel; `DU` adds them up in a
`select` loop that also prints the running total when a ticker fires.

```
walkDir goroutines → sizes chan → DU's select loop (+ ticker)
```

## Web Search (`search/`)

```go
// HTTP handler — GET /search?q=goroutine&timeout=3s
site := template.Must(template.ParseGlob("public/templates/*.gohtml"))
if err := search.AddTemplate(site); err != nil {
	log.Fatal(err)
}
gw := clients.NewGateway(nil, nil, clients.NewWikiSearch())
http.HandleFunc("/search", search.Handler(gw, func() *template.Template { return site }))
```

Searches Wikipedia with a per-request deadline, carried by a `context` derived from the
request, so the call to Wikipedia stops when the timeout passes or the client hangs up. With no
`q` it shows a search form. It runs on the site at [the-gpl.com/search](https://the-gpl.com/search):
set the timeout to `1ms` to see the deadline cut a search off. A search that runs out of time
gets 504, any other failure 502, and the site limits how often each client can search.

The handler takes a `Searcher`, a one-method interface that `*clients.Gateway` satisfies, so
tests pass a fake. The page is `search/results.gohtml`, embedded in the binary with
`//go:embed` as `resultsTemplate`. `AddTemplate` parses it into the site's templates, because
it uses their `head`, `navflex` and `footer`.

### The Wikipedia client (`clients/wikisearch.go`)

```go
wiki := clients.NewWikiSearch()
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()
results, err := wiki.Search(ctx, "goroutine")
```

`Search` calls the MediaWiki action API (`list=search`) on English Wikipedia, which needs no key,
and returns up to 10 `WikiResult`s, each with a `Title` and the article's `URL`. It builds the
request with `http.NewRequestWithContext`, so the transport stops it, even mid-reply, when `ctx`
ends. It then returns `ctx`'s error, so the handler can tell a deadline (504) from a failure (502).

This follows the Go blog's [Go Concurrency Patterns: Context](https://go.dev/blog/context),
whose example called Google's AJAX search API. Google has shut that API down, so this calls
Wikipedia instead. The blog also passed the user's IP address to Google in a `context` value;
Wikipedia has no use for it, so this doesn't. For a request-scoped `context` value that is used,
see `withClient` in `serve/web/ratelimit.go`. The blog's `httpDo` ran the request in a goroutine
and `select`ed on its reply and on `ctx.Done()`, because in 2014 a request could not carry a
`context`. Since Go 1.7 it can, and the transport does that work itself.

## Running Tests

```bash
go test ./chapter8/...
go test -v ./chapter8/search/...
go test -v -run 'Wiki|Gateway_Search' ./clients/
```

## Go Features Demonstrated

- Goroutine lifecycle and `go` statement
- Unbuffered channels for synchronisation
- Buffered channels as semaphores (`make(chan struct{}, N)`)
- `select` to wait on several channels: sizes or the ticker in `DU`, arrivals, departures and messages in the chat broadcaster
- `context.Context` for cancellation and timeout propagation
- `net.Listener` / `net.Conn` for TCP servers
- `sync.WaitGroup` for goroutine fan-out
- Pipeline pattern: producer → channel → consumer
- Fan-out: the chat broadcaster copies each message to every client's channel
- Fan-in: many goroutines writing to one channel (the `DU` walkers, the chat clients)
- `MaxGoRoutines` constant as a concurrency knob (half of `MaxOpenFiles`, 1024)
