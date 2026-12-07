package four

import (
	"aoc2026/internal/util"
	"log"
	"slices"
)

func Run() {
	RunTwo()
}

func RunOne() {
	bytes := util.GetInputForDay(4, false)
	lines := util.SplitTextIntoSlice(string(bytes))

	total := 0
	for _, line := range lines {
		var searchSeq []string
		found := false
		count := 0

		for found == false {
			if count > len(line)-1 {
				break
			}
			searchSeq = append(searchSeq, line[count])
			found = checkIfCanSequence(line, searchSeq)
			if found {
				found = true
			}
			count++
		}
		//log.Printf("Sequence is %s (%d instructions)", strings.Join(searchSeq, ""), count)
		total += count
	}
	log.Printf("Total was %d", total)
}

func RunTwo() {
	bytes := util.GetInputForDay(4, false)
	lines := util.SplitTextIntoSlice(string(bytes))

	oneLine := slices.Concat(lines...)

	var searchSeq []string
	found := false
	count := 0

	for found == false {
		if count > len(oneLine)-1 {
			break
		}
		searchSeq = append(searchSeq, oneLine[count])
		found = checkIfCanSequence(oneLine, searchSeq)
		if found {
			found = true
		}
		count++

		//log.Printf("Sequence is %s (%d instructions)", strings.Join(searchSeq, ""), count)
	}
	log.Printf("Total was %d", count)
}

func checkIfCanSequence(line []string, sequence []string) bool {
	searchSeqLen := len(sequence)
	searchSeq := make([]string, searchSeqLen)
	copy(searchSeq, sequence)
	for i, letter := range line {
		letterToMatch := searchSeq[i%searchSeqLen]
		if letterToMatch == "?" {
			searchSeq[i%searchSeqLen] = letter
		}
		if letter != searchSeq[i%searchSeqLen] && letter != "?" {
			return false
		}
	}
	return true
}
