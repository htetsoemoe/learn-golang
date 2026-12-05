package main
import "fmt"

// Pass by value (don't change original value, send a copy)
func changeValue(val int) {
	val = 100
}

// Pass by pointer (send a memory address and change original value)
func changeValueByPointer(ptr *int) {
	*ptr = 100
}

func main() {
	x := 10
	changeValue(x)
	fmt.Println("Value of x after changValue:", x)

	y := 10
	changeValueByPointer(&y)
	fmt.Println("Value of y after changeValueByPointer:", y)
}