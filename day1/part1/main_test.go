package main

import (
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

func TestSample(t *testing.T) {
	util.TestFileInput(t, solve, "../testdata/example.txt", "186276")
}

func TestInput(t *testing.T) {
	util.TestFileInput(t, solve, "../testdata/input.txt", "236505828")
}
