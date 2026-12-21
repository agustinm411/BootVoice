package keys

import (
	"reflect"
	"testing"
)

func TestFeed(t *testing.T) {
	var p Parser
	got := p.Feed([]byte("\x1b[A\x1b[B\r\x1b[5~\x1b[6~\x1b[[Ahñ+\x1b[2~"))
	want := []Key{{Code: Up}, {Code: Down}, {Code: Enter}, {Code: PgUp}, {Code: PgDn}, {Code: F1},
		{Code: Rune, Rune: 'h'}, {Code: Rune, Rune: 'ñ'}, {Code: Rune, Rune: '+'}, {Code: Unknown}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
	if p.Pending() {
		t.Fatal("quedó pendiente")
	}
}

func TestLoneEscNeedsTimeout(t *testing.T) {
	var p Parser
	if got := p.Feed([]byte{0x1b}); len(got) != 0 || !p.Pending() {
		t.Fatalf("%v", got)
	}
	if got := p.Timeout(); !reflect.DeepEqual(got, []Key{{Code: Esc}}) {
		t.Fatalf("%v", got)
	}
}

func TestSplitSequence(t *testing.T) {
	var p Parser
	if got := p.Feed([]byte("\x1b[")); len(got) != 0 {
		t.Fatalf("%v", got)
	}
	if got := p.Feed([]byte("B")); !reflect.DeepEqual(got, []Key{{Code: Down}}) {
		t.Fatalf("%v", got)
	}
	// UTF-8 partido
	if got := p.Feed([]byte{0xc3}); len(got) != 0 {
		t.Fatalf("%v", got)
	}
	if got := p.Feed([]byte{0xb1}); !reflect.DeepEqual(got, []Key{{Code: Rune, Rune: 'ñ'}}) {
		t.Fatalf("%v", got)
	}
}

func TestEscThenLetter(t *testing.T) {
	var p Parser
	if got := p.Feed([]byte("\x1bx")); !reflect.DeepEqual(got, []Key{{Code: Esc}, {Code: Rune, Rune: 'x'}}) {
		t.Fatalf("%v", got)
	}
}

func TestArrowsAndBackspace(t *testing.T) {
	var p Parser
	got := p.Feed([]byte("\x1b[D\x1bOC\x7f\x08"))
	want := []Key{{Code: Left}, {Code: Right}, {Code: Backspace}, {Code: Backspace}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

// F2 en la consola de Linux, en xterm y en VT220.
func TestF2(t *testing.T) {
	var p Parser
	got := p.Feed([]byte("\x1b[[B\x1bOQ\x1b[12~"))
	want := []Key{{Code: F2}, {Code: F2}, {Code: F2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}
