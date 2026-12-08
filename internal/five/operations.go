package five

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
)

func parseOp(opStr string, p int64) int64 {
	r := regexp.MustCompile(`\[(\d*)(\W*)(\w+)]`)
	m := r.FindStringSubmatch(opStr)
	if m == nil {
		return 0
	}
	preNum, op, numStr := m[1], m[2], m[3]
	num, err := strconv.ParseInt(numStr, 0, 64)
	if err != nil {
		if strings.Contains(numStr, "oct") {
			return oct(p)
		} else if strings.Contains(numStr, "bksp") {
			return bksp(p)
		}
	}
	if strings.Contains(op, "*") {
		return p * num
	} else if strings.Contains(op, "/") {
		return p / num
	} else if strings.Contains(op, ">") {
		return replace(p, preNum, numStr)
	}

	return suffix(p, num)
}

func suffix(i, app int64) int64 {
	num, err := strconv.ParseInt(fmt.Sprintf("%d%d", i, app), 10, 64)
	if err != nil {
		log.Printf("couldn't parse that weird appended string")
	}
	return num
}

func oct(i int64) int64 {
	if i <= 0 {
		return 0
	}
	octStr := strconv.FormatInt(i, 8)
	octNum, err := strconv.ParseInt(octStr, 0, 64)
	if err != nil {
		log.Printf("couldn't parse that weird oct string")
		return 0
	}
	return octNum
}

func bksp(i int64) int64 {
	if i <= 0 {
		return 0
	}
	str := strconv.FormatInt(i, 10)
	newStr := str[:len(str)-1]
	num, err := strconv.ParseInt(newStr, 10, 64)
	if err != nil {
		return 0
	}
	return num
}

func replace(i int64, search, replace string) int64 {
	str := strconv.FormatInt(i, 10)
	newStr := strings.ReplaceAll(str, search, replace)
	num, err := strconv.ParseInt(newStr, 10, 64)
	if err != nil {
		log.Printf("couldn't parse that weird string [replace]")
		return 0
	}
	return num

}

func sumSlice(nums []int64) int64 {
	total := int64(0)
	for _, n := range nums {
		total += n
	}
	return total
}
