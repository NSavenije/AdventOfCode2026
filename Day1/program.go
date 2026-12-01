package main

import (
	"log"
	"math"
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

	log.Println(solve(counts, func(a, b int) bool { return a > b }))
	log.Println(solve(counts, func(a, b int) bool { return a < b }))
}

func solve(counts map[int]int, f func(int, int) bool) int {
	return fold(func(a, b int) int { return a * b }, 1, findTailN(counts, 3, f))
}

func findTailN(counts map[int]int, n int, f func(int, int) bool) []int {
	a, b, c := getInit(f), getInit(f), getInit(f)
	akey, bkey, ckey := -1, -1, -1
	for key, value := range counts {
		if f(value, a) {
			c = b
			b = a
			a = value
			ckey = bkey
			bkey = akey
			akey = key
		} else if f(value, b) {
			c = b
			b = value
			ckey = bkey
			bkey = key
		} else if f(value, c) {
			c = value
			ckey = key
		}
	}
	return []int{akey, bkey, ckey}
}

func fold(f func(int, int) int, init int, xs []int) int {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

func getInit(f func(int, int) bool) int {
	if f(1, 0) {
		return math.MinInt
	}
	return math.MaxInt
}
