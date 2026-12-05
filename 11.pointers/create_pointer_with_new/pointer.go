package main
import "fmt"

func main() {
	// Create a pointer and its memory address using with new()
	// p is the *int type and which pointing value is zero
	p := new(int)

	fmt.Println("Value of p (address):", p)
	fmt.Println("Value of *p (zero value):", *p)

	// Change a value from pointer
	*p = 100
	fmt.Println("New value at *p:", p)
}