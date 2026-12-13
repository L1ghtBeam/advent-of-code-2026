package util

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestSolution(t *testing.T, f func(io.Reader, io.Writer) error, input string, solution string) {
	sample, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}

	var output strings.Builder
	err = f(sample, &output)
	if err != nil {
		t.Fatal(err)
	}

	ans := strings.TrimSuffix(output.String(), "\n")
	if ans != solution {
		t.Fatal("expected", solution, "got", ans)
	}
}
