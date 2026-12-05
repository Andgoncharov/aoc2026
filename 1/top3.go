package main

import (
	"fmt"
	"os"
	"strings"
	"strconv"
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
	var top [3]struct{ val, cnt int }
	for i, c := range cnts {
		if c > top[0].cnt {
			top[2], top[1] = top[1], top[0]
			top[0].val, top[0].cnt = i, c
		} else if c > top[1].cnt {
			top[2] = top[1]
			top[1].val, top[1].cnt = i, c
		} else if c > top[2].cnt {
			top[2].val, top[2].cnt = i, c
		}
	}
	fmt.Println("Result: ", top[0].val * top[1].val * top[2].val)
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
