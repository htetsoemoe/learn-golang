package main
import "fmt"

func main() {
	// Create int channel with buffer capacity 2
	ch := make(chan int, 2)

	// While buffer was not full, there is no block
	ch <- 1
	ch <- 2

	// If you're not uncomment, while buffer was full there is block and got panic
	// ch <- 3

	fmt.Println(<-ch)
	fmt.Println(<-ch)
}