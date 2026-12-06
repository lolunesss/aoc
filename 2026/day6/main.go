package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Graph map[int][]int

func readGraph() Graph {
	graph := Graph{}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		dashSplits := strings.Split(line, "-")
		from, _ := strconv.Atoi(dashSplits[0])
		toSplits := strings.Split(dashSplits[1], ",")

		for _, s := range toSplits {
			toNode, _ := strconv.Atoi(s)
			graph[from] = append(graph[from], toNode)
			graph[toNode] = append(graph[toNode], from)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading input")
	}
	return graph
}

func printGraph(graph Graph) {
	fmt.Printf("Number of nodes : %d\n", len(graph))
	for k, v := range graph {
		fmt.Printf("%d : ", k)
		for _, d := range v {
			fmt.Printf(" %d", d)
		}
		fmt.Println()
	}
}

func findConnectedToNodeWithNEdges(graph Graph, node int, n int, used map[int]bool) int {
	neighbours := graph[node]
	for _, neighbour := range neighbours {
		if used[neighbour] {
			continue
		}
		if len(graph[neighbour]) == n {
			return neighbour
		}
	}
	return -1
}

func findNodesWithNEdge(graph Graph, n int) []int {
	r := []int{}
	for k, v := range graph {
		if len(v) == n {
			r = append(r, k)
		}
	}
	return r
}

func findConnectedToLessThanNPoints(graph Graph, n int) []int {
	nodes := []int{}
	for k, v := range graph {
		if len(v) < n {
			nodes = append(nodes, k)
		}
	}
	return nodes
}

func removeNodeFromGraph(graph Graph, node int) {
	graph[node] = nil
	delete(graph, node)
	for k := range graph {
		graph[k] = slices.DeleteFunc(graph[k], func(a int) bool {
			return a == node
		})
	}
}

func deepCopyGraph(original Graph) Graph {
	if original == nil {
		return nil
	}
	copied := make(Graph, len(original))

	for k, v := range original {
		if v != nil {
			sliceCopy := make([]int, len(v))
			copy(sliceCopy, v)
			copied[k] = sliceCopy
		} else {
			copied[k] = nil
		}
	}

	return copied
}

func ans1(graph Graph) int {
	for len(graph) > 1 {
		nodes := findConnectedToLessThanNPoints(graph, 4)
		for _, node := range nodes {
			removeNodeFromGraph(graph, node)
		}
	}
	nodes := slices.Collect(maps.Keys(graph))
	return nodes[0]
}

func printGrid(grid [][]int) {
	for _, r := range grid {
		for _, v := range r {
			fmt.Printf("%4d ", v)
		}
		fmt.Println()
	}
	fmt.Println()
}

func findEdgeNotUsed(graph Graph, grid [][]int, x int, y int, used map[int]bool) int {
	node := grid[x][y]
	neighbours := graph[node]
	for _, n := range neighbours {
		if !used[n] {
			return n
		}
	}
	return -1
}

func findPosition(grid [][]int, n int) (int, int) {
	for x := range grid {
		for y := range grid {
			if grid[x][y] == n {
				return x, y
			}
		}
	}
	return -1, -1
}

func checkGrid(grid [][]int) (bool, int, int) {
	x1, y1 := findPosition(grid, 1)
	x2, y2 := findPosition(grid, 2)
	x3, y3 := findPosition(grid, 3)

	gx1, gy1 := 47, 30
	gx2, gy2 := 29, 59
	gx3, gy3 := 56, 35

	if gx2-gx1 != x2-x1 {
		return false, -1, -1
	}
	if gy2-gy1 != y2-y1 {
		return false, -1, -1
	}
	if gx3-gx1 != x3-x1 {
		return false, -1, -1
	}
	if gy3-gy1 != y3-y1 {
		return false, -1, -1
	}
	if gx3-gx2 != x3-x2 {
		return false, -1, -1
	}
	if gy3-gy2 != y3-y2 {
		return false, -1, -1
	}
	return true, gx1 - x1, gy1 - y1
}

func createGrid(graph Graph) ([][]int, int, int) {
	n := int(math.Sqrt(float64(len(graph))))
	fmt.Printf("Size of graph : %d\n", n)
	edges := findNodesWithNEdge(graph, 2)
	for _, edge := range edges {
		ps := graph[edge]
		for _, p := range ps {
			used := map[int]bool{}
			grid := make([][]int, n)
			for i := range grid {
				grid[i] = make([]int, n)
			}
			grid[0][0] = edge
			used[edge] = true

			grid[0][1] = p
			used[p] = true
			edge = p

			for i := 2; i < n-1; i++ {
				node := findConnectedToNodeWithNEdges(graph, edge, 3, used)
				grid[0][i] = node
				used[node] = true
				edge = node
			}
			node := findConnectedToNodeWithNEdges(graph, edge, 2, used)
			used[node] = true
			grid[0][n-1] = node

			for i := 0; i < n-1; i++ {
				for j := range n {
					node := findEdgeNotUsed(graph, grid, i, j, used)
					grid[i+1][j] = node
					used[node] = true
				}
			}
			if ok, x, y := checkGrid(grid); ok {
				return grid, x, y
			}
		}
	}
	return nil, -1, -1
}

func ans2(graph Graph) (int, int) {
	grid, x, y := createGrid(graph)
	printGrid(grid)
	n := int(math.Sqrt(float64(len(graph))))
	for i := range n {
		for j := range n {
			if grid[i][j] == 2026 {
				return i + x, j + y
			}
		}
	}
	return -1, -1
}

func main() {
	graph := readGraph()
	graphCopy := deepCopyGraph(graph)
	fmt.Printf("Answer 1 : %d\n", ans1(graph))
	x, y := ans2(graphCopy)
	fmt.Printf("Answer 2 : %d, %d\n", x, y)
}
