package main

import (
	"fmt"
	"log"
	"sort"
	"strconv"

	"adventofcode2026/aocinput"
)

func main() {
	lines, err := aocinput.Lines("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}

	freqs := map[int]int{}
	for _, line := range lines {
		key, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("invalid key in line %q: %s", line, err)
		}
		freqs[key]++
	}

	fmt.Println(solve(freqs, func(a, b int) bool { return a > b }))
	fmt.Println(solve(freqs, func(a, b int) bool { return a < b }))
}

func solve(freqs map[int]int, f func(int, int) bool) int {
	return fold(func(a, b int) int { return a * b }, 1, findTailN(freqs, 3, f))
}

func findTailN(freqs map[int]int, n int, compare func(int, int) bool) []int {
	keys := make([]int, 0, len(freqs))
	for k := range freqs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return compare(freqs[keys[i]], freqs[keys[j]])
	})
	return keys[:min(n, len(keys))]
}

func fold(f func(int, int) int, init int, xs []int) int {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}
