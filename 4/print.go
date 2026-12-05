package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("./input.txt")
	checkError(err)

	lines := strings.Fields(string(data))
	maxLength := 0
	for i := range lines {
		if len(lines[i]) > maxLength {
			maxLength = len(lines[i])
		}
	}

	if maxLength == 0 {
		panic("Wrong input")
	}
	price := 0
	code := make([]byte, maxLength)
	for _, l := range lines {
		llen := len(l)
		sz := 1
		for ; sz <= llen; sz++ {
			for i := 0; i < sz; i++ {
				code[i] = l[i]
			}
			i, k := 0, 0
			for ; i < llen; i, k = i+1, k+1 {
				if k >= sz {
					k -= sz
				}
				if l[i] == '?' {
					continue
				}
				if code[k] == '?' {
					code[k] = l[i]
				} else if code[k] != l[i] {
					break
				}
			}
			if i == llen {
				break
			}
		}

		price += sz
	}

	fmt.Println("Total price: ", price)
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
