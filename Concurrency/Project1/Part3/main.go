package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	producerChan := make(chan int, 2)

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			producerChan <- i
		}
		close(producerChan)
	}()

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range producerChan {
				time.Sleep(time.Millisecond)
				fmt.Println(j)
			}
		}()
	}

	wg.Wait()
}
