package chapter6

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

var testInts = struct {
	a []uint
	b []uint
}{a: []uint{0, 1, 127, 2, 1022, 5, 62, 63, 128, 129, 254, 255, 256, 1023, 1024, 64, 2147483647},
	b: []uint{2047, 3, 7, 254, 1024, 65, 130, 640, 257, 300, 512, 4294967295},
}

// TestIntSet_Has tests if an uint is in set
//
//	cd chapter 6
//	go test -run TestIntSet_Has -v
func TestIntSet_Has(t *testing.T) {
	t.Run("Null Set", func(t *testing.T) {
		var setA *IntSet
		for _, v := range testInts.a {
			setA.Add(v)
		}
		setA.Has(5)
	})

	t.Run("Add numbers to set", func(t *testing.T) {
		setA := New()
		for _, v := range testInts.a {
			setA.Add(v)
		}
		t.Logf("Set A: %v", setA) // String is on pointer receiver
		for _, v := range testInts.a {
			if !setA.Has(v) {
				t.Logf("%d is not in set: %v", v, setA)
				t.Fail()
			}
		}
	})

}

// TestIntSet_Add tests adding uint to the set
//
//	cd chapter 6
//	go test -run TestIntSet_Add -v
func TestIntSet_Add(t *testing.T) {
	setA := New()
	for _, v := range testInts.a {
		setA.Add(v)
	}
	t.Logf("Set A: %v", setA) // String is on pointer receiver
}

// TestIntSet_RemoveInts tests remove uint to the set
//
//	cd chapter 6
//	go test -run TestIntSet_RemoveInts -v
func TestIntSet_RemoveInts(t *testing.T) {
	setA := New()
	for _, v := range testInts.a {
		setA.Add(v)
	}
	t.Logf("Set A: %v", setA) // String is on pointer receiver
	t.Logf("Len of Set A before removing: %d", setA.Len())
	setA.RemoveInts(2, 62, 64, 127, 128, 129)
	t.Logf("Set A: %v", setA) // String is on pointer receiver
	t.Logf("Len of Set A after removing: %d", setA.Len())

	if setA.Has(2) || setA.Has(62) || setA.Has(64) || setA.Has(127) || setA.Has(128) || setA.Has(129) {
		t.Logf("Item not removed. Still in setA")
		t.Fail()
	}
	if setA.Len() != 11 {
		t.Logf("Item not removed from SetA: %v", setA) // A U B
		t.Fail()
	}
}

// TestIntSet_UnionWith tests if an int is in set
//
//	cd chapter 6
//	go test -run TestIntSet_UnionWith -v
func TestIntSet_UnionWith(t *testing.T) {
	setA := New()
	setA.AddInts(testInts.a...)
	setB := NewWithInts(testInts.b...)
	t.Logf("Set A: %v", setA) // String is on pointer receiver
	t.Logf("Len of Set A: %d", setA.Len())
	t.Logf("Set B: %v", setB) // String is on pointer receiver
	t.Logf("Len of Set B: %d", setB.Len())
	setA.UnionWith(setB)
	t.Logf("Set A U B: %v", setA)              // A U B
	t.Logf("Len of Set A U B: %d", setA.Len()) // A U B
	if setA.Len() != 27 {
		t.Logf("Set A U B invalid: %v", setA) // A U B
		t.Fail()
	}
}

// TestIntSet_Copy tests if copy works
//
//	cd chapter 6
//	go test -run TestIntSet_Copy -v
func TestIntSet_Copy(t *testing.T) {
	setA := NewWithInts(testInts.a...)
	setB := setA.Copy()
	if setA.Len() != setB.Len() {
		t.Logf("Copy failed: Set A: %v, SetB: %v", setA, setB)
		t.Fail()
	}
	t.Logf("Set A: %v", setA)
	t.Logf("Set B: %v", setB)
}

// TestIntSet_Clear tests if clear worked
//
//	cd chapter 6
//	go test -run TestIntSet_Clear -v
func TestIntSet_Clear(t *testing.T) {
	setA := NewWithInts(testInts.a...)
	t.Logf("Set A: %v", setA)
	t.Logf("Set A Length: %d", setA.Len())
	setA.Clear()
	if setA.Len() != 0 {
		t.Logf("Clear failed: Set A: %v, Length: %d", setA, setA.Len())
		t.Fail()
	}
	t.Logf("Set A after clearning: %v", setA)
	t.Logf("Set A length after clearning: %d", setA.Len())
}

// TestIntSet_Elements gets a slice of elements
//
//	cd chapter 6
//	go test -run TestIntSet_Elements -v
func TestIntSet_Elements(t *testing.T) {
	setA := NewWithInts(testInts.a...)
	expected := make([]uint, len(testInts.a))
	copy(expected, testInts.a)
	sort.Slice(expected, func(i, j int) bool {
		return expected[i] < expected[j]
	})
	for i, v := range setA.Elements() {
		if v != expected[i] {
			t.Logf("Elements failed: Expected: %d, Got: %d", testInts.a[i], v)
			t.Fail()
		}
	}
	t.Logf("Set A: %v", setA)
	t.Logf("Elements A: %v", setA.Elements())
}

// setOps lists the pairs of sets the set-operation tests run on.
var setOps = []struct {
	name string
	a, b []uint
}{
	{"overlapping", []uint{1, 2, 3}, []uint{2, 3, 4}},
	{"test sets", testInts.a, testInts.b},
	{"disjoint", []uint{0, 64, 128}, []uint{1, 65, 129}},
	{"identical", []uint{5, 70, 700}, []uint{5, 70, 700}},
	{"one empty", []uint{3, 300}, nil},
	{"both empty", nil, nil},
}

// want applies keep to each number in a or b and returns, sorted, those it keeps.
// It is the model the set operations are checked against.
func want(a, b []uint, keep func(inA, inB bool) bool) []uint {
	inA, inB := map[uint]bool{}, map[uint]bool{}
	for _, v := range a {
		inA[v] = true
	}
	for _, v := range b {
		inB[v] = true
	}
	r := []uint{}
	seen := map[uint]bool{}
	for _, v := range append(append([]uint{}, a...), b...) {
		if !seen[v] && keep(inA[v], inB[v]) {
			r = append(r, v)
		}
		seen[v] = true
	}
	sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
	return r
}

// checkSet fails the test if got does not hold exactly the numbers in w.
func checkSet(t *testing.T, got *IntSet, w []uint) {
	t.Helper()
	assert.Equal(t, w, append([]uint{}, got.Elements()...), "elements") // nil and empty both mean no elements
	assert.Equal(t, len(w), got.Len(), "Len")
	for _, v := range w {
		assert.True(t, got.Has(v), "Has(%d)", v)
	}
}

// TestIntSet_setOperations checks union, intersection, difference and
// symmetric difference, and that only UnionWith changes its receiver.
//
//	go test -run TestIntSet_setOperations -v ./chapter6
func TestIntSet_setOperations(t *testing.T) {
	for _, tc := range setOps {
		t.Run(tc.name, func(t *testing.T) {
			a, b := NewWithInts(tc.a...), NewWithInts(tc.b...)
			wantA := want(tc.a, nil, func(inA, _ bool) bool { return inA })
			wantB := want(tc.b, nil, func(inA, _ bool) bool { return inA })

			checkSet(t, a.IntersectWith(b), want(tc.a, tc.b, func(inA, inB bool) bool { return inA && inB }))
			// DifferenceWith returns its argument minus its receiver: b − a.
			checkSet(t, a.DifferenceWith(b), want(tc.a, tc.b, func(inA, inB bool) bool { return inB && !inA }))
			checkSet(t, a.SymmetricDifference(b), want(tc.a, tc.b, func(inA, inB bool) bool { return inA != inB }))
			checkSet(t, b.SymmetricDifference(a), want(tc.a, tc.b, func(inA, inB bool) bool { return inA != inB }))
			checkSet(t, a, wantA) // unchanged
			checkSet(t, b, wantB) // unchanged

			a.UnionWith(b)
			checkSet(t, a, want(tc.a, tc.b, func(inA, inB bool) bool { return inA || inB }))
			checkSet(t, b, wantB)
		})
	}
}

// TestIntSet_Len checks that adding a number twice counts it once, and that
// removing a number not in the set changes nothing.
//
//	go test -run TestIntSet_Len -v ./chapter6
func TestIntSet_Len(t *testing.T) {
	s := NewWithInts(1, 64, 128)
	s.Add(1)
	s.AddInts(64, 64, 128)
	checkSet(t, s, []uint{1, 64, 128})

	s.Remove(2)
	s.Remove(1)
	s.Remove(1)
	checkSet(t, s, []uint{64, 128})

	c := s.Copy()
	c.Add(64)
	checkSet(t, c, []uint{64, 128})

	e := New()
	e.UnionWith(NewWithInts(5, 500))
	checkSet(t, e, []uint{5, 500})

	checkSet(t, NewWithInts(testInts.a...), want(testInts.a, nil, func(inA, _ bool) bool { return inA }))
}
