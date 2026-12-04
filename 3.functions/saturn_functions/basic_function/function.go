package main
import "fmt"

// Upper Case - Exported (Public)
func SayHello() {
	fmt.Println("Hello (Public)!")
}

// Lower Case - Unexported (Private)
func sayHello() {
	fmt.Println("Hello (Private)!")
}

func main() {
	// Invoke function
	sayHello()
	SayHello()
}