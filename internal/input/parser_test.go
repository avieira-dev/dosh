package input

import (
	"reflect"
	"testing"
)

func feed(data string) []Key {
	parser := Parser{}

	var keys []Key

	for _, b := range []byte(data) {
		if key, complete := parser.Parse(b); complete {
			keys = append(keys, key)
		}
	}

	return keys
}

func special(value SpecialKey) Key {
	return Key{Type: Special, Value: value}
}

func char(value rune) Key {
	return Key{Type: Simple, Value: SimpleKey(value)}
}

func TestParserSingleKeys(t *testing.T) {
	tests := []struct {
		name string
		data string
		want Key
	}{
		{"letter", "a", char('a')},
		{"utf-8 two bytes", "ç", char('ç')},
		{"utf-8 four bytes", "😀", char('😀')},
		{"ctrl+a", "\x01", special(KeyCtrlA)},
		{"ctrl+c", "\x03", special(KeyCtrlC)},
		{"ctrl+f", "\x06", special(KeyCtrlF)},
		{"tab", "\t", special(KeyTab)},
		{"ctrl+k", "\x0b", special(KeyCtrlK)},
		{"enter", "\r", special(KeyEnter)},
		{"ctrl+q", "\x11", special(KeyCtrlQ)},
		{"ctrl+r", "\x12", special(KeyCtrlR)},
		{"ctrl+s", "\x13", special(KeyCtrlS)},
		{"ctrl+v", "\x16", special(KeyCtrlV)},
		{"ctrl+x", "\x18", special(KeyCtrlX)},
		{"ctrl+y", "\x19", special(KeyCtrlY)},
		{"ctrl+z", "\x1a", special(KeyCtrlZ)},
		{"backspace", "\x7f", special(KeyBackspace)},
		{"arrow up", "\x1b[A", special(KeyArrowUp)},
		{"arrow down", "\x1b[B", special(KeyArrowDown)},
		{"arrow right", "\x1b[C", special(KeyArrowRight)},
		{"arrow left", "\x1b[D", special(KeyArrowLeft)},
		{"shift+up", "\x1b[1;2A", special(KeyShiftArrowUp)},
		{"shift+down", "\x1b[1;2B", special(KeyShiftArrowDown)},
		{"shift+right", "\x1b[1;2C", special(KeyShiftArrowRight)},
		{"shift+left", "\x1b[1;2D", special(KeyShiftArrowLeft)},
		{"ctrl+right", "\x1b[1;5C", special(KeyCtrlRight)},
		{"ctrl+left", "\x1b[1;5D", special(KeyCtrlLeft)},
		{"shift+ctrl+right", "\x1b[1;6C", special(KeyShiftCtrlRight)},
		{"shift+ctrl+left", "\x1b[1;6D", special(KeyShiftCtrlLeft)},
		{"home csi", "\x1b[H", special(KeyHome)},
		{"end csi", "\x1b[F", special(KeyEnd)},
		{"home ss3", "\x1bOH", special(KeyHome)},
		{"end ss3", "\x1bOF", special(KeyEnd)},
		{"home tilde 1", "\x1b[1~", special(KeyHome)},
		{"home tilde 7", "\x1b[7~", special(KeyHome)},
		{"end tilde 4", "\x1b[4~", special(KeyEnd)},
		{"end tilde 8", "\x1b[8~", special(KeyEnd)},
		{"shift+home", "\x1b[1;2H", special(KeyShiftHome)},
		{"shift+end", "\x1b[1;2F", special(KeyShiftEnd)},
		{"delete", "\x1b[3~", special(KeyDelete)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := feed(tt.data)

			if !reflect.DeepEqual(got, []Key{tt.want}) {
				t.Errorf("feed(%q) = %v, want [%v]", tt.data, got, tt.want)
			}
		})
	}
}

func TestParserSequenceOfKeys(t *testing.T) {
	got := feed("a\x1b[Aç")
	want := []Key{char('a'), special(KeyArrowUp), char('ç')}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParserDropsUnknownSequence(t *testing.T) {
	got := feed("\x1b[99Za")
	want := []Key{char('a')}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
