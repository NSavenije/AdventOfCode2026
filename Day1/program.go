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

	counts := map[int]int{}
	for _, line := range lines {
		amount, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("invalid amount in line %q: %s", line, err)
		}
		counts[amount]++
	}

	fmt.Println(solve(counts, func(a, b int) bool { return a > b }))
	fmt.Println(solve(counts, func(a, b int) bool { return a < b }))
}

func solve(counts map[int]int, f func(int, int) bool) int {
	return fold(func(a, b int) int { return a * b }, 1, findTailN(counts, 3, f))
}

func findTailN(counts map[int]int, n int, compare func(int, int) bool) []int {
	keys := make([]int, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return compare(counts[keys[i]], counts[keys[j]])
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
