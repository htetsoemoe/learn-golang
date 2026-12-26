package main
import "fmt"

// Number constraint interface (a set of Number)
type Number interface {
	~int | ~int16 | ~int32 | ~int64 | ~float32 | ~float64
}

func SumNumbers[T Number] (numbers []T) T {
	var sum T
	for _, n := range numbers {
		sum += n
	}
	return  sum
}

func main() {
	intSlice := []int {1, 2, 3, 4, 5}
	fmt.Printf("Sum of ints: %d\n", SumNumbers(intSlice))

	floatSlice := []float64 {1.1, 1.2, 1.3}
	fmt.Printf("Sum of floats: %f\n", SumNumbers(floatSlice))
}
