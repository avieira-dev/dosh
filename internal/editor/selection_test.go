package editor

import (
	"reflect"
	"testing"

	"github.com/avieira-dev/dosh/internal/input"
)

func TestSelectRightBuildsSelection(t *testing.T) {
	ed := newTestEditor("hello")

	ed.SelectRight()
	ed.SelectRight()
	ed.SelectRight()

	if !ed.HasSelection() {
		t.Fatal("expected an active selection")
	}

	if got := ed.SelectedText(); got != "hel" {
		t.Errorf("SelectedText = %q, want %q", got, "hel")
	}
}

func TestSelectionCollapsesAtAnchor(t *testing.T) {
	ed := newTestEditor("hello")

	ed.SelectRight()
	ed.SelectLeft()

	if ed.HasSelection() {
		t.Error("selection should be empty after returning to the anchor")
	}
}

func TestSelectionBackwards(t *testing.T) {
	ed := newTestEditor("hello")
	ed.Column = 3

	ed.SelectLeft()
	ed.SelectLeft()

	if got := ed.SelectedText(); got != "el" {
		t.Errorf("SelectedText = %q, want %q", got, "el")
	}
}

func TestSelectionAcrossLines(t *testing.T) {
	ed := newTestEditor("abc", "def", "ghi")
	ed.Column = 1

	ed.SelectDown()

	if got := ed.SelectedText(); got != "bc\nd" {
		t.Errorf("SelectedText = %q, want %q", got, "bc\nd")
	}

	tests := []struct {
		row                int
		wantStart, wantEnd int
		wantSelected       bool
	}{
		{0, 1, 3, true},
		{1, 0, 1, true},
		{2, 0, 0, false},
	}

	for _, tt := range tests {
		start, end, selected := ed.selectionBounds(tt.row)

		if start != tt.wantStart || end != tt.wantEnd || selected != tt.wantSelected {
			t.Errorf("selectionBounds(%d) = (%d, %d, %v), want (%d, %d, %v)",
				tt.row, start, end, selected, tt.wantStart, tt.wantEnd, tt.wantSelected)
		}
	}
}

func TestDeleteSelectionAcrossLines(t *testing.T) {
	ed := newTestEditor("abc", "def", "ghi")
	ed.Column = 1

	ed.SelectDown()
	ed.SelectDown()

	if !ed.DeleteSelection() {
		t.Fatal("DeleteSelection should report success")
	}

	if got := linesText(ed); !reflect.DeepEqual(got, []string{"ahi"}) {
		t.Errorf("lines = %v, want [ahi]", got)
	}

	if ed.Row != 0 || ed.Column != 1 || !ed.Dirty {
		t.Errorf("cursor (%d, %d), dirty %v", ed.Row, ed.Column, ed.Dirty)
	}

	ed.Undo()

	want := []string{"abc", "def", "ghi"}

	if got := linesText(ed); !reflect.DeepEqual(got, want) {
		t.Errorf("after Undo = %v, want %v", got, want)
	}
}

func TestDeleteSelectionWithoutSelection(t *testing.T) {
	ed := newTestEditor("abc")

	if ed.DeleteSelection() {
		t.Error("DeleteSelection without a selection should return false")
	}
}

func TestInsertReplacesSelection(t *testing.T) {
	ed := newTestEditor("hello")

	ed.SelectRight()
	ed.SelectRight()
	ed.SelectRight()
	ed.Insert(input.SimpleKey('X'))

	if got := linesText(ed)[0]; got != "Xlo" {
		t.Errorf("line = %q, want %q", got, "Xlo")
	}
}

func TestInsertText(t *testing.T) {
	single := newTestEditor("ab")
	single.Column = 1
	single.InsertText("XY")

	if got := linesText(single)[0]; got != "aXYb" || single.Column != 3 {
		t.Errorf("single-line paste: %q, column %d", got, single.Column)
	}

	multi := newTestEditor("ab")
	multi.Column = 1
	multi.InsertText("X\nY")

	if got := linesText(multi); !reflect.DeepEqual(got, []string{"aX", "Yb"}) {
		t.Errorf("multi-line paste: %v", got)
	}

	if multi.Row != 1 || multi.Column != 1 {
		t.Errorf("cursor after multi-line paste: (%d, %d)", multi.Row, multi.Column)
	}
}
