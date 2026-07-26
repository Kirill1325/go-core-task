package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"slices"
)

var (
	infoLog  = log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	warnLog  = log.New(os.Stdout, "WARN: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLog = log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
)

func createRandomSlice(size int, limit int) ([]int, error) {
	if size <= 0 {
		return nil, errors.New("size must be greater than 0")
	}
	if limit <= 0 {
		return nil, errors.New("limit must be greater than 0")
	}

	slice := make([]int, size)
	for i := range size {
		slice[i] = rand.IntN(limit)
	}
	return slice, nil
}

func sliceExample(slice []int) ([]int, error) {
	if slice == nil {
		return nil, errors.New("slice cannot be nil")
	}

	var evenSlice []int

	for _, v := range slice {
		if v%2 == 0 {
			evenSlice = append(evenSlice, v)
		}
	}

	if len(evenSlice) == 0 {
		return nil, errors.New("no even numbers found")
	}

	return evenSlice, nil
}

func addElements(slice []int, number int) ([]int, error) {
	if slice == nil {
		return nil, errors.New("slice cannot be nil")
	}
	return append(slice, number), nil
}

func copySlice(slice []int) ([]int, error) {
	if slice == nil {
		return nil, errors.New("slice cannot be nil")
	}

	if len(slice) == 0 {
		return nil, errors.New("cannot copy an empty slice")
	}

	copiedSlice := make([]int, len(slice))
	copy(copiedSlice, slice)

	return copiedSlice, nil
}

func removeElement(slice []int, index int) ([]int, error) {
	if slice == nil {
		return nil, errors.New("slice cannot be nil")
	}
	if index < 0 || index >= len(slice) {
		return nil, fmt.Errorf("index %d out of bounds for slice of length %d", index, len(slice))
	}

	return slices.Delete(slice, index, index+1), nil
}

func main() {
	randomSlice, err := createRandomSlice(10, 100)
	if err != nil {
		errorLog.Printf("Failed to create random slice due to: %v\n", err)
	}
	infoLog.Printf("Random slice : %v\n", randomSlice)

	evenSlice, err := sliceExample(randomSlice)
	if err != nil {
		errorLog.Printf("Failed to find even numbers due to: %v", err)
	}
	infoLog.Printf("Filtered slice: %v\n", evenSlice)

	appendedSlice, err := addElements(randomSlice, 10000)
	if err != nil {
		errorLog.Printf("Failed to add element due to: %v", err)
	}
	infoLog.Printf("Slice after append: %v\n", appendedSlice)

	copiedSlice, err := copySlice(appendedSlice)
	if err != nil {
		errorLog.Printf("Failed to copy slice due to: %v", err)
	}
	infoLog.Printf("Copied slice: %v\n", copiedSlice)

	removed, err := removeElement(copiedSlice, 3)
	if err != nil {
		errorLog.Printf("Failed to remove element due to: %v\n", err)
	}
	infoLog.Printf("Slice after remove: %v\n", removed)
}
