package modern_test

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
)

// Number is a constraint: an interface that lists the types allowed.
// The ~ admits named types whose underlying type is listed.
type Number interface {
	~int | ~int64 | ~float64
}

// Sum adds up values of any Number type.
func Sum[T Number](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func Example_constraints() {
	type Meters float64
	fmt.Println(Sum(1, 2, 3), Sum[Meters](1.5, 2.5))
	// Output: 6 4
}

func Example_sortFunc() {
	type person struct {
		name string
		age  int
	}
	people := []person{{"Bo", 25}, {"Cy", 31}, {"Ana", 31}}
	slices.SortFunc(people, func(a, b person) int {
		return cmp.Or(
			cmp.Compare(b.age, a.age),       // oldest first,
			strings.Compare(a.name, b.name), // then by name
		)
	})
	fmt.Println(people)
	// Output: [{Ana 31} {Cy 31} {Bo 25}]
}

func Example_serveMux() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "item %s", r.PathValue("id"))
	})

	for _, method := range []string{"GET", "POST"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, "/items/42", nil))
		fmt.Println(method, rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	// Output:
	// GET 200 item 42
	// POST 405 Method Not Allowed
}

func Example_errorsAsType() {
	_, err := os.Open("/no/such/file")
	fmt.Println(errors.Is(err, fs.ErrNotExist)) // instead of os.IsNotExist(err)

	if pe, ok := errors.AsType[*fs.PathError](err); ok { // no target variable
		fmt.Println(pe.Op, pe.Path)
	}
	// Output:
	// true
	// open /no/such/file
}
