package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

func typeof(variable any) string {
	return fmt.Sprintf("%T", variable)
}

func combineString(variables ...any) string {
	var combined []string

	for _, v := range variables {
		combined = append(combined, fmt.Sprint(v))
	}

	return strings.Join(combined, " ")
}

func getRuneSlice(str string) []rune {
	return []rune(str)
}

func encodeWithSalt(runes []rune, salt string) string {
	data := []byte(string(runes))

	h := hmac.New(sha256.New, []byte(salt))
	h.Write(data)

	return hex.EncodeToString(h.Sum(nil))
}

func main() {
	var numDecimal int = 42
	var numOctal int = 052
	var numHexadecimal int = 0x2A
	var pi float64 = 3.14
	var name string = "Golang"
	var isActive bool = true
	var complexNum complex64 = 1 + 2i

	fmt.Printf("Type of dec: %v\n", typeof(numDecimal))
	fmt.Printf("Type of oct: %v\n", typeof(numOctal))
	fmt.Printf("Type of hex: %v\n", typeof(numHexadecimal))
	fmt.Printf("Type of fl: %v\n", typeof(pi))
	fmt.Printf("Type of str: %v\n", typeof(name))
	fmt.Printf("Type of b: %v\n", typeof(isActive))
	fmt.Printf("Type of complex: %v\n", typeof(complexNum))

	combinedString := combineString(numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum)
	fmt.Printf("Combined string: %s\n", combinedString)

	runeSlice := getRuneSlice(combinedString)
	fmt.Printf("Rune Slice: %v\n", runeSlice)

	encodedString := encodeWithSalt(runeSlice, "go-2024")
	fmt.Printf("Encoded string: %v\n", encodedString)
}
