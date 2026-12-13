package main

import (
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

func TestSample(t *testing.T) {
	util.TestFileInput(t, solve, "../testdata/example.txt", "193050")
}

func TestInput(t *testing.T) {
	util.TestFileInput(t, solve, "../testdata/input.txt", "275757876")
}
