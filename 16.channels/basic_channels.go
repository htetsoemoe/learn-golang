package main
import (
	"fmt"
	"time"
)

func producer(ch chan string) {
	fmt.Println("Producer: Sending a message...")
	time.Sleep( 2 * time.Second)
	ch <- "Hello form Producer" // Sends string value to channel
}

func main() {
	// Create a string channel using make()
	messages := make(chan string)

	// Run producer function as goroutine
	go producer(messages)

	fmt.Println("Main: Waiting for a message...")

	// Wait and block here until message arrived from producer
	msg := <-messages // Received string message from channel and assigns to msg

	fmt.Println("Main: Received message:", msg)
}