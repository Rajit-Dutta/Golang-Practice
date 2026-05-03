package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan string, 10)

	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("timeout 1")
				return
			default:
			}
			select {
			case <-ctx.Done():
				fmt.Println("timeout 2")
				return
			case job, ok := <-jobs:
				if !ok {
					return
				}
				fmt.Println("Processing-%d", job)
				time.Sleep(300 * time.Millisecond)
			}
		}
	}()

	for i := 1; i <= 10; i++ {
		jobs <- fmt.Sprintf("Job-%d", i)
	}
	close(jobs)

	time.Sleep(1 * time.Second)
	cancel()

	time.Sleep(500 * time.Millisecond)
}
