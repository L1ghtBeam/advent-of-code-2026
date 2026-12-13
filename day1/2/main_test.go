package main

import (
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

func TestSample01P2(t *testing.T) {
	util.TestSolution(t, solve, "../testdata/example.txt", "193050")
}

func TestInput01P2(t *testing.T) {
	util.TestSolution(t, solve, "../testdata/input.txt", "275757876")
}
