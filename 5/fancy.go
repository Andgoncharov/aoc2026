package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Command func(int) int

func parseCommand(token string) (Command, error) {
	s := strings.TrimSuffix(strings.TrimPrefix(token, "["), "]")
	switch {
	case s == "bksp":
		return func(x int) int { return x / 10 }, nil
	case s == "oct":
		return func(x int) int {
			n, _ := strconv.Atoi(strconv.FormatInt(int64(x), 8))
			return n
		}, nil
	case strings.HasPrefix(s, "*"), strings.HasPrefix(s, "/"):
		n, err := strconv.Atoi(s[1:])
		if err != nil {
			return nil, fmt.Errorf("command %q: %w", token, err)
		}
		if s[0] == '*' {
			return func(x int) int { return x * n }, nil
		}
		return func(x int) int { return x / n }, nil
	}
	if from, to, ok := strings.Cut(s, "->"); ok {
		return func(x int) int {
			n, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(x), from, to))
			return n
		}, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return nil, fmt.Errorf("unknown command %q", token)
	}
	return func(x int) int { return x*10 + n }, nil
}

func parseInput(data string) ([]Command, error) {
	var commands []Command
	for _, token := range strings.Fields(data) {
		cmd, err := parseCommand(token)
		if err != nil {
			return nil, err
		}
		commands = append(commands, cmd)
	}
	return commands, nil
}

func reachable(commands []Command, maxDepth, limit int) map[int]struct{} {
	seen := map[int]struct{}{0: {}}
	frontier := []int{0}
	for steps := 0; len(frontier) > 0 && steps != maxDepth; steps++ {
		var next []int
		for _, x := range frontier {
			for _, cmd := range commands {
				y := cmd(x)
				if y >= limit {
					continue
				}
				if _, ok := seen[y]; ok {
					continue
				}
				seen[y] = struct{}{}
				next = append(next, y)
			}
		}
		frontier = next
	}
	return seen
}

func sum(set map[int]struct{}) int {
	total := 0
	for v := range set {
		total += v
	}
	return total
}

func checkError(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	data, err := os.ReadFile("input.txt")
	checkError(err)
	commands, err := parseInput(string(data))
	checkError(err)

	fmt.Println("Result 1:", sum(reachable(commands, 3, 1000)))
	fmt.Println("Result 2:", sum(reachable(commands, -1, 10000)))
}

