package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "no such page")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
}

func main() {
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest("GET", "/old", nil))
	res := rec.Result()
	fmt.Printf("%d %q\n", res.StatusCode, res.Header.Get("Cache-Control"))
}
