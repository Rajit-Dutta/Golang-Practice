package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	numChannel := generate(ctx)
	squaredChannel := square(ctx, numChannel)
	sumNum := sum(ctx, squaredChannel)

	fmt.Println(<-sumNum)

}

func generate(ctx context.Context) chan int {
	numbers := make(chan int, 20)
	go func() {
		defer close(numbers)
		for i := range 20 {
			select {
			case <-ctx.Done():
				return
			case numbers <- i:
			}
		}
	}()
	return numbers
}

func square(ctx context.Context, ch chan int) chan int {
	squareNumbers := make(chan int, 20)
	go func() {
		defer close(squareNumbers)
		for i := range ch {
			select {
			case <-ctx.Done():
				return
			case squareNumbers <- (i * i):
			}
		}
	}()
	return squareNumbers
}

func sum(ctx context.Context, ch chan int) chan int {
	sum := make(chan int)
	total := 0
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case val, ok := <-ch:
				if !ok {
					sum <- total
					return
				}
				total += val
			}
		}
	}()
	return sum
}
