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

	log.Println(part1(counts))
	log.Println(part2(counts))
}

func part1(counts map[int]int) int {
	gt := func(a, b int) bool { return a > b }
	akey, bkey, ckey := findTailN(counts, 3, gt)
	return akey * bkey * ckey
}

func part2(counts map[int]int) int {
	lt := func(a, b int) bool { return a < b }
	akey, bkey, ckey := findTailN(counts, 3, lt)
	return akey * bkey * ckey
}

func findTailN(counts map[int]int, n int, f func(int, int) bool) (int, int, int) {
	a, b, c := getInit(f), getInit(f), getInit(f)
	akey, bkey, ckey := -1, -1, -1
	for key, value := range counts {
		if apply(f, value, a) {
			c = b
			b = a
			a = value
			ckey = bkey
			bkey = akey
			akey = key
		} else if apply(f, value, b) {
			c = b
			b = value
			ckey = bkey
			bkey = key
		} else if apply(f, value, c) {
			c = value
			ckey = key
		}
	}
	return akey, bkey, ckey
}

func apply(f func(int, int) bool, a, b int) bool {
	return f(a, b)
}

func getInit(f func(int, int) bool) int {
	if apply(f, 1, 0) {
		return math.MinInt
	}
	return math.MaxInt
}
