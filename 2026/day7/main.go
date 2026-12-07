package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const (
	EmptyInstruction = iota
	AtInstruction    = iota
	BetweenInstruction
	FromInstruction
)

type Instruction struct {
	instructionType int
	delta           []int
	point           string
	otherPoints     []string
}

func convertLineToInstruction(line string) Instruction {
	isSplit := strings.Split(line, " is ")
	point := isSplit[0]

	rest := isSplit[1]

	if strings.HasPrefix(rest, "at") {
		splits := strings.Split(rest, " ")
		coords := splits[1]
		coordsStrings := strings.Split(coords, ",")
		x, _ := strconv.Atoi(coordsStrings[0])
		y, _ := strconv.Atoi(coordsStrings[1])
		return Instruction{
			point:           point,
			instructionType: AtInstruction,
			delta:           []int{x, y},
		}
	} else if strings.HasPrefix(rest, "between") {
		others := rest[8:]
		otherPoints := strings.Split(others, " and ")
		return Instruction{
			instructionType: BetweenInstruction,
			point:           point,
			otherPoints:     otherPoints,
		}
	} else {
		parts := strings.Split(rest, " from ")
		otherPoints := []string{parts[1]}
		numbers := strings.Split(parts[0], ",")
		dx, _ := strconv.Atoi(numbers[0])
		dy, _ := strconv.Atoi(numbers[1])
		return Instruction{
			point:           point,
			instructionType: FromInstruction,
			otherPoints:     otherPoints,
			delta:           []int{dx, dy},
		}

	}
}

const eps = 1e-10

type SolutionResult struct {
	Particular []float64   // One valid solution (with free variables set to 0)
	NullBasis  [][]float64 // Basis vectors for free variables (empty if solution is unique)
}

func SolveGeneralLinear(A [][]float64, b []float64) (*SolutionResult, error) {
	m := len(A)
	if m == 0 || len(b) != m {
		return nil, errors.New("invalid matrix or vector dimensions")
	}
	n := len(A[0])
	if n == 0 {
		return nil, errors.New("matrix cannot have 0 columns")
	}

	// 1. Build augmented matrix [A | b]
	aug := make([][]float64, m)
	for i := range A {
		if len(A[i]) != n {
			return nil, errors.New("jagged matrix is not allowed")
		}
		aug[i] = make([]float64, n+1)
		copy(aug[i], A[i])
		aug[i][n] = b[i]
	}

	// 2. Gauss-Jordan Elimination to Reduced Row Echelon Form (RREF)
	pivotRow := 0
	pivotCols := []int{}               // Tracks which columns have pivots
	colToPivotRow := make(map[int]int) // Maps pivot column -> its row index

	for col := 0; col < n && pivotRow < m; col++ {
		// Partial pivoting: find max element in current column from pivotRow downwards
		maxRow := pivotRow
		for r := pivotRow + 1; r < m; r++ {
			if math.Abs(aug[r][col]) > math.Abs(aug[maxRow][col]) {
				maxRow = r
			}
		}

		// If column is all zeros below pivotRow, it's a free variable; move to next column
		if math.Abs(aug[maxRow][col]) < eps {
			continue
		}

		// Swap rows
		aug[pivotRow], aug[maxRow] = aug[maxRow], aug[pivotRow]

		// Normalize pivot row so pivot element becomes 1
		pivotVal := aug[pivotRow][col]
		for j := col; j <= n; j++ {
			aug[pivotRow][j] /= pivotVal
		}

		// Eliminate all other entries in this column (both above and below)
		for r := 0; r < m; r++ {
			if r != pivotRow && math.Abs(aug[r][col]) > eps {
				factor := aug[r][col]
				for j := col; j <= n; j++ {
					aug[r][j] -= factor * aug[pivotRow][j]
				}
			}
		}

		pivotCols = append(pivotCols, col)
		colToPivotRow[col] = pivotRow
		pivotRow++
	}

	// 3. Check for inconsistency (rows like [0 0 ... 0 | non-zero])
	for r := pivotRow; r < m; r++ {
		if math.Abs(aug[r][n]) > eps {
			return nil, errors.New("system is inconsistent: no solution exists")
		}
	}

	// 4. Construct Particular Solution (set all free variables = 0)
	particular := make([]float64, n)
	for _, col := range pivotCols {
		r := colToPivotRow[col]
		particular[col] = aug[r][n]
	}

	// 5. Construct Null Space Basis for Free Variables (if any)
	isPivot := make(map[int]bool)
	for _, col := range pivotCols {
		isPivot[col] = true
	}

	var nullBasis [][]float64
	for freeCol := 0; freeCol < n; freeCol++ {
		if isPivot[freeCol] {
			continue
		}
		basisVec := make([]float64, n)
		basisVec[freeCol] = 1.0 // Set this free variable to 1, others to 0

		for _, pCol := range pivotCols {
			r := colToPivotRow[pCol]
			basisVec[pCol] = -aug[r][freeCol]
		}
		nullBasis = append(nullBasis, basisVec)
	}

	return &SolutionResult{
		Particular: particular,
		NullBasis:  nullBasis,
	}, nil
}

func ans2(instructions []Instruction) (x int, y int) {
	unknownIndices := map[string]int{}
	unknowns := []string{}
	for _, instruction := range instructions {
		if _, ok := unknownIndices[instruction.point]; !ok {
			unknowns = append(unknowns, instruction.point)
			unknownIndices[instruction.point] = len(unknowns) - 1
		}
		for _, point := range instruction.otherPoints {
			if _, ok := unknownIndices[point]; !ok {
				unknowns = append(unknowns, point)
				unknownIndices[point] = len(unknowns) - 1
			}
		}
	}
	A := make([][]float64, 0)
	Y := make([]float64, 0)
	for _, instruction := range instructions {
		if instruction.instructionType == AtInstruction {
			index := unknownIndices[instruction.point]
			eq1 := make([]float64, 2*len(unknowns))
			eq1[2*index] = 1
			Y = append(Y, float64(instruction.delta[0]))
			A = append(A, eq1)

			eq2 := make([]float64, 2*len(unknowns))
			eq2[2*index+1] = 1
			A = append(A, eq2)
			Y = append(Y, float64(instruction.delta[1]))
		} else if instruction.instructionType == BetweenInstruction {
			i1 := unknownIndices[instruction.point]
			i2 := unknownIndices[instruction.otherPoints[0]]
			i3 := unknownIndices[instruction.otherPoints[1]]

			eq1 := make([]float64, 2*len(unknowns))
			eq1[i1*2] = 2
			eq1[i2*2] = -1
			eq1[i3*2] = -1
			Y = append(Y, 0)
			A = append(A, eq1)

			eq2 := make([]float64, 2*len(unknowns))
			eq2[i1*2+1] = 2
			eq2[i2*2+1] = -1
			eq2[i3*2+1] = -1
			Y = append(Y, 0)
			A = append(A, eq2)

		} else if instruction.instructionType == FromInstruction {
			i1 := unknownIndices[instruction.point]
			i2 := unknownIndices[instruction.otherPoints[0]]

			eq1 := make([]float64, 2*len(unknowns))
			eq1[i1*2] = 1
			eq1[i2*2] = -1
			Y = append(Y, float64(instruction.delta[0]))
			A = append(A, eq1)

			eq2 := make([]float64, 2*len(unknowns))
			eq2[i1*2+1] = 1
			eq2[i2*2+1] = -1
			Y = append(Y, float64(instruction.delta[1]))
			A = append(A, eq2)
		}
	}
	X, err := SolveGeneralLinear(A, Y)
	if err != nil {
		fmt.Printf("Error in solving : %v", err)
		return 0, 0
	}
	index := unknownIndices["X"]
	return int(X.Particular[index*2]), int(X.Particular[index*2+1])
}

func ans1(instructions []Instruction, coord string, coordMap map[string][2]int) (x int, y int) {
	coords, ok := coordMap[coord]
	if ok {
		return coords[0], coords[1]
	}

	var instruction Instruction
	for _, i := range instructions {
		if i.point == coord {
			instruction = i
		}
	}

	if instruction.instructionType == FromInstruction {
		otherPoint := instruction.otherPoints[0]
		x, y := ans1(instructions, otherPoint, coordMap)
		coordMap[coord] = [2]int{x + instruction.delta[0], y + instruction.delta[1]}
		return x + instruction.delta[0], y + instruction.delta[1]
	}

	if instruction.instructionType == BetweenInstruction {
		x1, y1 := ans1(instructions, instruction.otherPoints[0], coordMap)
		x2, y2 := ans1(instructions, instruction.otherPoints[1], coordMap)
		coordMap[coord] = [2]int{(x1 + x2) / 2, (y1 + y2) / 2}
		return (x1 + x2) / 2, (y1 + y2) / 2
	}
	return -1, -1
}

func partition[T any](s []T, fn func(T) bool) (matched, unmatched []T) {
	for _, v := range s {
		if fn(v) {
			matched = append(matched, v)
		} else {
			unmatched = append(unmatched, v)
		}
	}
	return matched, unmatched
}

func main() {
	var instructionTexts []string
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			break
		}
		instructionTexts = append(instructionTexts, line)
	}

	var instructions []Instruction
	for _, instr := range instructionTexts {
		instructions = append(instructions, convertLineToInstruction(instr))
	}

	atInstructions, otherInstructions := partition(instructions, func(instruction Instruction) bool {
		return instruction.instructionType == AtInstruction
	})

	coordMap := map[string][2]int{}
	for _, i := range atInstructions {
		coordMap[i.point] = [2]int{i.delta[0], i.delta[1]}
	}

	x, y := ans1(otherInstructions, "SHOVEL", coordMap)
	fmt.Printf("Answer 1 %d,%d\n", x, y)

	x, y = ans2(instructions)
	fmt.Printf("Answer 2 %d,%d\n", x, y)
}
