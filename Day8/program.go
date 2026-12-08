package main

import (
	"adventofcode2026/aocinput"
	"log"
	"slices"
	"strconv"
)

func main() {
	lines, err := aocinput.Lines("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}
	seed := lines[0]
	start := atoi(lines[1]) + 100000000000000
	length := atoi(lines[2])
	step := 1
	for len(seed) < start+length {
		index := step - 1
		size := step
		seed += reverseString(seed[index : index+size])
		step++
	}

	println(seed[start-1 : start+length-1])
}

func resolve(p int) byte {
	1(1+)
}

func reverseString(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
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
