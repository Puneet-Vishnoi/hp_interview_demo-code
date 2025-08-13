package main

import (
	"fmt"
	"sync"
	"time"
)

// Job represents the data to be processed
type Job struct {
	ID    int
	Value int
}

// Worker simulates a consumer
func worker(id int, jobs <-chan Job, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Worker %d processing Job ID %d: %d * 2 = %d\n", id, job.ID, job.Value, job.Value*2)
		time.Sleep(500 * time.Millisecond) // simulate work
	}
	fmt.Printf("Worker %d exiting\n", id)
}

// Producer generates jobs and sends them to the jobs channel
func producer(jobs chan<- Job, total int) {
	for i := 1; i <= total; i++ {
		job := Job{ID: i, Value: i * 10}
		fmt.Printf("Produced Job ID %d\n", job.ID)
		jobs <- job
		time.Sleep(100 * time.Millisecond) // simulate delay
	}
	close(jobs) // signal no more jobs
}

func main() {
	numWorkers := 3
	totalJobs := 10

	jobs := make(chan Job, totalJobs)
	var wg sync.WaitGroup

	// Start consumers
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, &wg)
	}

	// Start producer
	go producer(jobs, totalJobs)

	// Wait for all consumers to finish
	wg.Wait()
	fmt.Println("All jobs processed. Exiting.")
}
