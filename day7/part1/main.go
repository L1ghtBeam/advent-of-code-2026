package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
)

type Vec struct {
	X int
	Y int
}

type Instruction interface {
	Name() string
	Dependencies() []string
	Compute(map[string]Vec) bool
}

type At struct {
	name   string
	global Vec
}

func (instr At) Name() string           { return instr.name }
func (instr At) Dependencies() []string { return nil }
func (instr At) Compute(m map[string]Vec) bool {
	m[instr.name] = instr.global
	return true
}

type From struct {
	name     string
	relative Vec
	source   string
}

func (instr From) Name() string           { return instr.name }
func (instr From) Dependencies() []string { return []string{instr.source} }
func (instr From) Compute(m map[string]Vec) bool {
	sourceVec, ok := m[instr.source]
	if !ok {
		return false
	}

	m[instr.name] = Vec{sourceVec.X + instr.relative.X, sourceVec.Y + instr.relative.Y}
	return true
}

type Between struct {
	name    string
	source1 string
	source2 string
}

func (instr Between) Name() string           { return instr.name }
func (instr Between) Dependencies() []string { return []string{instr.source1, instr.source2} }
func (instr Between) Compute(m map[string]Vec) bool {
	a, ok := m[instr.source1]
	if !ok {
		return false
	}
	b, ok := m[instr.source2]
	if !ok {
		return false
	}

	m[instr.name] = Vec{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
	return true
}

var regAll = regexp.MustCompile(`^([A-Z]+) is (.+)$`)

var regAt = regexp.MustCompile(`^at ([+-]?\d+),([+-]?\d+)$`)
var regFrom = regexp.MustCompile(`^([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`)
var regBetween = regexp.MustCompile(`^between ([A-Z]+) and ([A-Z]+)$`)

func parseLine(line string) (Instruction, error) {
	matches := regAll.FindStringSubmatch(line)
	if matches == nil {
		return nil, fmt.Errorf("failed to parse line %q", line)
	}

	name, rest := matches[1], matches[2]
	if submatches := regAt.FindStringSubmatch(rest); submatches != nil {
		// is at
		return At{
			name:   name,
			global: parseVec(submatches[1], submatches[2]),
		}, nil
	} else if submatches := regFrom.FindStringSubmatch(rest); submatches != nil {
		// is X,Y from X
		return From{
			name:     name,
			relative: parseVec(submatches[1], submatches[2]),
			source:   submatches[3],
		}, nil
	} else if submatches := regBetween.FindStringSubmatch(rest); submatches != nil {
		// is between
		return Between{
			name:    name,
			source1: submatches[1],
			source2: submatches[2],
		}, nil
	}

	return nil, fmt.Errorf("failed to parse %q of line %q", rest, line)
}

func parseVec(x, y string) Vec {
	xInt, err := strconv.Atoi(x)
	if err != nil {
		panic(fmt.Sprintf("%q is not a number", x))
	}

	yInt, err := strconv.Atoi(y)
	if err != nil {
		panic(fmt.Sprintf("%q is not a number", y))
	}

	return Vec{X: xInt, Y: yInt}
}

func parseInput(r io.Reader) ([]Instruction, error) {
	var instrs []Instruction
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		instr, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("parse error: %w", err)
		}
		instrs = append(instrs, instr)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan error: %w", err)
	}
	return instrs, nil
}

func compute(instrs []Instruction, goal string) (Vec, error) {
	type StackItem struct {
		Seen bool
		Name string
	}

	m := make(map[string]Instruction)
	for _, instr := range instrs {
		m[instr.Name()] = instr
	}

	root, ok := m[goal]
	if !ok {
		return Vec{}, fmt.Errorf("goal %q not found", goal)
	}

	locMap := make(map[string]Vec)

	var stack []StackItem
	for _, dependency := range root.Dependencies() {
		stack = append(stack, StackItem{false, dependency})
	}

	for len(stack) > 0 {
		item := &stack[len(stack)-1]

		name := item.Name
		instr, ok := m[name]
		if !ok {
			return Vec{}, fmt.Errorf("dependency %q not found", name)
		}

		ok = instr.Compute(locMap)
		if ok {
			// pop and done
			stack = stack[:len(stack)-1]
			continue
		}

		// !ok, so dependencies required

		// infinite loop prevention
		if item.Seen {

			return Vec{}, fmt.Errorf("dependencies of %q cannot be satisfied", name)
		}
		item.Seen = true

		for _, dependency := range instr.Dependencies() {
			stack = append(stack, StackItem{Seen: false, Name: dependency})
		}
	}

	ok = root.Compute(locMap)
	if !ok {
		return Vec{}, fmt.Errorf("dependencies of %q cannot be satisfied", goal)
	}
	return locMap[root.Name()], nil
}

func solve(r io.Reader, w io.Writer) error {
	instrs, err := parseInput(r)
	if err != nil {
		return err
	}
	ans, err := compute(instrs, "SHOVEL")
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%d,%d\n", ans.X, ans.Y)
	return nil
}

func main() {
	if err := solve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
