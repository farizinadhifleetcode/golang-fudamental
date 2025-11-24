package main

func main() {
	// create channel
	messages := make(chan string)

	// goroutine. starts worker
	go func() {

		messages <- "Hello, World!"
	}()

	// receive message
	msg := <-messages
	// print message
	println(msg)
	// close channel
	close(messages)
}
