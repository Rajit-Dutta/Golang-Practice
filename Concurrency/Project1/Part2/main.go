package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				fmt.Println("End of an era")
				return
			case <-time.After(300 * time.Millisecond):
				fmt.Println("Working dawg")
			}
		}
	}()

	wg.Wait()
}
