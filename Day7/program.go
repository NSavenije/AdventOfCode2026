package main

import (
	"adventofcode2026/aocinput"
	"fmt"
	"log"
	"math/big"
	"strconv"
	"strings"
)

type Point struct {
	X int
	Y int
}

type Node struct {
	LHS        string // the name this equation defines
	Kind       string // at from between
	X, Y       int    // at
	Dx, Dy     int    // from
	Ref        string // from
	RefA, RefB string // between
}

func main() {
	lines, err := aocinput.Lines("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}

	nodes := map[string]Node{}
	var order []Node
	for _, line := range lines {
		name, node := parseLine(line)
		node.LHS = name
		nodes[name] = node
		order = append(order, node)
	}

	cache := map[string]Point{}
	shovel := resolve("SHOVEL", nodes, cache)
	fmt.Println("part1:", shovel.X, ",", shovel.Y)

	x, y := solveFor("X", order)
	fmt.Println("part2:", x, ",", y)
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

// term is one named unknown in a linear equation, with its coefficient.
type term struct {
	name string
	coef int64
}

// equation represents coef·var (+ coef·var ...) = rhsX (and rhsY for the
// matching y-component), e.g. "2*LHS - RefA - RefB = 0" for a "between".
type equation struct {
	terms      []term
	rhsX, rhsY *big.Rat
}

func (n Node) equation() equation {
	switch n.Kind {
	case "at":
		return equation{
			terms: []term{{n.LHS, 1}},
			rhsX:  big.NewRat(int64(n.X), 1),
			rhsY:  big.NewRat(int64(n.Y), 1),
		}
	case "from":
		return equation{
			terms: []term{{n.LHS, 1}, {n.Ref, -1}},
			rhsX:  big.NewRat(int64(n.Dx), 1),
			rhsY:  big.NewRat(int64(n.Dy), 1),
		}
	case "between":
		return equation{
			terms: []term{{n.LHS, 2}, {n.RefA, -1}, {n.RefB, -1}},
			rhsX:  big.NewRat(0, 1),
			rhsY:  big.NewRat(0, 1),
		}
	}
	panic("unknown kind: " + n.Kind)
}

// solveFor finds the coordinates of target, which may not be determinable
// by simple substitution alone: the puzzle input contains cyclic clusters
// of locations (e.g. "A is between B and C" where B and C are each only
// known in terms of the other) that are individually underdetermined, yet
// pin down some other location exactly. Those clusters are solved with
// exact-rational Gauss-Jordan elimination.
func solveFor(target string, nodes []Node) (string, string) {
	resolvedX := map[string]*big.Rat{}
	resolvedY := map[string]*big.Rat{}

	eqs := make([]equation, len(nodes))
	for i, n := range nodes {
		eqs[i] = n.equation()
	}

	// Phase 1: propagate simple substitutions to a fixpoint. Any equation
	// with exactly one unresolved atom lets us solve for it directly.
	for changed := true; changed; {
		changed = false
		for _, eq := range eqs {
			unknownName := ""
			unknownCoef := int64(0)
			knownX := new(big.Rat)
			knownY := new(big.Rat)
			unknownCount := 0
			for _, t := range eq.terms {
				if x, ok := resolvedX[t.name]; ok {
					knownX.Add(knownX, new(big.Rat).Mul(x, big.NewRat(t.coef, 1)))
					knownY.Add(knownY, new(big.Rat).Mul(resolvedY[t.name], big.NewRat(t.coef, 1)))
					continue
				}
				unknownCount++
				unknownName = t.name
				unknownCoef = t.coef
			}
			if unknownCount != 1 {
				continue
			}
			// unknownCoef * unknown + known = rhs  =>  unknown = (rhs - known) / unknownCoef
			vx := new(big.Rat).Sub(eq.rhsX, knownX)
			vx.Quo(vx, big.NewRat(unknownCoef, 1))
			vy := new(big.Rat).Sub(eq.rhsY, knownY)
			vy.Quo(vy, big.NewRat(unknownCoef, 1))
			resolvedX[unknownName] = vx
			resolvedY[unknownName] = vy
			changed = true
		}
	}

	if x, ok := resolvedX[target]; ok {
		return x.RatString(), resolvedY[target].RatString()
	}

	// Phase 2: whatever is left over is a residual system of equations
	// that each still have 2+ unresolved atoms. Solve it exactly.
	residual := []equation{}
	varSet := map[string]struct{}{}
	for _, eq := range eqs {
		unresolved := equation{rhsX: new(big.Rat).Set(eq.rhsX), rhsY: new(big.Rat).Set(eq.rhsY)}
		count := 0
		for _, t := range eq.terms {
			if x, ok := resolvedX[t.name]; ok {
				unresolved.rhsX.Sub(unresolved.rhsX, new(big.Rat).Mul(x, big.NewRat(t.coef, 1)))
				unresolved.rhsY.Sub(unresolved.rhsY, new(big.Rat).Mul(resolvedY[t.name], big.NewRat(t.coef, 1)))
				continue
			}
			unresolved.terms = append(unresolved.terms, t)
			varSet[t.name] = struct{}{}
			count++
		}
		if count >= 2 {
			residual = append(residual, unresolved)
		}
	}

	vars := make([]string, 0, len(varSet))
	index := map[string]int{}
	for v := range varSet {
		index[v] = len(vars)
		vars = append(vars, v)
	}

	n := len(vars)
	m := len(residual)
	// augmented matrix: n variable columns + rhsX + rhsY
	matrix := make([][]*big.Rat, m)
	for r, eq := range residual {
		row := make([]*big.Rat, n+2)
		for c := range row {
			row[c] = new(big.Rat)
		}
		for _, t := range eq.terms {
			row[index[t.name]].Add(row[index[t.name]], big.NewRat(t.coef, 1))
		}
		row[n].Set(eq.rhsX)
		row[n+1].Set(eq.rhsY)
		matrix[r] = row
	}

	rowForCol := make([]int, n)
	for i := range rowForCol {
		rowForCol[i] = -1
	}

	pivotRow := 0
	for col := 0; col < n && pivotRow < m; col++ {
		sel := -1
		for r := pivotRow; r < m; r++ {
			if matrix[r][col].Sign() != 0 {
				sel = r
				break
			}
		}
		if sel == -1 {
			continue
		}
		matrix[pivotRow], matrix[sel] = matrix[sel], matrix[pivotRow]

		pivotVal := new(big.Rat).Set(matrix[pivotRow][col])
		for c := col; c < n+2; c++ {
			matrix[pivotRow][c].Quo(matrix[pivotRow][c], pivotVal)
		}

		for r := range m {
			if r == pivotRow {
				continue
			}
			factor := matrix[r][col]
			if factor.Sign() == 0 {
				continue
			}
			factor = new(big.Rat).Set(factor)
			for c := col; c < n+2; c++ {
				if matrix[pivotRow][c].Sign() == 0 {
					continue
				}
				matrix[r][c].Sub(matrix[r][c], new(big.Rat).Mul(factor, matrix[pivotRow][c]))
			}
		}

		rowForCol[col] = pivotRow
		pivotRow++
	}

	ti, ok := index[target]
	if !ok {
		log.Fatalf("%s never appears in any equation", target)
	}
	row := rowForCol[ti]
	if row == -1 {
		log.Fatalf("%s is not constrained by any equation", target)
	}
	for c := range n {
		if c != ti && matrix[row][c].Sign() != 0 {
			log.Fatalf("%s is not uniquely determined by the puzzle input", target)
		}
	}

	return matrix[row][n].RatString(), matrix[row][n+1].RatString()
}
