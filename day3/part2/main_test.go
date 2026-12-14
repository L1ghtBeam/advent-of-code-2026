package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

func TestExamples(t *testing.T) {
	testdata := filepath.Join("..", "testdata")

	test_dirs, err := os.ReadDir(testdata)
	if err != nil {
		t.Fatal(err)
	}

	for _, subdir := range test_dirs {
		if !(subdir.IsDir() && strings.HasSuffix(subdir.Name(), "_square")) {
			continue
		}
		prefix := strings.TrimSuffix(subdir.Name(), "_square")
		_, err := strconv.Atoi(prefix)
		if err != nil {
			t.Fatalf("Prefix of directory %v is not a number", subdir.Name())
		}

		dir := filepath.Join(testdata, subdir.Name())
		testDirWithAns(t, dir, prefix)
	}
}

func testDirWithAns(t *testing.T, directory string, ans string) {
	t.Helper()

	tests, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}

	for i, test := range tests {
		if test.IsDir() {
			continue
		}

		input_file := filepath.Join(directory, test.Name())
		tester := func(t *testing.T) {
			t.Helper()
			util.TestFileInput(t, solve, input_file, ans)
		}
		t.Run(fmt.Sprintf("%v-%d", ans, i), tester)
	}
}

func TestInput(t *testing.T) {
	util.TestFileInput(t, solve, "../testdata/input.txt", "1573")
}
