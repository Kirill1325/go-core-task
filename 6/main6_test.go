package main

import (
	"testing"
	"time"
)

func TestRandomGenerator(t *testing.T) {
	quit := make(chan struct{})
	limit := 100
	defer close(quit)

	gen := randomGenerator(quit, limit)

	for range 10 {
		num := <-gen
		if num < 0 || num >= limit {
			t.Errorf("Value %d out of range [0, 100)", num)
		}
	}
}

func TestRandomGeneratorCleanup(t *testing.T) {
	quit := make(chan struct{})
	gen := randomGenerator(quit, 100)

	<-gen

	close(quit)

	select {
	case _, ok := <-gen:
		if ok {
			t.Error("Channel should have been closed")
		}
	case <-time.After(1 * time.Second):
		t.Error("Deadlock detected: Goroutine did not exit after quit signal")
	}
}
