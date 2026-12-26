package screen

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// rank is the order of the sessions that do not wait: those that work, those that finished, and the rest.
func rank(s core.Session) int {
	switch s.State {
	case core.Working:
		return 0
	case core.AtRest:
		return 1
	}
	return 2
}

// inRow is how many cards of sessions stand beside each other.
func inRow(w, cards int) int {
	switch {
	case w >= 200:
		return max(1, min(cards, 3))
	case w >= 90:
		return max(1, min(cards, 2))
	}
	return 1
}

// lastRows is how many rows of its last words a card has, when the one beside it is not taller. A question has more.
const lastRows = 2

func (s *sheet) cardsOf(list []core.Session, n int) {
	var cards []panel
	for some := range slices.Chunk(list, n) {
		from, tall := len(cards), 0
		for _, x := range some {
			c := s.session(x, n, lastRows)
			cards, tall = append(cards, c), max(tall, len(c.lines))
		}
		for i, x := range some { // the lower one of two shows more of its text
			if less := tall - len(cards[from+i].lines); less > 0 {
				cards[from+i] = s.session(x, n, lastRows+less)
			}
		}
	}
	s.panels(cards, n)
}

// breath lets a colour get darker and come back, once in some seconds. It stands still where a colour cannot fade.
func breath(v View, c Color, seconds, deep float64) Color {
	if !v.Moves || v.Few {
		return c
	}
	return mix(darker(c, deep), c, (math.Sin(2*math.Pi*float64(v.Beat)/(Beats*seconds))+1)/2)
}

// session is the card of one: a sign for its state and its name, how it stands and since when, what it asks or does or
// said last, and what belongs to it. All rows line up with the name.
func (s *sheet) session(x core.Session, n, rows int) panel {
	const indent = "  " // as wide as the sign
	p, w := s.v.Picture, s.inside(n)-len(indent)
	row := func(bits ...bit) ends { return left(append([]bit{{indent, soft}}, bits...)...) }

	out := panel{edge: rules, side: quiet, do: Action{Kind: OpenSession, Session: x.ID}}
	sign, act := s.v.sign(ofSession(x, p.Now)), pill("open ›", softer, chipBG)
	switch {
	case x.Waiting():
		act = pill("answer ›", ink, warm)
		out.edge, out.side = mix(darker(warm, 0.35), warm, pulse(s.v.Beat)), warm
		if x.NoTyping != "" {
			act = tinted("open ›", warm)
		}
	case x.State == core.Working:
		out.side = calm
	}

	names := wrap(oneLine(x.Name), w)
	if len(names) == 0 {
		names = []string{""}
	}
	for _, l := range names[:len(names)-1] {
		out.lines = append(out.lines, left(sign, bit{l, strong}))
		sign.text = indent
	}
	name := names[len(names)-1]
	stands, full := standing(p.Now, x), fullness(x)
	facts := pack(stands, " · ", w, Width(name)+2)
	first := []bit{sign, {name, strong}}
	if len(facts[0]) > 0 {
		first = append(append(first, bit{"  ", soft}), facts[0]...)
	}
	out.lines = append(out.lines, left(first...))
	// How full it is stands in the second row on every card, whatever fits beside the name.
	second := full
	switch {
	case len(facts) == 1: // all of the rest is beside the name
	case len(facts[0]) == 0:
		second = slices.Concat(stands[:1], full, stands[1:])
	default:
		second = append(second, stands[1:]...)
	}
	for _, r := range pack(second, " · ", w, 0) {
		if len(r) > 0 {
			out.lines = append(out.lines, row(r...))
		}
	}

	head := len(out.lines)
	say := func(text string, st Style, rows int) {
		if text == "" {
			return
		}
		for _, l := range inRows(text, w, rows) {
			out.lines = append(out.lines, row(bit{l, st}))
		}
	}
	says := func(st Style, rows int) {
		for _, l := range inRowsOf(lastLines(x), w, rows) {
			out.lines = append(out.lines, row(bit{l, st}))
		}
	}
	switch {
	case x.Waiting():
		say(asked(p, x), normal, rows+2)
		if x.NoTyping != "" {
			for _, l := range wrap(oneLine("No answers: "+x.NoTyping), w) {
				out.lines = append(out.lines, row(bit{l, soft}))
			}
		}
	case x.Now != "" || x.Agents > 0:
		doing := []bit{{oneLine(x.Now), normal}, {count(x.Agents, "agent"), Style{FG: calm}}}
		for _, r := range pack(doing, " · ", w, 0) {
			out.lines = append(out.lines, row(r...))
		}
		says(soft, rows)
	default:
		says(normal, rows)
	}

	// The last row has the button, and what is short enough to stand beside it.
	chips, signs := s.chips(x)
	var more []bit
	if q, why := p.Asked(x); x.State == core.Asking && why == "" {
		more = append(more, bit{count(len(q.Answers), "answer"), soft})
	}
	if t, known := p.TreeOf(x); known && x.State == core.AtRest && t.Err == nil && t.Changed > 0 {
		more = append(more, bit{fmt.Sprintf("%d changed, not committed", t.Changed), Style{FG: warn}})
	}
	room := w - 1 - Width(act.text)
	last, own := spaced(chips, more), 0
	above := func(pieces []bit, between string) {
		for _, r := range pack(pieces, between, w, 0) {
			if len(r) > 0 {
				out.lines, own = append(out.lines, row(led(r, chips, signs)...)), own+1
			}
		}
	}
	if s.W < 60 || length(last) > room {
		above(chips, " ")
		if last = more; length(more) > room {
			above(more, " · ")
			last = nil
		}
	}
	last = led(last, chips, signs)
	out.foot = 1 + own
	// Beside the last line, or it would be alone in a row. Where cards stand beside each other only a card of two rows does
	// that, and none that has room to spare, or its text would go down with the button.
	low := rows == lastRows && own == 0 && len(out.lines) <= head+1
	if end := &out.lines[len(out.lines)-1]; len(last) == 0 && (n == 1 || low) && length(end.left)+1+Width(act.text) <= s.inside(n) {
		end.right = []bit{act}
		return out
	}
	out.lines = append(out.lines, ends{left: append([]bit{{indent, soft}}, last...), right: []bit{act}})
	return out
}

func spaced(chips, more []bit) (out []bit) {
	for i, c := range append(slices.Clone(chips), more...) {
		if i > 0 {
			out = append(out, bit{" ", soft})
		}
		out = append(out, c)
	}
	return out
}

func count(n int, what string) string {
	switch n {
	case 0:
		return ""
	case 1:
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

// standing is what a session is at and since when.
func standing(now time.Time, x core.Session) (out []bit) {
	switch {
	case x.Waiting():
		out = append(out, bit{does(x), Style{FG: blue}}, bit{"waits " + lasting(now, x.Since), soft})
	case x.State == core.Working:
		prompt := bit{"last prompt " + agoText(now, x.Since), soft} // it says what it is: that is not how long it works
		if x.Began.IsZero() {
			out = append(out, bit{does(x), Style{FG: calm}}, prompt)
			break
		}
		out = append(out, bit{does(x) + " " + lasting(now, x.Began), Style{FG: calm}})
		if x.Began.Sub(x.Since).Abs() >= time.Minute {
			out = append(out, prompt)
		}
	case x.State == core.AtRest:
		out = append(out, bit{does(x) + " " + agoText(now, x.Since), soft})
	default: // nor what its time would mean
		out = append(out, bit{does(x), soft})
	}
	return out
}

// fullness is how full the context of a session is, or nothing if nobody knows.
func fullness(x core.Session) []bit {
	look := soft
	switch {
	case x.Full <= 0:
		return nil
	case x.Full >= fullContext:
		look = Style{FG: bad, Bold: true}
	case x.Full >= 75:
		look = Style{FG: warn, Bold: true}
	}
	return []bit{{fmt.Sprintf("context %d%%", x.Full), look}}
}

// chips name the tasks and the pull request that belong to a session, as far as its worktree says it, and their signs.
func (s *sheet) chips(x core.Session) (out, signs []bit) {
	p := s.v.Picture
	b, tasks := p.TasksOf(x)
	for _, t := range tasks {
		chip, sign := s.v.taskChip(b, t)
		out, signs = append(out, chip), append(signs, sign)
	}
	if q, ok := p.PullOf(x); ok {
		chip, sign := s.v.pullChip(q)
		out, signs = append(out, chip), append(signs, sign)
	}
	return out, signs
}

// pack puts pieces beside each other as long as there is room, with something between them, and begins a new row for the
// next one if there is none. The first row has something in it already. Only a piece that is wider than a row is broken.
func pack(pieces []bit, between string, w, used int) [][]bit {
	rows := [][]bit{nil}
	for _, p := range pieces {
		if p.text == "" {
			continue
		}
		at := len(rows) - 1
		gap := 0
		if len(rows[at]) > 0 {
			gap = Width(between)
		}
		if used > 0 && used+gap+Width(p.text) > w {
			rows, used, gap, at = append(rows, nil), 0, 0, at+1
		}
		if gap > 0 {
			rows[at] = append(rows[at], bit{between, soft})
		}
		lines := []string{p.text} // as it is, because a chip has a space at each end
		if Width(p.text) > w {
			lines = wrap(p.text, w)
		}
		for i, l := range lines {
			if i > 0 {
				rows, used, gap = append(rows, nil), 0, 0
			}
			rows[len(rows)-1] = append(rows[len(rows)-1], bit{l, p.Style})
			used += gap + Width(l)
		}
	}
	return rows
}
