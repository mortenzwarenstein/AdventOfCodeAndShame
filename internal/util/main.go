package util

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	PATHF = "data/%d/%sdata.txt"
)

type KV struct {
	Key   int
	Value int
}

func FindItemInSlice[L any](list []L, operation func(L) bool) *L {
	i := slices.IndexFunc(list, operation)
	if i == -1 {
		return nil
	}
	return &list[i]
}

func GetInputForDay(day int, testdata bool) []byte {
	prefix := ""
	if testdata {
		prefix = "test"
	}
	filePath := fmt.Sprintf(PATHF, day, prefix)
	file, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}

	return file
}

func ByteSliceToInt(input []byte) []int {
	ints := make([]int, 0)
	for field := range strings.FieldsSeq(string(input)) {
		n, err := strconv.Atoi(field)
		if err != nil {
			log.Fatal(err)
		}
		ints = append(ints, n)
	}
	return ints
}

func SplitTextIntoSlice(text string) [][]string {
	lines := strings.Split(text, "\n")
	matrix := make([][]string, len(lines))
	for i, line := range lines {
		matrix[i] = strings.Split(line, "")
	}
	return matrix
}

func RemoveDuplicateValues(intSlice []int64) []int64 {
	keys := make(map[int64]bool)
	list := make([]int64, 0)

	for _, entry := range intSlice {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}
