package main

import (
	"adventofcode2026/aocinput"
	"fmt"
	"log"
	"strconv"
	"strings"
)

func main() {
	lines, err := aocinput.Lines("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}
	instructions := strings.Split(lines[0], " ")

	funcs := make([]func(string) string, len(instructions))
	for i, instruction := range instructions {
		funcs[i] = parseButton(instruction)
	}

	results := make(map[string]struct{})
	queue := []string{"0"}
	for len(queue) > 0 {
		current := queue[0]
		for f := range funcs {
			res := funcs[f](current)
			if _, ok := results[res]; !ok {
				queue = append(queue, res)
				results[res] = struct{}{}
			}
		}
		queue = queue[1:]
	}

	total := 0
	for str := range results {
		num, _ := strconv.Atoi(str)
		total += num
	}
	fmt.Println(total)
}

const maxLen = 4

// capLen rejects a result that grew past the display's digit limit,
// returning the unchanged value instead (matches the puzzle's button behavior).
func capLen(disp, res string) string {
	if len(res) > maxLen {
		return disp
	}
	return res
}

func parseButton(button string) func(string) string {
	button = strings.Trim(button, "[]")

	switch {
	case button == "oct":
		return oct
	case button == "bksp":
		return bksp
	case strings.HasPrefix(button, "*"):
		return multBy(atoi(button[1:]))
	case strings.HasPrefix(button, "/"):
		return divBy(atoi(button[1:]))
	case strings.Contains(button, "->"):
		from, to, _ := strings.Cut(button, "->")
		return replaceDigits(from, to)
	default:
		return appendDigits(button)
	}
}

func atoi(s string) int {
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
	val, _ := strconv.Atoi(disp)
	return capLen(disp, fmt.Sprintf("%o", val))
}

func multBy(factor int) func(string) string {
	return func(disp string) string {
		val, _ := strconv.Atoi(disp)
		return capLen(disp, strconv.Itoa(val*factor))
	}
}

func divBy(divisor int) func(string) string {
	return func(disp string) string {
		val, _ := strconv.Atoi(disp)
		return strconv.Itoa(val / divisor)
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
			return capLen(disp, digits)
		}
		return capLen(disp, disp+digits)
	}
}
