package main

import (
	"os"
	"fmt"
	"strings"
)

func main() {
	data, err := os.ReadFile("./input.txt")
	checkError(err)

	rows := strings.Fields(string(data))
	rcnt := len(rows)
	if rcnt <= 0 {
		panic("No data")
	}
	ccnt := len(rows[0])
	if ccnt <= 0 {
		panic("Wrong data")
	}
	forest := make([]string, rcnt)
	squares := make([][]int, rcnt)
	for i, r := range rows {
		forest[i] = r
		squares[i] = make([]int, ccnt - 1)
	}

	for i := 0; i < rcnt - 1; i++ {
		for j := 0; j < ccnt - 1; j++ {
			maxSize := min(rcnt - i, ccnt - j)
			for s := 1; s < maxSize; s++ {
				for r := 0; r < s; r++ {
					if j + r < ccnt && forest[i][j + r] == '#' &&
						i + r < rcnt && forest[i + r][j + s] == '#' &&
						i + s - r >= 0 && forest[i + s - r][j] == '#' &&
						j + s - r >= 0 && forest[i + s][j + s - r] == '#' {
						squares[i][j]++
					}
				}
			} 
		}
	}

	res := 0
	for _, r := range(squares) {
		for _, c := range(r) {
			res += c
		}
	}
	fmt.Println("Result: ", res)
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}