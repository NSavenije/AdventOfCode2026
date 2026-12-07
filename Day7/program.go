package main

import (
	"adventofcode2026/aocinput"
	"fmt"
	"log"
	"strconv"
	"strings"
)

type Point struct {
	X int
	Y int
}

type Node struct {
	Kind       string // at from between
	X, Y       int    // at
	Dx, Dy     int    // from
	Ref        string // from
	RefA, RefB string // between
}

func main() {
	lines, err := aocinput.Lines("small.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}

	nodes := map[string]Node{}
	for _, line := range lines {
		name, node := parseLine(line)
		nodes[name] = node
	}

	cache := map[string]Point{}
	shovel := resolve("SHOVEL", nodes, cache)
	fmt.Println(shovel.X, ",", shovel.Y)
}

func resolve(name string, nodes map[string]Node, cache map[string]Point) Point {
	if p, ok := cache[name]; ok {
		return p
	}

	node, ok := nodes[name]
	if !ok {
		log.Fatalf("unknown node: %s", name)
	}

	var p Point
	switch node.Kind {
	case "at":
		p = Point{node.X, node.Y}
	case "from":
		base := resolve(node.Ref, nodes, cache)
		p = Point{base.X + node.Dx, base.Y + node.Dy}
	case "between":
		a := resolve(node.RefA, nodes, cache)
		b := resolve(node.RefB, nodes, cache)
		p = Point{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
	default:
		log.Fatalf("unknown kind: %s", node.Kind)
	}

	cache[name] = p
	return p
}

func parseLine(line string) (string, Node) {
	parts := strings.SplitN(line, " is ", 2)
	name, rest := parts[0], parts[1]

	switch {
	case strings.HasPrefix(rest, "at "):
		coords := strings.Split(rest[len("at "):], ",")
		return name, Node{Kind: "at", X: unsafeAtoi(coords[0]), Y: unsafeAtoi(coords[1])}
	case strings.HasPrefix(rest, "between "):
		refs := strings.Split(rest[len("between "):], " and ")
		return name, Node{Kind: "between", RefA: refs[0], RefB: refs[1]}
	default:
		fields := strings.Split(rest, " from ")
		coords := strings.Split(fields[0], ",")
		return name, Node{Kind: "from", Dx: unsafeAtoi(coords[0]), Dy: unsafeAtoi(coords[1]), Ref: fields[1]}
	}
}

func unsafeAtoi(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		log.Fatalf("bad int %q: %s", s, err)
	}
	return val
}
