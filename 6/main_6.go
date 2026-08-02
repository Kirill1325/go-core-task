package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func randomGenerator(quit chan struct{}, limit int) <-chan int {
	ch := make(chan int)

	go func() {
		for {
			select {
			case ch <- rand.IntN(limit):
			case <-quit:
				close(ch)
				return
			}
		}
	}()

	return ch
}

func main() {
	quit := make(chan struct{})
	limit := 100
	randomChan := randomGenerator(quit, limit)

	for i := 1; i <= 5; i++ {
		number := <-randomChan
		fmt.Printf("Random Number %d: %d\n", i, number)

		time.Sleep(2000 * time.Millisecond)
	}

	close(quit)
}
