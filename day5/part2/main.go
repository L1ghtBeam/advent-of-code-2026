package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Button interface {
	Press(display int) int
}

type Append struct {
	A int
}

type Multiply struct {
	A int
}

type Divide struct {
	A int
}

type Replace struct {
	A, B int
}

type Octal struct{}
type Backspace struct{}

func (button Append) Press(display int) int {
	return display*10 + button.A
}

func (button Multiply) Press(display int) int {
	return display * button.A
}

func (button Divide) Press(display int) int {
	return display / button.A
}

func (button Replace) Press(display int) int {
	old := strconv.Itoa(display)
	builder := strings.Builder{}

	a, b := '0'+rune(button.A), '0'+rune(button.B)
	for _, r := range old {
		if r == a {
			builder.WriteRune(b)
		} else {
			builder.WriteRune(r)
		}
	}

	disp, err := strconv.Atoi(builder.String())
	if err != nil {
		panic(err)
	}
	return disp
}

func (button Octal) Press(display int) int {
	oct := strconv.FormatInt(int64(display), 8)
	disp, err := strconv.Atoi(oct)
	if err != nil {
		panic(err)
	}
	return disp
}

func (button Backspace) Press(display int) int {
	return display / 10
}

var regex = regexp.MustCompile(`\[(?:([\*/]?)(\d)|(\d)->(\d)|oct|bksp)\]`)

func parseButtons(line string) []Button {
	buttons := make([]Button, 0)

	for _, matches := range regex.FindAllStringSubmatch(line, -1) {
		if matches[1] == "" && matches[2] != "" {
			// [A]
			buttons = append(buttons, Append{getDigit(matches[2])})
		} else if matches[1] == "*" {
			// [*A]
			buttons = append(buttons, Multiply{getDigit(matches[2])})
		} else if matches[1] == "/" {
			// [/A]
			buttons = append(buttons, Divide{getDigit(matches[2])})
		} else if matches[3] != "" {
			// [A->B]
			buttons = append(buttons, Replace{getDigit(matches[3]), getDigit(matches[4])})
		} else if matches[0] == "[oct]" {
			// [oct]
			buttons = append(buttons, Octal{})
		} else if matches[0] == "[bksp]" {
			// [bksp]
			buttons = append(buttons, Backspace{})
		} else {
			panic("Unknown button!")
		}
	}

	return buttons
}

func getDigit(s string) int {
	d, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return d
}

func SafePress(button Button, display int) int {
	tryDisplay := button.Press(display)
	if tryDisplay > 9999 {
		return display
	}
	return tryDisplay
}

func bfsVisit(display int, buttons []Button, visited map[int]bool, q *[]int) {
	for _, button := range buttons {
		newDisplay := SafePress(button, display)
		if visited[newDisplay] {
			continue
		}
		// visit and push onto queue
		visited[newDisplay] = true
		*q = append(*q, newDisplay)
	}
}

func bfs(buttons []Button) map[int]bool {
	visited := make(map[int]bool)
	q := make([]int, 1)
	// root
	visited[0] = true
	q[0] = 0

	for len(q) > 0 {
		// pop
		display := q[0]
		q = q[1:]

		// visit
		bfsVisit(display, buttons, visited, &q)
	}

	return visited
}

func solve(r io.Reader, w io.Writer) error {
	var buttons []Button

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		buttons = append(buttons, parseButtons(line)...)
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	visited := bfs(buttons)
	sum := 0
	for k := range visited {
		sum += k
	}
	fmt.Fprintln(w, sum)
	return nil
}

func main() {
	if err := solve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
