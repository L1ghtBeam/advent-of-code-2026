package main

import (
	"bufio"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"iter"
	"math"
	"os"
	"regexp"
	"strconv"
)

type InstructionsMap map[string][]Instruction
type LocationMap map[string]Vec

type InstructionIndex struct {
	Name  string
	Index int
}
type DependentsMap map[string][]InstructionIndex

type Instruction interface {
	Dependencies() []string
	Compute(LocationMap) (Vec, bool)
}

type Vec struct {
	X int
	Y int
}

type AtInstr struct {
	global Vec
}

func (instr AtInstr) Dependencies() []string { return nil }
func (instr AtInstr) Compute(m LocationMap) (Vec, bool) {
	return instr.global, true
}

type FromInstr struct {
	relative Vec
	source   string
}

func (instr FromInstr) Dependencies() []string { return []string{instr.source} }
func (instr FromInstr) Compute(m LocationMap) (Vec, bool) {
	sourceVec, ok := m[instr.source]
	if !ok {
		return Vec{}, false
	}

	return Vec{sourceVec.X + instr.relative.X, sourceVec.Y + instr.relative.Y}, true
}

type BetweenInstr struct {
	source1 string
	source2 string
}

func (instr BetweenInstr) Dependencies() []string { return []string{instr.source1, instr.source2} }
func (instr BetweenInstr) Compute(m LocationMap) (Vec, bool) {
	a, ok := m[instr.source1]
	if !ok {
		return Vec{}, false
	}
	b, ok := m[instr.source2]
	if !ok {
		return Vec{}, false
	}

	return Vec{(a.X + b.X) / 2, (a.Y + b.Y) / 2}, true
}

type TwiceAsFarInstr struct {
	far   string
	close string
}

func (instr TwiceAsFarInstr) Dependencies() []string { return []string{instr.far, instr.close} }
func (instr TwiceAsFarInstr) Compute(m LocationMap) (Vec, bool) {
	f, ok := m[instr.far]
	if !ok {
		return Vec{}, false
	}
	c, ok := m[instr.close]
	if !ok {
		return Vec{}, false
	}

	dir := Vec{c.X - f.X, c.Y - f.Y}
	return Vec{c.X + dir.X, c.Y + dir.Y}, true
}

var regAll = regexp.MustCompile(`^([A-Z]+) is (.+)$`)

var regAt = regexp.MustCompile(`^at ([+-]?\d+),([+-]?\d+)$`)
var regFrom = regexp.MustCompile(`^([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`)
var regBetween = regexp.MustCompile(`^between ([A-Z]+) and ([A-Z]+)$`)

// would've been 10x easier to just return a list of (string, Instruction) pairs, but at least
// I learned something
func parseLine(line string) (iter.Seq2[string, Instruction], error) {
	matches := regAll.FindStringSubmatch(line)
	if matches == nil {
		return nil, fmt.Errorf("failed to parse line %q", line)
	}

	name, rest := matches[1], matches[2]
	if submatches := regAt.FindStringSubmatch(rest); submatches != nil {
		// is at

		return func(yield func(string, Instruction) bool) {
			yield(name, AtInstr{global: parseVec(submatches[1], submatches[2])})
		}, nil

	} else if submatches := regFrom.FindStringSubmatch(rest); submatches != nil {
		// is U,V from X

		return func(yield func(string, Instruction) bool) {
			var ok bool
			v := parseVec(submatches[1], submatches[2])
			ok = yield(name, FromInstr{
				relative: v,
				source:   submatches[3],
			})
			if !ok {
				return
			}
			yield(submatches[3], FromInstr{
				relative: Vec{-v.X, -v.Y},
				source:   name,
			})
		}, nil

	} else if submatches := regBetween.FindStringSubmatch(rest); submatches != nil {
		// is between

		return func(yield func(string, Instruction) bool) {
			var ok bool
			ok = yield(name, BetweenInstr{
				source1: submatches[1],
				source2: submatches[2],
			})
			if !ok {
				return
			}
			ok = yield(submatches[1], TwiceAsFarInstr{
				close: name,
				far:   submatches[2],
			})
			if !ok {
				return
			}
			ok = yield(submatches[2], TwiceAsFarInstr{
				close: name,
				far:   submatches[1],
			})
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

func parseInput(r io.Reader) (InstructionsMap, error) {
	m := make(InstructionsMap)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		parseIter, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("parse error: %w", err)
		}
		for name, instr := range parseIter {
			m[name] = append(m[name], instr)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan error: %w", err)
	}
	return m, nil
}

func searchAll(instrsMap InstructionsMap) LocationMap {
	// map from nodes to slice of in degrees, where i is the inDeg for
	// the ith instruction for that node.
	inDegs := make(map[string][]int)

	// map from nodes to their dependMap, including i where instrs[i]
	// contains the dependency
	dependMap := make(DependentsMap)

	// set up maps
	for node, instrs := range instrsMap {
		for i, instr := range instrs {
			dependencies := instr.Dependencies()
			inDegs[node] = append(inDegs[node], len(dependencies))
			for _, required := range dependencies {
				dependMap[required] = append(dependMap[required], InstructionIndex{Name: node, Index: i})
			}
		}
	}

	locMap := make(LocationMap)

	var q []InstructionIndex
	seen := make(map[string]bool)

	// if any of the inDeg are 0, the node is ready to be calculated using
	// the ith instruction
	// find all nodes ready before starting (any node containing an AtInstr)
	for n, degs := range inDegs {
		if instrIndex, ok := findInstrIndex(n, degs); ok {
			q = append(q, instrIndex)
			seen[instrIndex.Name] = true
		}
	}

	for len(q) > 0 {
		// pop
		n := q[0]
		q = q[1:]

		// compute
		instr := instrsMap[n.Name][n.Index]
		v, ok := instr.Compute(locMap)
		if !ok {
			panic("out of order error")
		}
		locMap[n.Name] = v

		// find new ready nodes
		for _, dependent := range dependMap[n.Name] {
			if seen[dependent.Name] {
				continue
			}

			inDegs[dependent.Name][dependent.Index] = inDegs[dependent.Name][dependent.Index] - 1
			if inDegs[dependent.Name][dependent.Index] == 0 {
				// ready to compute
				q = append(q, dependent)
				seen[dependent.Name] = true
			}
		}
	}

	return locMap
}

func findInstrIndex(node string, degs []int) (InstructionIndex, bool) {
	for i, deg := range degs {
		if deg == 0 {
			return InstructionIndex{Name: node, Index: i}, true
		}
	}
	return InstructionIndex{}, false
}

func drawAll(locMap LocationMap, w, wf io.Writer) error {
	if len(locMap) < 1 {
		return errors.New("nothing to draw")
	}

	// find boundaries
	minX, minY, maxX, maxY := math.MaxInt, math.MaxInt, math.MinInt, math.MinInt
	for _, v := range locMap {
		if v.X < minX {
			minX = v.X
		}
		if v.X > maxX {
			maxX = v.X
		}
		if v.Y < minY {
			minY = v.Y
		}
		if v.Y > maxY {
			maxY = v.Y
		}
	}
	fmt.Fprintf(w, "offset %d,%d\n", minX, minY)

	img := image.NewGray(image.Rect(minX, minY, maxX, maxY))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.Gray{255}}, image.Point{}, draw.Src)

	stamp := makeStamp(20)
	for _, v := range locMap {
		stamp(img, image.Pt(v.X, v.Y))
	}

	if err := png.Encode(wf, img); err != nil {
		return err
	}

	return nil
}

func makeStamp(sideLength int) func(dst draw.Image, at image.Point) {
	sprite := image.NewRGBA(image.Rect(-sideLength, -sideLength, sideLength+1, sideLength+1))

	for x := -sideLength; x <= sideLength; x++ {
		for y := -sideLength; y <= sideLength; y++ {
			if x != 0 || y != 0 {
				sprite.Set(x, y, color.RGBA{0, 0, 0, 255})
			}
		}
	}

	return func(dst draw.Image, at image.Point) {
		r := sprite.Bounds().Add(at)
		draw.Draw(dst, r, sprite, sprite.Bounds().Min, draw.Over)
	}
}

func solve(r io.Reader, w, wf io.Writer) error {
	instrsMap, err := parseInput(r)
	if err != nil {
		return err
	}
	locMap := searchAll(instrsMap)
	if err := drawAll(locMap, w, wf); err != nil {
		return err
	}
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "not enough arguments")
		os.Exit(1)
	}
	f, err := os.Create(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := solve(os.Stdin, os.Stdout, f); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
