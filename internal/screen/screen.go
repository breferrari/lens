// Package screen turns a picture and a size into cells and tap areas. It runs nothing, reads nothing and has no clock,
// so every screen can be tested without a terminal.
package screen

import (
	"bytes"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// The looks are those of a document, so that its text can be drawn as it is.
type (
	Color     = core.Color
	ColorKind = core.ColorKind
	Style     = core.Style
	Image     = core.Image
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
	Ref     core.Ref  // for OpenRef
	Page    int       // for OpenEarlier
	Prompt  string    // for Choose and Confirm: which question it was meant for, or "" for a message
	Answer  string    // and the key of the answer, or the words of the message
	Edit    core.Edit // for Choose, Write and Confirm, if they are about a task and not a session
	Version string    // for what is about an update
}

// ActionKind names an action.
type ActionKind string

// OpenSession shows one session.
const OpenSession ActionKind = "open session"

// What a session can be told. Only Confirm and TypeOnly type something.
const (
	Choose   ActionKind = "choose"
	Confirm  ActionKind = "confirm"
	TypeOnly ActionKind = "type it without sending"
	GoToPane ActionKind = "go to its pane"
	Write    ActionKind = "write to it" // opens the field
)

// What the tile of a newer release does: the first tap says what is going to happen, and the second one does it. After the
// restart Home says that Lens was updated, until the user reads what is new or puts that away.
const (
	ChooseUpdate  ActionKind = "choose the update"
	InstallUpdate ActionKind = "install the update"
	ReadNews      ActionKind = "read what the update brought"
	HideNews      ActionKind = "put the update away"
)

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

	Pictures []Placed

	Scroll   int  // where it really is, inside what there is
	Page     int  // rows that a page down moves
	Back     int  // and a page up
	Step     int  // rows that a key moves
	Up, Down bool // whether there is more
	Above    int  // rows of the page of a task before its text

	taken int      // rows of the page that the foot needs
	note  []string // what stands above the bar, in rows
	top   int      // the first row that scrolls
	end   int      // the row after the last one of a page that shows all it has, or 0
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
	f := &Frame{W: w, H: h, Step: 1, top: bodyTop, Rows: make([][]Cell, h)}
	all := make([]Cell, w*h)
	for y := range f.Rows {
		f.Rows[y] = all[y*w : (y+1)*w : (y+1)*w]
	}
	if len(all) > 0 {
		all[0].Text = " "
		for n := 1; n < len(all); n *= 2 {
			copy(all[n:], all[:n])
		}
	}
	return f
}

// String is the text of a frame, without its looks.
func (f *Frame) String() string {
	b := make([]byte, 0, 2*f.W*f.H)
	for _, r := range f.Rows {
		from := len(b)
		for i := range r {
			b = append(b, r[i].Text...)
		}
		b = append(b[:from+len(bytes.TrimRight(b[from:], " "))], '\n')
	}
	return string(b)
}

// put writes a text and returns the column after it. What does not fit is left out.
func (f *Frame) put(x, y int, s string, st Style) int {
	if simple(s) {
		if y >= 0 && y < f.H {
			r := f.Rows[y][:f.W]
			for i := max(0, -x); i < len(s) && x+i < len(r); i++ {
				r[x+i] = Cell{s[i : i+1], st}
			}
		}
		return x + len(s)
	}
	for p, w := range parts(s) {
		if y >= 0 && y < f.H && x >= 0 && x+w <= f.W {
			switch {
			case w > 0:
				f.Rows[y][x] = Cell{p, st}
				if w == 2 {
					f.Rows[y][x+1] = Cell{"", st}
				}
			case x > 0:
				f.Rows[y][x-1].Text += p
			}
		}
		x += w
	}
	return x
}

func oneLine(s string) string { return strings.ReplaceAll(core.Readable(s), "\n", " ") }

// clip makes a text one line that is at most w wide.
func clip(s string, w int) string {
	s = oneLine(s)
	if Width(s) <= w {
		return s
	}
	if w < 1 {
		return ""
	}
	if simple(s) {
		return s[:w-1] + "…"
	}
	n, end := 0, 0
	for p, c := range parts(s) {
		if n += c; n > w-1 {
			break
		}
		end += len(p)
	}
	return s[:end] + "…"
}
