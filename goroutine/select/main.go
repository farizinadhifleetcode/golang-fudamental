package main

import "time"

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	// create goroutine
	go func() {
		time.Sleep(3 * time.Second) // simulate some work
		ch1 <- "Hello, World!"
	}()

	go func() {
		time.Sleep(1 * time.Second) // simulate some work
		ch2 <- "Hello, World2!"
	}()

	// receive message
	for i := 1; i <= 2; i++ {
		select {
		case msg1 := <-ch1:
			println(msg1)
		case msg2 := <-ch2:
			println(msg2)
		}

	}
	close(ch1)
	close(ch2)
}
