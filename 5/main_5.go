package main

func Intersection(a, b []int) (bool, []int) {
	set := make(map[int]bool, len(a))
	for _, v := range a {
		set[v] = true
	}

	seen := make(map[int]bool)
	result := []int{}

	for _, v := range b {
		if set[v] && !seen[v] {
			result = append(result, v)
			seen[v] = true
		}
	}

	return len(result) > 0, result
}