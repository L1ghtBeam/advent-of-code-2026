package main

import (
	"path/filepath"
	"testing"

	"github.com/L1ghtBeam/advent-of-code-2026/internal/util"
)

func pressButton(t *testing.T, button Button, display, want int) {
	t.Helper()

	got := button.Press(display)
	if want != got {
		t.Errorf("%#v on %d = %d, expected %d", button, display, got, want)
	}
}

func TestAppend(t *testing.T) {
	b := Append{3}

	pressButton(t, b, 0, 3)
	pressButton(t, b, 3, 33)
}

func TestMultiply(t *testing.T) {
	b := Multiply{11}

	pressButton(t, b, 0, 0)
	pressButton(t, b, 123, 1353)
}

func TestDivide(t *testing.T) {
	b := Divide{7}

	pressButton(t, b, 118, 16)
	pressButton(t, b, 16, 2)
}

func TestReplace(t *testing.T) {
	b1 := Replace{1, 8}
	pressButton(t, b1, 101, 808)

	b2 := Replace{0, 8}
	pressButton(t, b2, 0, 8)
}

func TestOct(t *testing.T) {
	b := Octal{}

	pressButton(t, b, 123, 173)
	pressButton(t, b, 173, 255)
}

func TestBackspace(t *testing.T) {
	b := Backspace{}

	pressButton(t, b, 26, 2)
	pressButton(t, b, 2, 0)
}

func TestParse(t *testing.T) {
	example := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	got := parseButtons(example)
	wanted := []Button{Append{9}, Multiply{9}, Divide{2}, Replace{1, 9}, Octal{}, Backspace{}}

	for i, want := range wanted {
		if i >= len(got) {
			t.Errorf("Wanted %#v but got nil", want)
		} else if want != got[i] {
			t.Errorf("%d: Wanted %#v but got %#v", i, want, got[i])
		}
	}
}

func TestSafePress(t *testing.T) {
	b := Multiply{2}
	want := 8192
	got := SafePress(b, 8192)
	if want != got {
		t.Errorf("SafePress(%#v, %d) = %d, expected %d", b, 8192, got, want)
	}
}

func TestExample(t *testing.T) {
	util.TestFileInput(t, solve, filepath.Join("..", "testdata", "example.txt"), "35332647")
}

func TestInput(t *testing.T) {
	util.TestFileInput(t, solve, filepath.Join("..", "testdata", "input.txt"), "41404222")
}
