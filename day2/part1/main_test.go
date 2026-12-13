package main

import (
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

func TestExamples(t *testing.T) {
	inputs := []string{"obbvb", "roygbv", "vbgyor", "vvvvvv"}
	outputs := []string{"16", "11", "30", "35"}

	util.TestManyInputs(t, solve, inputs, outputs)
}

func TestInput(t *testing.T) {
	util.TestFileInput(t, solve, "../testdata/input.txt", "3505")
}
