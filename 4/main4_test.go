package main

import (
	"reflect"
	"testing"
)

func TestFindMissing(t *testing.T) {
	tests := []struct {
		name   string
		sliceA []string
		sliceB []string
		expected   []string
	}{
		{
			name:   "Basic case",
			sliceA: []string{"apple", "banana", "cherry"},
			sliceB: []string{"banana"},
			expected:   []string{"apple", "cherry"},
		},
		{
			name:   "Both empty",
			sliceA: []string{},
			sliceB: []string{},
			expected:   nil,
		},
		{
			name:   "Slice 1 is empty",
			sliceA: []string{},
			sliceB: []string{"a", "b"},
			expected:   nil,
		},
		{
			name:   "Slice 2 is empty",
			sliceA: []string{"a", "b"},
			sliceB: []string{},
			expected:   []string{"a", "b"},
		},
		{
			name:   "Identical slices",
			sliceA: []string{"a", "b"},
			sliceB: []string{"a", "b"},
			expected:   nil,
		},
		{
			name:   "1 contains duplicates that are missing in 2",
			sliceA: []string{"a", "a", "b"},
			sliceB: []string{"b"},
			expected:   []string{"a", "a"},
		},
		{
			name:   "2 contains duplicates",
			sliceA: []string{"a", "b"},
			sliceB: []string{"b", "b", "b"},
			expected:   []string{"a"},
		},
		{
			name:   "Case sensitivity",
			sliceA: []string{"Apple"},
			sliceB: []string{"apple"},
			expected:   []string{"Apple"},
		},
		{
			name:   "Special characters and spaces",
			sliceA: []string{" ", "!@#", ""},
			sliceB: []string{"!@#"},
			expected:   []string{" ", ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := intersection(tt.sliceA, tt.sliceB)

			if len(got) == 0 && len(tt.expected) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("intersection() = %v, expected %v", got, tt.expected)
			}
		})
	}
}
