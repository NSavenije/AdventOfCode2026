// Package aocinput provides small helpers for reading Advent of Code
// puzzle input, either line by line or as a whole.
package aocinput

import (
	"bufio"
	"os"
	"strings"
)

// Lines reads path and returns its contents as a slice of lines, with
// line terminators stripped. Use this when each line is parsed
// independently (e.g. "L58", "R12", ...).
func Lines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

// ForEachLine streams path line by line, calling fn for each one.
// Prefer this over Lines when the input is too large to comfortably
// hold in memory at once.
func ForEachLine(path string, fn func(line string) error) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if err := fn(scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// Raw reads path and returns its entire contents as a single string,
// with one trailing newline trimmed, if present.
func Raw(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\n"), nil
}

// Grid reads path as a 2D grid of runes, one row per line. Handy for
// "parse a map" style puzzles.
func Grid(path string) ([][]rune, error) {
	lines, err := Lines(path)
	if err != nil {
		return nil, err
	}

	grid := make([][]rune, len(lines))
	for i, line := range lines {
		grid[i] = []rune(line)
	}
	return grid, nil
}

// Blocks splits path's contents into groups of lines separated by one
// or more blank lines. Handy for puzzles whose input comes as records
// separated by empty lines.
func Blocks(path string) ([][]string, error) {
	lines, err := Lines(path)
	if err != nil {
		return nil, err
	}

	var blocks [][]string
	var current []string
	for _, line := range lines {
		if line == "" {
			if len(current) > 0 {
				blocks = append(blocks, current)
				current = nil
			}
			continue
		}
		current = append(current, line)
	}
	if len(current) > 0 {
		blocks = append(blocks, current)
	}
	return blocks, nil
}
