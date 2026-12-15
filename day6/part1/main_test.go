package main

import (
	"path/filepath"
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

func TestExample(t *testing.T) {
	util.TestFileInput(t, solve, filepath.Join("..", "testdata", "example.txt"), "6")
}

func TestInput(t *testing.T) {
	util.TestFileInput(t, solve, filepath.Join("..", "testdata", "input.txt"), "1009")
}
