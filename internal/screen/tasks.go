package screen

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// What leads to the tasks of a project, and to one of them.
const (
	OpenBoard ActionKind = "open a board"
	OpenTask  ActionKind = "open a task"
)

func openBoard(b core.Board) Action { return Action{Kind: OpenBoard, Ref: b.Ref()} }

func openTask(b core.Board, t core.Task) Action { return Action{Kind: OpenTask, Ref: b.TaskRef(t)} }

// stages is how many tasks are in each phase, or that nobody knows.
func stages(b core.Board) bit {
	if b.Err != nil {
		return bit{"✗ not read", Style{FG: bad}}
	}
	return bit{fmt.Sprintf("%d to do · %d in progress · %d done", len(b.In(core.ToDo)), len(b.In(core.Doing)), len(b.In(core.Done))), soft}
}

// boardFailures says what of a board could not be read.
func boardFailures(b core.Board) (out []string) {
	if b.Err != nil {
		out = append(out, b.Err.Error())
	}
	for _, u := range b.Unread {
		out = append(out, u.Name+": "+u.Err.Error())
	}
	return out
}

// groundFailures says which projects did not answer.
func groundFailures(p core.Picture) (out []string) {
	for _, g := range p.Grounds {
		if g.Boards.Err != nil {
			out = append(out, "Tasks of "+g.Name+" not read"+since(g.Boards.At)+": "+g.Boards.Err.Error())
		}
	}
	return out
}

// taskFailures is all that could not be read, with the name of its project.
func taskFailures(p core.Picture) []string {
	out := groundFailures(p)
	for _, b := range p.Boards() {
		for _, f := range boardFailures(b) {
			out = append(out, b.Name+": "+f)
		}
	}
	return out
}

// mark says whether somebody works on a task that is in progress, with the signs of a session, or whether it waits on the
// user: a session on it does, or a question on it has no answer.
func (s *sheet) mark(b core.Board, t core.Task) bit {
	at := s.v.Picture.At(b, t)
	m := bit{"○ ", soft}
	switch {
	case b.Phase(t.Status) == core.Done:
		m = bit{"✓ ", Style{FG: good}}
	case len(t.Asks) > 0, slices.ContainsFunc(at, core.Session.Waiting):
		m = s.waits()
	case slices.ContainsFunc(at, isWorking):
		m = s.works()
	case b.Phase(t.Status) == core.Doing:
		m = bit{"○ ", Style{FG: calm}}
	default:
		return m
	}
	m.Bold = true
	return m
}

func isWorking(x core.Session) bool { return x.State == core.Working }

// checked is how far a task is, or "" if nothing says it.
func checked(t core.Task) string {
	if len(t.Criteria) == 0 {
		return ""
	}
	return fmt.Sprintf("%d of %d checked", t.Met(), len(t.Criteria))
}

// with names the sessions in the worktrees of a task, or gives "".
func (s *sheet) with(b core.Board, t core.Task) string {
	var names []string
	for _, x := range s.v.Picture.At(b, t) {
		names = append(names, oneLine(x.Name))
	}
	switch len(names) {
	case 0:
		return ""
	case 1:
		return "session " + names[0]
	}
	return "sessions " + strings.Join(names, ", ")
}

func hasQuestion(t core.Task) bool { return len(t.Asks) > 0 }

// tasksAsking are the tasks that wait on the user: those with a question on them, in progress or to do.
func tasksAsking(b core.Board) (out []core.Task) {
	for _, t := range slices.Concat(b.In(core.Doing), b.In(core.ToDo)) {
		if hasQuestion(t) {
			out = append(out, t)
		}
	}
	return out
}

// tasks has a card for each project of Backlog.md: how much there is to do, and all that is in progress. Those with a
// task that waits on the user come first.
func (s *sheet) tasks() {
	p := s.v.Picture
	list, failed := p.Boards(), taskFailures(p)
	if len(list)+len(failed) == 0 {
		return
	}
	slices.SortStableFunc(list, func(a, b core.Board) int { return btoi(len(tasksAsking(a)) == 0) - btoi(len(tasksAsking(b)) == 0) })
	n, doing, asks := inRow(s.W, len(list)), 0, 0
	var cards []panel
	for _, b := range list {
		cards = append(cards, s.project(b, n))
		doing, asks = doing+len(b.In(core.Doing)), asks+len(tasksAsking(b))
	}
	about := fmt.Sprintf("%d in progress", doing)
	if asks > 0 {
		about = fmt.Sprintf("%d waits on you · %s", asks, about)
		if asks > 1 {
			about = strings.Replace(about, "waits", "wait", 1)
		}
	}
	s.heading("TASKS", 0, about)
	s.warnings(failed)
	for some := range slices.Chunk(cards, n) { // each row of a card does something, so the shorter one is filled up
		tall := 0
		for _, c := range some {
			tall = max(tall, len(c.lines))
		}
		for i := range some {
			for c := &some[i]; len(c.lines) < tall; {
				c.lines, c.each = append(c.lines, ends{}), append(c.each, c.each[0])
			}
		}
	}
	s.panels(cards, n)
	s.gap()
}

// someTasks is how many tasks to do, and how many done today, a card names. Their heading says how many there are.
const someTasks = 3

// project is the card of a board: how much there is to do, and the tasks in groups by whose move it is. Its head and the
// rows between the tasks open the board, and the rows of a task open that.
func (s *sheet) project(b core.Board, n int) panel {
	c := panel{edge: rules}
	add := func(do Action, l ...ends) {
		for _, l := range l {
			c.lines, c.each = append(c.lines, l), append(c.each, do)
		}
	}
	w := s.inside(n)
	add(openBoard(b), ends{left: []bit{{b.Name, strong}}, right: []bit{{"board ›", Style{FG: softer}}}})
	add(openBoard(b), tally(b, w)...)
	group := func(name string, shown, of int, look Color) {
		text := fmt.Sprintf("  %d", shown)
		if of > shown {
			text += fmt.Sprintf(" of %d", of)
		}
		add(openBoard(b), ends{}, left(bit{name, Style{FG: look, Bold: true}}, bit{text, soft}))
	}
	asks := tasksAsking(b)
	doing, todo := slices.DeleteFunc(slices.Clone(b.In(core.Doing)), hasQuestion), slices.DeleteFunc(slices.Clone(b.In(core.ToDo)), hasQuestion)
	if len(asks) > 0 {
		group("WAITS ON YOU", len(asks), 0, warm)
	}
	for i, t := range asks {
		if i > 0 {
			add(openBoard(b), ends{})
		}
		add(openTask(b, t), s.named(b, t, w, append(s.pullOf(b, t), bit{"answer ›", Style{FG: softer}}))...)
		for _, q := range t.Asks {
			for _, l := range wrap(q, w-2) {
				add(openTask(b, t), left(bit{"  " + l, normal}))
			}
		}
		far, _ := criteria(t, w, s.withOf(b, t))
		add(openTask(b, t), far...)
	}
	slices.SortStableFunc(doing, func(x, y core.Task) int { return cmp.Compare(s.urge(b, x), s.urge(b, y)) })
	if len(doing) > 0 {
		group("IN PROGRESS", len(doing), 0, quiet)
	}
	for i, t := range doing {
		if i > 0 {
			add(openBoard(b), ends{})
		}
		add(openTask(b, t), s.named(b, t, w, s.pullOf(b, t))...)
		far, next := criteria(t, w, s.withOf(b, t))
		add(openTask(b, t), append(far, next...)...)
	}
	short := func(name string, list []core.Task, right func(core.Task) string) {
		if len(list) == 0 {
			return
		}
		some := list[:min(len(list), someTasks)]
		group(name, len(some), len(list), quiet)
		for _, t := range some {
			add(openTask(b, t), s.oneRow(b, t, w, right(t)))
		}
	}
	slices.SortStableFunc(todo, func(x, y core.Task) int { return cmp.Compare(s.urge(b, x), s.urge(b, y)) })
	short("TO DO", todo, func(t core.Task) string {
		return cmp.Or(strings.TrimSuffix(checked(t), " checked"), "no criteria")
	})
	short("DONE TODAY", b.DoneOn(s.v.Picture.Now), func(t core.Task) string { return ago(s.v.Picture.Now, t.Moved) })
	return c
}

// ago is agoText without the minutes of a full hour.
func ago(now, at time.Time) string { return strings.Replace(agoText(now, at), " h 0 min", " h", 1) }

// urge is the order of the tasks in a group: those that somebody works on, those whose session waits on the user, and
// the rest.
func (s *sheet) urge(b core.Board, t core.Task) int {
	switch at := s.v.Picture.At(b, t); {
	case slices.ContainsFunc(at, isWorking):
		return 0
	case slices.ContainsFunc(at, core.Session.Waiting):
		return 1
	}
	return 2
}

// sign says in which group of a card a task is. That of one in progress breathes while a session works on it.
func (s *sheet) sign(b core.Board, t core.Task) (m bit, id Style) {
	id = Style{FG: calm, Bold: true}
	switch p := b.Phase(t.Status); {
	case p == core.Done:
		return bit{"✓ ", Style{FG: good, Bold: true}}, soft
	case len(t.Asks) > 0:
		m, id.FG = s.waits(), warm
	case p != core.Doing:
		return bit{"○ ", soft}, id
	case slices.ContainsFunc(s.v.Picture.At(b, t), isWorking):
		m = s.works()
	default:
		m = bit{"◐ ", Style{FG: calm}}
	}
	m.Bold = true
	return m, id
}

// named is the sign of a task, its id and its whole title, with something at the right end of the first row.
func (s *sheet) named(b core.Board, t core.Task, w int, right []bit) (out []ends) {
	m, look := s.sign(b, t)
	for i := 1; i < len(right); i++ {
		right[i].text = "  " + right[i].text
	}
	room := w - 2
	if len(right) > 0 {
		room -= length(right) + 1
	}
	for i, l := range wrap(t.ID+" "+oneLine(t.Title), room) {
		if i > 0 {
			out = append(out, left(bit{"  " + l, strong}))
			continue
		}
		row := ends{left: []bit{m, {l, strong}}, right: right}
		if rest, ok := strings.CutPrefix(l, t.ID); ok {
			row.left = []bit{m, {t.ID, look}, {rest, strong}}
		}
		out = append(out, row)
	}
	return out
}

// oneRow is a task in one row. Its title is cut if it has to be, because the page of the task has all of it.
func (s *sheet) oneRow(b core.Board, t core.Task, w int, right string) ends {
	m, look := s.sign(b, t)
	title := clip(oneLine(t.Title), max(0, w-Width(m.text)-Width(t.ID)-1-Width(right)-1))
	return ends{left: []bit{m, {t.ID + " ", look}, {title, normal}}, right: []bit{{right, soft}}}
}

// withOf names the sessions in the worktrees of a task, each with its sign.
func (s *sheet) withOf(b core.Board, t core.Task) (out []bit) {
	for _, x := range s.v.Picture.At(b, t) {
		sign, look := "○ ", softer
		switch {
		case x.Waiting():
			sign, look = "● ", warm
		case isWorking(x):
			sign, look = "◐ ", calm
		}
		out = append(out, bit{sign + oneLine(x.Name), Style{FG: look}})
	}
	return out
}

// pullOf is the pull request of a task: how it stands and its number.
func (s *sheet) pullOf(b core.Board, t core.Task) []bit {
	if q, ok := s.v.Picture.PullFor(b, t); ok {
		return []bit{{fmt.Sprintf("%s #%d", mark(q.Stage), q.Number), Style{FG: tone(q.Stage).FG}}}
	}
	return nil
}

// tally is one bar in three parts, as long as the numbers beside it say. Without room beside them it has its own row.
func tally(b core.Board, w int) []ends {
	words := stages(b)
	n := []int{len(b.In(core.ToDo)), len(b.In(core.Doing)), len(b.In(core.Done))}
	all := n[0] + n[1] + n[2]
	if b.Err != nil || all == 0 {
		return []ends{left(words)}
	}
	long, beside := min(40, w-Width(words.text)-2), true
	if long < 12 {
		long, beside = w, false
	}
	kinds := 0
	for _, x := range n {
		if x > 0 {
			kinds++
		}
	}
	var bar []bit
	for i, at, sum, seen := 0, 0, 0, 0; i < len(n); i++ {
		if n[i] == 0 {
			continue
		}
		sum, seen = sum+n[i], seen+1
		end := seen + (sum*(long-kinds)+all/2)/all // every part has a cell at least
		bar = append(bar, bit{strings.Repeat("▄", end-at), Style{FG: []Color{track, calm, good}[i]}})
		at = end
	}
	if beside {
		return []ends{left(append(bar, bit{"  ", soft}, words)...)}
	}
	return []ends{left(bar...), left(words)}
}

// criteria is a bar with a piece for each criterion of a task, how many are met, and who is on it. After that comes the
// next one that is not met, on two rows at most.
func criteria(t core.Task, w int, who []bit) (out, next []ends) {
	const indent = "  "
	w -= len(indent)
	n, met := len(t.Criteria), t.Met()
	if n == 0 {
		for i, r := range pack(append([]bit{{"no criteria yet", soft}}, who...), " · ", w, 0) {
			if i == 0 || len(r) > 0 {
				out = append(out, left(append([]bit{{indent, soft}}, r...)...))
			}
		}
		return out, nil
	}
	words, room := bit{checked(t), soft}, 0
	if met == n {
		words = bit{checked(t), Style{FG: good}}
		if n > 1 {
			words.text = fmt.Sprintf("all %d checked", n)
		}
	}
	room = w - Width(words.text) - 2
	piece, gap := "▖", "" // half a cell, so the other half is the gap
	for _, long := range []int{3, 2, 1} {
		if n*(long+1)-1 <= min(room, 36) {
			piece, gap = strings.Repeat("▄", long), " "
			break
		}
	}
	var bar []bit
	for i, c := range t.Criteria {
		look := Style{FG: track}
		if c.Checked {
			look.FG = calm
		}
		if i > 0 && gap != "" {
			bar = append(bar, bit{gap, soft})
		}
		bar = append(bar, bit{piece, look})
	}
	if met == n { // the gaps close
		bar = []bit{{strings.Repeat("▄", length(bar)), Style{FG: good}}}
	}
	if length(bar) <= room {
		row := slices.Concat([]bit{{indent, soft}}, bar, []bit{{indent, soft}, words})
		for len(who) > 0 && length(row)+Width(who[0].text)+3 <= w+len(indent) {
			row, who = append(row, bit{" · ", soft}, who[0]), who[1:]
		}
		out = append(out, left(row...))
	} else {
		if met == n {
			bar = []bit{{strings.Repeat("▄", w), Style{FG: good}}}
		}
		for some := range slices.Chunk(bar, w) {
			out = append(out, left(append([]bit{{indent, soft}}, some...)...))
		}
		out = append(out, left(bit{indent, soft}, words))
	}
	if len(who) > 0 {
		for _, r := range pack(who, " · ", w, 0) {
			out = append(out, left(append([]bit{{indent, soft}}, r...)...))
		}
	}
	if i := slices.IndexFunc(t.Criteria, func(c core.Check) bool { return !c.Checked }); i >= 0 {
		for _, l := range inTwo("next: "+t.Criteria[i].Text, w) {
			next = append(next, left(bit{indent + l, Style{FG: softer}}))
		}
	}
	return out, next
}

// missing says how much of a board was not read, in a few words, or "". The board itself says what and why.
func missing(b core.Board) string {
	n := 0
	for _, u := range b.Unread {
		if u.File != "" {
			n++
		}
	}
	name := cmp.Or(b.Name, "tasks")
	switch {
	case b.Err != nil:
		return name + ": tasks not read"
	case n < len(b.Unread):
		return name + ": some tasks not read"
	case n == 1:
		return name + ": 1 file not read"
	case n > 1:
		return fmt.Sprintf("%s: %d files not read", name, n)
	}
	return ""
}

// OpenColumn shows another status of the open board. Page is its number, from 0.
const OpenColumn ActionKind = "open a column"

// tabs packs a button for each column into as many rows as they need.
func (f *Frame) tabs(d *core.Document) (rows [][]option) {
	for i, c := range d.Board.Columns() {
		o := option{title: fmt.Sprintf("%s %d", clip(oneLine(c.Name), f.W-10), len(c.Tasks)), short: true, marked: i == d.Column, do: Action{Kind: OpenColumn, Page: i}}
		if n := len(rows) - 1; n >= 0 && f.abreast(append(slices.Clone(rows[n]), o)) {
			rows[n] = append(rows[n], o)
			continue
		}
		rows = append(rows, []option{o})
	}
	return rows
}

// tab draws one row of them, on the page or on a sheet that scrolls.
func (f *Frame) tab(list []option, places []span, y int, low bool) (rows int) {
	for i, at := range places {
		if low {
			bg := chipBG
			if list[i].marked {
				bg = hotBG
			}
			f.block(at.x, y, at.w, 1, bg, []line{{list[i].title, strong}}, true)
			f.Taps = append(f.Taps, Tap{X: at.x, Y: y, W: at.w, H: 1, Do: list[i].do})
			continue
		}
		f.outlined(at, y, 3, list[i], "")
	}
	if low {
		return 1
	}
	return 3
}

// board shows one column of a project. The buttons for the others stay in place, if that leaves room for the tasks.
func (f *Frame) board(v View) {
	d, low := v.Doc, barHeight(f.H) == 1
	b := *d.Board
	v.Entered = 0
	s := &sheet{Frame: *blank(f.W, 0), v: v, low: low}
	tabs, high, gap := f.tabs(d), 3, 1
	if low {
		high, gap = 1, 0
	}
	top := f.top
	if all := len(tabs)*high + gap; all <= f.room()/2 {
		for _, r := range tabs {
			top += f.tab(r, f.columns(r), top, low)
		}
		top += gap
	} else {
		for _, r := range tabs {
			s.grow(high)
			s.blocks = append(s.blocks, block{from: s.y, to: s.y + high})
			s.y += s.tab(r, f.columns(r), s.y, low)
		}
		if len(tabs) > 0 {
			s.gap()
		}
	}
	if list := boardFailures(b); len(list) > 0 {
		s.warnings(list)
		s.gap()
	}
	if all := b.Columns(); d.Column < len(all) {
		s.column(b, all[d.Column].Tasks)
	}
	f.show(s, top, max(0, f.floor()))
}

func (s *sheet) column(b core.Board, list []core.Task) {
	if len(list) == 0 {
		text := "No task has this status."
		if len(b.Unread) > 0 {
			text = "No task that could be read has this status."
		}
		for _, l := range wrap(text, s.W-4) {
			s.line(2, left(bit{l, soft}))
		}
		return
	}
	n := 1
	if s.W >= 90 {
		n = 2
	}
	var cards []panel
	for _, t := range list {
		cards = append(cards, s.task(b, t, n))
	}
	s.panels(cards, n)
}

// task is the card of a task on its board, with its whole title.
func (s *sheet) task(b core.Board, t core.Task, n int) panel {
	w, m := s.inside(n), s.mark(b, t)
	c := panel{edge: rules, do: openTask(b, t)}
	name := t.ID
	if b.Phase(t.Status) == core.NoPhase && t.Status != "" { // the name of the column does not say it
		name += " · " + t.Status
	}
	c.lines = append(c.lines, ends{left: []bit{m, {name, Style{FG: m.FG, Bold: true}}}, right: []bit{{t.Priority, Style{FG: warn}}}})
	for _, l := range wrap(oneLine(t.Title), w) {
		c.lines = append(c.lines, left(bit{l, normal}))
	}
	if list := b.Waits(t); len(list) > 0 {
		var names []string
		for _, x := range list {
			if x.Missing {
				x.ID += " (not read)"
			}
			names = append(names, x.ID)
		}
		for _, l := range wrap("waits for "+strings.Join(slices.Compact(names), ", "), w) {
			c.lines = append(c.lines, left(bit{l, Style{FG: warn}}))
		}
	}
	open, done, with := pill("open ›", softer, chipBG), checked(t), s.with(b, t)
	switch both := strings.Trim(done+" · "+with, " ·"); {
	case Width(both)+1+Width(open.text) <= w:
		done = both
	default:
		for _, l := range wrap(with, w) {
			c.lines = append(c.lines, left(bit{l, soft}))
		}
	}
	c.lines = append(c.lines, ends{left: []bit{{done, soft}}, right: []bit{open}})
	return c
}

// aims is the button from a session to what it works on: its task, or the board if there are several.
func aims(v View, s core.Session) []option {
	b, list := v.Picture.TasksOf(s)
	switch len(list) {
	case 0:
		return nil
	case 1:
		return []option{{title: list[0].ID, do: openTask(b, list[0]), short: true}}
	}
	return []option{{title: fmt.Sprintf("%d tasks", len(list)), do: openBoard(b), short: true}}
}

// ways are the buttons below a task: its board, and each session in its worktrees.
func ways(v View) []option {
	b, t := *v.Doc.Board, *v.Doc.Task
	list := []option{{title: "Board", do: openBoard(b), short: true}}
	for _, s := range v.Picture.At(b, t) {
		list = append(list, option{title: "Session " + oneLine(s.Name), do: Action{Kind: OpenSession, Session: s.ID}, short: true})
	}
	return list
}
