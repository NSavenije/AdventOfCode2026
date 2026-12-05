package main

import (
	"adventofcode2026/aocinput"
	"fmt"
	"log"
	"strconv"
	"strings"
)

const maxLen = 4

func main() {
	lines, err := aocinput.Lines("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}
	instructions := strings.Split(lines[0], " ")

	funcs := buildFuncs(instructions)

	part1 := make(map[string]struct{})
	for a := range funcs {
		for b := range funcs {
			for c := range funcs {
				part1[funcs[c](funcs[b](funcs[a]("0")))] = struct{}{}
			}
		}
	}
	fmt.Println(sumDigits(part1))

	part2 := make(map[string]struct{})
	queue := []string{"0"}
	for len(queue) > 0 {
		current := queue[0]
		for f := range funcs {
			res := funcs[f](current)
			if len(res) > maxLen {
				continue
			}
			if _, ok := part2[res]; !ok {
				queue = append(queue, res)
				part2[res] = struct{}{}
			}
		}
		queue = queue[1:]
	}
	fmt.Println(sumDigits(part2))
}

func sumDigits(results map[string]struct{}) int {
	total := 0
	for str := range results {
		total += unsafeAtoi(str)
	}
	return total
}

func buildFuncs(instructions []string) []func(string) string {
	funcs := make([]func(string) string, len(instructions))
	for i, instruction := range instructions {
		funcs[i] = parseButton(instruction)
	}
	return funcs
}

func parseButton(button string) func(string) string {
	button = strings.Trim(button, "[]")

	switch {
	case button == "oct":
		return oct
	case button == "bksp":
		return bksp
	case strings.HasPrefix(button, "*"):
		return multBy(unsafeAtoi(button[1:]))
	case strings.HasPrefix(button, "/"):
		return divBy(unsafeAtoi(button[1:]))
	case strings.Contains(button, "->"):
		from, to, _ := strings.Cut(button, "->")
		return replaceDigits(from, to)
	default:
		return appendDigits(button)
	}
}

func unsafeAtoi(s string) int {
	val, _ := strconv.Atoi(s)
	return val
}

func bksp(disp string) string {
	if len(disp) <= 1 {
		return "0"
	}
	return disp[:len(disp)-1]
}

func oct(disp string) string {
	return fmt.Sprintf("%o", unsafeAtoi(disp))
}

func multBy(factor int) func(string) string {
	return func(disp string) string {
		return strconv.Itoa(unsafeAtoi(disp) * factor)
	}
}

func divBy(divisor int) func(string) string {
	return func(disp string) string {
		return strconv.Itoa(unsafeAtoi(disp) / divisor)
	}
}

func replaceDigits(from, to string) func(string) string {
	return func(disp string) string {
		return strings.ReplaceAll(disp, from, to)
	}
}

func appendDigits(digits string) func(string) string {
	return func(disp string) string {
		if disp == "0" {
			return digits
		}
		return disp + digits
	}
}
