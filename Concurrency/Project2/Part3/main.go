package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	commonJobs := make(chan string, 10)
	var wg sync.WaitGroup
	urls := []string{
		"https://example.com/page1",
		"https://example.com/page2",
		"https://example.com/page3",
		"https://example.com/page4",
		"https://example.com/page5",
		"https://example.com/page6",
		"https://example.com/page7",
		"https://example.com/page8",
		"https://example.com/page9",
		"https://example.com/page10",
		"https://example.com/page11",
		"https://example.com/page12",
		"https://example.com/page13",
		"https://example.com/page14",
		"https://example.com/page15",
		"https://example.com/page16",
		"https://example.com/page17",
		"https://example.com/page18",
		"https://example.com/page19",
		"https://example.com/page20",
	}
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range commonJobs {
				fmt.Println("Worker:", id)
				fmt.Println(" Reading:", job)
				time.Sleep(1 * time.Second)
			}
		}(w)
	}
	for _, i := range urls {
		commonJobs <- i
	}
	close(commonJobs)
	wg.Wait()
}
