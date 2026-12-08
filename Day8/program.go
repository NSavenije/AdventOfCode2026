package main

import (
	"adventofcode2026/aocinput"
	"log"
	"math"
	"sort"
	"strconv"
)

func main() {
	lines, err := aocinput.Lines("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}
	seed := lines[0]
	start := atoi(lines[1])
	length := atoi(lines[2])

	result := make([]byte, length)
	for i := range length {
		result[i] = resolveChar(seed, start-1+i)
	}
	println(string(result))
	start = atoi(lines[1]) + 100000000000000

	for i := range length {
		result[i] = resolveChar(seed, start-1+i)
	}
	println(string(result))
}

func resolveChar(seed string, p int) byte {
	lenseed := len(seed)
	for p >= lenseed {
		bound := 2 * int(math.Sqrt(float64(p)))
		i := sort.Search(bound, func(i int) bool {
			return lengthAtStep(lenseed, i) > p
		})

		lenBefore := lengthAtStep(lenseed, i-1)
		offset := p - lenBefore
		// abcdeaCB
		//        ^
		// index 1 of block 2
		// p = 2 * (2-1) - 1
		// p = 1
		p = 2*(i-1) - offset
	}
	return seed[p]
}

func lengthAtStep(l int, i int) int {
	return l + i*(i+1)/2
}

func atoi(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		log.Fatalf("bad int %q: %s", s, err)
	}
	return val
}

// abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc
// abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc
// ceacbede
// dceacbed
