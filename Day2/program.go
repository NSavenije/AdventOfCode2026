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
	indices := map[rune]int{}
	indices['r'] = 0
	indices['o'] = 1
	indices['y'] = 2
	indices['g'] = 3
	indices['b'] = 4
	indices['v'] = 5
	distance := 0
	this := 'r'
	freqs := map[rune]int{}
	for _, next := range instructions {
		freqs[next]++
		nextIndex := indices[next]
		thisIndex := indices[this]
		distMod := nextIndex - thisIndex
		if distMod <= 0 {
			distMod = distMod + 6
		}
		distance += distMod
		this = next
	}

	fmt.Println(distance)
	distance = 0
	distance += freqs['r'] * 6
	distance += 5
	distance += (freqs['v'] - 1) * 6
	distance += 4
	distance += (freqs['g'] - 1) * 6
	distance += 5
	distance += (freqs['y'] - 1) * 6
	distance += 5
	distance += (freqs['o'] - 1) * 6
	fmt.Println(distance)

}

// (286 + 107 + 206 + 195 + 181) * 6 + 19
