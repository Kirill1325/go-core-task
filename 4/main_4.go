package main

import (
	"fmt"
)

func intersection(slice1 []string, slice2 []string) []string {
	diff := make(map[string]struct{})
	for _, item := range slice2 {
		diff[item] = struct{}{}
	}

	var res []string

	for _, v := range slice1 {
		if _, found := diff[v]; !found {
			res = append(res, v)
		}
	}

	return res
}

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	result := intersection(slice1, slice2)
	fmt.Println(result)
}
