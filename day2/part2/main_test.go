package main

import (
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

func TestExamples(t *testing.T) {
	inputs := []string{"rybryb", "vrvbvg", "groovyyoyo", "roygbvroygbvroygbv"}
	outputs := []string{"32", "33", "55", "103"}

	util.TestManyInputs(t, solve, inputs, outputs)
}

func TestInput(t *testing.T) {
	util.TestFileInput(t, solve, "../testdata/input.txt", "5869")
}
