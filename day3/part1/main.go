package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
)

const tree byte = '#'

type vec struct{ Row, Column int }

func isTree(grid [][]byte, x vec) bool {
	if x.Row < 0 || x.Row >= len(grid) {
		return false
	}
	row := grid[x.Row]

	if x.Column < 0 || x.Column >= len(row) {
		return false
	}

	return row[x.Column] == tree
}

func countSquares(grid [][]byte) int {
	count := 0
	M, N := len(grid), len(grid[0])
	for r := range M - 1 {
		for c := range N - 1 {
			x := vec{r, c}
			count += countSquaresFromCorner(grid, x)
		}
	}
	return count
}

func countSquaresFromCorner(grid [][]byte, corner vec) int {
	if !isTree(grid, corner) {
		return 0
	}

	count := 0

	M, N := len(grid), len(grid[0])
	maxSize := min(M-corner.Row-1, N-corner.Column-1)
	for i := 1; i <= maxSize; i++ {
		if isTree(grid, vec{corner.Row + i, corner.Column}) &&
			isTree(grid, vec{corner.Row, corner.Column + i}) &&
			isTree(grid, vec{corner.Row + i, corner.Column + i}) {
			count += 1
		}
	}
	return count
}

func solve(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)

	var rows [][]byte
	for scanner.Scan() {
		rows = append(rows, slices.Clone(scanner.Bytes()))
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	count := countSquares(rows)

	fmt.Fprintln(w, strconv.Itoa(count))
	return nil
}

func main() {
	if err := solve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
