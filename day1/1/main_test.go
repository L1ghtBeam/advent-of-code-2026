package main

import (
	"os"
	"strings"
	"testing"
)

func TestSample(t *testing.T) {
	sample, err := os.Open("testdata/sample.txt")
	if err != nil {
		t.Fatal(err)
	}

	var output strings.Builder
	err = solve(sample, &output)
	if err != nil {
		t.Fatal(err)
	}

	ans := strings.TrimSuffix(output.String(), "\n")
	if ans != "186276" {
		t.Fatal("expected 186276 got", ans)
	}
}

func TestInput(t *testing.T) {
	sample, err := os.Open("testdata/input.txt")
	if err != nil {
		t.Fatal(err)
	}

	var output strings.Builder
	err = solve(sample, &output)
	if err != nil {
		t.Fatal(err)
	}

	ans := strings.TrimSuffix(output.String(), "\n")
	if ans != "236505828" {
		t.Fatal("expected 186276 got", ans)
	}
}
