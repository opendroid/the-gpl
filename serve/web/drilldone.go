package web

import (
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/opendroid/the-gpl/drills"
)

const (
	// drillDonePath is where a chapter page reports that a reader opened a
	// drill's answer.
	drillDonePath = "/drill/done"

	// A reader opens at most ten answers on a page. These limits leave room
	// for that and bound a script: per client, a burst of 30, then one every
	// 3 s; per instance, a burst of 100, then ten a second.
	drillClientEvery = 3 * time.Second
	drillClientBurst = 30
	drillGlobalEvery = 100 * time.Millisecond
	drillGlobalBurst = 100
)

// drillChapters maps each drill's id to its chapter.
var drillChapters = sync.OnceValue(func() map[string]int {
	ds, err := drills.Load()
	if err != nil {
		slog.Error("drillDone: drills", "err", err)
	}
	m := make(map[string]int, len(ds))
	for _, d := range ds {
		m[d.ID] = d.Chapter
	}
	return m
})

// newDrillLimiter returns a callLimiter with the drill-done limits.
func newDrillLimiter() *callLimiter {
	return newCallLimiter(drillClientEvery, drillClientBurst, drillGlobalEvery, drillGlobalBurst)
}

// drillDoneHandler logs that a reader finished a drill: the chapter page
// sends POST /drill/done?id=<drill id> when its answer is first opened. The
// request carries no body and no cookie, and the log line names only the
// drill and its chapter. It answers 204, or an error with no log line.
func drillDoneHandler(lim *callLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "Use POST.", http.StatusMethodNotAllowed)
			return
		}
		if !sameOrigin(r) {
			http.Error(w, "Only pages on this site can report drills.", http.StatusForbidden)
			return
		}
		id := r.URL.Query().Get("id")
		chapter, ok := drillChapters()[id]
		if !ok {
			http.Error(w, "No such drill.", http.StatusNotFound)
			return
		}
		if !lim.allow(clientIP(r)) {
			http.Error(w, "Too many requests.", http.StatusTooManyRequests)
			return
		}
		slog.Info("drill: answer shown", "drill", id, "chapter", chapter)
		w.WriteHeader(http.StatusNoContent)
	}
}
