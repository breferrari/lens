package screen

import (
	"cmp"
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
		f.put(x, y, strings.Repeat("▄", max(0, w)), Style{FG: bg})
		f.put(x, y+3, strings.Repeat("▀", max(0, w)), Style{FG: bg})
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
	f.put(x, y, strings.Repeat(" ", max(0, w)), Style{BG: bg})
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
	for _, s := range v.Picture.Sessions.Value {
		if s.Waiting() {
			waiting = append(waiting, s)
		} else {
			others = append(others, s)
		}
	}
	slices.SortStableFunc(others, func(a, b core.Session) int {
		if a.State == core.AtRest && b.State == core.AtRest { // the one that finished last is the one to look at
			return b.Since.Compare(a.Since)
		}
		return cmp.Compare(rank(a), rank(b))
	})
	end := max(0, f.floor())
	s := &sheet{Frame: *blank(f.W, 0), v: v, low: f.H < 18}
	s.header(waiting, others)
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
	s.update()
	s.pulls()
	s.sessions(others)
	s.tasks()
	s.trees()
	s.mentions()
	s.more()
	s.earlier()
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
	tasks := allAsking(p)
	if nothing(p, waiting, tasks) {
		s.line(1, left(bit{"✓", Style{FG: good}}, bit{" Nothing.", normal}))
	}
	button := func(l line, do Action) {
		s.grow(1)
		s.tile(1, s.y, s.W-2, 1, chipBG, []line{l}, do)
		s.y++
	}
	signed := func(x state, l line, do Action) {
		sign := s.v.signed(x)
		l.text = sign.text + " " + l.text
		button(l, do)
		l.FG, l.BG = sign.FG, chipBG
		s.put(2, s.y-1, sign.text, l.Style)
	}
	for _, x := range waiting {
		signed(ofSession(x, p.Now), title(x), Action{Kind: OpenSession, Session: x.ID})
	}
	for _, x := range tasks {
		signed(waits, line{x.task.ID + asksWord + x.task.Asks[0].Text, Style{Bold: true, FG: warm}}, openTask(x.board, x.task))
	}
	if text := updateFailure(p); text != "" {
		s.line(1, left(bit{text, Style{FG: bad}}))
	}
	s.shortUpdate(button)
	s.shortCame()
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
		signed(ofPull(q.Pull), line{fmt.Sprintf("#%d %s: %s", q.Number, q.State, q.Title), tone(q.Stage)}, Action{Kind: OpenRef, Ref: q.Ref})
	}
	if more > 0 {
		button(line{morePulls(more), strong}, Action{Kind: AllPulls})
	}
	for _, x := range others {
		signed(ofSession(x, p.Now), title(x), Action{Kind: OpenSession, Session: x.ID})
	}
	for _, b := range boardsByMove(p) {
		if b.Err == nil {
			text := stages(b).text
			if all := inStages(b); len(b.In(core.ToVerify)) > 0 { // without room for all, what goes on counts most
				for _, some := range [][]string{all, all[:3], all[1:3]} {
					if text = strings.Join(some, " · "); Width(b.Name+": "+text) <= s.W-4 {
						break
					}
				}
			}
			button(line{b.Name + ": " + text, strong}, openBoard(b))
		}
	}
	for _, c := range smallMentions(s.v) {
		button(line{c.text, Style{Bold: true, FG: c.FG}}, c.do)
	}
	for _, r := range byMove(p, s.signOf) {
		button(line{r.Name + ": " + s.v.counts(r), strong}, openTrees(r))
	}
	for _, r := range s.allAgain() {
		button(line{r.inOne(), r.name.Style}, r.do)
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

// header has the name, the sum of it all, and the chip that quits. On a phone the sum is one row of signs. In a low pane it
// says only how many wait, because its rows are needed for the sessions.
func (s *sheet) header(waiting, others []core.Session) {
	p, all := s.v.Picture, s.v.allWaiting(waiting)
	n := len(all)
	first := bit{strconv.Itoa(n) + " waiting on you", Style{FG: warm, Bold: true}}
	switch {
	case !p.Sessions.Known():
		first = bit{"could not look yet", soft}
	case n == 0:
		first = bit{"nothing waiting", Style{FG: good, Bold: true}}
	}
	quit := bit{" quit ", Style{FG: softer, BG: chipBG}}
	chip := s.W - 2 - Width(quit.text)
	if s.W < noChip {
		quit.text, chip = "", s.W
	}
	if s.W < 60 || s.low {
		s.grow(1)
		x := 1
		if s.W >= 34 { // without room for both, the sum stays
			x = 2
			for i, c := range "LENS" {
				x = s.put(x, 0, string(c), Style{FG: shade(i*4, 16, s.v.Beat), Bold: true})
			}
			x += 2
		}
		first.Style = soft
		room, sum := chip-1-x, []bit{first}
		if !s.low {
			sum = s.signs(first, n, others, room)
		}
		s.ends(x, 0, room, left(sum...))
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
	const beside = 22
	room := s.W - beside - 2
	sum := []bit{first}
	if n > 0 && p.Sessions.Known() {
		sum = []bit{s.v.sign(waits), first}
		sum = append(sum, s.v.who(all, room-length(sum))...)
	}
	s.ends(beside, 0, room, left(sum...))

	// The terminal's own button to close is right above the first row, so the one that quits is in the second.
	s.ends(beside, 1, chip-3-beside, left(s.v.tallied(s.v.goesOn(others), nil, 0, 2, chip-3-beside)...))
	s.put(chip, 1, quit.text, quit.Style)
	s.Taps = append(s.Taps, Tap{X: chip - 1, Y: 0, W: s.W - chip + 1, H: 3, Do: Action{Kind: Quit}})

	last := ends{left: s.v.tallied(s.v.quiet(others), &soft, 0, 1, room)}
	if u := p.Update.Value; u.Version != "" {
		if ready := []bit{newer, {"update " + oneLine(u.Version), strong}}; length(ready) <= room-length(last.left)-2 {
			last.right = ready
		}
	}
	if at := p.Sessions.At; !at.IsZero() { // of the sessions only: the pull requests say by themselves how old they are
		var gap []bit
		if len(last.right) > 0 {
			gap = []bit{{between, soft}}
		}
		read := bit{"sessions read " + at.Format("15:04"), soft}
		if beside := room - length(last.left) - length(last.right) - length(gap) - 2; Width(read.text) <= beside { // or what is quiet is said without it
			read.text = fits(beside, s.v.again(s.v.Reading, read.text), read.text)
			last.right = slices.Concat(last.right, gap, []bit{read})
		}
	}
	s.ends(beside, 2, room, last)
	s.y = 3
}

// signs is the sum on a phone: each count is its sign and the number. That nothing waits gives way to them, because it
// stands right below too.
func (s *sheet) signs(first bit, n int, others []core.Session, room int) []bit {
	list := s.v.goesOn(others)
	if n > 0 && s.v.Picture.Sessions.Known() {
		return s.v.tallied(append([]counted{{waits, n, shorter(n, "", "")}}, list...), nil, 2, 2, room)
	}
	least := 0
	if !s.v.Picture.Sessions.Known() { // nor may that be missing
		least = Width(first.text + between)
	}
	counts := s.v.tallied(list, nil, 2, 2, room-least)
	if len(counts) == 0 {
		return []bit{first}
	}
	if Width(first.text+between)+length(counts) > room {
		return counts
	}
	return append([]bit{first, {between, soft}}, counts...)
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

func nothing(p core.Picture, waiting []core.Session, tasks []boardTask) bool {
	return len(waiting)+len(tasks) == 0 && p.Sessions.Known() && p.Sessions.Err == nil
}

// waiting has a card for each session that waits, and below them a line for each task. The question of a task can stay
// open for days, and the task has its whole entry under Tasks.
func (s *sheet) waiting(list []core.Session) {
	p := s.v.Picture
	tasks := allAsking(p)
	s.heading("WAITING ON YOU", len(list)+len(tasks), "")
	s.warnings(failures(p))
	if nothing(p, list, tasks) {
		s.line(2, left(bit{"✓", Style{FG: good}}, bit{" Nothing. ", normal}, bit{"Questions and prompts show up here.", soft}))
	}
	n := 1
	if s.W >= 90 {
		n = max(2, inRow(s.W, len(list)))
	}
	s.cardsOf(list, n)
	for _, x := range tasks {
		s.asking(x)
	}
	s.gap()
}

const asksWord = " asks: " // between a task and its question

// asking is the line of a task that waits: its number and its question, in two rows if one has no room for them. A task
// with several questions shows the first one, and its page has them all.
func (s *sheet) asking(x boardTask) {
	const in, below = 2, 4 // where its rows begin
	id, act := oneLine(x.task.ID), []bit{{"answer ›", Style{FG: softer}}}
	text, top := id+asksWord+oneLine(x.task.Asks[0].Text), s.y
	row := func(text string) []bit {
		if question, ok := strings.CutPrefix(text, id+asksWord); ok {
			return []bit{{id, Style{FG: warm, Bold: true}}, {asksWord, soft}, {question, normal}}
		}
		return []bit{{text, normal}}
	}
	if w := s.W - 2 - in; Width(text)+1+length(act) <= w {
		s.line(in, ends{left: row(text), right: act})
	} else {
		first := ""
		if rows := wrap(text, w); len(rows) > 0 {
			first = rows[0]
		}
		s.line(in, left(row(first)...))
		s.line(below, ends{left: row(strings.TrimSpace(strings.TrimPrefix(text, first))), right: act})
	}
	s.blocks = append(s.blocks, block{top, s.y, nil})
	s.Taps = append(s.Taps, Tap{X: 1, Y: top, W: s.W - 2, H: s.y - top, Do: openTask(x.board, x.task)})
}

// title is a session in one row, behind its sign.
func title(x core.Session) line {
	st := look(x)
	if x.Waiting() {
		st = Style{Bold: true, FG: warm}
	}
	return line{x.Name + ": " + does(x), st}
}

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
		if strings.ContainsAny(l, "#*`") {
			l = marks.ReplaceAllString(l, "")
		}
		if l = strings.TrimSpace(l); strings.Trim(l, "-_") != "" { // not a line, and not the edge of code
			return l
		}
	}
	return ""
}

// lastLines are the rows of a card: what lastWords gives, and the lines that follow it, each as it reads, with the number
// or dash of a list. Empty lines are left out, so no row is empty while text follows.
func lastLines(s core.Session) (out []string) {
	if s.Question() != "" {
		return []string{lastWords(s)}
	}
	for l := range strings.Lines(s.Last) {
		if rest, list := strings.CutPrefix(strings.TrimSpace(l), "* "); list { // a star is cleared away as a mark, so it is a dash
			l = "- " + rest
		}
		if strings.ContainsAny(l, "#*`") {
			l = marks.ReplaceAllString(l, "")
		}
		if l = strings.TrimSpace(l); strings.Trim(l, "-_") != "" {
			out = append(out, l)
		}
	}
	return out
}

// inRowsOf breaks lines into at most n rows. Each line begins a row, and the last row is cut if its line goes on.
func inRowsOf(lines []string, w, n int) (out []string) {
	for _, l := range lines {
		if len(out) >= n {
			break
		}
		out = append(out, inRows(l, w, n-len(out))...)
	}
	return out
}

func (s *sheet) sessions(list []core.Session) {
	if len(list) == 0 {
		return
	}
	s.heading("SESSIONS", 0, "")
	s.cardsOf(list, inRow(s.W, len(list)))
	s.gap()
}

// more has the pictures.
func (s *sheet) more() {
	n, err := s.v.Picture.Pictures.Value, s.v.Picture.Pictures.Err
	if n == 0 && err == nil {
		return
	}
	s.heading("MORE", 0, "")
	if err != nil {
		s.warnings([]string{"Pictures not read" + since(s.v.Picture.Pictures.At) + ": " + err.Error()})
	}
	s.gap()
	if n > 0 {
		name := fmt.Sprintf("%d pictures", n)
		if n == 1 {
			name = "1 picture"
		}
		s.rows([]row{{sign: bit{"·", soft}, name: bit{name, strong}, what: "in the folder of pictures", do: Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefPictures}}}})
		s.gap()
	}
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
