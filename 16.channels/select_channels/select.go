package main
import (
	"fmt"
	"time"
)

func main() {
	c1 := make(chan string)
	c2 := make(chan string)

	// Producer goroutine
	go func ()  {
		time.Sleep(1 * time.Second)	
		c1 <- "One"
	}()

	// Producer goroutine
	go func() {
		time.Sleep(2 * time.Second)
		c2 <- "Two"
	}()

	// Select blocks/waits until send/receive data from c1 and c2 channels
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-c1:
			fmt.Println("received", msg1)
		case msg2 := <-c2:
			fmt.Println("received", msg2)
		}
	}
}