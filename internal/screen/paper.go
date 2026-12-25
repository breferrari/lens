package screen

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// The actions of the page of a pull request.
const (
	OpenWeb  ActionKind = "open in the browser"
	AllFiles ActionKind = "all files" // shows those that were left out
)

const (
	firstFiles = 6 // cards of files before the one for the rest
	slowest    = 5 // checks that passed and are named
)

// papered says whether what is open is a pull request that is shown on a page of its own. A pane of a few rows has no
// room for cards, and while the user chooses a session, the sessions are the page.
func (f *Frame) papered(v View) bool {
	return v.Doc != nil && v.Doc.Paper != nil && v.Which == nil && barHeight(f.H) > 1
}

// paper draws a pull request: its card from Home, where it comes from, what it says, its checks and its files. What a
// tap opens is a card, and what a button does stands below the page.
func (f *Frame) paper(v View) {
	p := v.Doc.Paper
	s := &sheet{Frame: *blank(f.W, 0), v: v}
	if v.Failed != "" {
		s.warnings([]string{v.Failed})
	}
	s.panels([]panel{s.top(p)}, 1)
	s.gap()
	if tiles := s.origins(p); len(tiles) > 0 {
		n := 1
		if s.W >= 70 && len(tiles) > 1 {
			n = 2
		}
		s.panels(tiles, n)
		s.gap()
	}
	s.reading(p)
	s.gap()
	s.files(p)
	end := max(0, f.floor()-f.taken)
	f.show(s, 0, end)
	f.acts(f.actsOf(v), f.paperRow(), v.Chosen, end)
}

// top is the card of the pull request as Home has it, with all that is known about it.
func (s *sheet) top(p *core.Paper) panel {
	const indent = "  "
	w, stage, state := s.inside(1)-len(indent), core.Draft, strings.ToLower(p.State)
	look, sign := tone(stage), "○ "
	if q := s.v.Doc.Pull; q != nil {
		stage, state = q.Stage, q.State
		look, sign = tone(stage), mark(stage)+" "
	} else if p.State == "MERGED" {
		look, sign = Style{Bold: true, FG: lilac}, "✓ "
	}
	word := tinted(state, look.FG)
	var lines []ends
	titles := wrap(oneLine(p.Title), max(12, w-Width(word.text)-1))
	alone := Width(word.text) > w/2 // a long word has a row of its own
	if alone {
		titles = wrap(oneLine(p.Title), w)
	}
	for i, l := range titles {
		e := left(bit{indent, look}, bit{l, strong})
		if i == 0 {
			e.left[0].text = sign
			if !alone {
				e.right = []bit{word}
			}
		}
		lines = append(lines, e)
	}
	if alone {
		lines = append(lines, left(bit{indent, soft}, bit{clip(word.text, w), word.Style}))
	}
	facts := []bit{{fmt.Sprintf("%s #%d", p.Repo, p.Number), Style{FG: softer, Bold: true}}, {"by " + p.Author, soft}}
	if !p.Made.IsZero() {
		facts = append(facts, bit{"opened " + ago(s.v.Picture.Now, p.Made), soft})
	}
	if p.Branch != "" && p.Base != "" {
		facts = append(facts, bit{p.Branch + " → " + p.Base, soft})
	}
	if p.Behind {
		facts = append(facts, bit{"behind " + p.Base, Style{FG: warn}})
	}
	for _, l := range p.Labels {
		facts = append(facts, bit{l, soft})
	}
	for _, r := range pack(facts, " · ", w, 0) {
		lines = append(lines, left(append([]bit{{indent, soft}}, r...)...))
	}
	if at := s.v.about(); s.v.Doc.Pull != nil && still(at, w) != "" {
		text := "its session still works: it may push again"
		if len(at) > 1 {
			text = still(at, w) + ": they may push again"
		}
		for _, l := range wrap(text, w) {
			lines = append(lines, left(bit{indent + l, Style{FG: warn}}))
		}
	}
	return panel{edge: rules, side: look.FG, foot: none, lines: lines}
}

// about gives the sessions of the repository of a pull request.
func (v View) about() []core.Session {
	repo, _ := v.Picture.Repo(v.Doc.Ref.In)
	return v.Picture.In(repo)
}

// origins are the sessions and the tasks that a pull request comes from. Each is a tile that leads there.
func (s *sheet) origins(p *core.Paper) (out []panel) {
	n := 1
	tasks := s.tasksOf()
	at := s.v.about()
	if s.W >= 70 && len(tasks)+len(at) > 1 {
		n = 2
	}
	w := s.inside(n)
	for _, x := range at {
		out = append(out, s.sessionTile(x, w))
	}
	for _, x := range tasks {
		out = append(out, s.taskTile(x.board, x.task, w))
	}
	return out
}

// sessionTile leads to a session: to its pane if the terminal can show that, and otherwise to its page.
func (s *sheet) sessionTile(x core.Session, w int) panel {
	t := panel{edge: rules, foot: none, do: Action{Kind: OpenSession, Session: x.ID}}
	to := "open ›"
	if x.Pane != "" && s.v.Can.Why(core.Focus) == "" {
		to, t.do = "go to its pane ›", Action{Kind: GoToPane, Session: x.ID}
	}
	sign := bit{"○ ", soft}
	switch {
	case x.Waiting():
		sign = s.waits()
	case x.State == core.Working:
		sign = s.works()
	}
	t.lines = []ends{leads("SESSION", to)}
	for i, r := range pack(append([]bit{{oneLine(x.Name), strong}}, standing(s.v.Picture.Now, x)...), " · ", w-2, 0) {
		if i > 0 {
			sign.text = "  "
		}
		t.lines = append(t.lines, left(append([]bit{sign}, r...)...))
	}
	what := bit{cmp.Or(oneLine(x.Now), lastWords(x)), Style{FG: softer}}
	if tree, known := s.v.Picture.TreeOf(x); known && x.State == core.AtRest && tree.Err == nil {
		what = bit{"It left nothing uncommitted", Style{FG: softer}}
		if tree.Changed > 0 {
			what = bit{fmt.Sprintf("%d changed, not committed", tree.Changed), Style{FG: warn}}
		}
	}
	if what.text != "" {
		for _, l := range inTwo(what.text, w-2) {
			t.lines = append(t.lines, left(bit{"  " + l, what.Style}))
		}
	}
	return t
}

type boardTask struct {
	board core.Board
	task  core.Task
}

// tasksOf are the tasks on whose branch the pull request is.
func (s *sheet) tasksOf() (out []boardTask) {
	for _, b := range s.v.Picture.Boards() {
		for _, t := range b.Tasks {
			if q, there := s.v.Picture.PullFor(b, t); there && q.Ref == s.v.Doc.Ref {
				out = append(out, boardTask{b, t})
			}
		}
	}
	return out
}

// reading is what the pull request says, with the checks beside it if there is room.
func (s *sheet) reading(p *core.Paper) {
	if s.W < 110 {
		s.words(ticked(p.Text), s.W)
		s.gap()
		s.checks(p, 1, s.W-2)
		s.gap()
		return
	}
	from, lw := s.y, (s.W-3)*3/5
	s.words(ticked(p.Text), lw)
	end := s.y
	s.y = from
	s.checks(p, lw+2, s.W-lw-3)
	s.y = max(s.y, end)
	s.gap()
}

// words puts a text on the sheet that is as wide as it says.
func (s *sheet) words(list []core.Paragraph, w int) { s.wordsAt(0, list, w) }

// wordsAt is that from a column on.
func (s *sheet) wordsAt(x int, list []core.Paragraph, w int) {
	for len(list) > 0 && strings.TrimSpace(joined(list[0])) == "" {
		list = list[1:]
	}
	f := blank(w, 40) // high enough for the margins of a usual pane
	rows := f.lay(list)
	f = blank(w, max(40, len(rows)))
	f.top = 0
	f.paint(list, rows, 0, 0, len(rows))
	s.grow(len(rows))
	for y := range rows {
		copy(s.Rows[s.y+y][x:], f.Rows[y])
	}
	for _, t := range f.Taps {
		t.X, t.Y = t.X+x, t.Y+s.y
		s.Taps = append(s.Taps, t)
	}
	s.y += len(rows)
}

// ticked turns the dashes under a heading "Checked" into green ticks.
func ticked(list []core.Paragraph) []core.Paragraph {
	out, under := slices.Clone(list), false
	for i, p := range out {
		text := strings.TrimSpace(joined(p))
		if len(p.Spans) == 1 && p.Spans[0].Bold && text != "" {
			under = strings.EqualFold(text, "checked")
			continue
		}
		if !under || len(p.Spans) == 0 {
			continue
		}
		first := p.Spans[0]
		for _, dash := range []string{"- ", "– ", "• "} {
			if rest, is := strings.CutPrefix(first.Text, dash); is {
				first.Text = rest
				out[i].Spans = append([]core.Span{{Text: "✓ ", FG: good, Bold: true}, first}, p.Spans[1:]...)
				break
			}
		}
	}
	return out
}

// checks names the checks once: a bar with a piece for each, how they stand, and which. What failed or runs is always
// named, and of those that passed the slowest.
func (s *sheet) checks(p *core.Paper, x, w int) {
	now := s.v.Picture.Now
	list := core.InOrder(p.Checks, now)
	n := map[core.Going]int{}
	var began, ended time.Time
	for _, c := range list {
		n[c.How]++
		if !c.Began.IsZero() && (began.IsZero() || c.Began.Before(began)) {
			began = c.Began
		}
		if c.Ended.After(ended) {
			ended = c.Ended
		}
	}
	row := func(l ends) {
		s.grow(1)
		s.ends(x, s.y, w, l)
		s.y++
	}
	var facts []bit
	add := func(k core.Going, word string, c Color) {
		if n[k] > 0 {
			facts = append(facts, bit{fmt.Sprintf("%d %s", n[k], word), Style{FG: c}})
		}
	}
	add(core.Broken, "failing", bad)
	add(core.GivenUp, "cancelled", quiet)
	add(core.Runs, "running", calm)
	switch {
	case len(list) == 0:
		facts = []bit{{"none", soft}}
	case len(facts) == 0:
		facts = []bit{{fmt.Sprintf("all %d passed", len(list)), Style{FG: good}}}
		if len(list) == 1 {
			facts[0].text = "it passed"
		}
	case n[core.Runs] > 0:
		facts = append(facts, bit{fmt.Sprintf("%d of %d", len(list)-n[core.Runs], len(list)), soft})
	default:
		add(core.Passed, "passed", quiet)
	}
	if n[core.Runs] > 0 {
		ended = now
	}
	if !began.IsZero() && ended.After(began) {
		facts = append(facts, bit{took(ended.Sub(began)), soft})
	}
	name := []bit{{"CHECKS", Style{FG: quiet, Bold: true}}}
	said := pack(facts, " · ", w-1, 0)
	if len(said) == 1 && length(said[0])+length(name) < w {
		row(ends{left: name, right: said[0]})
	} else {
		row(ends{left: name})
		for _, r := range said {
			row(ends{left: r})
		}
	}
	if len(list) == 0 {
		return
	}
	row(ends{left: s.pieces(p.Checks, w)})
	s.gap()
	passed := 0
	for i, c := range list {
		look, sign, time := Style{FG: good}, "✓ ", took(c.Took(now))
		switch c.How {
		case core.Broken:
			look, sign = Style{FG: bad}, "✗ "
			if time != "" {
				time = "failed after " + time
			}
		case core.GivenUp:
			look, sign, time = soft, "○ ", "cancelled"
		case core.Runs:
			look, sign = s.works().Style, "◌ "
		case core.Passed:
			if left := len(list) - i; passed == slowest && left > 1 {
				rest := fmt.Sprintf("  and %d more, all passed", left)
				row(ends{left: []bit{{rest, soft}}})
				return
			}
			passed++
		}
		right := []bit{{time, soft}}
		if c.How == core.Broken {
			right[0].FG = bad
		}
		names := wrap(c.Name, max(8, w-3-length(right)))
		for k, l := range names {
			if k > 0 {
				sign, right = "  ", nil
			}
			row(ends{left: []bit{{sign, look}, {l, normal}}, right: right})
		}
	}
}

// took is how long something was, or "" if that is not known.
func took(d time.Duration) string {
	switch {
	case d <= 0:
		return ""
	case d < time.Minute:
		return fmt.Sprintf("%d s", max(1, int(d.Seconds())))
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	}
	return fmt.Sprintf("%d h %d min", int(d.Hours()), int(d.Minutes())%60)
}

// pieces is a bar with a piece for each check. While some run, the colours of the name go through what is done, and a
// light walks through each piece that runs.
func (s *sheet) pieces(list []core.Run, w int) (out []bit) {
	list = slices.SortedStableFunc(slices.Values(list), func(a, b core.Run) int { // what runs stands at the end
		return cmp.Compare(btoi(a.How == core.Runs), btoi(b.How == core.Runs))
	})
	n := len(list)
	if !slices.ContainsFunc(list, func(c core.Run) bool { return c.How != core.Passed }) {
		return []bit{{strings.Repeat("▄", w), Style{FG: good}}}
	}
	gap := 1
	if 2*n-1 > w {
		gap = 0
	}
	runs, beat := slices.ContainsFunc(list, func(c core.Run) bool { return c.How == core.Runs }), 0
	if s.v.Moves {
		beat = s.v.Beat
	}
	at := 0
	for i, c := range list {
		to := (i + 1) * (w + gap) / n
		long := to - gap - at
		for k := range max(0, long) {
			var col Color
			switch c.How {
			case core.Broken:
				col = bad
			case core.GivenUp:
				col = quiet
			case core.Runs:
				col = mix(track, calm, 0.28)
				if beat > 0 {
					far := (0.5-0.5*math.Cos(float64(beat)/Beats*1.6+float64(i)*1.1))*float64(long-1) - float64(k)
					col = mix(col, calm, 0.85*math.Exp(-far*far/1.7))
				}
			default:
				if col = darker(good, barDim); runs {
					col = darker(shade(at+k, 16, beat), barDim)
				}
			}
			out = append(out, bit{"▄", Style{FG: col}})
		}
		if gap > 0 && i < n-1 {
			out = append(out, bit{" ", soft})
		}
		at = to
	}
	return out
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// files has a card for each file, and one for all changes together.
func (s *sheet) files(p *core.Paper) {
	if p.AllFiles == 0 {
		return
	}
	of := fmt.Sprintf("%s#%d", p.Repo, p.Number)
	diff := func(name string) Action {
		return Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefDiff, Name: name, In: of}}
	}
	counts := []bit{{fmt.Sprintf("+%d", p.Added), Style{FG: good}}, {fmt.Sprintf(" −%d", p.Removed), Style{FG: bad}}, {" · " + count(p.AllFiles, "file"), soft}}
	head := ends{left: []bit{{"FILES  ", Style{FG: quiet, Bold: true}}}}
	const most = 24
	if long := min(most, s.W-4-length(head.left)-length(counts)-2); long >= 6 && p.Added+p.Removed > 0 {
		green := int(math.Round(float64(long*p.Added) / float64(p.Added+p.Removed)))
		if p.Added > 0 && p.Removed > 0 {
			green = min(long-1, max(1, green))
		}
		head.left = append(head.left, bit{strings.Repeat("▄", green), Style{FG: good}}, bit{strings.Repeat("▄", long-green), Style{FG: bad}}, bit{"  ", soft})
	}
	head.left = append(head.left, counts...)
	const hint = "tap one for its changes"
	if length(head.left)+Width(hint)+2 <= s.W-4 {
		head.right = []bit{{hint, soft}}
	}
	s.line(1, head)

	n := 1
	switch {
	case s.W >= 150:
		n = 3
	case s.W >= 90:
		n = 2
	}
	w := s.inside(n)
	shown := p.Files
	if len(shown) > firstFiles+1 && !s.v.AllFiles {
		shown = shown[:firstFiles]
	}
	arrow := bit{"  ›", Style{FG: softer}}
	var cards []panel
	for _, x := range shown {
		right := []bit{{fmt.Sprintf("+%d", x.Added), Style{FG: good}}, {fmt.Sprintf(" −%d", x.Removed), Style{FG: bad}}, arrow}
		c := panel{edge: rules, do: diff(x.Path)}
		for i, l := range wrap(x.Path, max(8, w-3-length(right))) {
			e := left(bit{"  ", soft}, bit{l, strong})
			if i == 0 {
				e.left[0].text, e.right = "± ", right
			}
			c.lines = append(c.lines, e)
		}
		cards = append(cards, c)
	}
	if left := len(p.Files) - len(shown); left > 0 {
		cards = append(cards, panel{edge: rules, do: Action{Kind: AllFiles}, lines: []ends{{left: []bit{{count(left, "more file"), strong}}, right: []bit{{"show all", Style{FG: softer}}, arrow}}}})
	}
	all := "all changes together"
	if unnamed := p.AllFiles - len(p.Files); unnamed > 0 {
		all = fmt.Sprintf("all changes together, also in %s that GitHub does not name here", count(unnamed, "file"))
	}
	last := panel{edge: rules, do: diff("")}
	for i, l := range wrap(all, w-4) {
		e := left(bit{l, normal})
		if i == 0 {
			e.right = []bit{arrow}
		}
		last.lines = append(last.lines, e)
	}
	s.panels(append(cards, last), n)
}

// act is a button below a page.
type act struct {
	name   string
	do     Action
	main   bool // the thing to do
	off    bool
	picked bool // it is the one that was chosen
	alone  bool // it has a row of its own
}

// actsOf are the buttons that do something to a pull request. At most one of them is the thing to do.
func (f *Frame) actsOf(v View) (out []act) {
	web := act{name: "Open on GitHub", do: Action{Kind: OpenWeb}}
	q := v.Doc.Pull
	if q == nil {
		return []act{web}
	}
	var open []core.Session
	for _, s := range v.about() {
		if s.Pane != "" {
			open = append(open, s)
		}
	}
	if len(open) == 0 {
		return []act{web}
	}
	for _, m := range q.Messages() {
		a := act{name: m.Name, do: Action{Kind: Choose, Session: open[0].ID, Answer: m.Words}, main: m.Main}
		if len(open) > 1 {
			a.do = Action{Kind: Which, Answer: m.Words}
		}
		if !slices.ContainsFunc(open, func(s core.Session) bool { return s.Not(m) == "" }) {
			a.off, a.main = true, false
			a.name += notYet(open)
		}
		out = append(out, a)
	}
	if len(out) > 1 && out[0].off && !out[1].off && q.Stage == core.Ready { // until it can be asked to merge, the question is the thing to do
		out[1].main = true
		out[0], out[1] = out[1], out[0]
	}
	out = append(out, web)
	if q.Stage == core.Running {
		out = append(out, act{name: fmt.Sprintf("Merge #%d: not yet, %s", q.Number, count(q.Checks-q.Done, "check")+runs(q.Checks-q.Done)), off: true})
	}
	return out
}

// notYet says why none of these sessions can be asked now, if it is what they do.
func notYet(open []core.Session) string {
	all := func(state core.State) bool {
		return !slices.ContainsFunc(open, func(s core.Session) bool { return s.State != state })
	}
	switch {
	case all(core.Working) && len(open) > 1:
		return ": not yet, they work"
	case all(core.Working):
		return ": not yet, it works"
	case all(core.Asking) && len(open) == 1:
		return ": not yet, it asks you"
	}
	return ""
}

func runs(n int) string {
	if n == 1 {
		return " runs"
	}
	return " run"
}

// shelf is a row of buttons.
type shelf struct {
	acts []act
	high int
}

// shelves puts buttons into rows, at most so many beside each other and only if all their words have room. It gives the
// rows that all of them need, with the rule above.
func (f *Frame) shelves(list []act, most int) (out []shelf, all int) {
	pad := 1 // rows above and below a name
	if f.H < 30 {
		pad = 0
	}
	room := func(n int) int { return max(4, (f.W-2-(n-1))/n-4) }
	for _, a := range list {
		at := len(out) - 1
		if at >= 0 && !a.alone && !out[at].acts[0].alone && len(out[at].acts) < most {
			row := append(slices.Clone(out[at].acts), a)
			if !slices.ContainsFunc(row, func(a act) bool { return Width(a.name) > room(len(row)) }) {
				out[at].acts = row
				continue
			}
		}
		out = append(out, shelf{[]act{a}, len(wrap(a.name, room(1))) + 2*pad})
	}
	all = 1
	for i, r := range out {
		if all += r.high; pad == 0 && i > 0 { // or they would be one
			all++
		}
	}
	return out, all
}

// acts draws the buttons of a page from a row on.
func (f *Frame) acts(list []act, most int, chosen string, y int) {
	rows, _ := f.shelves(list, most)
	f.put(1, y, strings.Repeat("─", max(0, f.W-2)), Style{FG: rules})
	y++
	for _, r := range rows {
		w, x := f.W-2-(len(r.acts)-1), 1
		for i, a := range r.acts {
			bw := w / len(r.acts)
			if i == len(r.acts)-1 {
				bw = f.W - 1 - x
			}
			look, edge := Style{FG: textFG, Bold: true}, rules
			switch {
			case a.off:
				look = Style{FG: offFG}
			case a.picked:
				look.FG, edge = calm, calm
			case a.main, chosen != "" && a.do.Answer == chosen:
				look = Style{FG: rgb(214, 245, 208), BG: darker(good, 0.55), Bold: true}
			}
			if f.H < 30 && look.BG == (Color{}) {
				look.BG = chipBG
			}
			var lines []line
			for _, l := range wrap(a.name, bw-4) {
				lines = append(lines, line{l, look})
			}
			if look.BG == (Color{}) {
				f.outline(x, y, bw, r.high, edge)
				for i, l := range lines {
					f.put(x+(bw-Width(l.text))/2, y+1+i, l.text, look)
				}
			} else {
				f.block(x, y, bw, r.high, look.BG, lines, true)
			}
			if !a.off {
				f.Taps = append(f.Taps, Tap{X: x, Y: y, W: bw, H: r.high, Do: a.do, Bar: true})
			}
			x += bw + 1
		}
		if y += r.high; f.H < 30 {
			y++
		}
	}
}

// paperRow is how many buttons may stand beside each other below a pull request.
func (f *Frame) paperRow() int {
	if f.W >= 90 {
		return 3
	}
	return 1
}
