package main
import "fmt"

func PrintSlice[T any](s []T) {
	for _, v := range s {
		fmt.Printf("%v ", v)
	}
	fmt.Println("\n")
}

func main() {
	// invoke PrintSlice with integer type
	intSlice := []int{2, 4, 6, 8}
	fmt.Println("Integer Slice: ")
	PrintSlice(intSlice)

	// invoke PrintSlice with string type
	stringSlice := []string{"Hello", "World", "Go"}
	fmt.Println("String Slice: ")
	PrintSlice(stringSlice)
}