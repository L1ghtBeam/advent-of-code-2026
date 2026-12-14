package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)

func tryK(barcode []byte, k int) bool {
	instr := make([]byte, k)
	for i := range k {
		instr[i] = '?'
	}

	// i index into barcode, j into instr
	i, j := 0, 0
	for i < len(barcode) {
		if barcode[i] != '?' {
			if instr[j] == '?' {
				// instruction compatable, union
				instr[j] = barcode[i]
			} else if instr[j] != barcode[i] {
				// incompatable, so impossible
				return false
			}
		}

		i += 1
		j = (j + 1) % k
	}
	// got through entire barcode, so this length good
	return true
}

func findK(barcode []byte) int {
	for k := 1; k < len(barcode); k++ {
		if tryK(barcode, k) {
			return k
		}
	}
	// worst case, always possible that k = len(barcode)
	return len(barcode)
}

func solve(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanBytes)

	buffer := make([]byte, 0)
	for scanner.Scan() {
		data := scanner.Bytes()[0]
		if data == '\n' {
			continue
		}
		buffer = append(buffer, data)
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	ans := findK(buffer)
	fmt.Fprintln(w, strconv.Itoa(ans))
	return nil
}

func main() {
	if err := solve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
