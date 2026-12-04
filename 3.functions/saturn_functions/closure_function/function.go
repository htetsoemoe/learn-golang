package main
import "fmt"

// Closure Function
func intSeq() func() int {
	i := 0
	return  func() int {
		i++
		return  i
	}
}

func main() {
	nextInt := intSeq()

	// when invoke nextInt return its i value
	fmt.Println(nextInt())
	fmt.Println(nextInt())
	fmt.Println(nextInt())

	fmt.Println("__________________\n")

	// If we want a new i value, we need to invoke intSeq() again
	newInt := intSeq()
	fmt.Println(newInt())
}