package three

import (
	"aoc2026/internal/util"
	"log"
	"strings"
)

const (
	tree   = "#"
	ground = "."
)

func Run() {
	RunOne()
}

func RunOne() {
	bytes := util.GetInputForDay(3, false)
	matrix := SplitTextIntoSlice(string(bytes))
	totalSquareCount := 0
	for y := range matrix {
		for x := range matrix {
			if matrix[y][x] == tree {
				totalSquareCount += CheckTreeSquares(matrix, x, y)
			}
		}
	}
	log.Printf("D3A1: %d squares", totalSquareCount)
}

func SplitTextIntoSlice(text string) [][]string {
	lines := strings.Split(text, "\n")
	matrix := make([][]string, len(lines))
	for i, line := range lines {
		matrix[i] = strings.Split(line, "")
	}
	return matrix
}

func CheckTreeSquares(matrix [][]string, x, y int) int {
	maxWidth := len(matrix[0])
	maxHeight := len(matrix)
	squareCount := 0
	// check if there's another tree to the right
	for i := x; i < maxWidth; i++ {
		nextTreeDistance := 0
		pos := matrix[y][i]
		if pos == tree {
			nextTreeDistance = i - x
		}

		if nextTreeDistance == 0 || (y+nextTreeDistance) >= maxHeight || (x+nextTreeDistance) >= maxWidth {
			continue // there's no tree to the right or checking would overextend
		}

		// if there is: check if there's a tree at the same amount down of the current tree
		hasTreeDown := matrix[y+nextTreeDistance][x] == tree
		hasTreeAcross := matrix[y+nextTreeDistance][x+nextTreeDistance] == tree
		if hasTreeDown && hasTreeAcross {
			squareCount++
		}
	}
	return squareCount
}
