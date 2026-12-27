package main
import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	// After goroutine have finished using 'defer' to reduce one to the 'WaitGroup' counter
	defer wg.Done() // <====== After goroutine have finished Don() was invoked and reduce counter (one)

	fmt.Printf("Worker %d starting\n", id)

	// Stimulate long worker using time.Sleep
	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

func main() {
	// Create a WaitGroup variable
	var wg sync.WaitGroup

	// Run 3 worker goroutines
	for i := 1; i <= 3; i++ {
		// Increase one to WaitGroup counter
		wg.Add(1) // <====== Add counter value for each goroutines

		// Run worker function as goroutine and pass WaitGroup pointer to worker function
		go worker(i, &wg)
	}

	// Wait until all goroutines have finished
	wg.Wait() // <====== Wait until all goroutines have finished

	fmt.Println("All workers have finished")
}