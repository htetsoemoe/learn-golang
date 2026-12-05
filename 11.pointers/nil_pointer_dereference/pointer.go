package main

import "fmt"

func printPointer(p *string) {
	// Check before dereferencing a pointer.
	if p != nil {
		fmt.Println("Value of p:", *p)
	} else {
		fmt.Println("p is a nil pointer, cannot dereference.")
	}
}

func main() {
	name := "Go Language"
	printPointer(&name)
	printPointer(nil)
}