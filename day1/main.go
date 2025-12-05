package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Rotation struct {
	dir int // 0 - left, 1 - right
	val int64
}

func main() {
	f, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	// collect vals into slice
	vals := []Rotation{}

	for scanner.Scan() {
		line := scanner.Text()

		// L5, R60

		r := Rotation{}

		if line[0] == 'L' {
			r.dir = 0
		} else {
			r.dir = 1
		}

		v, err := strconv.ParseInt(line[1:], 10, 32)
		if err != nil {
			// should never happen
			panic(err)
		}
		r.val = v

		vals = append(vals, r)
	}

	// c := countPart1(50, vals)
	c := countPart2(50, vals)
	fmt.Printf("Result: %v", c)
}

// Count zeroes
func countPart1(start int64, vals []Rotation) int {
	cur := start

	c := 0
	for _, r := range vals {
		r.val = r.val % 100
		if r.dir == 0 {
			cur -= r.val
			if cur < 0 {
				cur = 100 + cur
			}
		} else {
			cur += r.val
			if cur > 99 {
				cur = cur - 100
			}
		}
		if cur == 0 {
			c++
		}
		// fmt.Println(cur)
	}

	return c
}

func countPart2(start int64, vals []Rotation) int {
	cur := start

	c := 0
	for _, r := range vals {
		c += int(r.val / 100)
		r.val = r.val % 100
		prev := cur
		if r.dir == 0 {
			cur -= r.val
			if cur < 0 {
				cur = 100 + cur
				// ugh
				if cur != 0 && prev != 0 {
					c++
				}
			}
		} else {
			cur += r.val
			if cur > 99 {
				cur = cur - 100
				// ugh
				if cur != 0 && prev != 0 {
					c++
				}
			}
		}
		if cur == 0 {
			c++
		}
		fmt.Println(c, cur)
	}

	return c
}
