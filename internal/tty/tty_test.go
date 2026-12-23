package tty

import (
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/screen"
)

func TestPrint(t *testing.T) {
	t.Parallel()
	bold := screen.Style{Bold: true, FG: screen.Color{Kind: screen.Palette, R: 2}, BG: screen.Color{Kind: screen.Exact, R: 1, G: 2, B: 3}}
	f := &screen.Frame{W: 3, H: 2, Rows: [][]screen.Cell{{{Text: "a", Style: bold}, {Text: "b", Style: bold}, {Text: " "}}, {{Text: "日"}, {}, {Text: "c"}}}}
	var b strings.Builder
	if err := Print(&b, f); err != nil {
		t.Fatal(err)
	}
	if want := "\x1b[0;1;38;5;2;48;2;1;2;3mab\x1b[0m \x1b[0m\r\n日c\x1b[0m\r\n"; b.String() != want {
		t.Errorf("got  %q\nwant %q", b.String(), want)
	}
}

// Invariant 5: even a cell that was filled wrongly cannot act on the terminal.
func TestInvariant5NothingFromACellActsOnTheTerminal(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	if err := Print(&b, &screen.Frame{W: 1, H: 1, Rows: [][]screen.Cell{{{Text: "\x1b]52;c;x\x07\u009b\x7f"}}}}); err != nil {
		t.Fatal(err)
	}
	if got := strings.ReplaceAll(b.String(), "\x1b[0m", ""); strings.ContainsAny(got, "\x1b\x07\u009b\x7f") {
		t.Errorf("a control code got through: %q", got)
	}
}
