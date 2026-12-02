package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const route = "roygbv"

func jump(a, b byte) int {
	i1 := strings.IndexByte(route, a)
	i2 := strings.IndexByte(route, b)
	if i2 > i1 {
		return i2 - i1
	} else {
		return i2 - i1 + 6
	}
}

func findDistance(path string) int {
	totalSteps := 0
	current := byte('r')
	for _, s := range []byte(path) {
		sc := jump(current, s)
		totalSteps += sc
		current = s
	}
	return totalSteps
}

func countSteps(path string) map[byte]int {
	count := map[byte]int{}
	for _, s := range path {
		count[byte(s)]++
	}
	return count
}

func maximumSteps(path string) int {
	stepCounts := countSteps(path)
	optimal := "rvbgyo"
	stepCount := 0
	current := byte('r')

	for _, s := range []byte(optimal) {
		counts := stepCounts[s]
		if counts > 0 {
			stepCount += jump(current, s) + (counts-1)*6
			current = s
		}
	}
	return stepCount
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var path string
	if scanner.Scan() {
		path = scanner.Text()
	}

	fmt.Printf("Answer : %d\n", findDistance(path))
	fmt.Printf("Answer2 : %d\n", maximumSteps(path))
}
