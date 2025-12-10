package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Range struct {
	start, end int64
}

func main() {
	f, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)
	vals := []Range{}

	for scanner.Scan() {
		line := scanner.Text()

		vals = append(vals, parse(line)...)
	}

	result := InvalidIDs(vals)
	fmt.Printf("Result: %v", result)
}

func parse(line string) []Range {
	vals := []Range{}
	rangeVals := strings.Split(line, ",")

	for _, r := range rangeVals {
		val := strings.Split(r, "-")
		if len(val) != 2 {
			panic("incorrect value")
		}

		start, err := strconv.ParseInt(val[0], 10, 64)
		if err != nil {
			panic(err)
		}

		end, err := strconv.ParseInt(val[1], 10, 64)
		if err != nil {
			panic(err)
		}

		vals = append(vals, Range{start, end})
	}

	return vals
}

func InvalidIDs(vals []Range) int64 {
	var result int64

	for _, v := range vals {
		start, end := v.start, v.end

		result += count(start, end)
	}

	return result
}

func count(start, end int64) int64 {
	var result int64

	for val := start; val <= end; val++ {
		if isInvalid(val) {
			result += val
		}
	}

	return result
}

func isInvalid(val int64) bool {
	s := strconv.FormatInt(val, 10)

	for i := 1; i <= len(s)/2; i++ {
		if len(s)%i == 0 {
			b := make([]byte, 0, len(s))

			for k := 0; k < len(s)/i; k++ {
				b = append(b, []byte(s[:i])...)
			}

			if string(b) == s {
				return true
			}
		}
	}

	return false
}

// func isInvalid(val int64) bool {
// 	s := strconv.FormatInt(val, 10)
//
// 	if len(s)%2 != 0 {
// 		return false
// 	}
//
// 	for i := 0; i < len(s)/2; i++ {
// 		if s[i] != s[i+len(s)/2] {
// 			return false
// 		}
// 	}
//
// 	return true
// }
