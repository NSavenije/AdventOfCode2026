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

	counts := map[int]int{}
	for _, line := range lines {
		amount, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("invalid amount in line %q: %s", line, err)
		}
		counts[amount]++

	}

	a := 1000000
	b := 1000000
	c := 1000000
	akey := -1
	bkey := -1
	ckey := -1
	for key, value := range counts {
		// if value > a {
		// 	c = counts[bkey]
		// 	b = counts[ckey]
		// 	a = value
		// 	ckey = bkey
		// 	bkey = akey
		// 	akey = key
		// } else if value > b {
		// 	c = counts[ckey]
		// 	b = value
		// 	ckey = bkey
		// 	bkey = key
		// } else if value > c {
		// 	c = value
		// 	ckey = key
		// }
		if value < a {
			c = b
			b = a
			a = value
			ckey = bkey
			bkey = akey
			akey = key
		} else if value < b {
			c = b
			b = value
			ckey = bkey
			bkey = key
		} else if value < c {
			c = value
			ckey = key
		}
	}

	mul := akey * bkey * ckey

	fmt.Println(a, b, c, akey, bkey, ckey, mul)

}
