package main

import (
	"adventofcode2026/aocinput"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
)

func main() {
	lines, err := aocinput.Lines("input.txt")
	if err != nil {
		log.Fatalf("failed to read input file: %s", err)
	}
	connections := map[int][]int{}
	for _, line := range lines {
		parts := strings.Split(line, "-")
		ids := []int{}

		left, _ := strconv.Atoi(parts[0])
		ids = append(ids, left)

		for value := range strings.SplitSeq(parts[1], ",") {
			id, _ := strconv.Atoi(value)
			ids = append(ids, id)
		}
		for i := 1; i < len(ids); i++ {
			connections[ids[0]] = append(connections[ids[0]], ids[i])
			connections[ids[i]] = append(connections[ids[i]], ids[0])
		}
	}
	drawGrid(connections)
}

func drawGrid(conns map[int][]int) {
	corners := []int{}
	edges := []int{}
	// Get corners
	for i, conn := range conns {
		if len(conn) == 2 {
			corners = append(corners, i)
		}
		if len(conn) == 3 {
			edges = append(edges, i)
		}
	}

	cornerSet := map[int]bool{}
	for _, c := range corners {
		cornerSet[c] = true
	}

	n := len(edges)/4 + 2
	grid := make([][]int, n)
	for i := range grid {
		grid[i] = make([]int, n)
		for j := range grid[i] {
			grid[i][j] = -1
		}
	}

	cur := corners[0]
	dX := 0
	dy := -1
	x := 0
	y := 0
	onGrid := map[int]bool{}
	gridPos := map[int]Point{}
	for {
		grid[y][x] = cur
		onGrid[cur] = true
		gridPos[cur] = Point{x, y}
		if len(conns[cur]) == 0 {
			break
		}
		newX, newY := x+dX, y+dy
		if cornerSet[cur] || grid[newY][newX] != -1 {
			dX, dy = -dy, dX
			newX, newY = x+dX, y+dy
		}

		// r is the placed node already one ring out next to the cell we're about to move into.
		// It's the only common neighbour of cur and the next node, so it determines which remaining connection of cur is next step.
		rX, rY := newX+dy, newY-dX
		next := -1
		if rY >= 0 && rY < n && rX >= 0 && rX < n && grid[rY][rX] != -1 {
			r := grid[rY][rX]
			for _, candidate := range conns[cur] {
				if onGrid[candidate] {
					continue
				}
				if slices.Contains(conns[r], candidate) {
					next = candidate
					break
				}
			}
		}
		if next == -1 {
			// we're still on the outer border pcik the lowest-degree neighbour.
			for _, candidate := range conns[cur] {
				if onGrid[candidate] {
					continue
				}
				if next == -1 || len(conns[candidate]) < len(conns[next]) {
					next = candidate
				}
			}
		}
		if next == -1 {
			break
		}
		x, y = newX, newY

		conns[cur] = removeValue(conns[cur], next)
		conns[next] = removeValue(conns[next], cur)
		cur = next
	}
	fmt.Println(grid[x][y])
	// printGrid(grid)

	// Part2
	// Ah right affine transform matrix
	// src triangle (1,2,3), dest triangle (1',2',3')
	// source matrix
	// src = {{x1,x2,x3},{y1,y2,y3},{1,1,1}}
	// dst = {{xPrime1,xPrime2,xPrime3},{yPrime1,yPrime2,yPrime3},{1,1,1}}
	// transformMatrix = dst * src ^ -1

	src := Mat{{gridPos[1].X, gridPos[2].X, gridPos[3].X}, {gridPos[1].Y, gridPos[2].Y, gridPos[3].Y}, {1, 1, 1}}
	dst := Mat{{47, 29, 56}, {30, 59, 35}, {1, 1, 1}}
	det := determinant(src)
	adjSrc := adjugate(src)
	// ints, devide by det later to avoid all zeroes all the time
	scaledTransform := matMul(dst, adjSrc)
	goal := Mat{{gridPos[2026].X}, {gridPos[2026].Y}, {1}}
	scaledRes := matMul(scaledTransform, goal)
	fmt.Println(scaledRes[0][0]/det, ",", scaledRes[1][0]/det)

}

type Mat [3][3]int
type Point struct {
	X int
	Y int
}

func matMul(m1 Mat, m2 Mat) Mat {
	var res Mat
	if len(m1[0]) != len(m2) {
		panic("Cant mul these mats, bro!")
	}
	for i := range len(m1) {
		for j := range len(m2[0]) {
			sum := 0
			for k := range len(m2) {
				sum = sum + (m1[i][k] * m2[k][j])
			}
			res[i][j] = sum
		}
	}
	return res
}

func adjugate(mat Mat) Mat {
	cofactors := Mat{
		{
			mat[1][1]*mat[2][2] - mat[1][2]*mat[2][1],
			-1 * (mat[1][0]*mat[2][2] - mat[1][2]*mat[2][0]),
			mat[1][0]*mat[2][1] - mat[1][1]*mat[2][0],
		},
		{
			-1 * (mat[0][1]*mat[2][2] - mat[0][2]*mat[2][1]),
			mat[0][0]*mat[2][2] - mat[0][2]*mat[2][0],
			-1 * (mat[0][0]*mat[2][1] - mat[0][1]*mat[2][0]),
		},
		{
			mat[0][1]*mat[1][2] - mat[0][2]*mat[1][1],
			-1 * (mat[0][0]*mat[1][2] - mat[0][2]*mat[1][0]),
			mat[0][0]*mat[1][1] - mat[0][1]*mat[1][0],
		},
	}
	var adj Mat
	for i := range 3 {
		for j := range 3 {
			adj[i][j] = cofactors[j][i]
		}
	}
	return adj
}

func determinant(mat Mat) int {
	fst := mat[0][0] * (mat[1][1]*mat[2][2] - mat[1][2]*mat[2][1])
	snd := mat[0][1] * (mat[1][0]*mat[2][2] - mat[1][2]*mat[2][0])
	trd := mat[0][2] * (mat[1][0]*mat[2][1] - mat[1][1]*mat[2][0])
	return (fst - snd + trd)
}

func removeValue(s []int, v int) []int {
	for i, x := range s {
		if x == v {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}
