package screen

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// briefed says whether what is open is a task that is shown on a page of its own. A pane of a few rows has no room for
// cards, and has its text.
func (f *Frame) briefed(v View) bool {
	return v.Doc != nil && v.Doc.Task != nil && v.Doc.Board != nil && v.Doc.Brief != nil && barHeight(f.H) > 1
}

// brief draws a task: its line from Home, what it asks, what belongs to it, and what it says. What a tap opens is a
// card, and what a button does stands below the page.
func (f *Frame) brief(v View) {
	b, t := *v.Doc.Board, *v.Doc.Task
	s := &sheet{Frame: *blank(f.W, 0), v: v}
	s.panels([]panel{s.headOf(b, t)}, 1)
	s.gap()
	if asksNow(b, t) {
		s.panels([]panel{s.askedOn(t)}, 1)
		s.gap()
	}
	if x, waits := v.tryOf(b, t); waits {
		s.panels([]panel{s.triedOn(t, x)}, 1)
		s.gap()
	}
	if tiles := s.beginnings(b, t); len(tiles) > 0 {
		s.panels(tiles, s.placed(len(tiles)))
		s.gap()
	}
	f.Above = s.y
	if v.Above > 0 && v.Scroll > 0 { // a tile or a question that came or went must not move what the user reads
		s.v.Scroll = max(0, v.Scroll+f.Above-v.Above)
	}
	s.tells(b, t, *v.Doc.Brief)
	if facts := s.dates(b, t); len(facts) > 0 {
		s.gap()
		for _, r := range pack(facts, " · ", s.W-4, 0) {
			s.line(2, left(r...))
		}
	}
	top, end := 0, max(0, f.floor()-f.taken)
	if v.Failed != "" { // it stays while the rest scrolls
		why := &sheet{Frame: *blank(f.W, 0), v: v}
		why.warnings([]string{v.Failed})
		top = min(why.y, end)
		copy(f.Rows[:top], why.Rows)
	}
	f.show(s, top, end)
	if list := v.briefActs(); len(list) > 0 {
		f.acts(list, f.briefRow(v), "", end)
	}
}

// briefActs are the buttons that do something with a task. While the user writes, the one that sends is there instead.
func (v View) briefActs() []act {
	if v.Doc.Task.Path == "" || v.Writing != nil {
		return nil
	}
	return append(append(v.answerActs(), v.tryActs()...), act{name: "Open its file", do: Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefFile, Name: v.Doc.Task.Path}}})
}

// asksNow says whether a task waits on the user. A question on one that is done holds up nothing, and stands in its text.
func asksNow(b core.Board, t core.Task) bool {
	return hasQuestion(t) && b.Phase(t.Status) != core.Done
}

// named is the status of a task. The usual ones are written as elsewhere in Lens, and others as the project has them.
func named(b core.Board, t core.Task) string {
	if p := string(b.Phase(t.Status)); strings.EqualFold(p, strings.TrimSpace(t.Status)) {
		return p
	}
	return oneLine(t.Status)
}

// since is how a task stands, and since when.
func (s *sheet) since(b core.Board, t core.Task) string {
	name, now := named(b, t), s.v.Picture.Now
	switch p := b.Phase(t.Status); {
	case t.Moved.IsZero():
	case p == core.Done:
		return name + " " + ago(now, t.Moved)
	case p == core.Doing, p == core.ToVerify:
		return name + " " + strings.TrimSuffix(lasting(now, t.Moved), " 0 min")
	}
	return name
}

// headOf is the task as Home has it, with all that is known about it. It leads to the board.
func (s *sheet) headOf(b core.Board, t core.Task) panel {
	const indent = "  " // as wide as the sign
	w, stands := s.inside(1), s.since(b, t)
	facts := []bit{{oneLine(b.Name), Style{FG: softer, Bold: true}}}
	add := func(before, text, after string) {
		if text != "" {
			facts = append(facts, bit{before + oneLine(text) + after, soft})
		}
	}
	out, word := panel{edge: rules, side: quiet, foot: none, do: openBoard(b)}, pill(stands, softer, chipBG)
	switch p := b.Phase(t.Status); {
	case asksNow(b, t):
		out.side, word = warm, pill(strings.TrimSpace("waits on you "+s.waited(t)), ink, warm)
		add("", stands, "")
	case p == core.Done:
		out.side, word = good, tinted(stands, good)
	case p == core.Doing:
		out.side, word = calm, tinted(stands, calm)
	case p == core.ToVerify:
		out.side, word = blue, tinted("waits for your try", blue)
		add("", stands, "")
	}
	add("", t.Priority, " priority")
	add("milestone ", t.Milestone, "")
	add("", strings.Join(t.Labels, ", "), "")
	add("given to ", strings.Join(t.Assignees, ", "), "")
	add("part of ", t.Parent, "")

	switch {
	case strings.TrimSpace(word.text) == "":
		out.lines = s.named(b, t, w, nil)
	case Width(word.text) > w/2: // it has rows of its own
		out.lines = s.named(b, t, w, nil)
		for _, l := range wrap(strings.TrimSpace(word.text), w-len(indent)-2) {
			out.lines = append(out.lines, left(bit{indent, soft}, pill(l, word.FG, word.BG)))
		}
	default:
		out.lines = s.named(b, t, w, []bit{word})
	}
	way := bit{"board ›", Style{FG: softer}}
	for i, r := range pack(facts, " · ", w-len(indent)-Width(way.text)-1, 0) {
		l := left(append([]bit{{indent, soft}}, r...)...)
		if i == 0 {
			l.right = []bit{way}
		}
		out.lines = append(out.lines, l)
	}
	return out
}

// waited is how long the first of the open questions has no answer, or "" if one does not say it.
func (s *sheet) waited(t core.Task) string {
	first := slices.MinFunc(t.Asks, func(a, b core.Question) int { return a.At.Compare(b.At) })
	if first.At.IsZero() {
		return ""
	}
	return strings.TrimSuffix(lasting(s.v.Picture.Now, first.At), " 0 min")
}

// askedOn has the open questions of a task.
func (s *sheet) askedOn(t core.Task) panel {
	out := panel{edge: warm, side: warm, foot: none, lines: []ends{left(bit{"IT ASKS YOU", Style{FG: quiet, Bold: true}})}}
	for i, q := range t.Asks {
		if i > 0 {
			out.lines = append(out.lines, ends{})
		}
		number := ""
		if len(t.Asks) > 1 && q.Number > 0 {
			number = fmt.Sprintf("Q%d ", q.Number)
		}
		for k, l := range wrap(oneLine(q.Text), s.inside(1)-Width(number)) {
			if k > 0 {
				number = strings.Repeat(" ", Width(number))
			}
			out.lines = append(out.lines, left(bit{number, Style{FG: warm, Bold: true}}, bit{l, strong}))
		}
		who := "asked"
		if q.By != "" {
			who += " by " + oneLine(q.By)
		}
		if !q.At.IsZero() {
			who += " " + ago(s.v.Picture.Now, q.At)
		}
		if who == "asked" {
			continue
		}
		for _, l := range wrap(who, s.inside(1)) {
			out.lines = append(out.lines, left(bit{l, soft}))
		}
	}
	if why := s.v.uneditable(t); why != "" {
		out.lines = append(out.lines, ends{})
		for _, l := range wrap(why+"answer this", s.inside(1)) {
			out.lines = append(out.lines, left(bit{l, soft}))
		}
	}
	return out
}

// triedOn says what the user is to try, and what each of the two answers does.
func (s *sheet) triedOn(t core.Task, x trial) panel {
	out := panel{edge: blue, side: blue, foot: none, lines: []ends{left(bit{"YOUR TRY", Style{FG: quiet, Bold: true}})}}
	add := func(text string, look Style) {
		for _, l := range wrap(oneLine(text), s.inside(1)) {
			out.lines = append(out.lines, left(bit{l, look}))
		}
	}
	rest := len(t.Criteria) - t.Met() - 1
	well := "it is ticked and " + t.ID + " is " + x.works.To + "."
	switch {
	case len(t.Criteria) == 0:
		add("It has no criteria.", strong)
	case x.at < 0:
		add("All criteria are met.", strong)
	default:
		add(t.Criteria[x.at].Text, strong)
	}
	switch {
	case x.why != "":
		add(x.why+"take your answer", soft)
		return out
	case x.at < 0:
		well = t.ID + " is " + x.works.To + "."
	case rest > 0:
		well = fmt.Sprintf("it is ticked, and %d more %s left to try.", rest, map[bool]string{true: "is", false: "are"}[rest == 1])
	}
	add("If it works, "+well, soft)
	add("If it does not, you write what you saw, and "+t.ID+" goes back to "+x.failed.To+".", soft)
	return out
}

// beginnings are where a task is worked on and what comes before it. Each is a tile that leads there.
func (s *sheet) beginnings(b core.Board, t core.Task) (out []panel) {
	p := s.v.Picture
	at, needs := p.At(b, t), b.Needed(t)
	pull, there := p.PullFor(b, t)
	w := s.inside(s.placed(len(at) + btoi(there) + len(needs)))
	for _, x := range at {
		out = append(out, s.sessionTile(x, w))
	}
	if there {
		out = append(out, s.pullTile(pull, w))
	}
	for _, x := range needs {
		out = append(out, s.needTile(b, t, x, w))
	}
	return out
}

// needTile is a task that has to be done before this one, and says whether it still holds it. One of which Lens only
// knows the number leads nowhere.
func (s *sheet) needTile(b core.Board, t core.Task, x core.Wait, w int) panel {
	out := panel{edge: rules, foot: none, do: openTask(b, x.Task), lines: []ends{leads("NEEDS FIRST", "open ›")}}
	facts := []bit{{s.since(b, x.Task), soft}}
	switch {
	case x.Missing:
		facts = []bit{{"not read, so it may still hold this task", Style{FG: warn}}}
	case x.Away:
		facts = []bit{{"done, and off the board", soft}}
	}
	if x.Missing || x.Away {
		sign := bit{"✓ ", Style{FG: good, Bold: true}}
		if x.Missing {
			sign = bit{"○ ", Style{FG: warn}}
		}
		out.do, out.lines = Action{}, []ends{leads("NEEDS FIRST", ""), left(sign, bit{x.ID, strong})}
	} else {
		out.lines = append(out.lines, s.named(b, x.Task, w, nil)...)
	}
	switch holding := b.Waits(t); {
	case b.Phase(t.Status) == core.Done, x.Missing:
	case len(holding) == 0:
		facts = append(facts, bit{"nothing holds this task", soft})
	case slices.ContainsFunc(holding, func(o core.Wait) bool { return o.Key == x.Key && o.ID == x.ID }):
		facts = append(facts, bit{"still holds this task", Style{FG: warn}})
	}
	for _, r := range pack(facts, " · ", w-2, 0) {
		out.lines = append(out.lines, left(append([]bit{{"  ", soft}}, r...)...))
	}
	return out
}

// tells is the text of a task with its lists: beside it if there is room, and before it on a phone.
func (s *sheet) tells(b core.Board, t core.Task, say core.Brief) {
	lists, text := len(t.Criteria)+len(t.Finishing) > 0, len(say.Text) > 0
	if s.W < 110 || !lists {
		if lists {
			s.lists(b, t, say, 0, s.W)
		}
		if lists && text {
			s.gap()
		}
		s.words(say.Text, min(s.W, lastRead))
		return
	}
	from, x, w := s.y, 0, (s.W-3)/2
	if text {
		s.words(say.Text, min(w, lastRead))
		x, w = w, s.W-w
	}
	end := s.y
	s.y = from
	s.lists(b, t, say, x, w)
	s.y = max(s.y, end)
}

// lists are the criteria of a task with their bar, and below them its definition of done.
func (s *sheet) lists(b core.Board, t core.Task, say core.Brief, x, w int) {
	head := func(name string, list []core.Check, what string) {
		s.grow(1)
		s.ends(x+2, s.y, w-4, ends{left: []bit{{name, Style{FG: quiet, Bold: true}}}, right: s.howFar(b, t, list, what)})
		s.y++
	}
	if len(t.Criteria) > 0 {
		head("CRITERIA", t.Criteria, " checked")
		for row := range slices.Chunk(s.inPieces(b, t, w-4), w-4) {
			s.grow(1)
			s.ends(x+2, s.y, w-4, left(row...))
			s.y++
		}
		s.gap()
		s.boxes(b, t, core.TickCriterion, t.Criteria, say.Criteria, x, w)
	}
	if len(t.Finishing) > 0 {
		if len(t.Criteria) > 0 {
			s.gap()
		}
		head("DONE MEANS", t.Finishing, "")
		s.boxes(b, t, core.TickFinishing, t.Finishing, say.Finishing, x, w)
	}
	if why := s.v.uneditable(t); why != "" {
		s.gap()
		s.wordsAt(x, []core.Paragraph{{Spans: []core.Span{{Text: why + "tick this", Style: soft}}}}, w)
	}
}

// boxes draws the lines of a list. What is met is ticked and quiet. If they are done one after the other, the first one
// that is not met is the next, and the others wait. In a task to verify it is the one to try. All of them leave room for
// that word, or a text would get another number of rows when it is met. Each one that Backlog.md can change is a card.
func (s *sheet) boxes(b core.Board, t core.Task, kind core.EditKind, list []core.Check, says []core.Paragraph, x, w int) {
	word, next, room := "next", -1, 0
	try, waits := s.v.tryOf(b, t)
	if waits {
		word = "try this"
	}
	if kind == core.TickCriterion {
		room = Width(word) + 2
		next = slices.IndexFunc(list, func(c core.Check) bool { return !c.Checked })
	}
	var rows []core.Paragraph
	for i, c := range list {
		p, sign, look := core.Paragraph{Indent: 2}, core.Span{Text: "○ ", FG: quiet}, Style{FG: quiet}
		switch {
		case c.Checked:
			sign.Text, sign.FG, look.FG = "✓ ", good, softer
		case i == next:
			sign.FG, sign.Bold = calm, true
		}
		p.Spans = append(p.Spans, sign)
		for _, a := range says[i].Spans {
			if i == next {
				a.Bold = true
			} else {
				a.Style = look
			}
			p.Spans = append(p.Spans, a)
		}
		card := c.Place > 0 && s.v.uneditable(t) == ""
		if i != next && !card {
			rows = append(rows, p)
			continue
		}
		if len(rows) > 0 {
			s.wordsAt(x, rows, w-room)
			rows = nil
		}
		if card {
			says, e := "", ticks(kind, t, c)
			if i == next {
				says = word
			}
			if waits && i == next {
				e = try.works // the same as its button
			}
			s.box(p, e, says, room, x, w)
			continue
		}
		at := s.y
		s.wordsAt(x, []core.Paragraph{p}, w-room)
		s.put(x+w-room, at, word, Style{FG: calm})
	}
	if len(rows) > 0 {
		s.wordsAt(x, rows, w-room)
	}
}

// dates says when a task was made, and when it changed since then.
func (s *sheet) dates(b core.Board, t core.Task) (out []bit) {
	add := func(what string, at time.Time) {
		out = append(out, bit{what + " " + ago(s.v.Picture.Now, at), soft})
	}
	if !t.Created.IsZero() {
		add("made", t.Created)
	}
	moved, changed := t.Moved.After(t.Created), t.Updated.After(t.Created)
	if moved && changed && t.Moved.Equal(t.Updated) { // an older file has one time for all of it
		add("changed", t.Updated)
		return out
	}
	if moved {
		to := named(b, t)
		if strings.HasPrefix(to, "to ") {
			to = "“" + to + "”"
		}
		add("moved to "+to, t.Moved)
	}
	if changed {
		add("text changed", t.Updated)
	}
	return out
}

// howFar says how many lines of a list of a task are met, or nothing if it has none.
func (s *sheet) howFar(b core.Board, t core.Task, list []core.Check, what string) []bit {
	n, met := len(list), core.Met(list)
	if n == 0 {
		return nil
	}
	words := bit{fmt.Sprintf("%d of %d%s", met, n, what), soft}
	if met == n {
		last := bit{words.text, Style{FG: good}}
		if n > 1 {
			last.text = fmt.Sprintf("all %d%s", n, what)
		}
		words = s.v.gauge(Bar{Ref: b.TaskRef(t)}, Criteria(list), false).said(words, last)
	}
	return []bit{words}
}

// inPieces is the bar of the criteria of a task: a piece for each, all of the same length. If there is
// no room for them all in a row, a piece is half a column, and the bar can be longer than that row. When all are met the
// gaps close.
func (s *sheet) inPieces(b core.Board, t core.Task, room int) []bit {
	n, long := len(t.Criteria), (room+1)/len(t.Criteria)-1
	at, w := make([][2]int, n), n
	for i := range at {
		at[i] = [2]int{2 * i, 2*i + 1} // the other half is the gap
		if long > 0 {
			at[i] = [2]int{2 * i * (long + 1), 2*i*(long+1) + 2*long}
			w = at[i][1] / 2
		}
	}
	g := s.v.gauge(Bar{Ref: b.TaskRef(t)}, Criteria(t.Criteria), false)
	if core.Met(t.Criteria) == n && (g.done() || w > room) { // in several rows it ends at once
		return allDone(min(w, max(room, 0)))
	}
	return g.pieces(at, w)
}
