package clipboard

import (
	"testing"
)

func TestInternalClipboardFallback(t *testing.T) {
	internalClipboard = ""

	_, err := Paste()
	if err == nil {
		t.Error("Paste() on empty clipboard should return an error")
	}

	text := "test clipboard content"
	err = Copy(text)
	if err != nil {
		t.Errorf("Copy() returned unexpected error: %v", err)
	}

	got, err := Paste()
	if err != nil {
		t.Fatalf("Paste() returned unexpected error: %v", err)
	}

	if got != text {
		t.Errorf("Paste() = %q, want %q", got, text)
	}
}
