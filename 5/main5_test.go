package main

import (
	"sort"
	"testing"
)

// helper
func equalSlices(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	sortedA := make([]int, len(a))
	sortedB := make([]int, len(b))
	copy(sortedA, a)
	copy(sortedB, b)
	sort.Ints(sortedA)
	sort.Ints(sortedB)
	for i := range sortedA {
		if sortedA[i] != sortedB[i] {
			return false
		}
	}
	return true
}

func TestIntersectionBasic(t *testing.T) {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	hasIntersection, result := Intersection(a, b)

	if !hasIntersection {
		t.Error("Expected intersection to exist")
	}
	if !equalSlices(result, []int{64, 3}) {
		t.Errorf("Expected [64, 3], got %v", result)
	}
}

func TestIntersectionNone(t *testing.T) {
	a := []int{1, 2, 3}
	b := []int{4, 5, 6}

	hasIntersection, result := Intersection(a, b)

	if hasIntersection {
		t.Error("Expected no intersection")
	}
	if len(result) != 0 {
		t.Errorf("Expected empty slice, got %v", result)
	}
}

func TestIntersectionIdentical(t *testing.T) {
	a := []int{1, 2, 3}
	b := []int{1, 2, 3}

	hasIntersection, result := Intersection(a, b)

	if !hasIntersection {
		t.Error("Expected intersection")
	}
	if !equalSlices(result, []int{1, 2, 3}) {
		t.Errorf("Expected [1, 2, 3], got %v", result)
	}
}

func TestIntersectionOneEmpty(t *testing.T) {
	a := []int{1, 2, 3}
	b := []int{}

	hasIntersection, result := Intersection(a, b)

	if hasIntersection {
		t.Error("Expected no intersection with empty slice")
	}
	if len(result) != 0 {
		t.Errorf("Expected empty slice, got %v", result)
	}
}

func TestIntersectionBothEmpty(t *testing.T) {
	a := []int{}
	b := []int{}

	hasIntersection, result := Intersection(a, b)

	if hasIntersection {
		t.Error("Expected no intersection")
	}
	if len(result) != 0 {
		t.Errorf("Expected empty slice, got %v", result)
	}
}

func TestIntersectionDuplicates(t *testing.T) {
	a := []int{1, 1, 2, 2, 3}
	b := []int{2, 2, 3, 3, 4}

	hasIntersection, result := Intersection(a, b)

	if !hasIntersection {
		t.Error("Expected intersection")
	}
	if !equalSlices(result, []int{2, 3}) {
		t.Errorf("Expected [2, 3], got %v", result)
	}
}
