package main
import "fmt"

func sumAll(numbers ...int) int {
	total := 0

	// numbers is int slice ([]int)
	for _, number := range numbers {
		total += number
	}

	return  total
}

func main() {
	fmt.Println(sumAll(1, 2, 3))
	fmt.Println(sumAll(10, 20, 30, 40))

	// If we want pass to variadic function use ... for unpack
	nums := []int {7, 7, 7}
	fmt.Println(sumAll(nums...))
}