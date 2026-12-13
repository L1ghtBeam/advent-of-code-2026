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

	table := compute_table()

	distance := 0
	prev := 'r'
	for scanner.Scan() {
		next, i := utf8.DecodeRune(scanner.Bytes())
		if i < 1 {
			return fmt.Errorf("utf8 decode error: %X", scanner.Bytes())
		}
		if unicode.IsSpace(next) {
			continue
		}

		d, ok := table[ColorPair{prev, next}]
		if !ok {
			return fmt.Errorf("no table entry for %v", ColorPair{prev, next})
		}
		distance += d
		prev = next
	}

	if err := scanner.Err(); err != nil {
		return err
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
