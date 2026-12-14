package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

const tree byte = '#'

type vec struct{ Row, Column int }

func get(grid [][]byte, x vec) (byte, error) {
	if x.Row < 0 || x.Row >= len(grid) {
		return 0, errors.New("out of range")
	}
	row := grid[x.Row]

	if x.Column < 0 || x.Column >= len(row) {
		return 0, errors.New("out of range")
	}

	return row[x.Column], nil
}

func isTree(grid [][]byte, x vec) bool {
	b, err := get(grid, x)
	return err == nil && b == tree
}

// given two tree locations in the same row, check if this forms a square
func isSquare(grid [][]byte, x1, x2 vec) (bool, error) {
	if x1.Row != x2.Row || x2.Column <= x1.Column {
		return false, errors.New("invalid locations")
	}

	sideLength := x2.Column - x1.Column
	x3 := vec{x1.Row + sideLength, x1.Column}
	x4 := vec{x2.Row + sideLength, x2.Column}
	return isTree(grid, x3) && isTree(grid, x4), nil
}

func countSquares(grid [][]byte) (int, error) {
	count := 0
	for r, row := range grid {
		for c1, b := range row {
			if b != tree {
				continue
			}

			x1 := vec{r, c1}
			for c2 := c1 + 1; c2 < len(row); c2++ {
				x2 := vec{r, c2}
				if !isTree(grid, x2) {
					continue
				}

				yes, err := isSquare(grid, x1, x2)
				if err != nil {
					return 0, err
				}
				if yes {
					count += 1
				}

			}
		}
	}
	return count, nil
}

func solve(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)

	var rows [][]byte
	for scanner.Scan() {
		rows = append(rows, scanner.Bytes())
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	count, err := countSquares(rows)
	if err != nil {
		return err
	}

	fmt.Fprintln(w, strconv.Itoa(count))
	return nil
}

func main() {
	if err := solve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
