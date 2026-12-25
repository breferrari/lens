package screen

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func rgb(r, g, b uint8) Color { return Color{Kind: Exact, R: r, G: g, B: b} }

var (
	tileBG   = rgb(42, 43, 60)
	hotBG    = rgb(49, 86, 140)
	offBG    = rgb(30, 31, 44)
	keyBG    = rgb(58, 60, 84)
	cursorBG = blue
	calm     = rgb(137, 220, 235)
	bad      = rgb(243, 139, 168)
	warm     = rgb(250, 179, 135)
	faint    = rgb(88, 91, 112)
	dim      = Style{Dim: true}
)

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

// home shows who needs the user first, and then what the others do.
func (f *Frame) home(v View) {
	var waiting, others []core.Session
	working := 0
	for _, s := range v.Picture.Sessions.Value {
		switch {
		case s.Waiting():
			waiting = append(waiting, s)
			continue
		case s.State == core.Working:
			working++
		}
		others = append(others, s)
	}
	end := max(0, f.floor())
	s := &sheet{Frame: *blank(f.W, 0), v: v, low: f.H < 18}
	s.header(len(waiting), working)
	if s.low { // so short that a card would hide who else waits, and the header stays where it is
		f.show(s, 0, min(1, end))
		s = &sheet{Frame: *blank(f.W, 0), v: v}
		s.short(waiting, others)
		s.quit()
		f.show(s, min(1, end), end)
		return
	}
	s.gap()
	s.waiting(waiting)
	s.pulls()
	s.sessions(others)
	s.tasks()
	s.trees()
	s.mentions()
	s.more()
	s.quit()
	f.show(s, 0, end)
}

// short is Home without what can be left out: headings, what was said last, since when, and why there are no answers.
// All of that is one tap away. Each has one row.
func (s *sheet) short(waiting, others []core.Session) {
	p := s.v.Picture
	for _, text := range slices.Concat(failures(p), pullFailures(p), mentionFailures(p)) {
		s.line(1, left(bit{text, Style{FG: bad}}))
	}
	if nothing(p, waiting) {
		s.line(1, left(bit{"✓", Style{FG: good}}, bit{" Nothing.", normal}))
	}
	button := func(l line, do Action) {
		s.grow(1)
		s.tile(1, s.y, s.W-2, 1, chipBG, []line{l}, do)
		s.y++
	}
	for _, x := range waiting {
		button(line{title(x), Style{Bold: true, FG: warm}}, Action{Kind: OpenSession, Session: x.ID})
	}
	for _, text := range groundFailures(p) {
		s.line(1, left(bit{text, Style{FG: bad}}))
	}
	for _, b := range p.Boards() {
		if text := missing(b); text != "" {
			button(line{text, Style{Bold: true, FG: bad}}, openBoard(b))
		}
	}
	list, more := pulls(s.v)
	for _, q := range list {
		button(line{fmt.Sprintf("%s #%d %s: %s", mark(q.Stage), q.Number, q.State, q.Title), tone(q.Stage)}, Action{Kind: OpenRef, Ref: q.Ref})
	}
	if more > 0 {
		button(line{morePulls(more), strong}, Action{Kind: AllPulls})
	}
	for _, x := range others {
		button(line{title(x), look(x)}, Action{Kind: OpenSession, Session: x.ID})
	}
	for _, b := range p.Boards() {
		if b.Err == nil {
			button(line{b.Name + ": " + stages(b).text, strong}, openBoard(b))
		}
	}
	for _, c := range smallMentions(s.v) {
		button(line{c.text, Style{Bold: true, FG: s.colour(c)}}, c.do)
	}
	for _, r := range byName(p) {
		button(line{r.Name + ": " + counts(r), strong}, openTrees(r))
	}
	for _, e := range s.v.Earlier {
		button(line{e.Title, strong}, Action{Kind: OpenEarlier, Page: e.Page})
	}
}

const noChip = 26 // columns. In a pane with fewer the chip would hide the sum, so the button is at the end

func (s *sheet) quit() {
	if s.W < noChip {
		s.grow(1)
		s.tile(1, s.y, s.W-2, 1, chipBG, []line{{"Quit Lens", strong}}, Action{Kind: Quit})
		s.y++
	}
}

// Name is the name in large letters.
var Name = []string{"█   █▀▀ █▄ █ █▀▀", "█   █▀▀ █ ▀█ ▀▀█", "▀▀▀ ▀▀▀ ▀  ▀ ▀▀▀"}

// NameColour is the colour of one of its columns, after so many beats.
func NameColour(column, beat int) Color { return shade(column, len([]rune(Name[0])), beat) }

// header has the name, the sum of it all, and the chip that quits.
func (s *sheet) header(waiting, working int) {
	p := s.v.Picture
	first := bit{strconv.Itoa(waiting) + " waiting on you", Style{FG: warm, Bold: true}}
	switch {
	case !p.Sessions.Known():
		first = bit{"could not look yet", soft}
	case waiting == 0:
		first = bit{"nothing waiting", Style{FG: good, Bold: true}}
	}
	quit := bit{" quit ", Style{FG: softer, BG: chipBG}}
	chip := s.W - 2 - Width(quit.text)
	if s.W < noChip {
		quit.text, chip = "", s.W
	}
	if s.W < 60 || s.low {
		first.Style = soft
		s.grow(1)
		x := 1
		if s.W >= 34 { // without room for both, the sum stays
			x = 2
			for i, c := range "LENS" {
				x = s.put(x, 0, string(c), Style{FG: shade(i*4, 16, s.v.Beat), Bold: true})
			}
			x += 2
		}
		s.ends(x, 0, chip-1-x, left(first))
		if s.W >= noChip {
			s.put(chip, 0, quit.text, quit.Style)
			s.Taps = append(s.Taps, Tap{X: chip - 1, Y: 0, W: s.W - chip + 1, H: 2, Do: Action{Kind: Quit}})
		}
		s.y = 1
		return
	}
	s.grow(3)
	s.blocks = append(s.blocks, block{0, 3, nil})
	for y, l := range Name {
		x := 2
		for i, c := range []rune(l) {
			x = s.put(x, y, string(c), Style{FG: NameColour(i, s.v.Beat)})
		}
	}
	var rest []bit
	if n, _ := ready(p); n > 0 {
		rest = append(rest, bit{fmt.Sprintf("%d ready to merge", n), Style{FG: good}})
	}
	if working > 0 {
		text := fmt.Sprintf("%d sessions working", working)
		if working == 1 {
			text = "1 session working"
		}
		if len(rest) > 0 {
			text = " · " + text
		}
		rest = append(rest, bit{text, soft})
	}
	const beside = 22
	s.ends(beside, 0, s.W-beside-2, left(first))
	s.ends(beside, 1, s.W-beside-2, left(rest...))
	at := 1 // the terminal's own button to close is right above the first row
	for _, y := range []int{1, 0, 2} {
		if used := beside + map[int]int{0: length([]bit{first}), 1: length(rest), 2: -4}[y]; used+3 <= chip {
			at = y
			break
		}
	}
	s.put(chip, at, quit.text, quit.Style)
	s.Taps = append(s.Taps, Tap{X: chip - 1, Y: 0, W: s.W - chip + 1, H: 3, Do: Action{Kind: Quit}})
	s.y = 3
}

// give shortens a long name, so that what is known about it stays.
func give(name string, w int, rest string) string { return clip(name, max(12, w-Width(rest))) }

// inTwo breaks a text into at most two rows.
func inTwo(text string, w int) []string { return inRows(text, w, 2) }

func inRows(text string, w, n int) []string {
	lines := wrap(oneLine(text), w)
	if len(lines) == 0 {
		return []string{""}
	}
	if len(lines) > n {
		lines = append(lines[:n-1], clip(strings.Join(lines[n-1:], " "), w))
	}
	return lines
}

// since is the age of what is late, or nothing if it never came.
func since(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return " since " + at.Format("15:04")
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

func (s *sheet) waiting(list []core.Session) {
	p := s.v.Picture
	s.heading("WAITING ON YOU", len(list), "")
	s.warnings(failures(p))
	if nothing(p, list) {
		s.line(2, left(bit{"✓", Style{FG: good}}, bit{" Nothing. ", normal}, bit{"Questions and prompts show up here.", soft}))
	}
	edge, n := mix(darker(warm, 0.35), warm, pulse(s.v.Beat)), 1
	if s.W >= 90 {
		n = 2
	}
	room := s.inside(n)
	card := func(x core.Session, rows int) panel {
		lines := []ends{left(bit{"●", Style{FG: edge}}, bit{" " + give(x.Name, room-4, does(x)), strong}, bit{"  " + does(x), Style{FG: blue}})}
		for _, l := range inRows(asked(p, x), room, rows) {
			lines = append(lines, left(bit{l, normal}))
		}
		act := pill("answer ›", ink, warm)
		if x.NoTyping != "" {
			for _, l := range wrap(oneLine("No answers: "+x.NoTyping), room) {
				lines = append(lines, left(bit{l, soft}))
			}
			act = tinted("open ›", warm)
		}
		lines = append(lines, ends{left: []bit{{"waiting " + strings.TrimSuffix(agoText(p.Now, x.Since), " ago"), soft}}, right: []bit{act}})
		return panel{edge: edge, lines: lines, do: Action{Kind: OpenSession, Session: x.ID}}
	}
	var cards []panel
	for some := range slices.Chunk(list, n) {
		tall := 0
		for _, x := range some {
			tall = max(tall, len(card(x, 2).lines))
		}
		for _, x := range some { // the lower one of two shows more of its text
			cards = append(cards, card(x, 2+tall-len(card(x, 2).lines)))
		}
	}
	s.panels(cards, n)
	s.gap()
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
		if l = strings.TrimSpace(marks.ReplaceAllString(l, "")); strings.Trim(l, "-_") != "" { // not a line, and not the edge of code
			return l
		}
	}
	return ""
}

func (s *sheet) sessions(list []core.Session) {
	if len(list) == 0 {
		return
	}
	s.heading("SESSIONS", 0, "")
	n := 1
	if s.W >= 90 && len(list) > 1 {
		n = 2
	}
	var cards []panel
	for _, x := range list {
		mark, name, when := "○ ", strong, does(x)+" · "+agoText(s.v.Picture.Now, x.Since)
		if x.State == core.Unknown { // nor what its time would mean
			when = does(x)
		}
		if x.State == core.Working {
			mark, name = spin(s.v.Beat)+" ", Style{FG: calm, Bold: true}
			prompt := "last prompt " + agoText(s.v.Picture.Now, x.Since) // the time never stands alone: it is not how long it works
			if when = does(x) + " · " + prompt; Width(x.Name)+Width(when)+4 > s.inside(n) {
				when = prompt // its mark turns, and that says that it works
			}
		}
		lines := []ends{left(bit{mark + give(x.Name, s.inside(n)-4, when), name}, bit{"  " + when, soft})}
		if last := lastWords(x); last != "" {
			lines = append(lines, left(bit{last, normal}))
		}
		cards = append(cards, panel{edge: rules, lines: lines, do: Action{Kind: OpenSession, Session: x.ID}})
	}
	s.panels(cards, n)
	s.gap()
}

// more ends Home with the pictures and what was opened before.
func (s *sheet) more() {
	var cards []panel
	n := 1
	if s.W >= 90 {
		n = 2
	}
	add := func(name, says string, edge Color, act bit, do Action) {
		name = give(name, s.inside(n)-3, says+act.text)
		cards = append(cards, panel{edge: edge, lines: []ends{{left: []bit{{name, strong}, {"  " + says, soft}}, right: []bit{act}}}, do: do})
	}
	open := pill("open ›", softer, chipBG)
	if n := s.v.Picture.Pictures.Value; n > 0 {
		name := fmt.Sprintf("%d pictures", n)
		if n == 1 {
			name = "1 picture"
		}
		add(name, "", rules, open, Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefPictures}})
	}
	for _, e := range s.v.Earlier {
		if e.New {
			add(e.Title, "waits for you", warm, pill("answer ›", ink, warm), Action{Kind: OpenEarlier, Page: e.Page})
			continue
		}
		add(e.Title, "opened earlier", rules, open, Action{Kind: OpenEarlier, Page: e.Page})
	}
	err := s.v.Picture.Pictures.Err
	if err == nil && len(cards) == 0 {
		return
	}
	s.heading("MORE", 0, "")
	if err != nil {
		s.warnings([]string{"Pictures not read" + since(s.v.Picture.Pictures.At) + ": " + err.Error()})
	}
	s.panels(cards, n)
	s.gap()
}

func agoText(now, then time.Time) string {
	m := int(now.Sub(then) / time.Minute)
	switch {
	case m < 1:
		return "just now"
	case m < 60:
		return fmt.Sprintf("%d min ago", m)
	case m < 600:
		return fmt.Sprintf("%d h %d min ago", m/60, m%60)
	case m < 1440:
		return fmt.Sprintf("%d h ago", m/60)
	}
	return fmt.Sprintf("%d d ago", m/1440)
}
