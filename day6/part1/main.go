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
type NodeDepth map[Node]int

// return node with max depth
func bfs(adj Graph, roots []Node) Node {
	var maxDepth Node

	depth := make(NodeDepth)
	for _, n := range roots {
		depth[n] = 0
	}
	q := roots

	for len(q) > 0 {
		n := q[0]
		q = q[1:]

		maxDepth = n

		for _, adj := range adj[n] {
			if _, ok := depth[adj]; ok {
				continue
			}

			depth[adj] = 1 + depth[n]
			q = append(q, adj)
		}
	}

	return maxDepth
}

var lineRegex = regexp.MustCompile(`^(\d+)-(\d+(?:,\d+)*)$`)
var numRegex = regexp.MustCompile(`\d+`)

func parseLine(line string, adj Graph) error {
	matches := lineRegex.FindStringSubmatch(line)
	if matches == nil {
		return errors.New("Invalid line")
	}

	value, err := strconv.Atoi(matches[1])
	if err != nil {
		// shouldn't happen (%d+) is valid num
		panic(err)
	}
	u := Node(value)

	for _, match := range numRegex.FindAllString(matches[2], -1) {
		value, err := strconv.Atoi(match)
		if err != nil {
			// shouldn't happen
			panic(err)
		}
		v := Node(value)

		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	return nil
}

func findRoots(adj Graph) []Node {
	var roots []Node
	for n, adj_list := range adj {
		if len(adj_list) < 4 {
			// all internal nodes connect to 4 others, edges to 3 others, and corners to 2
			roots = append(roots, n)
		}
	}
	return roots
}

func solve(r io.Reader, w io.Writer) error {
	adj := make(Graph)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if err := parseLine(scanner.Text(), adj); err != nil {
			return fmt.Errorf("Failed to parse line %q: %w", scanner.Text(), err)
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	roots := findRoots(adj)
	ans := bfs(adj, roots)
	fmt.Fprintln(w, ans)
	return nil
}

func main() {
	if err := solve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
