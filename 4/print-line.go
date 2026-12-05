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
	line := strings.Join(lines, "")

	price := 0
	llen := len(line)
	code := make([]byte, llen)
		
	sz := 1
	for ; sz <= llen; sz++ {
		for i := 0; i < sz; i++ {
			code[i] = line[i]
		}
		i, k := 0, 0
		for ; i < llen; i, k = i + 1, k + 1 {
			if k >= sz {
				k -= sz
			}
			if line[i] == '?' {
				continue
			}
			if code[k] == '?' {
				code[k] = line[i]
			} else if code[k] != line[i] {
				break
			}
		}
		if i == llen {
			break
		}
	}

	price += sz

	fmt.Println("Total price: ", price)
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}