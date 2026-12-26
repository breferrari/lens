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
	return bit{strings.Join(inStages(b), " · "), soft}
}

// inStages is the same in pieces. Few projects have tasks to verify, so without one nothing is said of them.
func inStages(b core.Board) []string {
	list := []string{fmt.Sprintf("%d to do", len(b.In(core.ToDo))), fmt.Sprintf("%d in progress", len(b.In(core.Doing)))}
	if n := len(b.In(core.ToVerify)); n > 0 {
		list = append(list, fmt.Sprintf("%d to verify", n))
	}
	return append(list, fmt.Sprintf("%d done", len(b.In(core.Done))))
}

// asMany puts counts beside each other. Without room for all, the last ones are not there, because half a number is wrong.
func asMany(list []string, room int) string {
	for ; len(list) > 1; list = list[:len(list)-1] {
		if text := strings.Join(list, " · "); Width(text) <= room {
			return text
		}
	}
	return strings.Join(list, "")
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

// tasksAsking are the tasks that wait on the user: those with a question on them that are not done.
func tasksAsking(b core.Board) (out []core.Task) {
	for _, t := range slices.Concat(b.In(core.Doing), b.In(core.ToVerify), b.In(core.ToDo)) {
		if hasQuestion(t) {
			out = append(out, t)
		}
	}
	return out
}

// allAsking are those of all projects, as Home names them.
func allAsking(p core.Picture) (out []boardTask) {
	for _, b := range p.Boards() {
		for _, t := range tasksAsking(b) {
			out = append(out, boardTask{b, t})
		}
	}
	return out
}

// boardsByMove are the projects with tasks in the order of Home: those with a task that waits on the user, those with a
// task that a session works on now, and the rest. Among those that are alike it is the name, so a card changes its place
// only when its state changes.
func boardsByMove(p core.Picture) []core.Board {
	list := p.Boards()
	move := func(b core.Board) int {
		switch {
		case len(tasksAsking(b)) > 0:
			return 0
		case slices.ContainsFunc(b.Tasks, func(t core.Task) bool { return worked(p, b, t) }):
			return 1
		}
		return 2
	}
	slices.SortStableFunc(list, func(a, b core.Board) int { return cmp.Compare(move(a), move(b)) })
	return list
}

// tasks has a card for each project of Backlog.md: how much there is to do, and all that is in progress. They are in the
// order of boardsByMove.
func (s *sheet) tasks() {
	p := s.v.Picture
	list, failed := boardsByMove(p), taskFailures(p)
	if len(list)+len(failed) == 0 {
		return
	}
	n, doing, verify, asks := inRow(s.W, len(list)), 0, 0, 0
	var cards []panel
	for _, b := range list {
		cards = append(cards, s.project(b, n))
		doing, verify, asks = doing+len(b.In(core.Doing)), verify+len(b.In(core.ToVerify)), asks+len(tasksAsking(b))
	}
	about := []string{fmt.Sprintf("%d in progress", doing)}
	if verify > 0 {
		about = slices.Insert(about, 0, fmt.Sprintf("%d to verify", verify))
	}
	switch {
	case asks == 1:
		about = slices.Insert(about, 0, "1 waits on you")
	case asks > 1:
		about = slices.Insert(about, 0, fmt.Sprintf("%d wait on you", asks))
	}
	text := strings.Join(about, " · ")
	if verify > 0 {
		text = asMany(about, s.W-len(" TASKS  ")-2)
	}
	s.heading("TASKS", 0, text)
	s.warnings(failed)
	level(cards, n)
	s.panels(cards, n)
	s.gap()
}

// level fills up the shorter cards of a row, because each row of a card does something.
func level(cards []panel, n int) {
	for some := range slices.Chunk(cards, n) {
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
	rest := func(p core.Phase) []core.Task { return slices.DeleteFunc(b.In(p), hasQuestion) }
	doing, verify, todo := rest(core.Doing), rest(core.ToVerify), rest(core.ToDo)
	if len(asks) > 0 {
		group("WAITS ON YOU", len(asks), 0, warm)
	}
	for i, t := range asks {
		if i > 0 {
			add(openBoard(b), ends{})
		}
		right, act := s.pullOf(b, t), bit{"answer ›", Style{FG: softer}}
		if len(right) > 0 {
			act.text = "  " + act.text
		}
		right = append(right, act)
		add(openTask(b, t), s.named(b, t, w, right)...)
		for _, q := range t.Asks {
			for _, l := range wrap(q.Text, w-2) {
				add(openTask(b, t), left(bit{"  " + l, normal}))
			}
		}
		far, _ := s.criteria(b, t, w, true)
		add(openTask(b, t), far...)
	}
	if len(verify) > 0 {
		group("TO VERIFY", len(verify), 0, quiet)
	}
	for _, t := range verify {
		add(openTask(b, t), s.toTry(b, t, w))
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
		far, next := s.criteria(b, t, w, true)
		add(openTask(b, t), append(far, next...)...)
	}
	short := func(name string, list []core.Task, right func(core.Task) []bit) {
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
	short("TO DO", todo, func(t core.Task) []bit {
		if len(t.Criteria) == 0 {
			return []bit{{"no criteria", soft}}
		}
		return s.howFar(b, t, t.Criteria, "")
	})
	short("DONE TODAY", b.DoneOn(s.v.Picture.Now), func(t core.Task) []bit { return []bit{{ago(s.v.Picture.Now, t.Moved), soft}} })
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

// sign is that of a task, and how its id looks.
func (s *sheet) sign(b core.Board, t core.Task) (m bit, id Style) {
	x := ofTask(s.v.Picture, b, t)
	m, id = s.v.sign(x), Style{FG: calm, Bold: true}
	switch p := b.Phase(t.Status); {
	case p == core.Done:
		id = soft
	case hasQuestion(t):
		id.FG = warm
	}
	m.Bold = x.still != "○"
	return m, id
}

// named is the sign of a task, its id and its whole title, with something at the right end of the first row.
func (s *sheet) named(b core.Board, t core.Task, w int, right []bit) (out []ends) {
	m, look := s.sign(b, t)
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
func (s *sheet) oneRow(b core.Board, t core.Task, w int, right []bit) ends {
	m, look := s.sign(b, t)
	title := clip(oneLine(t.Title), max(0, w-Width(m.text)-Width(t.ID)-1-length(right)-1))
	return ends{left: []bit{m, {t.ID + " ", look}, {title, normal}}, right: right}
}

// toTry is a task to verify in one row: its title and the first criterion that is not met, which says what to try. Each
// has half of the room at least, if it needs that.
func (s *sheet) toTry(b core.Board, t core.Task, w int) ends {
	i := slices.IndexFunc(t.Criteria, func(c core.Check) bool { return !c.Checked })
	if i < 0 {
		return s.oneRow(b, t, w, nil)
	}
	m, look := s.sign(b, t)
	title, try, gap := oneLine(t.Title), oneLine(t.Criteria[i].Text), " · "
	room := max(0, w-Width(m.text+t.ID+" "+gap))
	title = clip(title, max(room/2, room-Width(try)))
	return left(m, bit{t.ID + " ", look}, bit{title, normal}, bit{gap, soft}, bit{clip(try, room-Width(title)), Style{FG: softer}})
}

// withOf names the sessions in the worktrees of a task, each with its sign, and gives the signs.
func (s *sheet) withOf(b core.Board, t core.Task) (out, signs []bit) {
	for _, x := range s.v.Picture.At(b, t) {
		st := ofSession(x, s.v.Picture.Now)
		if !st.moves() {
			st.Style = Style{FG: softer}
		}
		sign := s.v.sign(st)
		out, signs = append(out, bit{sign.text + oneLine(x.Name), st.Style}), append(signs, sign)
	}
	return out, signs
}

// pullOf is the pull request of a task: how it stands and its number.
func (s *sheet) pullOf(b core.Board, t core.Task) []bit {
	if q, ok := s.v.Picture.PullFor(b, t); ok {
		sign := s.v.sign(onChip(q))
		return []bit{sign, {fmt.Sprintf("#%d", q.Number), Style{FG: tone(q.Stage).FG}}}
	}
	return nil
}

// tally is one bar with a part for each phase, as long as the numbers beside it say. Without room beside them it has its
// own row.
func tally(b core.Board, w int) []ends {
	words := stages(b)
	n := []int{len(b.In(core.ToDo)), len(b.In(core.Doing)), len(b.In(core.ToVerify)), len(b.In(core.Done))}
	all := n[0] + n[1] + n[2] + n[3]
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
	long = max(long, kinds) // also where the pane has no room for that
	var bar []bit
	for i, at, sum, seen := 0, 0, 0, 0; i < len(n); i++ {
		if n[i] == 0 {
			continue
		}
		sum, seen = sum+n[i], seen+1
		end := seen + (sum*(long-kinds)+all/2)/all // every part has a cell at least
		bar = append(bar, bit{strings.Repeat("▄", end-at), Style{FG: []Color{track, calm, blue, good}[i]}})
		at = end
	}
	if beside {
		return []ends{left(append(bar, bit{"  ", soft}, words)...)}
	}
	if n[2] == 0 {
		return []ends{left(bar...), left(words)}
	}
	out, pieces := []ends{left(bar...)}, []bit{} // one count more may need a second row
	for _, x := range inStages(b) {
		pieces = append(pieces, bit{x, soft})
	}
	for _, r := range pack(pieces, " · ", w, 0) {
		out = append(out, left(r...))
	}
	return out
}

// criteria is a bar with a piece for each criterion of a task, how many are met, and who is on it. The bar has as many
// columns for every task, so all counts begin at one place. After that comes the next one that is not met, on two rows at
// most.
func (s *sheet) criteria(b core.Board, t core.Task, w int, whose bool) (out, next []ends) {
	const indent, long = "  ", 17 // three pieces fill it
	w -= len(indent)
	var who, signs []bit
	if whose {
		who, signs = s.withOf(b, t)
	}
	all := who
	if len(t.Criteria) == 0 {
		for i, r := range pack(append([]bit{{"no criteria yet", soft}}, who...), " · ", w, 0) {
			if i == 0 || len(r) > 0 {
				out = append(out, left(append([]bit{{indent, soft}}, led(r, all, signs)...)...))
			}
		}
		return out, nil
	}
	words := s.howFar(b, t, t.Criteria, " checked")
	g := s.v.gauge(Bar{Ref: b.TaskRef(t)}, Criteria(t.Criteria), false)
	if long+2+length(words) <= w {
		row := slices.Concat([]bit{{indent, soft}}, g.bar(long), []bit{{indent, soft}}, words)
		for len(who) > 0 && length(row)+Width(who[0].text)+3 <= w+len(indent) {
			row, who = append(row, bit{" · ", soft}, who[0]), who[1:]
		}
		out = append(out, left(led(row, all, signs)...))
	} else {
		out = append(out, left(append([]bit{{indent, soft}}, g.bar(w)...)...), left(append([]bit{{indent, soft}}, words...)...))
	}
	if len(who) > 0 {
		for _, r := range pack(who, " · ", w, 0) {
			out = append(out, left(append([]bit{{indent, soft}}, led(r, all, signs)...)...))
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
	w, x := s.inside(n), ofTask(s.v.Picture, b, t)
	m := s.v.sign(x)
	c := panel{edge: rules, do: openTask(b, t)}
	name := t.ID
	if b.Phase(t.Status) == core.NoPhase && t.Status != "" { // the name of the column does not say it
		name += " · " + t.Status
	}
	c.lines = append(c.lines, ends{left: []bit{m, {name, Style{FG: x.FG, Bold: true}}}, right: []bit{{t.Priority, Style{FG: warn}}}})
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
	open, done, with := pill("open ›", softer, chipBG), s.howFar(b, t, t.Criteria, " checked"), s.with(b, t)
	between := bit{" · ", soft}
	if len(done) == 0 {
		between.text = ""
	}
	switch both := append(slices.Clone(done), between, bit{with, soft}); {
	case with == "":
	case length(both)+1+Width(open.text) <= w:
		done = both
	default:
		for _, l := range wrap(with, w) {
			c.lines = append(c.lines, left(bit{l, soft}))
		}
	}
	c.lines = append(c.lines, ends{left: done, right: []bit{open}})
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
