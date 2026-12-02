package two

import (
	"aoc2026/internal/util"
	"bytes"
	"log"
	"slices"
)

var waypointOrder = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func Run() {
	RunOne()
	RunTwo()
}

func RunOne() {
	b := util.GetInputForDay(2, false)
	runes := bytes.Runes(b)
	log.Printf("D2A1: %d", traverse(runes))
}

func RunTwo() {
	b := util.GetInputForDay(2, false)
	runes := bytes.Runes(b)
	newOrder := make([]rune, 0)
	for i := range waypointOrder {
		if i == len(waypointOrder) {
			break
		}
		mod := 0
		if i == 0 {
			mod = len(waypointOrder)
		}
		idx := len(waypointOrder) - i - mod
		current := waypointOrder[idx]
		newOrder = append(newOrder, getOccurrencesForWaypoint(runes, current)...)
	}
	log.Printf("D2A2: %d", traverse(newOrder))
}

func traverse(runes []rune) int {
	currentPosition := 0
	totalMoves := 0
	for _, r := range runes {
		nextPosition := slices.Index(waypointOrder, r)

		if nextPosition < 0 {
			panic("Input not found????")
		}

		moves := nextPosition - currentPosition

		if moves <= 0 {
			moves = len(waypointOrder) - max(moves, -moves)
		}

		totalMoves += moves
		currentPosition = nextPosition
	}
	return totalMoves
}

func getOccurrencesForWaypoint(waypoints []rune, el rune) []rune {
	wpSlice := make([]rune, 0)
	for _, wp := range waypoints {
		if wp == el {
			wpSlice = append(wpSlice, wp)
		}
	}
	return wpSlice
}
