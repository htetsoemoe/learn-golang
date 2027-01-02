package main
import "fmt"

func main() {
	ch := make(chan int, 5)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)

	// After channel closed, loop data from buffer
	for n := range ch {
		fmt.Println(n)
	}
}