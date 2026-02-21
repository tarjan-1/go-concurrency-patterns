package main

import (
	"fmt"
	"sync"
	"time"
)

type Result struct {
	Value string
	Err error
}

var jobs = []string{
	"https://example.com/image1.jpg",
	"https://example.com/image2.jpg",
	"https://example.com/image3.jpg",
	"https://example.com/image4.jpg",
	"https://example.com/image5.jpg",
	"https://example.com/image6.jpg",
	"https://example.com/image7.jpg",
	"https://example.com/image8.jpg",
	"https://example.com/image9.jpg",
	"https://example.com/image10.jpg",
}

func worker(jobsChan chan string, wg *sync.WaitGroup, resultChan chan Result) {
	defer wg.Done()

	for job := range jobsChan {
		// Simulate image processing
		time.Sleep(50 * time.Millisecond) // Simulating processing time
		fmt.Printf("image processed: %s\n", job)
		resultChan <- Result{Value: job, Err: nil}
	}

	fmt.Println("Worker finished")
}

func main() {		
	startTime := time.Now()

	// fixing the worker size to 5
	var workerSize = 5

	var wg sync.WaitGroup
	jobsChan := make(chan string, len(jobs))
	resultChan := make(chan Result, len(jobs))

	for i := 0; i < workerSize; i++ {
		wg.Add(1)
		go worker(jobsChan, &wg, resultChan)
	}

	go func(){
		wg.Wait()
		close(resultChan)
	}()
		
	for _, job := range jobs {
		jobsChan <- job
	}
	close(jobsChan)

	for result := range resultChan {
		if result.Err != nil {
			fmt.Printf("Error processing image: %v\n", result.Err)
		} else {
			fmt.Printf("Processed image: %s\n", result.Value)
		}
	}

	
	fmt.Printf("Execution time: %s\n", time.Since(startTime))
}