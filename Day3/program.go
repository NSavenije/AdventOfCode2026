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
	part1 := 0
	part2 := 0
	for y, line := range lines {
		for x, col := range line {
			if col == '#' {
				part1 += findSquare(lines, x, y, false)
				part2 += findSquare(lines, x, y, true)
			}
		}
	}

	fmt.Println(part1)
	fmt.Println(part2)
}

func findSquare(lines [][]rune, x int, y int, rotate bool) int {
	max := x
	if y > max {
		max = y
	}
	maxRotate := 1
	if rotate == true {
		maxRotate = len(lines)
	}
	count := 0
	for i := 1; i < len(lines)-max; i++ {
		for rot := 0; rot < maxRotate; rot++ {
			if !inBounds(lines, y+i, x-rot) || !inBounds(lines, y+rot, x+i) || !inBounds(lines, y+i+rot, x+i-rot) {
				continue
			}
			if lines[y+i][x-rot] == '#' && lines[y+rot][x+i] == '#' && lines[y+i+rot][x+i-rot] == '#' {

				count++
			}
		}
	}
	return count
}

func inBounds(lines [][]rune, y int, x int) bool {
	if y < 0 || y >= len(lines) {
		return false
	}
	if x < 0 || x >= len(lines[y]) {
		return false
	}
	return true
}
