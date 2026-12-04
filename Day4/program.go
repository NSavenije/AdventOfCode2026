package main

import (
	"adventofcode2026/aocinput"
	"fmt"
	"log"
)

func main() {
	lines, err := aocinput.Lines("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}
	total := 0
	for _, line := range lines {
		total += minInstructions(line)
	}
	fmt.Println(total)
}

func minInstructions(barcode string) int {
	// Potential Patters -> everything from the first non-? to the last non-?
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

	// test every Length of sequence from the start
	for patternLength := 1; patternLength <= (end - start + 1); patternLength++ {
		pattern := barcode[start : start+patternLength]
		valid := testPattern(barcode, pattern)
		fmt.Println(pattern, valid)
		if valid {
			return len(pattern)
		}
	}

	return len(barcode)
}

func testPattern(code string, pattern string) bool {
	// pattern rgb
	// code    ??rgbrgbrgbrgb???
	// start   ^

	for patternStart := 0; patternStart < len(pattern); patternStart++ {
		patternIndex := patternStart
		patternBytes := []byte(pattern)
		failed := false
		for codeIndex := 0; codeIndex < len(code); codeIndex++ {

			if code[codeIndex] != '?' && code[codeIndex] != patternBytes[patternIndex] {
				if patternBytes[patternIndex] == '?' {
					patternBytes[patternIndex] = code[codeIndex]
				} else {
					failed = true
					break
				}
			}
			patternIndex = (patternIndex + 1) % len(patternBytes)
		}
		if !failed {
			return true
		}
	}
	return false
}
