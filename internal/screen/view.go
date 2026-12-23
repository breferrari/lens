package screen

import (
	"fmt"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// View is all that decides what is drawn.
type View struct {
	Picture core.Picture
	Can     core.Abilities
	Session string // the session whose page is open; "" is Home
	Scroll  int    // rows
	Back    bool   // whether there is something to go back to
	Next    bool
	Follow  bool
	Note    string // one line above the bar
}

// The actions of the bar and of Home. What a tile of its own does is beside OpenSession.
const (
	GoBack       ActionKind = "back"
	GoNext       ActionKind = "next"
	GoHome       ActionKind = "home"
	PageUp       ActionKind = "page up"
	PageDown     ActionKind = "page down"
	FillWindow   ActionKind = "fill the window"
	ToggleFollow ActionKind = "follow"
	Quit         ActionKind = "quit"
)

// Draw draws what is open, with the bar below it.
func Draw(v View, w, h int) *Frame {
	f := blank(w, h)
	if v.Session == "" {
		f.home(v)
	} else {
		f.session(v)
	}
	f.bar(v)
	return f
}

func barHeight(w, h int) int {
	switch {
	case h < 18:
		return 1
	case w < 70:
		return 4
	}
	return 3
}

// scrolled keeps the scroll inside what there is, and says where one can still go.
func (f *Frame) scrolled(to, rows, room, page int) int {
	last := max(0, rows-room)
	f.Scroll, f.Page = max(0, min(to, last)), max(1, page)
	f.Up, f.Down = f.Scroll > 0, f.Scroll < last
	return f.Scroll
}

type button struct {
	icon, name string
	do         Action
	on, hot    bool
}

// bar holds a button for every key, big enough for a thumb.
func (f *Frame) bar(v View) {
	h := barHeight(f.W, f.H)
	y, narrow := f.H-h, f.W < 70
	f.put(1, y-1, clip(v.Note, f.W-2), Style{FG: Color{Kind: Palette, R: 3}})

	home := button{"⌂", "Home", Action{Kind: GoHome}, v.Session != "", false}
	n := 0
	for _, s := range v.Picture.Sessions.Value {
		if s.Waiting() {
			n++
		}
	}
	if home.on && n > 0 {
		home.hot = true
		if narrow {
			home.icon = fmt.Sprintf("⌂ %d", n)
		} else {
			home.name = fmt.Sprintf("Home %d", n)
		}
	}
	list := []button{
		{"‹", "Back", Action{Kind: GoBack}, v.Back, false},
		{"›", "Next", Action{Kind: GoNext}, v.Next, false},
		home,
		{"▲", "Up", Action{Kind: PageUp}, f.Up, false},
		{"▼", "Down", Action{Kind: PageDown}, f.Down, false},
		{"⤢", "Full", Action{Kind: FillWindow}, v.Can.Why(core.Zoom) == "", false},
		{"○", "Follow", Action{Kind: ToggleFollow}, v.Can.Why(core.Follow) == "", v.Follow},
	}
	if v.Follow {
		list[6].icon = "●"
	}
	var lengths []int
	for _, b := range list {
		lengths = append(lengths, len(b.name))
	}
	for i, at := range spread(len(list), f.W, lengths) {
		b := list[i]
		bg, icon, name := offBG, Style{Dim: true}, Style{Dim: true}
		if b.on {
			bg, icon, name = keyBG, Style{Bold: true}, Style{}
			if b.hot {
				bg = hotBG
			}
		}
		lines := []line{{b.icon + " " + b.name, icon}}
		if h == 4 {
			lines = []line{{b.icon, icon}, {b.name, name}}
		}
		f.block(at.x, y, at.w, h, bg, lines, true)
		// A missing ability still answers a tap, with the reason. The others have nothing to say.
		if b.on || b.do.Kind == FillWindow || b.do.Kind == ToggleFollow {
			f.Taps = append(f.Taps, Tap{at.x, y, at.w, h, b.do, true})
		}
	}
}

type span struct{ x, w int }

// spread gives n columns from margin to margin. Spare columns go to the longest names.
func spread(n, w int, lengths []int) []span {
	room := max(0, w-2-(n-1))
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return lengths[b] - lengths[a] })
	out := make([]span, n)
	for i, k := range order {
		out[k].w = room / n
		if i < room%n {
			out[k].w++
		}
	}
	x := 1
	for i := range out {
		out[i].x = x
		x += out[i].w + 1
	}
	return out
}

// session is the page of one session: what it last said.
func (f *Frame) session(v View) {
	title, sub, text := "This session has ended", "", ""
	for _, s := range v.Picture.Sessions.Value {
		if s.ID != v.Session {
			continue
		}
		title, sub, text = s.Name, does(s), s.Last
		if text == "" {
			text = "It has not said anything yet."
		}
		if s.NoTyping != "" {
			text += "\n\nNo answers: " + s.NoTyping
		}
	}
	if err := v.Picture.Sessions.Err; err != nil {
		sub = "Could not read the sessions: " + err.Error()
	}
	f.put(1, 0, clip(title, f.W-2), Style{Bold: true})
	f.put(1, 1, clip(sub, f.W-2), dim)
	f.put(0, 2, strings.Repeat("─", f.W), dim)
	const top = 3
	room := max(0, f.H-barHeight(f.W, f.H)-1-top)
	lines := wrap(core.Clean(text), min(f.W-3, 110))
	from := f.scrolled(v.Scroll, len(lines), room, room-2)
	for i := 0; i < room && from+i < len(lines); i++ {
		f.put(2, top+i, lines[from+i], Style{})
	}
}

func does(s core.Session) string {
	switch {
	case s.Waiting():
		return s.Want
	case s.State == core.Working:
		return "working"
	case s.State == core.Unknown:
		return "not known what it does"
	}
	return "finished"
}

// wrap breaks a text into lines of at most w columns, between words where it can.
func wrap(s string, w int) (out []string) {
	if w < 1 {
		return nil
	}
	for l := range strings.SplitSeq(s, "\n") {
		now, n := "", 0
		for _, word := range strings.SplitAfter(l, " ") {
			if n > 0 && n+Width(strings.TrimRight(word, " ")) > w {
				out, now, n = append(out, strings.TrimRight(now, " ")), "", 0
			}
			for _, r := range word {
				if n+runeWidth(r) > w {
					if r == ' ' {
						continue
					}
					out, now, n = append(out, now), "", 0
				}
				now += string(r)
				n += runeWidth(r)
			}
		}
		out = append(out, strings.TrimRight(now, " "))
	}
	return out
}
