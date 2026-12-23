package screen

import (
	"fmt"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func rgb(r, g, b uint8) Color { return Color{Exact, r, g, b} }

var (
	tileBG = rgb(42, 43, 60)
	hotBG  = rgb(49, 86, 140)
	calm   = rgb(137, 220, 235)
	bad    = rgb(243, 139, 168)
	green  = Color{Kind: Palette, R: 2}
	dim    = Style{Dim: true}
)

// fade runs from one colour of the name to the other.
func fade(t float64) Color {
	mix := func(a, b float64) uint8 { return uint8(a + (b-a)*t + 0.5) }
	return rgb(mix(137, 203), mix(220, 166), mix(235, 247))
}

type line struct {
	text string
	Style
}

// tile is a filled block, the unit everything that can be tapped is made of.
func (f *Frame) tile(x, y, w, h int, bg Color, lines []line, do Action) {
	first := max(0, (h-len(lines))/2)
	if len(lines) == 2 && h == 3 { // two lines cannot sit in the middle of three rows, so it gets half a row above and below
		for i := range w {
			f.put(x+i, y, "▄", Style{FG: bg})
			f.put(x+i, y+3, "▀", Style{FG: bg})
		}
		for i, l := range lines {
			f.fill(x, y+1+i, w, bg, l)
		}
		h = 4
	} else {
		for i := range h {
			var l line
			if i >= first && i-first < len(lines) {
				l = lines[i-first]
			}
			f.fill(x, y+i, w, bg, l)
		}
	}
	f.Taps = append(f.Taps, Tap{x, y, w, h, do})
}

func (f *Frame) fill(x, y, w int, bg Color, l line) {
	for i := range w {
		f.put(x+i, y, " ", Style{BG: bg})
	}
	l.BG = bg
	f.put(x+1, y, clip(l.text, w-2), l.Style)
}

// row is a part of Home that is drawn whole or not at all.
type row struct {
	h       int
	heading bool // never shown without what it heads
	draw    func(f *Frame, y int)
}

// Home shows who needs the user first, and then what the others do.
func Home(p core.Picture, w, h int) *Frame {
	f := blank(w, h)
	var waiting, others []core.Session
	for _, s := range p.Sessions.Value {
		if s.Waiting() {
			waiting = append(waiting, s)
		} else {
			others = append(others, s)
		}
	}
	top := f.header(summary(p, len(waiting)))
	bar := 3
	if h < 18 {
		bar = 1
	} else if w < 70 {
		bar = 4
	}
	end := h - bar - 1
	rows := append(waitingRows(p, waiting, w), sessionRows(p, others, w)...)
	y := top - 1
	for i, r := range rows {
		needs := r.h
		if r.heading && i+1 < len(rows) {
			needs += rows[i+1].h
		}
		if y+needs <= end {
			r.draw(f, y)
		}
		y += r.h
	}
	return f
}

func summary(p core.Picture, waiting int) string {
	switch {
	case !p.Sessions.Known():
		return "could not look yet"
	case waiting == 0:
		return "nothing waiting"
	}
	return fmt.Sprintf("%d waiting on you", waiting)
}

// header draws the name and the summary, and returns the first free row, counted from 1.
func (f *Frame) header(sum string) int {
	if f.W < 84 || f.H < 40 {
		x := f.put(1, 0, "LENS", Style{FG: fade(0), Bold: true})
		f.put(x+2, 0, clip(sum, f.W-9), Style{})
		return 3
	}
	for i, l := range []string{"█   █▀▀ █▄ █ █▀▀", "█   █▀▀ █ ▀█ ▀▀█", "▀▀▀ ▀▀▀ ▀  ▀ ▀▀▀"} {
		letters := []rune(l)
		for k, c := range letters {
			f.put(2+k, 1+i, string(c), Style{FG: fade(float64(k) / float64(len(letters)))})
		}
	}
	f.put(22, 1, "Now", Style{Bold: true})
	f.put(22, 2, clip(sum, f.W-24), dim)
	return 6
}

func heading(text string) row {
	return row{1, true, func(f *Frame, y int) { f.put(1, y, clip(text, f.W-3), dim) }}
}

func note(text string, c Color) row {
	return row{2, false, func(f *Frame, y int) { f.put(2, y, clip(text, f.W-4), Style{FG: c}) }}
}

type card struct {
	bg    Color
	lines []line
	do    Action
}

func cards(list []card, w int) (rows []row) {
	n := 1
	if w >= 84 {
		n = 2
	}
	room := w - 2 - (n - 1)
	for i := 0; i < len(list); i += n {
		tall := 3
		for _, c := range list[i:min(i+n, len(list))] {
			tall = max(tall, len(c.lines))
		}
		rows = append(rows, row{tall + 1, false, func(f *Frame, y int) {
			x := 1
			for k := range n {
				cw := room / n
				if k < room%n {
					cw++
				}
				if i+k < len(list) {
					c := list[i+k]
					f.tile(x, y, cw, tall, c.bg, c.lines, c.do)
				}
				x += cw + 1
			}
		}})
	}
	return rows
}

func waitingRows(p core.Picture, list []core.Session, w int) []row {
	rows := []row{heading("WAITING ON YOU")}
	if err := p.Sessions.Err; err != nil {
		text := "Could not read the sessions: " + err.Error()
		if p.Sessions.Known() {
			text = fmt.Sprintf("Could not read the sessions since %s: %v", p.Sessions.At.Format("15:04"), err)
		}
		rows = append(rows, note(text, bad))
	}
	if p.Panes != nil {
		rows = append(rows, note("The terminal did not answer: "+p.Panes.Error(), bad))
	}
	if len(list) == 0 && p.Sessions.Known() && p.Sessions.Err == nil {
		rows = append(rows, row{2, false, func(f *Frame, y int) {
			x := f.put(2, y, "✓", Style{FG: green})
			x = f.put(x, y, " Nothing. ", Style{})
			f.put(x, y, clip("Questions and prompts show up here.", f.W-4-x), dim)
		}})
	}
	var c []card
	for _, s := range list {
		l := []line{{"● " + s.Name + ": " + s.Want, Style{Bold: true}}, {s.Last, Style{}}, {agoText(p.Now, s.Since), Style{}}}
		if s.NoTyping != "" {
			l = append(l, line{"No answers: " + s.NoTyping, Style{}})
		}
		c = append(c, card{hotBG, l, Action{OpenSession, s.ID}})
	}
	return append(rows, cards(c, w)...)
}

func sessionRows(p core.Picture, list []core.Session, w int) []row {
	if len(list) == 0 {
		return nil
	}
	var c []card
	for _, s := range list {
		does, look, since := "finished", Style{Bold: true, Dim: true}, agoText(p.Now, s.Since)
		switch s.State {
		case core.Working:
			does, look, since = "working", Style{Bold: true, FG: calm}, "last prompt "+since
		case core.Unknown:
			does = "not known what it does"
		}
		c = append(c, card{tileBG, []line{{"● " + s.Name + ": " + does, look}, {s.Last, dim}, {since, Style{}}}, Action{OpenSession, s.ID}})
	}
	return append([]row{heading("SESSIONS")}, cards(c, w)...)
}

func agoText(now, then time.Time) string {
	m := int(now.Sub(then) / time.Minute)
	switch {
	case m < 1:
		return "just now"
	case m < 60:
		return fmt.Sprintf("%d min ago", m)
	case m < 1440:
		return fmt.Sprintf("%d h %d min ago", m/60, m%60)
	}
	return fmt.Sprintf("%d d ago", m/1440)
}
