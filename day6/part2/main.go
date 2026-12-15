package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
)

type Node int
type Graph map[Node][]Node
type Vec struct{ X, Y int }
type NodeVec map[Node]Vec

type GivenNode struct {
	N Node
	V Vec
}
type NodeVecList []GivenNode

type Rotation int

const (
	DEG_0 Rotation = iota
	DEG_90
	DEG_180
	DEG_270
)

type Flip int

const (
	NO_FLIP Flip = 0
	FLIP_X  Flip = 1 << iota
	FLIP_Y
)

// make a NodeVec relative to an arbitrary Node in adj
func calcLocalVec(adj Graph) NodeVec {
	nodeVec := make(NodeVec)
	var q []Node

	// define arbitrary corner as (0, 0)
	root := getCorner(adj)
	nodeVec[root] = Vec{0, 0}
	q = append(q, root)

	// start walking to another corner from root, marking root at (0, 0),
	// and all nodes along this edge as (x, 0)
	validEdge := unvisitedEdge(nodeVec)
	n, ok := findAdj(adj, root, validEdge)
	if !ok {
		panic("failed corner walk")
	}
	nodeVec[n] = Vec{1, 0}
	q = append(q, n)

	// walk until another corner
	for x := 2; len(adj[n]) > 2; x++ {
		n, ok = findAdj(adj, n, validEdge)
		if !ok {
			panic("failed corner walk")
		}
		nodeVec[n] = Vec{x, 0}
		q = append(q, n)
	}

	// corners are defined, bfs rest of nodes
	validUnvisited := unvisitedNode(nodeVec)
	for len(q) > 0 {
		n := q[0]
		q = q[1:]

		adj, ok := findAdj(adj, n, validUnvisited)
		if ok {
			// unvisited nodes must be directly below a visited one
			nodeVec[adj] = Vec{nodeVec[n].X, nodeVec[n].Y + 1}
			q = append(q, adj)
		}
	}

	return nodeVec
}

// get an arbitrary corner
func getCorner(adj Graph) Node {
	for n, adj_list := range adj {
		if len(adj_list) == 2 {
			return n
		}
	}
	panic("no corner exists")
}

func findAdj(adj Graph, n Node, valid func(Graph, Node) bool) (Node, bool) {
	for _, adj_node := range adj[n] {
		if valid(adj, adj_node) {
			return adj_node, true
		}
	}
	return 0, false
}

func unvisitedEdge(visited NodeVec) func(Graph, Node) bool {
	return func(adj Graph, n Node) bool {
		// skip internal nodes
		if len(adj[n]) > 3 {
			return false
		}
		// skip visited
		if _, ok := visited[n]; ok {
			return false
		}
		return true
	}
}

func unvisitedNode(visited NodeVec) func(Graph, Node) bool {
	return func(adj Graph, n Node) bool {
		// skip visited
		if _, ok := visited[n]; ok {
			return false
		}
		return true
	}
}

// use when parse is guaranteed
func AtoiRegex(s string) int {
	value, err := strconv.Atoi(s)
	if err != nil {
		// shouldn't happen (%d+) is valid num
		panic(err)
	}
	return value
}

var lineRegex = regexp.MustCompile(`^(\d+)-(\d+(?:,\d+)*)$`)
var numRegex = regexp.MustCompile(`\d+`)

func parseLine(line string, adj Graph) error {
	matches := lineRegex.FindStringSubmatch(line)
	if matches == nil {
		return errors.New("Invalid line")
	}

	u := Node(AtoiRegex(matches[1]))

	for _, match := range numRegex.FindAllString(matches[2], -1) {
		v := Node(AtoiRegex(match))

		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	return nil
}

func parseGraph(r io.Reader) (Graph, error) {
	adj := make(Graph)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if err := parseLine(scanner.Text(), adj); err != nil {
			return nil, fmt.Errorf("Failed to parse line %q: %w", scanner.Text(), err)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return adj, nil
}

func transform(n Node, vecMap NodeVec, rot Rotation, flip Flip) Vec {
	v := vecMap[n]
	if flip&FLIP_X != 0 {
		v.X = -v.X
	}
	if flip&FLIP_Y != 0 {
		v.Y = -v.Y
	}

	// rotation matrix
	switch rot {
	case DEG_0:
		return v
	case DEG_90:
		return Vec{-v.Y, v.X}
	case DEG_180:
		// same as a double flip, do all 4 rotations and leave out the double flip
		return Vec{-v.X, -v.Y}
	case DEG_270:
		return Vec{v.Y, -v.X}
	}
	panic("how did we get here")
}

func offsetTransform(n Node, vecMap NodeVec, rot Rotation, flip Flip, offset Vec) Vec {
	v := transform(n, vecMap, rot, flip)
	return Vec{v.X + offset.X, v.Y + offset.Y}
}

// finds the offset which makes the nodes in given match their transformed locations, or
// _, false if impossible
func findOffset(vecMap NodeVec, given NodeVecList, rot Rotation, flip Flip) (Vec, bool) {
	// find the transform required to match first ID
	n, actual := given[0].N, given[0].V
	local := transform(n, vecMap, rot, flip)

	// offset must be this to make this node work
	offset := Vec{actual.X - local.X, actual.Y - local.Y}

	// sanity check against what we just computed
	if actual != offsetTransform(n, vecMap, rot, flip, offset) {
		panic("math is wrong")
	}

	// check remaining given list for validity
	for i := 1; i < len(given); i++ {
		n, actual := given[i].N, given[i].V
		if actual != offsetTransform(n, vecMap, rot, flip, offset) {
			return Vec{}, false
		}
	}
	return offset, true
}

func solve(r io.Reader, w io.Writer, given NodeVecList, ansNode Node) error {
	adjGraph, err := parseGraph(r)
	if err != nil {
		return err
	}
	localVec := calcLocalVec(adjGraph)

	for _, t := range []Flip{NO_FLIP, FLIP_X, FLIP_Y} {
		for _, r := range []Rotation{DEG_0, DEG_90, DEG_180, DEG_270} {
			offset, ok := findOffset(localVec, given, r, t)
			if !ok {
				continue
			}
			ans := offsetTransform(ansNode, localVec, r, t, offset)
			fmt.Fprintf(w, "%d,%d\n", ans.X, ans.Y)
			return nil
		}
	}
	return errors.New("couldn't find the answer")
}

// accept "1:4,5;2:6,7" or "1:4,5 2:6,7" but not "1:4,52:6,7" or "1:4,5,2:6,7"
// (accepts ; but don't forget to quote it on bash)
var validCoordRegex = regexp.MustCompile(`^\d+:\d+,\d+([^\d:,]\d+:\d+,\d+)*$`)
var coordRegex = regexp.MustCompile(`(\d+):(\d+),(\d+)`)

func parseCoordinates(line string) (NodeVecList, error) {
	var li NodeVecList

	valid := validCoordRegex.FindString(line)
	if len(valid) == 0 {
		return nil, fmt.Errorf("malformed input")
	}

	all_matches := coordRegex.FindAllStringSubmatch(line, -1)
	if len(all_matches) < 3 {
		return nil, fmt.Errorf("need 3 given lights, got %v", len(all_matches))
	}

	for _, matches := range all_matches {
		n := Node(AtoiRegex(matches[1]))
		vec := Vec{AtoiRegex(matches[2]), AtoiRegex(matches[3])}

		li = append(li, GivenNode{n, vec})
	}

	return li, nil
}

// arg(1) : "1:47,30 2:29,59 3:56,35" given coordinates for problem (separator may be anything but ':' ',' and any digit)
// arg(2) : "2026" ID of the goal light
func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "not enough args (need 2, got %v)\n", len(os.Args)-1)
		os.Exit(1)
	}

	given, err := parseCoordinates(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "parsing argument %q failed: %v\n", os.Args[1], err)
		os.Exit(1)
	}

	a, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing argument 2: %v\n", err)
		os.Exit(1)
	}

	if err := solve(os.Stdin, os.Stdout, given, Node(a)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
