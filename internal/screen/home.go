package screen

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func rgb(r, g, b uint8) Color { return Color{Kind: Exact, R: r, G: g, B: b} }

var (
	tileBG   = rgb(42, 43, 60)
	hotBG    = rgb(49, 86, 140)
	offBG    = rgb(30, 31, 44)
	stripBG  = rgb(36, 37, 54)
	keyBG    = rgb(58, 60, 84)
	cursorBG = rgb(137, 180, 250)
	calm     = rgb(137, 220, 235)
	bad      = rgb(243, 139, 168)
	warm     = rgb(250, 179, 135)
	faint    = rgb(88, 91, 112)
	green    = Color{Kind: Palette, R: 2}
	dim      = Style{Dim: true}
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
	if len(lines) == 2 && h == 3 {
		h = 4 // the half rows
	}
	f.block(x, y, w, h, bg, lines, false)
	f.Taps = append(f.Taps, Tap{X: x, Y: y, W: w, H: h, Do: do})
}

func (f *Frame) block(x, y, w, h int, bg Color, lines []line, middle bool) {
	first := max(0, (h-len(lines))/2)
	if len(lines) == 2 && h == 4 { // two lines cannot sit in the middle of three rows, so it gets half a row above and below
		for i := range w {
			f.put(x+i, y, "▄", Style{FG: bg})
			f.put(x+i, y+3, "▀", Style{FG: bg})
		}
		for i, l := range lines {
			f.fill(x, y+1+i, w, bg, l, middle)
		}
	} else {
		for i := range h {
			var l line
			if i >= first && i-first < len(lines) {
				l = lines[i-first]
			}
			f.fill(x, y+i, w, bg, l, middle)
		}
	}
}

func (f *Frame) fill(x, y, w int, bg Color, l line, middle bool) {
	for i := range w {
		f.put(x+i, y, " ", Style{BG: bg})
	}
	l.BG = bg
	text, in := clip(l.text, w-2), 1
	if middle {
		text = clip(l.text, w)
		in = (w - Width(text)) / 2
	}
	f.put(x+in, y, text, l.Style)
}

// row is a part of Home that is drawn whole or not at all.
type row struct {
	h       int
	heading bool // never shown without what it heads
	draw    func(f *Frame, y int)
}

// home shows who needs the user first, and then what the others do.
func (f *Frame) home(v View) {
	p, w := v.Picture, f.W
	var waiting, others []core.Session
	for _, s := range p.Sessions.Value {
		if s.Waiting() {
			waiting = append(waiting, s)
		} else {
			others = append(others, s)
		}
	}
	rows, first := waitingRows(p, waiting, w)
	rest := slices.Concat(pullRows(v, w), sessionRows(others, p, w), mentionRows(v, w, f.H), treeRows(p, w), moreRows(v, w))
	rows = append(rows, rest...)
	sum, end := summary(p, len(waiting)), f.H-barHeight(w, f.H)-1
	top := f.headerHeight()
	if f.H < 18 { // so short that the details of one session would hide another one that waits
		first = 0
		for _, r := range rows[:len(rows)-len(rest)] {
			first += r.h
		}
	}
	small := first > end-top
	for i := range rows {
		small = small || needs(rows, i) > end-top
	}
	if small { // who waits, or a tile, would not fit: one row for each, and nothing between them
		rows, top = smallRows(v, waiting, others, w), 1
	}
	f.header(sum)
	all := 0
	for _, r := range rows {
		all += r.h
	}
	y := top - f.scrolled(v.Scroll, all, end-top, min(max(4, f.H-14), end-top))
	for i, r := range rows {
		if y >= top && y+needs(rows, i) <= end {
			r.draw(f, y)
		}
		y += r.h
	}
}

// needs is how many rows have to be free to draw one: a heading takes the first row below it along.
func needs(rows []row, i int) int {
	if rows[i].heading && i+1 < len(rows) {
		return rows[i].h + rows[i+1].h
	}
	return rows[i].h
}

// smallRows is Home without what can be left out: headings, what was said last, since when, and why there are no
// answers. All of that is one tap away.
func smallRows(v View, waiting, others []core.Session, w int) (rows []row) {
	p := v.Picture
	for _, text := range slices.Concat(failures(p), pullFailures(p), mentionFailures(p)) {
		rows = append(rows, row{1, false, func(f *Frame, y int) { f.put(1, y, clip(text, w-2), Style{FG: bad}) }})
	}
	if nothing(p, waiting) {
		rows = append(rows, row{1, false, func(f *Frame, y int) { f.put(f.put(1, y, "✓", Style{FG: green}), y, " Nothing.", Style{}) }})
	}
	button := func(bg Color, l line, do Action) {
		rows = append(rows, row{1, false, func(f *Frame, y int) { f.tile(1, y, w-2, 1, bg, []line{l}, do) }})
	}
	for _, s := range waiting {
		button(hotBG, line{title(s), Style{Bold: true}}, Action{Kind: OpenSession, Session: s.ID})
	}
	list, more := pulls(v)
	for _, q := range list {
		button(tileBG, line{pullTitle(q) + ": " + q.Title, tone(q.Stage)}, Action{Kind: OpenRef, Ref: q.Ref})
	}
	if more > 0 {
		button(tileBG, line{morePulls(more), Style{Bold: true}}, Action{Kind: AllPulls})
	}
	for _, s := range others {
		button(tileBG, line{title(s), look(s)}, Action{Kind: OpenSession, Session: s.ID})
	}
	for _, c := range smallMentions(v) {
		button(tileBG, line{c.text, Style{Bold: true, FG: Color{Kind: Palette, R: 6}}}, c.do)
	}
	for _, r := range byName(p) {
		button(tileBG, line{r.Name + ": " + counts(r), Style{Bold: true}}, openTrees(r))
	}
	for _, e := range v.Earlier {
		button(tileBG, line{e.Title, Style{Bold: true}}, Action{Kind: OpenEarlier, Page: e.Page})
	}
	button(tileBG, line{"Quit Lens", Style{Bold: true}}, Action{Kind: Quit})
	return rows
}

func summary(p core.Picture, waiting int) string {
	said := fmt.Sprintf("%d waiting on you", waiting)
	switch {
	case !p.Sessions.Known():
		said = "could not look yet"
	case waiting == 0:
		said = "nothing waiting"
	}
	if n, known := ready(p); known {
		said += fmt.Sprintf(" · %d ready to merge", n)
	}
	return said
}

func (f *Frame) largeName() bool { return f.W >= 84 && f.H >= 40 }

// headerHeight is the rows above the first one that scrolls.
func (f *Frame) headerHeight() int {
	if f.largeName() {
		return 5
	}
	return 2
}

// header draws the name and the summary. Without room for both, the summary stays.
func (f *Frame) header(sum string) {
	if !f.largeName() {
		x := 1
		if Width(sum) <= f.W-8 {
			x = f.put(1, 0, "LENS", Style{FG: fade(0), Bold: true}) + 2
		}
		f.put(x, 0, clip(sum, f.W-x-1), Style{})
		return
	}
	for i, l := range []string{"█   █▀▀ █▄ █ █▀▀", "█   █▀▀ █ ▀█ ▀▀█", "▀▀▀ ▀▀▀ ▀  ▀ ▀▀▀"} {
		letters := []rune(l)
		for k, c := range letters {
			f.put(2+k, 1+i, string(c), Style{FG: fade(float64(k) / float64(len(letters)))})
		}
	}
	f.put(22, 1, "Now", Style{Bold: true})
	f.put(22, 2, clip(sum, f.W-24), dim)
}

func heading(text string) row {
	return row{1, true, func(f *Frame, y int) { f.put(1, y, clip(text, f.W-3), dim) }}
}

// note is a line that says what is wrong, in two rows if it needs them.
func note(text string, w int, c Color) row {
	lines := inTwo(text, w-4)
	return row{len(lines) + 1, false, func(f *Frame, y int) {
		for i, l := range lines {
			f.put(2, y+i, l, Style{FG: c})
		}
	}}
}

// inTwo breaks a text into at most two rows.
func inTwo(text string, w int) []string {
	lines := wrap(oneLine(text), w)
	if len(lines) < 2 {
		return []string{clip(text, w)}
	}
	return []string{lines[0], clip(strings.Join(lines[1:], " "), w)}
}

// since is the age of what is late, or nothing if it never came.
func since(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return " since " + at.Format("15:04")
}

type card struct {
	bg    Color
	lines []line
	do    Action
}

func cards(list []card, w int) []row { return tiles(list, w, 3) }

func tiles(list []card, w, least int) (rows []row) {
	n := 1
	if w >= 84 {
		n = 2
	}
	room := w - 2 - (n - 1)
	for i := 0; i < len(list); i += n {
		tall := least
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

// failures says what could not be read.
func failures(p core.Picture) (out []string) {
	if err := p.Sessions.Err; err != nil {
		text := "Could not read the sessions: " + err.Error()
		if p.Sessions.Known() {
			text = fmt.Sprintf("Could not read the sessions since %s: %v", p.Sessions.At.Format("15:04"), err)
		}
		out = append(out, text)
	}
	if p.Panes != nil {
		out = append(out, "The terminal did not answer: "+p.Panes.Error())
	}
	return out
}

func nothing(p core.Picture, waiting []core.Session) bool {
	return len(waiting) == 0 && p.Sessions.Known() && p.Sessions.Err == nil
}

// waitingRows also gives the height up to the end of the first session.
func waitingRows(p core.Picture, list []core.Session, w int) (rows []row, first int) {
	rows = []row{heading("WAITING ON YOU")}
	for _, text := range failures(p) {
		rows = append(rows, note(text, w, bad))
	}
	if nothing(p, list) {
		rows = append(rows, row{2, false, func(f *Frame, y int) {
			x := f.put(2, y, "✓", Style{FG: green})
			x = f.put(x, y, " Nothing. ", Style{})
			f.put(x, y, clip("Questions and prompts show up here.", f.W-2-x), dim)
		}})
	}
	for _, r := range rows {
		first += r.h
	}
	var c []card
	for _, s := range list {
		l := []line{{title(s), Style{Bold: true}}, {asked(p, s), Style{}}, {agoText(p.Now, s.Since), Style{}}}
		if s.NoTyping != "" {
			l = append(l, line{"No answers: " + s.NoTyping, Style{}})
		}
		c = append(c, card{hotBG, l, Action{Kind: OpenSession, Session: s.ID}})
	}
	each := cards(c, w)
	if len(each) > 0 {
		first += each[0].h
	}
	return append(rows, each...), first
}

func title(s core.Session) string { return "● " + s.Name + ": " + does(s) }

// look is how the title of a session that does not wait looks.
func look(s core.Session) Style {
	if s.State == core.Working {
		return Style{Bold: true, FG: calm}
	}
	return Style{Bold: true, Dim: true}
}

var marks = regexp.MustCompile("^#+\\s|[*`]")

// asked is the line of a tile that waits.
func asked(p core.Picture, s core.Session) string {
	if q := p.Prompts[s.ID].Short; s.State == core.Asking && q != "" {
		return q
	}
	return lastWords(s)
}

// lastWords is the line of a tile: the question a session at rest ended with, or the first line of what it said.
func lastWords(s core.Session) string {
	if q := s.Question(); q != "" {
		return strings.TrimSpace(strings.NewReplacer("*", " ", "`", " ", "\n", " ").Replace(q))
	}
	for l := range strings.Lines(s.Last) {
		if strings.TrimSpace(l) != "" {
			return strings.TrimSpace(marks.ReplaceAllString(l, ""))
		}
	}
	return ""
}

func sessionRows(list []core.Session, p core.Picture, w int) []row {
	if len(list) == 0 {
		return nil
	}
	var c []card
	for _, s := range list {
		since := agoText(p.Now, s.Since)
		if s.State == core.Working {
			since = "last prompt " + since
		}
		c = append(c, card{tileBG, []line{{title(s), look(s)}, {lastWords(s), dim}, {since, Style{}}}, Action{Kind: OpenSession, Session: s.ID}})
	}
	return append([]row{heading("SESSIONS")}, cards(c, w)...)
}

// moreRows ends Home with the pictures, what was opened before, and the button that quits. That one is not in the bar,
// so nobody hits it by accident.
func moreRows(v View, w int) []row {
	rows := []row{heading("MORE")}
	if err := v.Picture.Pictures.Err; err != nil {
		rows = append(rows, note("Pictures not read"+since(v.Picture.Pictures.At)+": "+err.Error(), w, bad))
	}
	var c []card
	if n := v.Picture.Pictures.Value; n > 0 {
		name := fmt.Sprintf("%d pictures", n)
		if n == 1 {
			name = "1 picture"
		}
		c = append(c, card{tileBG, []line{{name, Style{Bold: true}}, {"open the gallery", dim}}, Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefPictures}}})
	}
	for _, e := range v.Earlier {
		says := line{"opened earlier", dim}
		if e.New {
			says = line{"waits for you", noteLook}
		}
		c = append(c, card{tileBG, []line{{e.Title, Style{Bold: true}}, says}, Action{Kind: OpenEarlier, Page: e.Page}})
	}
	rows = append(rows, tiles(c, w, 2)...)
	return append(rows, cards([]card{{tileBG, []line{{"Quit Lens", Style{Bold: true}}, {"or press q", dim}}, Action{Kind: Quit}}}, w)...)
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
