package util

import (
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestFileInput(t *testing.T, f func(io.Reader, io.Writer) error, input_file string, solution string) {
	t.Helper()

	r, err := os.Open(input_file)
	if err != nil {
		t.Fatal(err)
	}

	testSolution(t, f, r, solution)
}

func TestShortInput(t *testing.T, f func(io.Reader, io.Writer) error, input string, solution string) {
	t.Helper()

	testSolution(t, f, strings.NewReader(input), solution)
}

func TestManyInputs(t *testing.T, f func(io.Reader, io.Writer) error, inputs []string, solutions []string) {
	t.Helper()

	if len(inputs) != len(solutions) {
		t.Fatal("Length of inputs does not match solutions")
	}

	for i := range len(inputs) {
		tester := func(t *testing.T) {
			t.Helper()
			TestShortInput(t, f, inputs[i], solutions[i])
		}
		t.Run(strconv.Itoa(i), tester)
	}
}

func testSolution(t *testing.T, f func(io.Reader, io.Writer) error, r io.Reader, solution string) {
	t.Helper()

	var output strings.Builder
	err := f(r, &output)
	if err != nil {
		t.Fatal(err)
	}

	ans := strings.TrimSuffix(output.String(), "\n")
	if ans != solution {
		t.Fatal("expected", solution, "got", ans)
	}
}
