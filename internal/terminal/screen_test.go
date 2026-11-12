package terminal

import (
	"testing"
)

func TestMoveCursorSeq(t *testing.T) {
	got := MoveCursorSeq(5, 10)
	want := "\033[5;10H"

	if got != want {
		t.Errorf("MoveCursorSeq(5, 10) = %q, want %q", got, want)
	}
}

func TestClearLineSeq(t *testing.T) {
	got := ClearLineSeq()
	want := "\033[2K"

	if got != want {
		t.Errorf("ClearLineSeq() = %q, want %q", got, want)
	}
}
