package main

import (
	"fmt"
	"sync"
)

var (
	// create workgroup
	mu      sync.Mutex
	counter int
)

func increment() {
	mu.Lock()
	counter += 1
	defer mu.Unlock()

}

func main() {
	counter = 0

	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			increment()
			wg.Done()
		}()
	}

	wg.Wait()
	fmt.Printf("Counter : %d", counter)

}
