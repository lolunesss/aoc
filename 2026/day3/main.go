package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func isCorner(a byte) bool {
	return a == byte('#')
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	grid := []string{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			break
		}
		grid = append(grid, line)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Answer 1 : %d\n", countSquares(grid))
	fmt.Printf("Answer 2 : %d\n", countRotatedSquares(grid))
}

func isCornerAndInside(x, y int, grid []string) bool {
	n := len(grid)
	if x < 0 || x >= n {
		return false
	}
	if y < 0 || y >= n {
		return false
	}
	return isCorner(byte(grid[x][y]))
}

func countRotatedSquares(grid []string) int {
	n := len(grid)
	count := 0
	for r, row := range grid {
		for c, x := range []byte(row) {
			if !isCorner(x) {
				continue
			}
			for b := 1; b < n-r; b++ {
				for a := 0; a < n-c; a++ {
					if isCornerAndInside(r+b, c+a, grid) &&
						isCornerAndInside(r+a+b, c+a-b, grid) &&
						isCornerAndInside(r+a, c-b, grid) {
						count++
					}
				}
			}
		}
	}
	return count
}

func countSquares(grid []string) int {
	n := len(grid)
	count := 0
	for r, row := range grid {
		for c, x := range []byte(row) {
			if !isCorner(x) {
				continue
			}

			m := min(n-r, n-c)
			for i := 1; i < m; i++ {
				if isCorner(byte(grid[r+i][c])) && isCorner(byte(grid[r+i][c+i])) && isCorner(byte(grid[r][c+i])) {
					count++
				}
			}
		}
	}
	return count
}
