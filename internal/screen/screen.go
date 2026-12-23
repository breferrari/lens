// Package screen turns a picture and a size into cells and tap areas. It runs nothing, reads nothing and has no clock,
// so every screen can be tested without a terminal.
package screen

import (
	"strings"
	"unicode"

	"github.com/breferrari/lens/internal/core"
)

// The looks are those of a document, so that its text can be drawn as it is.
type (
	Color     = core.Color
	ColorKind = core.ColorKind
	Style     = core.Style
)

const (
	Default = core.Default
	Palette = core.Palette
	Exact   = core.Exact
)

// Cell is one place on the screen. A wide character fills one cell and leaves the next one empty.
type Cell struct {
	Text string
	Style
}

// Action is what a tap does, as data: a test can read it, and a tap on an old frame can be refused.
type Action struct {
	Kind    ActionKind
	Session string
	Ref     core.Ref // for OpenRef
	Page    int      // for OpenEarlier
}

// ActionKind names an action.
type ActionKind string

// OpenSession shows one session.
const OpenSession ActionKind = "open session"

// Tap is an area that does something.
type Tap struct {
	X, Y, W, H int // from 0
	Do         Action
	Bar        bool // in the bar, which stays where it is when the rest moves
	Text       bool // a name in a text: a tap beside it counts too. Without an action it only keeps others away
}

// Frame is one finished screen.
type Frame struct {
	W, H int
	Rows [][]Cell
	Taps []Tap

	Scroll   int  // where it really is, inside what there is
	Page     int  // rows that a page moves
	Step     int  // rows that a key moves
	Up, Down bool // whether there is more
}

// At is what a tap there would do, or nil.
func (f *Frame) At(x, y int) *Tap {
	for i := len(f.Taps) - 1; i >= 0; i-- {
		if t := &f.Taps[i]; !t.Text && x >= t.X && x < t.X+t.W && y >= t.Y && y < t.Y+t.H {
			return t
		}
	}
	return f.name(x, y)
}

func blank(w, h int) *Frame {
	f := &Frame{W: w, H: h, Step: 1, Rows: make([][]Cell, h)}
	for y := range f.Rows {
		f.Rows[y] = make([]Cell, w)
		for x := range f.Rows[y] {
			f.Rows[y][x].Text = " "
		}
	}
	return f
}

// String is the text of a frame, without its looks.
func (f *Frame) String() string {
	var b strings.Builder
	for _, r := range f.Rows {
		var l strings.Builder
		for _, c := range r {
			l.WriteString(c.Text)
		}
		b.WriteString(strings.TrimRight(l.String(), " ") + "\n")
	}
	return b.String()
}

// put writes a text and returns the column after it. What does not fit is left out.
func (f *Frame) put(x, y int, s string, st Style) int {
	for _, r := range s {
		w := runeWidth(r)
		if y >= 0 && y < f.H && x >= 0 && x+w <= f.W {
			switch {
			case w > 0:
				f.Rows[y][x] = Cell{string(r), st}
				if w == 2 {
					f.Rows[y][x+1] = Cell{"", st}
				}
			case x > 0:
				f.Rows[y][x-1].Text += string(r)
			}
		}
		x += w
	}
	return x
}

var wide = &unicode.RangeTable{
	R16: []unicode.Range16{{Lo: 0x1100, Hi: 0x115f, Stride: 1}, {Lo: 0x2e80, Hi: 0xa4cf, Stride: 1}, {Lo: 0xac00, Hi: 0xd7a3, Stride: 1}, {Lo: 0xf900, Hi: 0xfaff, Stride: 1}, {Lo: 0xff00, Hi: 0xff60, Stride: 1}},
	R32: []unicode.Range32{{Lo: 0x1f004, Hi: 0x1f004, Stride: 1}, {Lo: 0x1f0cf, Hi: 0x1f0cf, Stride: 1}, {Lo: 0x1f18e, Hi: 0x1f18e, Stride: 1}, {Lo: 0x1f191, Hi: 0x1f19a, Stride: 1}, {Lo: 0x1f300, Hi: 0x1faff, Stride: 1}, {Lo: 0x20000, Hi: 0x3fffd, Stride: 1}},
}

func runeWidth(r rune) int {
	switch {
	case r < 0x300: // most letters, and a long text asks about every one of them
		return 1
	case unicode.Is(unicode.M, r), r == 0x200b, r == 0x200c, r == 0x200d:
		return 0
	case unicode.Is(wide, r):
		return 2
	}
	return 1
}

// Width is how many columns a text takes.
func Width(s string) (n int) {
	for _, r := range s {
		n += runeWidth(r)
	}
	return n
}

func oneLine(s string) string { return strings.ReplaceAll(core.Readable(s), "\n", " ") }

// clip makes a text one line that is at most w wide.
func clip(s string, w int) string {
	s = oneLine(s)
	if Width(s) <= w {
		return s
	}
	n, end := 0, 0
	for i, r := range s {
		if n += runeWidth(r); n > w-1 {
			break
		}
		end = i + len(string(r))
	}
	if w < 1 {
		return ""
	}
	return s[:end] + "…"
}
