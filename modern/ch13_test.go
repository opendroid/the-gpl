package modern_test

import (
	"fmt"
	"unsafe"
)

func Example_unsafeAdd() {
	type header struct {
		version uint8
		length  uint32
	}
	var h header
	p := (*uint32)(unsafe.Add(unsafe.Pointer(&h), unsafe.Offsetof(h.length)))
	*p = 512
	fmt.Println(h.length)

	b := []byte("no copy")
	s := unsafe.String(unsafe.SliceData(b), len(b)) // b must not change while s is in use
	fmt.Println(s)
	// Output:
	// 512
	// no copy
}
