package main

import (
	"fmt"
	"os"
	"strings"
	"strconv"
	"math"
)

func main() {
	data, err := os.ReadFile("./input.txt")
	checkError(err)

	fields := strings.Fields(string(data))
	nums := make([]int, len(fields))
	for i, s := range fields {
		nums[i], err = strconv.Atoi(s)
		checkError(err)
	}

	cnts := make([]int, 1000)
	for _, v := range nums {
		if v > 999 {
			panic("Unexpected integer")
		}
		cnts[v]++
	}

	var low [3]struct{ val, cnt int }
	low[0].cnt, low[1].cnt, low[2].cnt = math.MaxInt, math.MaxInt, math.MaxInt
	for i, c := range cnts {
		if c == 0 {
			continue
		}
		if c < low[0].cnt {
			low[2], low[1] = low[1], low[0]
			low[0].val, low[0].cnt = i, c
		} else if c < low[1].cnt {
			low[2] = low[1]
			low[1].val, low[1].cnt = i, c
		} else if c < low[2].cnt {
			low[2].val, low[2].cnt = i, c
		}
	}
	fmt.Println("Result: ", low[0].val * low[1].val * low[2].val)
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
