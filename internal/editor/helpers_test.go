package editor

import (
	"github.com/avieira-dev/dosh/internal/input"
)

func newTestEditor(lines ...string) *Editor {
	converted := make([]Line, len(lines))

	for i, text := range lines {
		converted[i] = Line{Content: []rune(text)}
	}

	ed := NewEditor(converted)

	return &ed
}

func linesText(ed *Editor) []string {
	result := make([]string, len(ed.Lines))

	for i, line := range ed.Lines {
		result[i] = string(line.Content)
	}

	return result
}

func typeText(ed *Editor, text string) {
	for _, r := range text {
		ed.Insert(input.SimpleKey(r))
	}
}
