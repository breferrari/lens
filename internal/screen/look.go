package screen

import (
	"cmp"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/progress"
	"charm.land/lipgloss/v2"
)

// The look of Lens is that of the prototype on the branch prototype/look. The library makes the outlines, the colours in
// between and the bars. What comes from outside is written with put, so its width is counted as everywhere, and nothing
// in it can act.
var (
	ink    = rgb(30, 30, 46) // on a bright fill
	textFG = rgb(205, 214, 244)
	quiet  = rgb(127, 132, 156)
	softer = rgb(147, 153, 178)
	offFG  = rgb(108, 112, 134)
	rules  = rgb(69, 71, 90) // rules and quiet outlines
	lilac  = rgb(203, 166, 247)
	blue   = rgb(137, 180, 250)
	chipBG = rgb(42, 43, 60)
	behind = rgb(59, 61, 82) // everything, while a dialog is open

	normal = Style{FG: textFG}
	soft   = Style{FG: quiet}
	strong = Style{FG: textFG, Bold: true}
)

func lip(c Color) color.Color { return color.RGBA{c.R, c.G, c.B, 255} }

func unlip(c color.Color) Color {
	r, g, b, _ := c.RGBA()
	return rgb(uint8(r>>8), uint8(g>>8), uint8(b>>8))
}

func darker(c Color, by float64) Color { return unlip(lipgloss.Darken(lip(c), by)) }

func mix(a, b Color, t float64) Color {
	return unlip(lipgloss.Blend1D(21, lip(a), lip(b))[int(max(0, min(1, t))*20)])
}

// Beats is how many frames of motion there are in a second. A View counts them, so a frame is always drawn the same way.
const Beats = 30

// ToastBeats is how long a toast is seen.
const ToastBeats = 3 * Beats

// pulse goes from 0 to 1 and back, once in two seconds.
func pulse(beat int) float64 { return (math.Sin(float64(beat)/Beats*math.Pi) + 1) / 2 }

// flow is the colours of the name as a ring, so that they can travel.
var flow = lipgloss.Blend1D(48, lip(calm), lip(lilac), lip(calm))

func shade(i, n, beat int) Color {
	k := int(math.Floor(float64(i)/float64(n)*24-float64(beat)*0.4)) % len(flow)
	if k < 0 {
		k += len(flow)
	}
	return unlip(flow[k])
}

// away is how far a card is from its place after Home was opened. Each one starts a little after the one before it.
func (v View) away(card int) int {
	if v.Entered == 0 {
		return 0
	}
	t := max(0, float64(v.Beat-v.Entered-min(card, 15)*2)/8)
	if t >= 1 {
		return 0
	}
	return int((1 - t) * (1 - t) * 10)
}

// stamp puts what the library made into the cells. It knows the codes that the library writes, and drops others.
func (f *Frame) stamp(x, y int, s string) {
	for i, l := range strings.Split(s, "\n") {
		at, st := x, Style{}
		for l != "" {
			if strings.HasPrefix(l, "\x1b[") {
				if end := strings.IndexByte(l, 'm'); end > 0 {
					st, l = styled(st, l[2:end]), l[end+1:]
					continue
				}
			}
			end := strings.IndexByte(l[1:], 0x1b) + 1
			if end < 1 {
				end = len(l)
			}
			at, l = f.put(at, y+i, strings.TrimPrefix(l[:end], "\x1b"), st), l[end:]
		}
	}
}

func styled(st Style, codes string) Style {
	var n []uint8
	for c := range strings.SplitSeq(codes, ";") {
		v, _ := strconv.ParseUint(cmp.Or(c, "0"), 10, 8)
		n = append(n, uint8(v))
	}
	for i := 0; i < len(n); i++ {
		switch {
		case n[i] == 0:
			st = Style{}
		case n[i] == 1:
			st.Bold = true
		case (n[i] == 38 || n[i] == 48) && i+4 < len(n):
			c := rgb(n[i+2], n[i+3], n[i+4])
			if n[i] == 38 {
				st.FG = c
			} else {
				st.BG = c
			}
			i += 4
		}
	}
	return st
}

// bit is a piece of text with one look.
type bit struct {
	text string
	Style
}

// pill is a small button inside a card. The whole card can be tapped.
func pill(text string, fg, bg Color) bit {
	return bit{" " + text + " ", Style{FG: fg, BG: bg, Bold: true}}
}

func tinted(text string, c Color) bit { return pill(text, c, darker(c, 0.72)) }

const barDim = 0.18 // how much darker the bar is than the name

var track = rgb(69, 72, 100) // of a bar, where it is not full

// ends is a line with something at each end. The left end gives way.
type ends struct {
	left, right []bit
	full        float64 // with a bar in the room between them, how full it is
	bar         bool
	beat        int // of its motion, or 0 if it stands still
}

func left(p ...bit) ends { return ends{left: p} }

func length(p []bit) (n int) {
	for _, b := range p {
		n += Width(oneLine(b.text))
	}
	return n
}

func (f *Frame) ends(x, y, w int, l ends) {
	end := x + w
	if r := length(l.right); r > 0 {
		at := end - r
		for _, b := range l.right {
			at = f.put(at, y, oneLine(b.text), b.Style)
		}
		end -= r + 1
	}
	for _, b := range l.left {
		x = f.put(x, y, clip(b.text, end-x), b.Style)
	}
	if n := end - x; l.bar && n >= 3 {
		p := progress.New(progress.WithColors(lip(darker(calm, barDim)), lip(darker(lilac, barDim))),
			progress.WithFillCharacters('▄', '▄'), progress.WithoutPercentage(), progress.WithWidth(n))
		p.EmptyColor = lip(track)
		f.stamp(x, y, p.ViewAs(l.full))
		if l.beat > 0 {
			f.flowing(x, y, n, int(math.Round(l.full*float64(n))), l.beat)
		}
	}
}

// flowing lets the colours of the name travel through what is full of a bar, as dim as it is at rest. While nothing is, a
// short piece goes along it at the same pace, to say that something runs.
func (f *Frame) flowing(x, y, n, full, beat int) {
	color := func(i int) {
		if x+i < f.W { // while its card comes in, the rest of it is beyond the edge
			f.Rows[y][x+i].FG = darker(shade(i, 16, beat), barDim)
		}
	}
	if full > 0 {
		for i := range min(full, n) {
			color(i)
		}
		return
	}
	for i := range max(3, n/5) {
		color((beat*4/15 + i) % n) // shade moves 0.4 colours in a beat, and 24 of them are 16 columns
	}
}

const none = -1 // of the lines of a card stand at the bottom

// panel is a card: an outline without a fill. A fill means something to tap.
type panel struct {
	edge  Color
	side  Color // of a heavier left edge, if it has one
	lines []ends
	foot  int // how many of its lines stand at the bottom of a taller row, 1 if it does not say, or none
	do    Action
	each  []Action // instead of do, what each line opens
}

func (f *Frame) outline(x, y, w, h int, edge Color) {
	if w >= 2 && h >= 2 {
		f.stamp(x, y, lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lip(edge)).Width(w).Height(h).Render(""))
	}
}

// panels puts cards below each other on a sheet, n in a row, and gives the first row below them. Those in one row are
// equally tall, with their last lines at the bottom. A tap area is where its card is going to be, also while it still moves.
func (s *sheet) panels(list []panel, n int) {
	w := s.W - 2 - (n - 1)
	for i := 0; i < len(list); i += n {
		some, tall := list[i:min(i+n, len(list))], 0
		for _, p := range some {
			tall = max(tall, len(p.lines)+2)
		}
		s.grow(tall)
		x := 1
		var entries []stretch
		for k, p := range some {
			pw, off := w/n, 0
			if k == n-1 {
				pw = w - (n-1)*(w/n) // the last one takes what is left
			}
			if n == 1 {
				off = s.v.away(s.cards)
			}
			s.cards++
			s.outline(x+off, s.y, pw, tall, p.edge)
			if p.side != (Color{}) {
				s.put(x+off, s.y, "╭", Style{FG: p.side})
				for j := 1; j < tall-1; j++ {
					s.put(x+off, s.y+j, "┃", Style{FG: p.side})
				}
				s.put(x+off, s.y+tall-1, "╰", Style{FG: p.side})
			}
			for j, l := range p.lines {
				at := s.y + 1 + j
				if up := len(p.lines) - j; j > 0 && p.foot != none && up <= max(1, p.foot) {
					at = s.y + tall - 1 - up
				}
				s.ends(x+off+2, at, pw-4, l)
			}
			for j, do := range p.each {
				s.Taps = append(s.Taps, Tap{X: x, Y: s.y + 1 + j, W: pw, H: 1, Do: do})
				at := s.y + 1 + j
				switch n := len(entries) - 1; {
				case len(p.lines[j].left)+len(p.lines[j].right) == 0:
				case j > 0 && p.each[j-1] == do && n >= 0 && entries[n].to == at:
					entries[n].to++
				default:
					entries = append(entries, stretch{at, at + 1, x, pw})
				}
			}
			if p.each == nil && p.do != (Action{}) {
				s.Taps = append(s.Taps, Tap{X: x, Y: s.y, W: pw, H: tall, Do: p.do})
			}
			x += pw + 1
		}
		s.blocks = append(s.blocks, block{s.y, s.y + tall, entries})
		s.y += tall
	}
}

// inside is how wide the text in a card is, with n of them in a row.
func (s *sheet) inside(n int) int { return (s.W-2-(n-1))/n - 4 }

// sheet is a page that is as long as it needs to be. A window of it is shown.
type sheet struct {
	Frame
	v     View
	y     int // the first free row
	cards int // so far
	low   bool

	blocks   []block
	headings map[int]bool // the rows with one
}

// grow makes room for some more rows from y on.
func (s *sheet) grow(rows int) {
	if n := s.y + rows - s.H; n > 0 {
		s.Rows = append(s.Rows, blank(s.W, n).Rows...)
		s.H += n
	}
}

func (s *sheet) line(x int, l ends) {
	s.grow(1)
	s.ends(x, s.y, s.W-2-x, l)
	s.y++
}

func (s *sheet) gap() {
	s.grow(1)
	s.y++
}

// heading has a rule up to the edge. A number is no button, so it has no fill.
func (s *sheet) heading(name string, count int, right string) {
	s.grow(1)
	x := s.put(1, s.y, clip(name, s.W-3), Style{FG: quiet, Bold: true}) + 1
	if count > 0 {
		x = s.put(x, s.y, strconv.Itoa(count), Style{FG: warm, Bold: true})
	}
	x++
	end := s.W - 1
	if right != "" {
		right = clip(right, end-x-1)
		end -= Width(right) + 1
		s.put(end+1, s.y, right, soft)
	}
	s.put(x, s.y, strings.Repeat("─", max(0, end-x)), Style{FG: rules})
	if s.headings == nil {
		s.headings = map[int]bool{}
	}
	s.headings[s.y] = true
	s.y++
}

func (s *sheet) warnings(list []string) {
	for _, text := range list {
		rows := wrap(oneLine(text), s.W-6) // it names a cause, so all of it
		if s.low || s.W < 40 {             // but there it would hide who waits
			rows = inTwo(text, s.W-6)
		}
		for i, l := range rows {
			mark := "✗ "
			if i > 0 {
				mark = "  "
			}
			s.line(2, left(bit{mark + l, Style{FG: bad}}))
		}
	}
}

// show puts the part of a sheet that can be seen on the frame, from a row on.
func (f *Frame) show(s *sheet, from, end int) {
	room := max(0, end-from)
	f.top = from
	first, last := f.window(layout{rows: s.H, blocks: s.blocks, heading: s.headings, alike: len(s.headings) == 0, empty: func(y int) bool {
		return !slices.ContainsFunc(s.Rows[y], func(c Cell) bool { return strings.TrimSpace(c.Text) != "" || c.BG != Color{} })
	}}, s.v.Scroll, room, room-4)
	for y := first; y < last; y++ {
		copy(f.Rows[from+y-first], s.Rows[y])
	}
	var out []stretch // what is cut in one of two cards
	for _, b := range s.blocks {
		for _, e := range b.list {
			if e.cut(first, last) {
				out = append(out, e)
				for y := max(first, e.from); y < min(last, e.to); y++ {
					f.put(e.x+1, from+y-first, strings.Repeat(" ", e.w-2), Style{})
				}
			}
		}
	}
	if f.Up && first < last && s.headings[first] { // its rule gives a column, so that a time does not touch the arrow
		r := f.Rows[from]
		for x := f.W - 2; x > 0; x-- {
			if r[x].Text == "─" {
				copy(r[x:], r[x+1:])
				break
			}
		}
	}
	for _, t := range s.Taps {
		if slices.ContainsFunc(out, func(e stretch) bool { return t.X == e.x && e.from <= t.Y && t.Y < e.to }) {
			continue
		}
		top, end := max(first, t.Y), min(last, t.Y+t.H)
		if t.Y, t.H = from+top-first, end-top; t.H > 0 {
			f.Taps = append(f.Taps, t)
		}
	}
}

// slide moves the page to the right, on its way in. What can be tapped is where it is going to be.
func (f *Frame) slide(by, room int) {
	if by <= 0 {
		return
	}
	f.Pictures = nil
	by = min(by, f.W)
	for y := range max(0, min(room, f.H)) {
		r := blank(f.W, 1).Rows[0]
		n := f.W - by
		copy(r[by:], f.Rows[y][:n])
		if n > 0 && n < f.W && f.Rows[y][n].Text == "" { // half of a wide character
			r[f.W-1].Text = " "
		}
		f.Rows[y] = r
	}
}

// Stay takes the question back that comes before Lens ends.
const Stay ActionKind = "stay"

// askQuit is that question: a card over the dark screen. Only its two answers can be tapped.
func (f *Frame) askQuit(v View) {
	for _, r := range f.Rows {
		for x := range r {
			r[x].Style = Style{FG: behind}
		}
	}
	f.Taps, f.Pictures = nil, nil
	w, h, pad := min(40, f.W-4), 10, 3
	if f.H < h || w < 20 { // only the question and its answers
		w, h, pad = min(40, f.W), min(f.H, 4), 0
	}
	x, y := (f.W-w)/2, (f.H-h)/2
	for i := range h {
		f.put(x, y+i, strings.Repeat(" ", max(0, w)), Style{})
		for _, at := range []int{x - 1, x + w - 1} { // half of a wide character
			if at >= 0 && at+1 < f.W && f.Rows[y+i][at].Text != "" && Width(f.Rows[y+i][at].Text) == 2 {
				f.Rows[y+i][at].Text = " "
			}
		}
		if x+w < f.W && f.Rows[y+i][x+w].Text == "" {
			f.Rows[y+i][x+w].Text = " "
		}
	}
	at, tall := y, h-1
	if pad > 0 {
		f.outline(x, y, w, h, mix(rules, bad, float64(v.Beat-v.QuitAt)/6)) // it warms as it opens
		f.ends(x+pad, y+3, w-2*pad, left(bit{"Your sessions keep running.", soft}))
		at, tall = y+2, 3
	}
	f.ends(x+pad, at, w-2*pad, left(bit{"Quit Lens?", strong}))
	half := (w - 2*pad - 1) / 2
	f.large(x+pad, y+h-tall-pad+pad/3, half, tall, textFG, keyBG, "Stay", Action{Kind: Stay})
	f.large(x+pad+half+1, y+h-tall-pad+pad/3, w-2*pad-half-1, tall, ink, bad, "Quit", Action{Kind: Quit})
}

// large is a button of its own.
func (f *Frame) large(x, y, w, h int, fg, bg Color, name string, do Action) {
	f.block(x, y, w, h, bg, []line{{name, Style{FG: fg, Bold: true}}}, true)
	f.Taps = append(f.Taps, Tap{X: x, Y: y, W: w, H: h, Do: do})
}
