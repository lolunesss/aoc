package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func isSubstring(s string, sub string) bool {
	ans := []byte(sub)

	input := []byte(s)

	for len(input) > 0 {
		n := len(input)
		cs := min(n, len(ans))

		for i := range cs {
			if ans[i] == byte('?') {
				ans[i] = input[i]
			} else {
				if input[i] == byte('?') {
					continue
				}
				if input[i] != ans[i] {
					return false
				}
			}
		}
		input = input[cs:]
	}
	return true
}

func cost(s string) int {
	n := len(s)
	for i := 1; i <= n; i++ {
		if isSubstring(s, s[:i]) {
			return i
		}
	}
	return 0
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	ans1 := 0
	input2 := ""
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		input2 += line
		ans1 += cost(line)
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("error reading input : %v", err)
	}

	fmt.Printf("Answer 1: %d\n", ans1)
	fmt.Printf("Answer 2: %d\n", cost(input2))
}
