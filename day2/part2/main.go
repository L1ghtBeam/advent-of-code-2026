package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"unicode"
	"unicode/utf8"
)

const Colors = "roygbv"

type ColorPair struct{ X, Y rune }

func compute_table() map[ColorPair]int {
	table := make(map[ColorPair]int)

	for i, frm := range Colors {
		for j, to := range Colors {
			pair := ColorPair{X: frm, Y: to}

			if j > i {
				table[pair] = j - i
			} else {
				table[pair] = j - i + 6
			}
		}
	}

	return table
}

func solve(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanRunes)

	counter := make(map[rune]int)

	// count characters
	for scanner.Scan() {
		r, i := utf8.DecodeRune(scanner.Bytes())
		if i < 1 {
			return fmt.Errorf("utf8 decode error: %X", scanner.Bytes())
		}
		if unicode.IsSpace(r) {
			continue
		}

		counter[r] = 1 + counter[r]
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	table := compute_table()
	sequence := "rvbgyo"
	distance := 0
	prev := 'r'
	for _, next := range sequence {
		count := counter[next]
		if count < 1 {
			continue
		}

		// first step from prev -> next
		first_dist, ok := table[ColorPair{prev, next}]
		if !ok {
			return fmt.Errorf("pair %v not in color table", ColorPair{prev, next})
		}
		distance += first_dist

		// rest of the steps with prev = next
		prev = next
		dist, ok := table[ColorPair{prev, next}]
		if !ok {
			return fmt.Errorf("pair %v not found in color table", ColorPair{prev, next})
		}
		distance += dist * (count - 1)
	}

	fmt.Fprintln(w, strconv.Itoa(distance))
	return nil
}

func main() {
	if err := solve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
