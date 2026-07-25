package main

import (
	"testing"
)

func TestTypeof(t *testing.T) {
	inputs := []struct {
		input    any
		expected string
	}{
		{42, "int"},
		{052, "int"},
		{0x2A, "int"},
		{3.14, "float64"},
		{"Golang", "string"},
		{true, "bool"},
		{complex64(1 + 2i), "complex64"},
	}

	for _, input := range inputs {
		res := typeof(input.input)
		if res != input.expected {
			t.Errorf("typeof(%v) failed: expected %s, got %s", input.input, input.expected, res)
		}
	}
}

func TestCombineStrings(t *testing.T) {
	res := combineString(42, "Golang", true)
	expected := "42 Golang true"

	if res != expected {
		t.Errorf("combineString() failed: expected %s, got %s", expected, res)
	}
}

func TestGetRuneSlice(t *testing.T) {
	input := "test🌍"
	result := getRuneSlice(input)

	if len(result) != 5 {
		t.Errorf("getRuneSlice length failed: expected 5, got %d", len(result))
	}

	if result[4] != '🌍' {
		t.Errorf("getRuneSlice content failed: expected 🌍, got %c", result[2])
	}
}

func TestEncodeWithSalt(t *testing.T) {
	runes := []rune("hello")
	salt := "go-2024"

	hash1 := encodeWithSalt(runes, salt)
	hash2 := encodeWithSalt(runes, salt)

	if hash1 != hash2 {
		t.Error("encodeWithSalt failed: non-deterministic output")
	}

	hash3 := encodeWithSalt(runes, "different-salt")
	if hash1 == hash3 {
		t.Error("encodeWithSalt failed: different salts produced same hash")
	}
}
