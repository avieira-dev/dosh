package editor

import (
	"testing"
)

func TestHistoryUndoRedo(t *testing.T) {
	h := NewHistory()

	if _, ok := h.Undo(Snapshot{}); ok {
		t.Fatal("Undo on empty history should fail")
	}

	if _, ok := h.Redo(Snapshot{}); ok {
		t.Fatal("Redo on empty history should fail")
	}

	h.Push(Snapshot{Row: 1})

	previous, ok := h.Undo(Snapshot{Row: 2})
	if !ok || previous.Row != 1 {
		t.Fatalf("Undo = (%v, %v), want row 1", previous, ok)
	}

	next, ok := h.Redo(Snapshot{Row: 1})
	if !ok || next.Row != 2 {
		t.Fatalf("Redo = (%v, %v), want row 2", next, ok)
	}
}

func TestHistoryPushClearsRedo(t *testing.T) {
	h := NewHistory()

	h.Push(Snapshot{Row: 1})
	h.Undo(Snapshot{Row: 2})
	h.Push(Snapshot{Row: 3})

	if _, ok := h.Redo(Snapshot{}); ok {
		t.Error("Redo should be cleared after a new Push")
	}
}

func TestCloneLinesIsDeep(t *testing.T) {
	original := []Line{{Content: []rune("abc")}}
	cloned := cloneLines(original)

	cloned[0].Content[0] = 'X'

	if string(original[0].Content) != "abc" {
		t.Errorf("original was modified through the clone: %q", string(original[0].Content))
	}
}

func TestEditorUndoGroupsTyping(t *testing.T) {
	ed := newTestEditor("")

	typeText(ed, "abc")
	ed.Undo()

	if got := linesText(ed); got[0] != "" {
		t.Errorf("after Undo = %q, want empty line", got[0])
	}

	ed.Redo()

	if got := linesText(ed); got[0] != "abc" {
		t.Errorf("after Redo = %q, want %q", got[0], "abc")
	}
}

func TestEditorMovementBreaksUndoGroup(t *testing.T) {
	ed := newTestEditor("")

	typeText(ed, "ab")
	ed.MoveLeft()
	typeText(ed, "X")

	if got := linesText(ed)[0]; got != "aXb" {
		t.Fatalf("setup produced %q, want %q", got, "aXb")
	}

	ed.Undo()

	if got := linesText(ed)[0]; got != "ab" {
		t.Errorf("first Undo = %q, want %q", got, "ab")
	}

	ed.Undo()

	if got := linesText(ed)[0]; got != "" {
		t.Errorf("second Undo = %q, want empty", got)
	}
}

func TestEditorUndoNothing(t *testing.T) {
	ed := newTestEditor("abc")

	ed.Undo()

	if ed.StatusMessage != "Nothing to undo!" {
		t.Errorf("StatusMessage = %q", ed.StatusMessage)
	}
}
