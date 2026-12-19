package main

import (
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

var t1 = `X is +1,+1 from A
A is at 5,5`

func TestShort1(t *testing.T) {
	testShort(t, t1, "6,6")
}

var t2 = `A is at 0,0
B is at 4,4
X is between A and B`

func TestShort2(t *testing.T) {
	testShort(t, t2, "2,2")
}

var t3 = `A is at 0,0
B is between A and X
X is +4,+4 from B`

func TestShort3(t *testing.T) {
	testShort(t, t3, "8,8")
}

func testShort(t *testing.T, in, want string) {
	t.Helper()

	var out strings.Builder
	if err := solve(strings.NewReader(in), &out, "X"); err != nil {
		t.Fatalf("error: %v", err)
	}

	got := strings.TrimRight(out.String(), "\n")
	if got != want {
		t.Fatalf("Expected %q and got %q instead", want, got)
	}
}

func TestOldSolution(t *testing.T) {
	f := func(r io.Reader, w io.Writer) error {
		return solve(r, w, "SHOVEL")
	}
	util.TestFileInput(t, f, filepath.Join("..", "testdata", "input.txt"), "16477,15111")
}

func TestSolution(t *testing.T) {
	f := func(r io.Reader, w io.Writer) error {
		return solve(r, w, "X")
	}
	util.TestFileInput(t, f, filepath.Join("..", "testdata", "input.txt"), "15797,15050")
}
