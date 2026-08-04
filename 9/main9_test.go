package main

import (
	"math"
	"testing"
	"time"
)

func TestCubeNumbersBasic(t *testing.T) {
	in := make(chan uint8)
	out := make(chan float64)

	go calculate(in, out)

	tests := []struct {
		input    uint8
		expected float64
	}{
		{2, 8.0},
		{3, 27.0},
		{4, 64.0},
		{5, 125.0},
		{10, 1000.0},
	}

	go func() {
		defer close(in)
		for _, tc := range tests {
			in <- tc.input
		}
	}()

	for _, tc := range tests {
		select {
		case result := <-out:
			if result != tc.expected {
				t.Errorf("Cube of %d: expected %.2f, got %.2f", tc.input, tc.expected, result)
			}
		case <-time.After(1 * time.Second):
			t.Fatalf("Timed out waiting for cube of %d", tc.input)
		}
	}
}

func TestCubeNumbersEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    uint8
		expected float64
	}{
		{"zero", 0, 0.0},
		{"one", 1, 1.0},
		{"max uint8", 255, 16581375.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := make(chan uint8)
			out := make(chan float64)

			go calculate(in, out)

			go func() {
				in <- tc.input
				close(in)
			}()

			select {
			case result := <-out:
				if math.Abs(result-tc.expected) > 0.0001 {
					t.Errorf("Expected %.2f, got %.2f", tc.expected, result)
				}
			case <-time.After(1 * time.Second):
				t.Fatal("Timed out")
			}
		})
	}
}

func TestCubeNumbersChannelCloses(t *testing.T) {
	in := make(chan uint8)
	out := make(chan float64)

	go calculate(in, out)

	close(in)

	select {
	case _, ok := <-out:
		if ok {
			t.Error("Out channel should be closed")
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Out channel was not closed after input closed")
	}
}

func TestCubeNumbersEmptyInput(t *testing.T) {
	in := make(chan uint8)
	out := make(chan float64)

	go calculate(in, out)

	close(in)

	count := 0
	for range out {
		count++
	}

	if count != 0 {
		t.Errorf("Expected 0 results, got %d", count)
	}
}
