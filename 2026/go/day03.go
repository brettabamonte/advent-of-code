package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

type Position struct {
	row int
	col int
}

func main() {
	args := os.Args[1:]
	filePath := args[0]

	f, err := os.Open(filePath)
	if err != nil {
		fmt.Println("No file path")
		return
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)
	grid := make([][]rune, 0)
	for scanner.Scan() {
		line := scanner.Text()
		lineLen := len(line)
		if lineLen <= 0 {
			fmt.Println(lineLen)
			continue
		}
		newRow := make([]rune, lineLen)
		for col, char := range line {
			newRow[col] = char
		}
		grid = append(grid, newRow)
	}

	// Not the most performant solution. O(n^2)
	numSquares := 0
	for rowNum, row := range grid {
		for colNum, _ := range row {
			pos := Position{rowNum, colNum}
			squareCnt, err := numOfSquares(grid, pos)
			if err != nil {
				panic("unexpected error getting number of sqaures")
			}
			numSquares += squareCnt
		}
	}
	fmt.Printf("Result: %d\n", numSquares)
}

func numOfSquares(grid [][]rune, pos Position) (int, error) {
	res := 0
	gridRowLen := len(grid)
	if gridRowLen <= 0 {
		return 0, errors.New("cannot get number of squares when the grid has no rows.")
	}

	gridColLen := len(grid[0])
	if gridColLen <= 0 {
		return 0, errors.New("cannot get number of squares when the grid has no columns.")
	}

	if grid[pos.row][pos.col] != '#' {
		return res, nil
	}

	if pos.col + 1 >= gridColLen {
		return res, nil
	}

	// find all square chars to right
	for idx, char := range grid[pos.row][pos.col+1:] {
		colNum := idx + pos.col + 1
		if char != '#' {
			continue
		}
		distance := colNum - pos.col

		// out of bounds checks
		if distance+pos.row >= gridRowLen {
			break
		}

		// check if the bottom right & left corners are present
		if grid[pos.row+distance][colNum] == '#' &&
			grid[pos.row+distance][pos.col] == '#' {
			res++
		}
	}

	return res, nil
}
