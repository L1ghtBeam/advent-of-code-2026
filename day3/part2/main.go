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

// size >= 1, 0 <= offset < size
func isSquare(grid [][]byte, x vec, size, offset int) bool {
	// rotate each tree clockwise by offset
	return isTree(grid, vec{x.Row, x.Column + offset}) &&
		isTree(grid, vec{x.Row + offset, x.Column + size}) &&
		isTree(grid, vec{x.Row + size, x.Column + size - offset}) &&
		isTree(grid, vec{x.Row + size - offset, x.Column})
}

// size is inclusive
func findSquares(grid [][]byte, topLeft vec, size int) int {
	count := 0
	for offset := range size {
		if isSquare(grid, topLeft, size, offset) {
			count += 1
		}
	}
	return count
}

func countSquares(grid [][]byte) int {
	count := 0

	M, N := len(grid), len(grid[0])
	maxSize := min(M, N) - 1

	for size := maxSize; size > 0; size-- {
		for r := range M - size {
			for c := range N - size {
				count += findSquares(grid, vec{r, c}, size)
			}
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
