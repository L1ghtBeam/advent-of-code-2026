package main

import (
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

func TestSample01P1(t *testing.T) {
	util.TestSolution(t, solve, "../testdata/example.txt", "186276")
}

func TestInput01P1(t *testing.T) {
	util.TestSolution(t, solve, "../testdata/input.txt", "236505828")
}
