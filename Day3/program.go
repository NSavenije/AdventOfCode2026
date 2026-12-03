package main

import (
	"adventofcode2026/aocinput"
	"fmt"
	"log"
)

func main() {
	lines, err := aocinput.Grid("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}
	count := 0
	for y, line := range lines {
		for x, col := range line {
			if col == '#' {
				count += findSquare(lines, x, y)
			}
		}
	}

	fmt.Println(count)
}

func findSquare(lines [][]rune, x int, y int) int {
	max := x
	if y > max {
		max = y
	}
	count := 0
	for i := 1; i < len(lines)-max; i++ {
		if lines[y+i][x] == '#' && lines[y][x+i] == '#' && lines[y+i][x+i] == '#' {
			count++
		}
	}
	return count
}
