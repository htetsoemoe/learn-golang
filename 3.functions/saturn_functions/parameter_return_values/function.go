package main
import "fmt"

func add(a int, b int) int {
	return  a + b
}

func subtract(a, b int) int {
	return  a - b
}

func main() {
	sum := add(7, 3)
	fmt.Println("Sum:", sum)

	difference := subtract(10, 5)
	fmt.Println("Difference:", difference)
}