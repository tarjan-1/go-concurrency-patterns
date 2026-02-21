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

func worker(url string, wg *sync.WaitGroup, resultChan chan Result) {
	defer wg.Done()

	time.Sleep(50 * time.Millisecond)
	resultChan <- Result{Value: url, Err: nil}
}

func main() {
	startTime := time.Now()
	img1 := "https://www.google.com/images/branding/googlelogo/1x/googlelogo_color_272x92dp.png"
	img2 := "https://www.google.com/images/branding/googlelogo/1x/googlelogo_color_272x92dp.png"

	var wg sync.WaitGroup
	resultChan := make(chan Result, 2)
	
	wg.Add(1)
	go worker(img1, &wg, resultChan)

	fmt.Printf("Processed image: %s\n", <-resultChan)
	
	wg.Add(1)
	go worker(img2, &wg, resultChan)
	fmt.Printf("Processed image: %s\n", <-resultChan)

	wg.Wait()
	close(resultChan)

	for result := range resultChan {
		if result.Err != nil {
			fmt.Printf("Error processing image: %v\n", result.Err)
		} else {
			fmt.Printf("Processed image: %s\n", result.Value)
		}
	}

	
	fmt.Printf("Execution time: %s\n", time.Since(startTime))
}