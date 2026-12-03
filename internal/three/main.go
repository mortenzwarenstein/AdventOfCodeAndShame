package three

import (
	"aoc2026/internal/util"
	"log"
	"strings"
)

const (
	tree = "#"
)

func Run() {
	RunOne()
	RunTwo()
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

func RunTwo() {
	bytes := util.GetInputForDay(3, false)
	matrix := SplitTextIntoSlice(string(bytes))
	totalSquareCount := 0
	for y := range matrix {
		for x := range matrix {
			if matrix[y][x] == tree {
				totalSquareCount += CheckRotatedTreeSquares(matrix, x, y)
			}
		}
	}
	log.Printf("D3A2: %d squares", totalSquareCount)

}

func CheckRotatedTreeSquares(matrix [][]string, x int, y int) int {
	maxWidth := len(matrix[0])
	maxHeight := len(matrix)
	squareCount := 0

	for j := y; j < maxHeight; j++ {
		for i := x; i < maxWidth; i++ {
			if i == x {
				continue
			}
			if matrix[j][i] == tree {
				// get offset between first and second tree
				xOffset, yOffset := i-x, j-y
				// reversed is bottom left point
				blTreeX := x - yOffset
				blTreeY := y + xOffset
				if IsOutOfBounds(blTreeX, blTreeY, maxWidth, maxHeight) {
					continue
				}
				if matrix[blTreeY][blTreeX] != tree {
					continue
				}

				// offsets between point 2 and 3 should be the same as between 1 and 4
				// if not, no square
				oppOffsetX := i - blTreeX
				oppOffsetY := blTreeY - j
				oppX := x + oppOffsetY
				oppY := y + oppOffsetX
				if IsOutOfBounds(oppX, oppY, maxWidth, maxHeight) {
					continue
				}
				possTree := matrix[oppY][oppX]
				if possTree == tree {
					squareCount++
				}
			}
		}
	}
	return squareCount
}

func IsOutOfBounds(x, y, maxWidth, maxHeight int) bool {
	return x >= maxWidth || y >= maxHeight || y < 0 || x < 0
}
