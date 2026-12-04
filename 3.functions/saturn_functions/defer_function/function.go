package main
import "fmt"

func main() {
	// defer fmt.Println("world!") // This line work before this main }

	// fmt.Println("Hello") 
	// Hello 
	// world!

	// If we use too many defer which work LIFO (Last-In, First-Out) OR work in reversed order
	fmt.Println("Counting...")

	for i := 0; i < 3; i++ {
		defer fmt.Println(i)
	}

	fmt.Println("done")
}