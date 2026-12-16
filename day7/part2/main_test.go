package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	input := strings.NewReader("X is at 123,456\nY is -2,+8 from X\nZ is between X and Y\n")

	want := make(InstructionsMap)
	want["X"] = []Instruction{
		AtInstr{global: Vec{X: 123, Y: 456}},
		FromInstr{relative: Vec{2, -8}, source: "Y"},
		TwiceAsFarInstr{close: "Z", far: "Y"},
	}
	want["Y"] = []Instruction{
		FromInstr{relative: Vec{-2, 8}, source: "X"},
		TwiceAsFarInstr{close: "Z", far: "X"},
	}
	want["Z"] = []Instruction{
		BetweenInstr{source1: "X", source2: "Y"},
	}

	got, err := parseInput(input)
	if err != nil {
		t.Fatal(err)
	}

	if !maps.EqualFunc(want, got, slices.Equal) {
		t.Fatalf("Expected %+v but got %+v", want, got)
	}
}
