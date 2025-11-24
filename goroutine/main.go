package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(time.Second) // Simulate work
	}

}

func main() {

	// worker count
	workerCount := 3
	jobCount := 10

	jobs := make(chan int, jobCount)

	var wg sync.WaitGroup

	// create workers
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go worker(i, jobs, &wg)
	}

	// create jobs
	for j := 0; j < jobCount; j++ {
		jobs <- j
		fmt.Printf("Job %d sent to channel\n", j)
	}
	close(jobs) // close the channel to signal workers that there are no more jobs
	wg.Wait()

}
