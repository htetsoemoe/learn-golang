package main
import (
	"fmt"
	"sync"
)

var (
	counter = 0
	mu sync.Mutex // Declare mutex
)

func increment(wg *sync.WaitGroup) {
	defer wg.Done()

	// Lock before critical section
	mu.Lock()

	counter++

	// Unlock after critical section
	mu.Unlock()
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go increment(&wg) // goroutines
	}
	wg.Wait()
	fmt.Println("Final Counter:", counter)
}