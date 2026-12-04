package main

import (
	"adventofcode2026/aocinput"
	"fmt"
	"log"
	"strings"
)

func main() {
	lines, err := aocinput.Lines("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}
	total := 0
	var buffer strings.Builder

	for _, line := range lines {
		total += minInstructions(line)
		buffer.WriteString(line)
	}
	fmt.Println(total)
	fmt.Println(minInstructions(buffer.String()))
}

func minInstructions(barcode string) int {
	// Potential Patterns -> everything from the first non-? to the last non-?
	start := -1
	end := -1
	for i, c := range barcode {
		if start == -1 && c != '?' {
			start = i
		}
		if c != '?' {
			end = i
		}
	}
	if start == -1 {
		return 1
	}

	for length := 1; length <= (end - start + 1); length++ {
		if hasPeriod(barcode, length) {
			return length
		}
	}

	panic("unreachable: full-span period always matches")
}

func hasPeriod(barcode string, length int) bool {
	known := make([]byte, length)
	for i := 0; i < len(barcode); i++ {
		c := barcode[i]
		if c == '?' {
			continue
		}
		slot := i % length
		if known[slot] == 0 {
			known[slot] = c
		} else if known[slot] != c {
			return false
		}
	}
	return true
}
