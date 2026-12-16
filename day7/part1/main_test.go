package main

import (
	"path/filepath"
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

func TestParse(t *testing.T) {
	tests := []struct {
		input string
		want  Instruction
	}{
		{"X is at 123,456", At{name: "X", global: Vec{123, 456}}},
		{"Y is -2,+8 from X", From{name: "Y", relative: Vec{-2, 8}, source: "X"}},
		{"Z is between X and Y", Between{name: "Z", source1: "X", source2: "Y"}},
	}

	for _, test := range tests {
		got, err := parseLine(test.input)
		if err != nil {
			t.Error(err)
			continue
		}
		if got != test.want {
			t.Errorf("wanted %#v but got %#v instead", test.want, got)
		}
	}
}

func TestExample(t *testing.T) {
	util.TestFileInput(t, solve, filepath.Join("..", "testdata", "example.txt"), "10185,13797")
}

func TestInput(t *testing.T) {
	util.TestFileInput(t, solve, filepath.Join("..", "testdata", "input.txt"), "16477,15111")
}
