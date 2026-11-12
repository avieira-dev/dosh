package editor

import (
	"reflect"
	"testing"
)

func TestFindNextMatch(t *testing.T) {
	ed := newTestEditor("foo", "bar foo")
	ed.SearchQuery = "foo"

	row, column := ed.FindNextMatch()
	if row != 1 || column != 4 {
		t.Errorf("from (0,0) got (%d, %d), want (1, 4)", row, column)
	}

	ed.Row, ed.Column = 1, 4

	row, column = ed.FindNextMatch()
	if row != 0 || column != 0 {
		t.Errorf("wrap-around got (%d, %d), want (0, 0)", row, column)
	}

	ed.SearchQuery = "zzz"

	if row, _ = ed.FindNextMatch(); row != -1 {
		t.Errorf("no match should return -1, got %d", row)
	}
}

func TestReplaceCurrentMatch(t *testing.T) {
	ed := newTestEditor("foo foo")
	ed.SearchQuery = "foo"
	ed.ReplaceQuery = "bar"

	if !ed.ReplaceCurrentMatch() {
		t.Fatal("first replace should succeed")
	}

	if got := linesText(ed)[0]; got != "bar foo" || ed.Column != 4 {
		t.Errorf("after first replace: %q, column %d", got, ed.Column)
	}

	if !ed.ReplaceCurrentMatch() {
		t.Fatal("second replace should succeed")
	}

	if got := linesText(ed)[0]; got != "bar bar" {
		t.Errorf("after second replace: %q", got)
	}

	if ed.ReplaceCurrentMatch() {
		t.Error("third replace should report no match")
	}
}

func TestReplaceAllKeepsCursorInsideLine(t *testing.T) {
	ed := newTestEditor("foo bar foo")
	ed.SearchQuery = "foo"
	ed.ReplaceQuery = "x"
	ed.Column = 11

	if count := ed.ReplaceAll(); count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}

	if got := linesText(ed)[0]; got != "x bar x" {
		t.Errorf("line = %q", got)
	}

	if ed.Column > len(ed.Lines[ed.Row].Content) {
		t.Errorf("cursor column %d is past the end of the line (len %d)",
			ed.Column, len(ed.Lines[ed.Row].Content))
	}
}

func TestReplaceAllIsOneUndoStep(t *testing.T) {
	ed := newTestEditor("foo", "foo")
	ed.SearchQuery = "foo"
	ed.ReplaceQuery = "bar"

	ed.ReplaceAll()
	ed.Undo()

	want := []string{"foo", "foo"}

	if got := linesText(ed); !reflect.DeepEqual(got, want) {
		t.Errorf("after Undo = %v, want %v", got, want)
	}
}
