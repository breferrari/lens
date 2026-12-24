package tty

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty/ttytest"
)

func frame(rows ...[]screen.Cell) *screen.Frame {
	return &screen.Frame{W: len(rows[0]), H: len(rows), Rows: rows}
}

func cells(s string) (out []screen.Cell) {
	for _, r := range s {
		if out = append(out, screen.Cell{Text: string(r)}); r > 0x1100 {
			out = append(out, screen.Cell{})
		}
	}
	return out
}

func TestOnlyChangedCellsAreWritten(t *testing.T) {
	t.Parallel()
	bold := screen.Style{Bold: true, FG: screen.Color{Kind: screen.Palette, R: 2}, BG: screen.Color{Kind: screen.Exact, R: 1, G: 2, B: 3}}
	loud := cells("abc")
	loud[1].Style = bold
	for name, c := range map[string]struct {
		old, new *screen.Frame
		want     string
	}{
		"the first frame":         {nil, frame(cells("ab"), cells("cd")), "\x1b[0m\x1b[2J\x1b[1;1Hab\x1b[2;1Hcd"},
		"another size":            {frame(cells("ab")), frame(cells("abc")), "\x1b[0m\x1b[2J\x1b[1;1Habc"},
		"nothing":                 {frame(cells("ab")), frame(cells("ab")), ""},
		"two places in a row":     {frame(cells("abcde")), frame(cells("aXcdY")), "\x1b[1;2HX\x1b[1;5HY"},
		"only the looks":          {frame(cells("abc")), frame(loud), "\x1b[1;2H\x1b[0;1;38;5;2;48;2;1;2;3mb\x1b[0m"},
		"wide becomes narrow":     {frame(cells("日c")), frame(cells("abc")), "\x1b[1;1Hab"},
		"narrow becomes wide":     {frame(cells("abc")), frame(cells("日c")), "\x1b[1;1H日"},
		"behind a wide character": {frame(cells("日c")), frame(cells("日d")), "\x1b[1;3Hd"},
		"after a wide character":  {frame(cells("abcd")), frame(cells("日xy")), "\x1b[1;1H日\x1b[1;3Hxy"}, // the terminal may think it is narrow
		"after a joined one":      {frame(cells("abc")), frame([]screen.Cell{{Text: "⚠\ufe0f"}, {}, {Text: "x"}}), "\x1b[1;1H⚠\ufe0f\x1b[1;3Hx"},
		"after an accent":         {frame(cells("abc")), frame([]screen.Cell{{Text: "e\u0301"}, {Text: "x"}, {Text: "y"}}), "\x1b[1;1He\u0301\x1b[1;2Hxy"},
	} {
		if got := changes(c.old, c.new); got != c.want {
			t.Errorf("%s: got  %q\nwant %q", name, got, c.want)
		}
	}
}

// Invariant 5: even a cell that was filled wrongly cannot act on the terminal.
func TestInvariant5NothingFromACellActsOnTheTerminal(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	if err := Print(&b, frame([]screen.Cell{{Text: "\x1b]52;c;x\x07\u009b\x7f"}})); err != nil {
		t.Fatal(err)
	}
	got := strings.TrimPrefix(b.String(), "\x1b[0m\x1b[2J\x1b[1;1H")
	if strings.ContainsAny(got, "\x1b\x07\u009b\x7f") {
		t.Errorf("a control code got through: %q", got)
	}
}

func TestKeysAndTaps(t *testing.T) {
	t.Parallel()
	k := func(names ...string) (out []Event) {
		for _, n := range names {
			out = append(out, Event{Name: n})
		}
		return out
	}
	for in, want := range map[string][]Event{
		"hé1":                      k("h", "é", "1"),
		"\r\x7f\x03 ":              k("enter", "backspace", "ctrl-c", "space"),
		"\x1b[A\x1b[B\x1b[C\x1b[D": k("up", "down", "right", "left"),
		"\x1b[5~\x1b[6~":           k("page up", "page down"),
		"\x1b[<0;5;7M\x1b[<32;5;9M\x1b[<0;5;9m": {
			{Kind: Press, X: 4, Y: 6}, {Kind: Drag, X: 4, Y: 8}, {Kind: Release, X: 4, Y: 8}},
		"\x1b[<64;1;1M\x1b[<65;1;1M":                                 {{Kind: Wheel, By: -3}, {Kind: Wheel, By: 3}},
		"\x1b[<2;5;7M\x1b[<2;5;7m\x1b[<9;9M":                         nil, // the other buttons, and a broken code
		"\x1b[99;9X\x1b\x1bq\x01\xff":                                k("q"),
		"\x1b[200~1\r\x1b[Aq\x1b[201~h":                              append([]Event{{Kind: Paste, Name: "1\r\x1b[Aq"}}, k("h")...), // pasted text presses nothing
		"\x1b[200~" + strings.Repeat("a", mostText+1) + "\x1b[201~h": append([]Event{{Kind: Paste}}, k("h")...),
		"\x1b[<0;5\x1b[A":                                            k("up"),
		"\x1b[" + strings.Repeat("1", 200):                           nil,
	} {
		var whole parser
		if got := whole.feed([]byte(in)); !reflect.DeepEqual(got, want) {
			t.Errorf("%q gave %+v, want %+v", in, got, want)
		}
		var p parser
		var got []Event
		for _, b := range []byte(in) {
			got = append(got, p.feed([]byte{b})...)
		}
		if len(in) < 100 && !reflect.DeepEqual(got, want) {
			t.Errorf("%q, byte by byte, gave %+v, want %+v", in, got, want)
		}
		if len(p.rest) > 100 {
			t.Errorf("%q keeps %d bytes", in, len(p.rest))
		}
	}
}

func TestThePaneIsTakenAndGivenBack(t *testing.T) {
	t.Parallel()
	outside, inside := ttytest.New(t)
	before := ttytest.Settings(t, inside)
	term, err := Open(inside, inside)
	if err != nil {
		t.Fatal(err)
	}
	if now := ttytest.Settings(t, inside); now.Lflag&(syscall.ECHO|syscall.ICANON|syscall.ISIG) != 0 {
		t.Error("keys are still shown, or wait for Enter")
	}
	if w, h, err := term.Size(); w != 50 || h != 40 || err != nil {
		t.Errorf("got %d×%d, %v", w, h, err)
	}

	got := make(chan Event)
	ended := make(chan error, 1)
	ctx, stop := context.WithCancel(t.Context())
	go func() { ended <- term.Read(ctx, func(e Event) { got <- e }) }()
	if _, err := outside.WriteString("\x03\x1b[<0;2;3M"); err != nil {
		t.Fatal(err)
	}
	if e := <-got; e.Name != "ctrl-c" {
		t.Errorf("got %+v", e)
	}
	if e := <-got; e != (Event{Kind: Press, X: 1, Y: 2}) {
		t.Errorf("got %+v", e)
	}
	stop()
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Errorf("the reader ended with %v", err)
	}

	for range 2 {
		if err := term.Close(); err != nil {
			t.Error(err)
		}
	}
	if after := ttytest.Settings(t, inside); after != before {
		t.Errorf("the settings are now %+v, want %+v", after, before)
	}
	b := make([]byte, 4096)
	n, err := outside.Read(b)
	if text := string(b[:n]); err != nil || !strings.HasPrefix(text, enter) || !strings.HasSuffix(text, leave) {
		t.Errorf("the pane got %q, %v", text, err)
	}
}

func TestReadEndsWhenThePaneIsGone(t *testing.T) {
	t.Parallel()
	outside, inside := ttytest.New(t)
	term, err := Open(inside, inside)
	if err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() { ended <- term.Read(t.Context(), func(Event) {}) }()
	if err := outside.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-ended; !errors.Is(err, io.EOF) {
		t.Errorf("got %v", err)
	}
	_ = term.Close() // there is nothing left to give back
}

func TestOpenNeedsATerminal(t *testing.T) {
	t.Parallel()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = r.Close(), w.Close() }()
	if _, err := Open(r, w); err == nil || !strings.Contains(err.Error(), "needs a terminal") {
		t.Errorf("got %v", err)
	}
}

func TestEveryLookIsWritten(t *testing.T) {
	t.Parallel()
	f := &screen.Frame{W: 1, H: 1, Rows: [][]screen.Cell{{{Text: "a", Bold: true, Dim: true, Italic: true, Underline: true}}}}
	var b strings.Builder
	if err := Print(&b, f); err != nil || !strings.Contains(b.String(), "\x1b[0;1;2;3;4ma") {
		t.Errorf("got %q, %v", b.String(), err)
	}
}

// The codes of the kitty protocol: q=2 asks the terminal not to answer, C=1 not to move the cursor.
const gone = "\x1b_Ga=d,d=A,q=2\x1b\\"

func TestPicturesComeAndGo(t *testing.T) {
	t.Parallel()
	outside, inside := ttytest.New(t)
	term, err := Open(inside, inside)
	if err != nil {
		t.Fatal(err)
	}
	seen := make(chan string, 100)
	go func() {
		defer close(seen)
		b := make([]byte, 1<<16)
		for {
			n, err := outside.Read(b)
			if err != nil {
				return // the test is over
			}
			seen <- string(b[:n])
		}
	}()
	next := func() (text string) { // up to the end of one drawing
		for !strings.HasSuffix(text, "\x1b[?2026l") && !strings.HasSuffix(text, enter) && !strings.HasSuffix(text, leave) {
			text += <-seen
		}
		return text
	}
	next()

	a, b := &core.Image{PNG: []byte("abc")}, &core.Image{PNG: bytes.Repeat([]byte("x"), 3073)}
	with := func(text string, p ...screen.Placed) *screen.Frame {
		f := frame(cells(text))
		f.Pictures = p
		return f
	}
	showsA := func(id, place int) string {
		return fmt.Sprintf("\x1b[3;2H\x1b_Ga=T,f=100,q=2,C=1,c=4,r=5,i=%d,p=%d,m=0;YWJj\x1b\\", id, place)
	}
	frees := func(id int) string { return fmt.Sprintf("\x1b_Ga=d,d=I,i=%d,q=2\x1b\\", id) }
	long := base64.StdEncoding.EncodeToString(b.PNG)
	showsB := func(id int) string {
		return fmt.Sprintf("\x1b[1;1H\x1b_Ga=T,f=100,q=2,C=1,c=1,r=1,i=%d,p=1,m=1;", id) + long[:4096] + "\x1b\\\x1b_Gm=0;" + long[4096:] + "\x1b\\"
	}
	atA, atB := screen.Placed{X: 1, Y: 2, W: 4, H: 5, Image: a}, screen.Placed{W: 1, H: 1, Image: b}
	icon := screen.Placed{W: 2, H: 1, Image: &core.Image{PNG: []byte("i")}, Stays: true}
	moved := icon
	moved.X = 1
	for _, c := range []struct {
		name  string
		frame *screen.Frame
		want  string // or "" for nothing at all
	}{
		{"it opens", with("ab", atA), "\x1b[0m\x1b[2J\x1b[1;1Hab" + showsA(1, 6)},
		{"only a letter changes", with("ac", atA), "\x1b[1;2Hc"},
		{"nothing changes", with("ac", atA), ""},
		{"another one beside it", with("ac", atA, atB), showsB(2)},
		{"it leaves", with("ad"), frees(1) + frees(2) + "\x1b[1;2Hd"},
		{"there is none any more", with("ae"), "\x1b[1;2He"},
		{"it comes back", with("ae", atA), showsA(3, 6)},
		{"another size", with("aef", atA), gone + "\x1b[0m\x1b[2J\x1b[1;1Haef" + showsA(4, 8)},
		{"after a new size of the pane", nil, gone + "\x1b[0m\x1b[2J\x1b[1;1Haef" + showsA(5, 8)},
		{"nor then", with("aef"), frees(5)},
		{"an icon", with("aef", icon), "\x1b[1;1H\x1b_Ga=T,f=100,q=2,C=1,c=2,r=1,i=6,p=1,m=0;aQ==\x1b\\"},
		{"it moves", with("aef", moved), "\x1b_Ga=d,d=i,i=6,p=1,q=2\x1b\\\x1b[1;2H\x1b_Ga=p,q=2,C=1,c=2,r=1,i=6,p=2\x1b\\"},
		{"it goes, and is kept", with("aef"), "\x1b_Ga=d,d=i,i=6,p=2,q=2\x1b\\"},
		{"so it is not sent again", with("aef", icon), "\x1b[1;1H\x1b_Ga=p,q=2,C=1,c=2,r=1,i=6,p=1\x1b\\"},
		{"only what is around it changes", with("aeg", icon), "\x1b[1;3Hg"},
		{"it goes again", with("aef"), "\x1b_Ga=d,d=i,i=6,p=1,q=2\x1b\\\x1b[1;3Hf"},
		{"to be there at the end", with("aef", atB), showsB(7)},
	} {
		f := c.frame
		if f == nil {
			term.Forget()
			f = with("aef", atA)
		}
		if err := term.Draw(f); err != nil {
			t.Fatal(err)
		}
		if c.want == "" {
			continue // the next one shows that nothing came
		}
		if got := next(); got != "\x1b[?2026h"+c.want+"\x1b[?2026l" {
			t.Errorf("%s: got  %.300q\nwant %.300q", c.name, got, c.want)
		}
	}
	if err := term.Close(); err != nil {
		t.Error(err)
	}
	if got := next(); got != leave || !strings.HasPrefix(leave, gone) {
		t.Errorf("at the end it writes %q", got)
	}
}

func TestTheSizeOfACell(t *testing.T) {
	t.Parallel()
	_, inside := ttytest.New(t)
	term := &Terminal{out: inside}
	if w, h := term.Cell(); w != 0 || h != 0 {
		t.Errorf("a terminal that does not say: got %d×%d", w, h)
	}
	ttytest.ResizePixels(t, inside, 50, 40, 455, 720)
	if w, h := term.Cell(); w != 9 || h != 18 {
		t.Errorf("got %d×%d, want 9×18", w, h)
	}
}
