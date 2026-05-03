package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	results := make(chan string)
	var wg sync.WaitGroup

	for i := 1; i <= 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(time.Millisecond * time.Duration(rand.Intn(500)))
			results <- fmt.Sprintf("File-%d done", id)
		}(i)
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	for i := range results {
		fmt.Println(i)
	}
}
