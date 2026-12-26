package main
import "fmt"

// Comparable Generic Function
func Index[T comparable] (s []T, x T) int {
	for i, v := range s {
		if v == x {
			return i // returns found index
		}
	}
	return -1 // not found returns -1
}

func main() {
	// Int slice
	intSlice := []int {1, 2, 3, 4}
	fmt.Printf("Found at index: %d\n", Index(intSlice, 3))

	// String slice
	strSlice := []string {"foo", "bar", "baz"}
	fmt.Printf("Found at index: %d\n", Index(strSlice, "zoo"))
}