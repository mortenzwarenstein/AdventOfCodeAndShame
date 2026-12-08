package five

import (
	"aoc2026/internal/util"
	"log"
	"slices"
	"strconv"
	"strings"
)

func Run() {
	RunOne()
	RunTwo()
}

func RunOne() {
	b := util.GetInputForDay(5, false)
	ops := strings.Split(string(b), " ")
	total := findCombinationsForButton(ops, 0, make([]int64, 0), 3, 0)
	log.Printf("Total sum %d", sumSlice(total))
}

func RunTwo() {
	b := util.GetInputForDay(5, false)
	ops := strings.Split(string(b), " ")
	total := findCombinationsForButton(ops, 0, make([]int64, 0), 0, 0)
	log.Printf("Total sum %d", sumSlice(total))
}

func findCombinationsForButton(buttons []string, num int64, allNums []int64, maxDepth, currentDepth int) []int64 {
	seen := slices.Contains(allNums, num)
	if !seen {
		allNums = append(allNums, num)
	}
	if maxDepth != 0 {
		if currentDepth == maxDepth {
			return allNums
		}
	} else if seen {
		return allNums
	}
	for _, button := range buttons {
		newNum := parseOp(button, num)
		if len(strconv.FormatInt(newNum, 10)) > 4 {
			continue
		}
		allNums = findCombinationsForButton(buttons, newNum, allNums, maxDepth, currentDepth+1)
	}
	return allNums
}
