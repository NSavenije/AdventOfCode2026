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
	fmt.Println(instructions)
	funcs := []func(string) string{niltonine, bksp, onetonine, divtwo, oct, three, two, timesnine, timesfive}

	results := make(map[string]struct{})
	queue := []string{"0"}
	// for a := range funcs {
	// 	for b := range funcs {
	// 		for c := range funcs {
	// 			results[funcs[c](funcs[b](funcs[a]("0")))] = struct{}{}
	// 		}
	// 	}
	// }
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

func bksp(disp string) string {
	if len(disp) <= 1 {
		return "0"
	}
	return disp[:len(disp)-1]
}

func onetonine(disp string) string {
	return strings.ReplaceAll(disp, "1", "9")
}

func niltonine(disp string) string {
	return strings.ReplaceAll(disp, "0", "9")
}

func divtwo(disp string) string {
	val, _ := strconv.Atoi(disp)
	return strconv.Itoa(val / 2)
}

func oct(disp string) string {
	intValue, _ := strconv.Atoi(disp)
	octValue := fmt.Sprintf("%o", intValue)
	if len(octValue) > 4 {
		return disp
	}
	return octValue
}

func three(disp string) string {
	if len(disp) == 4 {
		return disp
	}
	if disp == "0" {
		return "3"
	}
	return (disp + "3")
}

func two(disp string) string {
	if len(disp) == 4 {
		return disp
	}
	if disp == "0" {
		return "2"
	}
	return (disp + "2")
}

func timesnine(disp string) string {
	val, _ := strconv.Atoi(disp)
	res := strconv.Itoa(val * 9)
	if len(res) > 4 {
		return disp
	}
	return res
}

func timesfive(disp string) string {
	val, _ := strconv.Atoi(disp)
	res := strconv.Itoa(val * 5)
	if len(res) > 4 {
		return disp
	}
	return res
}
