package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExample(t *testing.T) {
	r, err := os.Open(filepath.Join("..", "testdata", "example.txt"))
	if err != nil {
		t.Fatal(err)
	}

	var output strings.Builder
	given := NodeVecList{
		{1, Vec{11, 20}},
		{2, Vec{10, 22}},
		{3, Vec{12, 20}},
	}
	err = solve(r, &output, given, Node(7))
	if err != nil {
		t.Fatal(err)
	}

	ans := strings.TrimSuffix(output.String(), "\n")
	if ans != "12,22" {
		t.Fatal("expected", "12,22", "got", ans)
	}
}

func TestInput(t *testing.T) {
	r, err := os.Open(filepath.Join("..", "testdata", "input.txt"))
	if err != nil {
		t.Fatal(err)
	}

	var output strings.Builder
	given := NodeVecList{
		{1, Vec{47, 30}},
		{2, Vec{29, 59}},
		{3, Vec{56, 35}},
	}
	err = solve(r, &output, given, Node(2026))
	if err != nil {
		t.Fatal(err)
	}

	ans := strings.TrimSuffix(output.String(), "\n")
	if ans != "32,40" {
		t.Fatal("expected", "12,22", "got", ans)
	}
}

func TestInternallyConsistent(t *testing.T) {
	for _, input_file := range []string{"example.txt", "input.txt"} {
		r, err := os.Open(filepath.Join("..", "testdata", input_file))
		if err != nil {
			t.Fatal(err)
		}

		adj, err := parseGraph(r)
		if err != nil {
			t.Fatal(err)
		}

		nodeVec := calcLocalVec(adj)
		testConsistent(t, adj, nodeVec)
	}
}

func testConsistent(t *testing.T, adj Graph, nodeVec NodeVec) {
	t.Helper()

	for n, adj_list := range adj {
		for _, adj_node := range adj_list {
			if !isAdj(nodeVec[n], nodeVec[adj_node]) {
				t.Fatalf("Node %v (%+v) is not adjacent to node %v (%+v)", n, nodeVec[n], adj_node, nodeVec[adj_node])
			}
		}
	}
}

func isAdj(x1, x2 Vec) bool {
	dx := x2.X - x1.X
	if dx < 0 {
		dx = -dx
	}
	dy := x2.Y - x1.Y
	if dy < 0 {
		dy = -dy
	}
	return dx+dy <= 1
}

func TestParseGiven(t *testing.T) {
	givenArg := "1:11,20 2:10,22 3:12,20"
	given, err := parseCoordinates(givenArg)
	if err != nil {
		t.Fatal(err)
	}
	expected := NodeVecList{
		{1, Vec{11, 20}},
		{2, Vec{10, 22}},
		{3, Vec{12, 20}},
	}

	if len(given) != len(expected) {
		t.Fatalf("Length of given (%v) != length of expected (%v)", len(given), len(expected))
	}

	for i := range expected {
		if given[i] != expected[i] {
			t.Fatalf("Given %+v != expected %+v", given[i], expected[i])
		}
	}
}

func TestParseInvlid(t *testing.T) {
	givenArg := "1:11,20 2:10,223:12,20"
	given, err := parseCoordinates(givenArg)
	if err == nil {
		t.Fatalf("Parse on %s returned %v when it should've failed", givenArg, given)
	}
}
