package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(duplicateCount("ansar"))
	fmt.Println(duplicateCount("Abcde"))
}

func duplicateCount(s1 string) int {
	s1 = strings.ToLower(s1)
	counts := make(map[rune]int)
	for _, ch := range s1 {
		counts[ch]++
	}
	duplicates := 0
	for _, count := range counts {
		if count > 1 {
			duplicates++
		}
	}
	return duplicates
}
