package editor

import (
	"reflect"
	"testing"
)

func TestWrapLine(t *testing.T) {
	tests := []struct {
		name  string
		line  string
		width int
		want  [][2]int
	}{
		{"empty line", "", 5, [][2]int{{0, 0}}},
		{"shorter than width", "abc", 5, [][2]int{{0, 3}}},
		{"exactly width adds trailing empty row", "abcd", 4, [][2]int{{0, 4}, {4, 4}}},
		{"multiple of width", "abcdef", 3, [][2]int{{0, 3}, {3, 6}, {6, 6}}},
		{"remainder row", "abcde", 3, [][2]int{{0, 3}, {3, 5}}},
		{"wide characters", "日本語", 4, [][2]int{{0, 2}, {2, 3}}},
		{"wide char wider than width", "日", 1, [][2]int{{0, 1}}},
		{"combining mark stays with base", "e\u0301x", 1, [][2]int{{0, 2}, {2, 3}, {3, 3}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrapLine([]rune(tt.line), tt.width)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("wrapLine(%q, %d) = %v, want %v", tt.line, tt.width, got, tt.want)
			}
		})
	}
}

func TestVisualRows(t *testing.T) {
	ed := newTestEditor("abcdef", "")

	got := ed.visualRows(3)
	want := []visualRow{
		{Line: 0, Start: 0, End: 3},
		{Line: 0, Start: 3, End: 6},
		{Line: 0, Start: 6, End: 6},
		{Line: 1, Start: 0, End: 0},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("visualRows = %v, want %v", got, want)
	}
}

func TestCursorVisual(t *testing.T) {
	ed := newTestEditor("abcdef", "x")
	rows := ed.visualRows(3)

	tests := []struct {
		name       string
		row, col   int
		wantRow    int
		wantColumn int
	}{
		{"start of line", 0, 0, 0, 0},
		{"inside first row", 0, 2, 0, 2},
		{"wrap boundary belongs to next row", 0, 3, 1, 0},
		{"end of wrapped line", 0, 6, 2, 0},
		{"end of last line", 1, 1, 3, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRow, gotColumn := cursorVisual(rows, ed.Lines, tt.row, tt.col)

			if gotRow != tt.wantRow || gotColumn != tt.wantColumn {
				t.Errorf("cursorVisual(row=%d, col=%d) = (%d, %d), want (%d, %d)",
					tt.row, tt.col, gotRow, gotColumn, tt.wantRow, tt.wantColumn)
			}
		})
	}
}

func TestColumnAtVisualWidth(t *testing.T) {
	ascii := []rune("abcdef")
	asciiRow := visualRow{Line: 0, Start: 3, End: 6}

	wide := []rune("日本")
	wideRow := visualRow{Line: 0, Start: 0, End: 2}

	tests := []struct {
		name       string
		line       []rune
		row        visualRow
		target     int
		lastOfLine bool
		want       int
	}{
		{"target zero", ascii, asciiRow, 0, false, 3},
		{"target inside row", ascii, asciiRow, 1, false, 4},
		{"target past end, not last row", ascii, asciiRow, 10, false, 5},
		{"target past end, last row", ascii, asciiRow, 10, true, 6},
		{"wide char does not fit", wide, wideRow, 1, true, 0},
		{"wide char fits exactly", wide, wideRow, 2, true, 1},
		{"between wide chars", wide, wideRow, 3, true, 1},
		{"after all wide chars", wide, wideRow, 4, true, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := columnAtVisualWidth(tt.line, tt.row, tt.target, tt.lastOfLine)

			if got != tt.want {
				t.Errorf("columnAtVisualWidth(target=%d) = %d, want %d", tt.target, got, tt.want)
			}
		})
	}
}

func TestVisualRowEnd(t *testing.T) {
	ed := newTestEditor("abcdef")
	rows := ed.visualRows(3)

	want := []int{2, 5, 6}

	for i, expected := range want {
		if got := visualRowEnd(rows, i, ed.Lines); got != expected {
			t.Errorf("visualRowEnd(row %d) = %d, want %d", i, got, expected)
		}
	}
}
