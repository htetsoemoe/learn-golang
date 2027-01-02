// Directional Channels (chan<- T, <-chan T)

package main
import "fmt"

// chan<- T: Message Send-only Channel Function
func send(p chan<- string) {
	p <- "String data from send only message channel"
}

// <-chan T: Message Receive-only Channel Function
func receive(ch <-chan string) {
	msg := <-ch
	fmt.Println(msg)
}

func main() {
	// Create a string channel
	ch := make(chan string)
	// Producer goroutine
	go send(ch)
	// Consumer
	receive(ch)
}