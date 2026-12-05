package main

import (
	"os"
	"fmt"
)

func main() {
	data, err := os.ReadFile("./input.txt")
	checkError(err)

	c2s := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	str := string(data)
	steps := make([]int, len(str))
	for i, v := range(str) {
		steps[i] = c2s[byte(v)]
	}

	res := 0
	prev := 0
	for _, s := range(steps) {
		add := s - prev
		if add <= 0 {
			add += 6
		}
		prev = s
		res += add
	}

	fmt.Println("The answer is: ", res)
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
