package editor

import (
	"testing"
)

func TestPreviousGraphemeStart(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		column int
		want   int
	}{
		{"column zero", "abc", 0, 0},
		{"plain ascii", "abc", 3, 2},
		{"combining mark, after mark", "e\u0301x", 2, 0},
		{"combining mark, after x", "e\u0301x", 3, 2},
		{"emoji with skin tone", "a👍🏽b", 3, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := previousGraphemeStart([]rune(tt.line), tt.column); got != tt.want {
				t.Errorf("previousGraphemeStart(%q, %d) = %d, want %d", tt.line, tt.column, got, tt.want)
			}
		})
	}
}

func TestNextGraphemeEnd(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		column int
		want   int
	}{
		{"plain ascii", "abc", 0, 1},
		{"combining mark", "e\u0301x", 0, 2},
		{"after combining mark", "e\u0301x", 2, 3},
		{"emoji with skin tone", "a👍🏽b", 1, 3},
		{"end of line", "e\u0301x", 3, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextGraphemeEnd([]rune(tt.line), tt.column); got != tt.want {
				t.Errorf("nextGraphemeEnd(%q, %d) = %d, want %d", tt.line, tt.column, got, tt.want)
			}
		})
	}
}

func TestNormalizeGraphemeColumn(t *testing.T) {
	line := []rune("e\u0301x")

	tests := []struct {
		column int
		want   int
	}{
		{0, 0},
		{1, 0},
		{2, 2},
		{3, 3},
		{10, 3},
	}

	for _, tt := range tests {
		if got := normalizeGraphemeColumn(line, tt.column); got != tt.want {
			t.Errorf("normalizeGraphemeColumn(column=%d) = %d, want %d", tt.column, got, tt.want)
		}
	}
}

func TestDisplayWidth(t *testing.T) {
	tests := []struct {
		text string
		want int
	}{
		{"abc", 3},
		{"日本", 4},
		{"e\u0301", 1},
		{"", 0},
	}

	for _, tt := range tests {
		if got := displayWidth([]rune(tt.text)); got != tt.want {
			t.Errorf("displayWidth(%q) = %d, want %d", tt.text, got, tt.want)
		}
	}
}
