package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func freq(numbers []int) map[int]int {
	fmap := map[int]int{}
	for _, num := range numbers {
		fmap[num]++
	}
	return fmap
}

func product(numbers [3]int) int {
	return numbers[0] * numbers[1] * numbers[2]
}

func findTopAndBottomThree(fmap map[int]int) ([3]int, [3]int) {
	top := [3]int{0, 0, 0}
	bottom := [3]int{0, 0, 0}
	keys := slices.Collect(maps.Keys(fmap))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(fmap[b], fmap[a])
	})
	copy(top[:], keys)
	copy(bottom[:], keys[len(keys)-3:])
	return top, bottom
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var numbers []int

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Printf("Skilling invalid line in input  %q : %b", line, err)
		}
		numbers = append(numbers, num)
	}

	fmap := freq(numbers)
	topThree, bottomThree := findTopAndBottomThree(fmap)
	fmt.Printf("%v\n", topThree)
	fmt.Printf("%v\n", bottomThree)
	fmt.Printf("%v\n", product(topThree))
	fmt.Printf("%v\n", product(bottomThree))
}
