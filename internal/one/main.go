package one

import (
	"aoc2026/internal/util"
	"log"
	"slices"
)

func Run() {
	bytes := util.GetInputForDay(1, false)
	lines := util.ByteSliceToInt(bytes)

	occurrences := make([]util.KV, 0)

	for _, line := range lines {
		item := util.FindItemInSlice[util.KV](occurrences, func(i util.KV) bool { return i.Key == line })
		if item == nil {
			occurrences = append(occurrences, util.KV{Key: line, Value: 1})
		} else {
			item.Value++
		}
	}

	// a1
	slices.SortFunc(occurrences, func(a, b util.KV) int { return b.Value - a.Value })
	highest := occurrences[:3]
	total := 1
	for _, i := range highest {
		total *= i.Key
	}
	log.Printf("D1A1: %d", total)

	// a2
	slices.SortFunc(occurrences, func(a, b util.KV) int { return a.Value - b.Value })
	highest = occurrences[:3]
	total = 1
	for _, i := range highest {
		total *= i.Key
	}
	log.Printf("D1A1: %d", total)
}
