package file

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/avieira-dev/dosh/internal/editor"
)

func TestExists(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFilePath := filepath.Join(tmpDir, "test.txt")

	if Exists(tmpFilePath) {
		t.Errorf("Exists(%q) = true, want false for non-existent file", tmpFilePath)
	}

	err := os.WriteFile(tmpFilePath, []byte("hello"), 0644)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	if !Exists(tmpFilePath) {
		t.Errorf("Exists(%q) = false, want true for existing file", tmpFilePath)
	}
}

func TestOpenNonExistentFile(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFilePath := filepath.Join(tmpDir, "new.txt")

	f, err := Open(tmpFilePath)
	if err != nil {
		t.Fatalf("Open non-existent file returned error: %v", err)
	}

	if f.Path != tmpFilePath {
		t.Errorf("f.Path = %q, want %q", f.Path, tmpFilePath)
	}

	wantLines := []editor.Line{{Content: []rune{}}}
	if !reflect.DeepEqual(f.Lines, wantLines) {
		t.Errorf("f.Lines = %v, want %v", f.Lines, wantLines)
	}
}

func TestOpenAndSaveFile(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFilePath := filepath.Join(tmpDir, "sample.txt")

	initialContent := "line 1\nline 2"
	err := os.WriteFile(tmpFilePath, []byte(initialContent), 0644)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	f, err := Open(tmpFilePath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	wantLines := []editor.Line{
		{Content: []rune("line 1")},
		{Content: []rune("line 2")},
	}
	if !reflect.DeepEqual(f.Lines, wantLines) {
		t.Errorf("f.Lines = %v, want %v", f.Lines, wantLines)
	}

	f.Lines = append(f.Lines, editor.Line{Content: []rune("line 3")})
	err = f.Save(f.Lines)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	f2, err := Open(tmpFilePath)
	if err != nil {
		t.Fatalf("Open after save failed: %v", err)
	}

	wantLinesSaved := []editor.Line{
		{Content: []rune("line 1")},
		{Content: []rune("line 2")},
		{Content: []rune("line 3")},
	}
	if !reflect.DeepEqual(f2.Lines, wantLinesSaved) {
		t.Errorf("f2.Lines after save = %v, want %v", f2.Lines, wantLinesSaved)
	}
}
