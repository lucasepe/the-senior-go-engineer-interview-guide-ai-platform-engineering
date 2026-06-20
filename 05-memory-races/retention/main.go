// Command retention shows why a small subslice can retain a large allocation.
package main

import "fmt"

func main() {
	large := make([]byte, 8<<20)
	copy(large, "important")

	prefix := copyPrefix(large, len("important"))
	large = nil

	fmt.Printf("%q (len=%d cap=%d)\n", prefix, len(prefix), cap(prefix))
}

// copyPrefix gives the caller ownership of a right-sized allocation.
func copyPrefix(data []byte, size int) []byte {
	if size > len(data) {
		size = len(data)
	}
	result := make([]byte, size)
	copy(result, data[:size])
	return result
}
