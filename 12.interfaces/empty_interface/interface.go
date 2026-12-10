package main
import "fmt"

func describe(i interface{}) {
	fmt.Printf("Value: %v, Type: %T\n", i, i)

	// Safe type assertion
	s, ok := i.(string)
	if ok {
		fmt.Println("This is a string with length", len(s))
	}

	// Type assertion with switch which is more clear
	switch v := i.(type) {
	case int:
		fmt.Println("This is an integer, and its value is", v)
	case string:
		fmt.Println("This is a string, and its value is", v)
	default:
		fmt.Println("Unknown type!")
	}
	fmt.Println("---------------")
}

func main() {
	describe(42)
	describe("Hello")
	describe(false)
}