package drills

// drills lists every drill, in chapter order. Each needs testdata/<id>/main.go,
// testdata/<id>/output.txt for the latest Go, and one
// testdata/<id>/output-go<v>.txt per version in Older. Run
// `go test ./drills -update` to write the output files, then read them.
var drills = []Drill{
	{
		ID: "error-is", Chapter: 5,
		Title:    "Comparing a wrapped error",
		Question: "`find` wraps `ErrNotFound` with `%w`. What do the three lines print?",
		Answer:   "`false`, then `true`, then `find 42: not found`. Wrapping makes a new error value, so `==` no longer matches the sentinel. `errors.Is` follows the chain that `%w` builds and finds it there. The message keeps both parts. This has worked since Go 1.13.",
	},
	{
		ID: "errors-join", Chapter: 5,
		Title:    "Joining errors",
		Question: "`check` finds two problems with the password `gopher` and joins them. What do the three lines print?",
		Answer:   "`true`, then `\"shorter than 8\\nno digit\"`, then `true`. `errors.Join` (Go 1.20) wraps every non-nil error it is given, and `errors.Is` checks each of them, so it finds `ErrNoDigit` even though it came second. The joined message puts each error on its own line. Given no errors, or only nil ones, `Join` returns nil, so a good password gets a nil error and the caller's `err != nil` check still works.",
	},
	{
		ID: "errors-as", Chapter: 5,
		Title:    "Getting details out of a wrapped error",
		Question: "Opening a missing file fails, and the error is wrapped with `%w`. What do the three lines print?",
		Answer:   "`open /no/such/dir/config.json`, then `true`, then `false`. `errors.As` walks the chain that `%w` built, finds the `*fs.PathError` inside and points `pathErr` at it, so its fields can be read. `errors.Is` walks the same chain: the path error holds `syscall.ENOENT`, which matches `fs.ErrNotExist`. `os.IsNotExist` predates wrapping: it knows the `os` package's own error types but not `%w`, so it misses this one. Use `errors.Is(err, fs.ErrNotExist)` instead.",
	},
	{
		ID: "loop-variables", Chapter: 5, Older: []string{"1.21"},
		Title:    "Closures in a loop",
		Question: "The loop saves a function on each of its three passes, and then the program calls them all. What does it print when go.mod says `go 1.21`, and under the latest Go?",
		Answer:   "With `go 1.21` it prints `[3 3 3]`: the loop has one `i`, every closure shares it, and by the time they run it holds 3. From `go 1.22` on it prints `[0 1 2]`: each pass gets a new `i`, so each closure keeps its own. The go line decides, not the toolchain: a new toolchain still builds a `go 1.21` module the old way.",
	},
	{
		ID: "range-func-break", Chapter: 5,
		Title:    "Stopping an iterator early",
		Question: "`count` is an iterator, and the loop breaks after it gets `1`. What does it print?",
		Answer:   "`yield 0`, `got 0`, `yield 1`, `got 1`, then `stopped early`, and never `ran to the end`. In a range-over-func loop (Go 1.23), the loop body becomes the `yield` function: each call to `yield` runs the body once. When the body breaks, `yield` returns false, and the iterator must stop calling it, as `count` does by returning. An iterator that ignored the false and called `yield` again would make the program panic.",
	},
	{
		ID: "variadic-shared", Chapter: 5,
		Title:    "Passing a slice to a variadic function",
		Question: "`zeroFirst` sets its first argument to zero. What do the two lines print?",
		Answer:   "`[0 2 3]`, then `1 2`. Called with `s...`, the function gets `s` itself as `nums`: the same backing array, not a copy, so the write shows up in `s`. Called with separate values, Go builds a new slice to hold them, and `a` and `b` are copied into it, so they don't change.",
	},
	{
		ID: "defer-arguments", Chapter: 5,
		Title:    "Deferred calls and their arguments",
		Question: "Two calls are deferred while `x` is 1, and then `x` becomes 2. What does it print, and in what order?",
		Answer:   "`main ends with x = 2`, then `deferred closure sees x = 2`, then `deferred call got x = 1`. Deferred calls run when the function returns, the last one deferred first, so the closure runs before the `Println` deferred above it. A deferred call's arguments are evaluated when the `defer` statement runs, so that `Println` got 1. The closure takes no arguments: it reads `x` when it runs, and by then `x` is 2.",
	},
	{
		ID: "named-result-defer", Chapter: 5,
		Title:    "A deferred function changes the result",
		Question: "Both functions return 21, and a deferred function then doubles `n`. What does it print?",
		Answer:   "`42 21`. In `named`, `return 21` sets the named result `n` to 21, then the deferred function doubles it, and the caller gets `n` as it is at the end: 42. In `unnamed`, `return n` copies 21 into the unnamed result before the deferred function runs; doubling the local `n` afterwards changes nothing the caller sees. Named results are how a deferred function changes what a function returns, as the drill \"Turning a panic into an error\" does.",
	},
	{
		ID: "recover-error", Chapter: 5,
		Title:    "Turning a panic into an error",
		Question: "Dividing by zero panics. What do the two lines print?",
		Answer:   "`3 <nil>`, then `0 divide 7 by 0: runtime error: integer divide by zero`. The deferred function runs as the panic unwinds `divide`: `recover` stops the panic and returns its value, and the function sets the named result `err`. `divide` then returns normally, and `q` is 0 because the division never finished. `recover` does this only when a deferred function calls it directly, in the goroutine that panicked.",
	},
	{
		ID: "panic-nil", Chapter: 5, Older: []string{"1.20"},
		Title:    "Recovering from panic(nil)",
		Question: "The first function returns normally; the second panics with `nil`. What does `try` print with `go 1.20` in go.mod, and under the latest Go?",
		Answer:   "With `go 1.20`, both lines say `recovered <nil> (<nil>)`: `recover` returns nil both when nothing panicked and for `panic(nil)`, so code that checks `recover() != nil` takes that panic for a normal return. Since Go 1.21, `panic(nil)` panics with a `*runtime.PanicNilError` instead, a runtime error, which the second line shows. The go line decides: a module that says `go 1.20` or older keeps the old behavior through the `panicnil` GODEBUG setting.",
	},
	{
		ID: "closed-channel", Chapter: 8,
		Title:    "Receiving from a closed channel",
		Question: "Two values go into a buffered channel, and then it is closed. What do the three lines print?",
		Answer:   "`2 3`, then `1 2 0`, then `0 false`. Closing a channel doesn't throw away what is buffered: `len` still counts two values, and the first two receives get them. After that, every receive returns at once with the zero value. The two-value form tells a real 0 from a closed, empty channel: `ok` is false.",
	},
	{
		ID: "close-panics", Chapter: 8,
		Title:    "What a closed channel allows",
		Question: "Each line tries one operation and recovers if it panics. What does it print?",
		Answer:   "`receive: <nil>`, because receiving from a closed channel just returns the zero value. The other three panic: `send on closed channel`, `close of closed channel` and `close of nil channel`. So only the sender closes a channel, once, when it has nothing more to send; a receiver that closed it could make the sender panic. Receivers learn that a channel is done from `ok`, or when a `range` loop over it ends.",
	},
	{
		ID: "pipeline", Chapter: 8,
		Title:    "A pipeline of channels",
		Question: "`count` feeds `square`, and `main` ranges over the result. What does it print, and what would happen if `square` never closed `out`?",
		Answer:   "`[0 1 4 9 16]`, in order: each stage is one goroutine passing values along unbuffered channels, so nothing overtakes. Each stage closes its output when its input runs out, so the `range` loops end one after another. If `square` didn't close `out`, the loop in `main` would wait forever after 16; with every goroutine blocked, the runtime would stop the program with `all goroutines are asleep - deadlock!`. The `<-chan int` types put the direction in the signature, so the compiler rejects a send on an input.",
	},
	{
		ID: "leaked-senders", Chapter: 8,
		Title:    "Goroutines that never finish",
		Question: "`first` asks three goroutines for a reply and returns the first one. How many goroutines are left a moment later, with a buffered channel and then with an unbuffered one?",
		Answer:   "1, then 3. With room for three replies, the two slower goroutines send into the buffer and exit, leaving only `main`. With an unbuffered channel, a send waits for a receiver, and `first` receives only once, so the two slower goroutines wait forever. They are leaked: they keep their memory, and nothing ends them while the program runs. A buffer as big as the number of senders prevents it, as does a context that tells them to give up.",
	},
	{
		ID: "waitgroup-go", Chapter: 8,
		Title:    "Waiting with WaitGroup.Go",
		Question: "Three goroutines each store one word's length, and they can finish in any order. What does it print?",
		Answer:   "`[2 6 9]`, every time. Each goroutine writes only its own element, so they don't race, and the results land in input order however the goroutines are scheduled. `wg.Go` (Go 1.25) adds to the counter, runs the function in a new goroutine and marks it done when the function returns, so a forgotten `Done` or a late `Add` can't happen. `Wait` returns once every goroutine has finished, and their writes are visible to `main` from then on. Since Go 1.22 each pass of the loop has its own `i` and `w`, so the closures need no copies.",
	},
	{
		ID: "select-default", Chapter: 8,
		Title:    "Dropping work when the queue is full",
		Question: "The queue holds two jobs. Four jobs arrive, and then the queue is drained. What does it print?",
		Answer:   "`queued 0`, `queued 1`, `dropped 2`, `dropped 3`, `ran 0`, `ran 1`. A `select` with a `default` case never blocks: if no other case can proceed right away, `default` runs. Once the buffer is full a send would block, so jobs 2 and 3 are dropped instead of making the producer wait. Ranging over the closed channel then receives what was queued, and stops.",
	},
	{
		ID: "nil-channel-select", Chapter: 8,
		Title:    "Turning off a select case",
		Question: "Two goroutines send 1, 2 and 10, 20, 30, then close their channels, and `main` merges them. What does it print?",
		Answer:   "`5 63`: five values that add up to 63. They arrive in whatever order the goroutines send them, which is why the program prints only the count and the sum. Once a channel is closed, its case would be ready forever, returning zeros. Setting the variable to nil switches the case off: a nil channel never sends or receives, so `select` never picks it. The loop ends when both are nil.",
	},
	{
		ID: "timer-reset", Chapter: 8,
		Title:    "Resetting a timer that already fired",
		Question: "The timer fires after a millisecond, while `main` sleeps. Then `main` resets it to an hour and checks its channel. What does it print?",
		Answer:   "`no tick`. Since Go 1.23 a timer's channel is unbuffered: the time is handed over only to a receiver that is waiting while the timer is due, and once `Reset` or `Stop` returns, no stale time arrives. Before that, the channel had a buffer of one: the expired timer left its time there, `Reset` didn't remove it, and this program printed `stale tick`, so code had to stop the timer and drain the channel before resetting it. Modules with an older go line kept the old behavior until Go 1.27 removed that setting; now every module gets the new one.",
	},
	{
		ID: "close-broadcast", Chapter: 8,
		Title:    "Closing a channel to stop every goroutine",
		Question: "Three goroutines wait on `stop`, and `main` closes it. What does it print, and what would happen if `main` sent one value on `stop` instead?",
		Answer:   "`[0 1 2]`: all three wake up. A send reaches one receiver, but a closed channel is ready for every receiver, at once and from then on, so closing is how to tell many goroutines to stop. They finish in any order, which is why the ids are sorted. With a single send, one goroutine would wake and the other two would wait forever; `wg.Wait` would never return, and the runtime would stop the program with a deadlock error. `context` cancellation works the same way: `ctx.Done()` is a channel that gets closed.",
	},
	{
		ID: "context-cause", Chapter: 8,
		Title:    "Why a context was cancelled",
		Question: "The context is cancelled twice, each time with a reason. What do the three lines print?",
		Answer:   "`context canceled`, then `disk full`, then `context canceled disk full`. `Err` only ever reports that the context was cancelled or that its deadline passed. `WithCancelCause` (Go 1.20) lets the code that cancels give a reason, and `context.Cause` returns it. Only the first cancel counts, so `too late` is ignored. A context made from a cancelled one is cancelled at once and reports the same cause.",
	},
	{
		ID: "check-then-act", Chapter: 9,
		Title:    "Check and act under one lock",
		Question: "Ten goroutines each try to withdraw 30 from an account that holds 100. What does it print?",
		Answer:   "`3 10`, every time: three withdrawals succeed and 10 is left. `Withdraw` checks the balance and takes the money while it holds the lock, so no other goroutine can act between the two steps. If each step locked on its own, say a `Balance` method and then a `Deposit(-30)`, two goroutines could both see 40 and both withdraw, leaving -20. Reading `acct.balance` without the lock is safe here only because it happens after `wg.Wait`.",
	},
	{
		ID: "atomic-counter", Chapter: 9,
		Title:    "Counting from many goroutines",
		Question: "Fifty goroutines each add 1 a thousand times. What does it print, and what if `hits` were a plain `int64` incremented with `hits++`?",
		Answer:   "`50000`. `Add` reads, adds and writes in one step that no other goroutine can split, so no increment is lost. On a plain integer, `hits++` is three steps: two goroutines can read the same value and both write back one more, losing an increment. The total can come out short, by a different amount from run to run, yet some runs still print 50000, so a right-looking total proves nothing. The race detector reports the race either way. The typed atomics from Go 1.19, such as `atomic.Int64`, can be used only through their methods, so no plain read or write slips in by accident.",
	},
	{
		ID: "mutex-value-receiver", Chapter: 9,
		Title:    "A method that locks a copy",
		Question: "`Inc` and `IncPtr` both lock, add one and unlock, and each is called twice. What does it print?",
		Answer:   "`0`, then `2`. `Inc` has a value receiver, so each call gets a copy of the `Counter`, mutex included: it locks the copy, increments the copy and throws it away. `IncPtr` has a pointer receiver and changes `c` itself. A type that holds a mutex needs pointer receivers and must not be copied once used; `go vet` reports `Inc` as passing a lock by value.",
	},
	{
		ID: "defer-unlock", Chapter: 9,
		Title:    "Unlocking when the code panics",
		Question: "`update` panics while it holds the lock, and `safeUpdate` recovers. What does it print?",
		Answer:   "`update: empty input`, then `lock free: true`. Deferred calls run while a panic unwinds the stack, so the deferred `Unlock` releases the mutex before `safeUpdate` recovers. Had `update` called `mu.Unlock()` as its last line instead, the panic would have skipped it: the mutex would stay locked, `TryLock` would print `false`, and the next `Lock` would wait forever.",
	},
	{
		ID: "rwmutex-trylock", Chapter: 9,
		Title:    "Readers share, writers don't",
		Question: "One reader holds the `RWMutex`. What do the four lines print?",
		Answer:   "`true`, `false`, `true`, `false`. Any number of readers can hold an `RWMutex` together, so a second reader gets in, but a writer needs it alone and is refused. Once both readers leave, the writer gets it, and then a reader is refused. `TryLock` and `TryRLock` (Go 1.18) report whether they got the lock instead of waiting, which shows the state here; in real code, a plain `Lock` is almost always what you want.",
	},
	{
		ID: "once-values", Chapter: 9,
		Title:    "Loading once, for every goroutine",
		Question: "Three goroutines call `loadConfig` at the same time, and loading fails. How many loads run, and what does each caller get?",
		Answer:   "`loads: 1`, and all three get the same error. `sync.OnceValues` (Go 1.21) runs the function on the first call; callers that arrive while it runs wait for it, and every caller gets its results. An error is a result like any other, so a failed load is not tried again. If the load should be retried, `OnceValues` is the wrong tool.",
	},
	{
		ID: "once-panic", Chapter: 9,
		Title:    "When the function given to Once panics",
		Question: "`setup` panics. It runs through a `sync.Once` and through `sync.OnceFunc`, twice each. What does it print?",
		Answer:   "The first call through each panics with `no database`. The second `Once.Do` returns quietly, so `recover` gets `<nil>`: `Once` counts the call as done even though `setup` panicked, so whatever it was setting up stays half done and later callers never find out. A function from `sync.OnceFunc` (Go 1.21) remembers the panic and panics with the same value on every call, so the failure can't be missed.",
	},
	{
		ID: "duplicate-calls", Chapter: 9,
		Title:    "Computing each key once",
		Question: "Six goroutines ask the cache for two keys at the same time. How many times does `f` run?",
		Answer:   "`f ran 2 times`, and every goroutine gets the right length. The first goroutine to ask for a key adds a `call` to the map before it unlocks, then runs `f` outside the lock, so requests for other keys aren't held up. Goroutines that find the `call` already there wait on its `done` channel; closing it wakes them all and makes `value` visible to them. Without that placeholder, two goroutines that both missed would both run `f`.",
	},
	{
		ID: "sync-map", Chapter: 9,
		Title:    "sync.Map's atomic operations",
		Question: "What do the five lines print?",
		Answer:   "`Go false`, `Go true`, `true`, `Go 1.27 true`, `<nil> false`. `LoadOrStore` stores the value only if the key is absent, and returns the value in the map and whether it was already there, all in one step, so two goroutines can't both store. `CompareAndSwap` (Go 1.20) replaces the value only if it still equals the old one. `Clear` (Go 1.23) empties the map. A `sync.Map` suits keys written once and read many times, or goroutines working on separate keys; otherwise a plain map with a `Mutex` is simpler and keeps its types.",
	},
	{
		ID: "atomic-pointer", Chapter: 9,
		Title:    "Swapping a config with atomic.Pointer",
		Question: "The config is swapped from `info` to `debug`, and then two compare-and-swaps try to set `warn`. What does it print?",
		Answer:   "`info debug`, `false`, `false`, `debug`. `Swap` stores the new pointer and returns the old one in one step. `CompareAndSwap` compares pointers, not the structs they point to: `old` is no longer current, and a new `&Config{Level: \"debug\"}` is a different pointer even with the same contents, so neither swap happens. `atomic.Pointer[T]` (Go 1.19) lets readers `Load` a whole config while another goroutine stores a new one, as long as nobody changes a config after storing it.",
	},
}
