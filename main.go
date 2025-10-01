package main

import (
	"sync"
	"time"
)

func subscriber(id int, inputChan chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for value := range inputChan {
		// Process the value received from the channel
		println(id, value)
		time.Sleep(1 * time.Second) // Simulate some processing time
	}
}

func main() {
	inputChan := make(chan int)
	var wg sync.WaitGroup
	num_subscribers := 5
	wg.Add(num_subscribers)
	for i := 0; i < num_subscribers; i++ {
		go subscriber(i, inputChan, &wg)
	}
	for i := 0; i < 100; i++ {
		inputChan <- i
	}
	close(inputChan)
	wg.Wait()
}
