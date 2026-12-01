package util

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	URLF  = "https://adventofcode.com/2026/day/%d/input"
	PATHF = "data/%d/data.txt"
)

type KV struct {
	Key   int
	Value int
}

func GetBytesFromFile(fileName string) []byte {
	file, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	return file
}

func FindItemInSlice[L any](list []L, operation func(L) bool) *L {
	i := slices.IndexFunc(list, operation)
	if i == -1 {
		return nil
	}
	return &list[i]
}

func GetInputForDay(day int) []byte {
	filePath := fmt.Sprintf(PATHF, day)
	exists := fileExists(filePath)
	if !exists {
		res, err := http.Get(fmt.Sprintf(URLF, day))
		if err != nil {
			log.Fatal(err)
		}
		defer func(res *http.Response) {
			err := res.Body.Close()
			if err != nil {
				log.Fatal(err)
			}
		}(res)

		body, err := io.ReadAll(res.Body)
		if err != nil {
			log.Fatal(err)
		}

		err = os.WriteFile(fmt.Sprintf(PATHF, day), body, 0777)
		if err != nil {
			log.Fatal(err)
		}
		return body
	}
	return GetBytesFromFile(filePath)
}

func ByteSliceToInt(input []byte) []int {
	ints := make([]int, 0)
	for field := range strings.FieldsSeq(string(input)) {
		n, err := strconv.Atoi(field)
		if n <= 0 {
			fmt.Printf("HELP", n)
		}
		if err != nil {
			log.Fatal(err)
		}
		ints = append(ints, n)
	}
	return ints
}

func fileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	if err == nil {
		return true
	}
	return false
}
