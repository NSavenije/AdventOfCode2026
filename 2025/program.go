package main

import (
	"fmt"
	"log"
	"strconv"

	"adventofcode2026/aocinput"
)

func main() {
	lines, err := aocinput.Lines("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}

	zeroCount := 0
	dialPosition := 50
	for _, line := range lines {
		amount, err := strconv.Atoi(line[1:])
		if err != nil {
			log.Fatalf("invalid amount in line %q: %s", line, err)
		}

		switch line[0] {
		case 'L':
			dialPosition = mod(dialPosition-amount, 100)
		case 'R':
			dialPosition = mod(dialPosition+amount, 100)
		}

		if dialPosition == 0 {
			zeroCount++
		}
	}

	fmt.Println(zeroCount)
}

// mod returns n modulo m in the mathematical sense, always in [0, m),
// unlike Go's % operator which can return a negative result for a
// negative n.
func mod(n, m int) int {
	return (n%m + m) % m
}
