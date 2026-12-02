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

	instructions := lines[0]
	indices := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	part1 := 0
	current := 'r'
	freqs := map[rune]int{}
	for _, next := range instructions {
		freqs[next]++
		nextIndex := indices[next]
		currentIndex := indices[current]
		distMod := nextIndex - currentIndex
		if distMod <= 0 {
			distMod = distMod + 6
		}
		part1 += distMod
		current = next
	}

	fmt.Println(part1)
	part2 := 0
	part2 += freqs['r'] * 6
	part2 += 5
	part2 += (freqs['v'] - 1) * 6
	part2 += 4
	part2 += (freqs['g'] - 1) * 6
	part2 += 5
	part2 += (freqs['y'] - 1) * 6
	part2 += 5
	part2 += (freqs['o'] - 1) * 6
	fmt.Println(part2)

}
