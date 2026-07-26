package main

import (
	"reflect"
	"testing"
)

func TestCreateRandomSliceValidInput(t *testing.T) {
	size := 10
	limit := 100

	randomSlice, err := createRandomSlice(size, limit)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(randomSlice) != size {
		t.Errorf("Expected length %d, got %d", size, len(randomSlice))
	}

	for i, v := range randomSlice {
		if v < 0 || v >= limit {
			t.Errorf("Value at index %d is %d, expected between 0 and %d", i, v, limit-1)
		}
	}
}

func TestCreateRandomSliceInvalidSize(t *testing.T) {
	testCases := []struct {
		name  string
		size  int
		limit int
	}{
		{"zero size", 0, 100},
		{"negative size", -5, 100},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			randomSlice, err := createRandomSlice(testCase.size, testCase.limit)
			if err == nil {
				t.Error("Expected error, got nil")
			}
			if randomSlice != nil {
				t.Errorf("Expected nil slice, got %v", randomSlice)
			}
		})
	}
}

func TestCreateRandomSliceInvalidLimit(t *testing.T) {
	testCases := []struct {
		name  string
		size  int
		limit int
	}{
		{"zero limit", 10, 0},
		{"negative limit", 10, -5},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			randomSlice, err := createRandomSlice(testCase.size, testCase.limit)

			if err == nil {
				t.Error("Expected error, got nil")
			}
			if randomSlice != nil {
				t.Errorf("Expected nil slice, got %v", randomSlice)
			}
		})
	}
}

func TestSliceExample(t *testing.T) {
	inputSlice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	expectedOutput := []int{2, 4, 6, 8, 10}
	output, err := sliceExample(inputSlice)
	if err != nil {
		t.Errorf("Expected no error, got: %v\n", err)
	}

	if !reflect.DeepEqual(expectedOutput, output) {
		t.Errorf("Expected: %v, got: %v\n", expectedOutput, output)
	}
}

func TestSliceExampleNoEvens(t *testing.T) {
	inputSlice := []int{1, 3, 5, 7, 9}
	_, err := sliceExample(inputSlice)

	if err == nil {
		t.Error("Expected error: \"no even numbers found\", got nil")
	}
}

func TestAddElements(t *testing.T) {
	inputSlice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	numberToAdd := 1000
	expectedOutput := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1000}

	output, err := addElements(inputSlice, numberToAdd)
	if err != nil {
		t.Errorf("Expected no error, got: %v\n", err)
	}

	if !reflect.DeepEqual(expectedOutput, output) {
		t.Errorf("Expected: %v, got: %v\n", expectedOutput, output)
	}
}

func TestCopySlice(t *testing.T) {
	sliceToCopy := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	copiedSlice, err := copySlice(sliceToCopy)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	if !reflect.DeepEqual(sliceToCopy, copiedSlice) {
		t.Errorf("Slices are not equal. Original: %v, result: %v", sliceToCopy, copiedSlice)
	}
}

func TestCopySliceMutateOriginal(t *testing.T) {
	sliceToCopy := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	expected := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	copiedSlice, err := copySlice(sliceToCopy)
	if err != nil {
		t.Errorf("Expected no error, got: %v\n", err)
	}

	sliceToCopy[1] = 99

	if reflect.DeepEqual(sliceToCopy, expected) {
		t.Error("Original slice was not mutated — test is invalid\n")
	}

	if !reflect.DeepEqual(expected, copiedSlice) {
		t.Errorf("Mutation of original slice affects a copy. Copied slice: %v\n", copiedSlice)
	}
}

func TestRemoveElement(t *testing.T) {
	inputSlice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	indexToDelete := 5
	expected := []int{1, 2, 3, 4, 5, 7, 8, 9, 10}

	result, err := removeElement(inputSlice, indexToDelete)
	if err != nil {
		t.Errorf("Expected no error, got: %v\n", result)
	}

	if !reflect.DeepEqual(expected, result) {
		t.Errorf("Failed to remove value by index. Expected: %v, got: %v\n", expected, result)
	}
}

func TestRemoveElementOutOfBounds(t *testing.T) {
	inputSlice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	indexToDelete := 15

	_, err := removeElement(inputSlice, indexToDelete)
	if err == nil {
		t.Errorf("Expected error \"index %d out of bounds for slice of length %d\"", indexToDelete, len(inputSlice))
	}
}
