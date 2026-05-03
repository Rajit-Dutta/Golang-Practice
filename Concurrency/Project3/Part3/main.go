package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	jobs := make(chan int, 50)
	var wg sync.WaitGroup

	for w := 0; w < 5; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					<-ticker.C
					fmt.Printf("Worker %d processing job %d\n", id, job)
				}
				fmt.Println("Processing job:", job)
			}
		}(w)
	}
	for i := range 50 {
		jobs <- i
	}

	close(jobs)

	wg.Wait()
}
