package main

import (
	"fmt"
	"math"
)

func calculate(in <-chan uint8, out chan<- float64) {
	defer close(out)

	for number := range in {
		out <- math.Pow(float64(number), 3)
	}
}

func main() {
	in := make(chan uint8)
	out := make(chan float64)

	go calculate(in, out)

	go func() {
		defer close(in)

		for _, number := range []uint8{2, 3, 4, 5, 10} {
			in <- number
		}
	}()

	for cube := range out {
		fmt.Printf("%.2f\n", cube)
	}
}
