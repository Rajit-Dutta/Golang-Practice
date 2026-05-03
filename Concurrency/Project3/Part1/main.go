package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	requests := make(chan string, 10)
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
			defer cancel()

			workTime := time.Duration(rand.Intn(750)+50) * time.Millisecond

			select {
			case <-time.After(workTime):
				requests <- fmt.Sprintf("request-%d: OK", i)
			case <-ctx.Done():
				requests <- fmt.Sprintf("request-%d timeout", i)
			}

		}(i)
	}

	go func() {
		wg.Wait()
		close(requests)
	}()

	for i := range requests {
		fmt.Println(i)
	}
}
