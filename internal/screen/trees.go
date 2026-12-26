package screen

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// byMove is the repositories in the order of Home, by the signs of their worktrees, so that the order and the card cannot
// say two things. First those with the user's move: a worktree does not merge or cannot be read, nobody has what is in
// it, or its session waits. Then those in which a session works, then the quiet ones. Among those that are alike it is
// the name and the folder, never what moved last: a card changes its place only when its state changes.
func byMove(p core.Picture, sign func(core.Repo, core.Tree) state) []core.Repo {
	move := func(r core.Repo) int {
		work, out := p.Work(r), 2
		list := work.Rows
		if work.Main != nil {
			list = append([]core.Tree{*work.Main}, list...)
		}
		for _, t := range list {
			switch x := sign(r, t); {
			case x.FG == bad, x.FG == warn, x.FG == warm: // it does not merge, nobody has what is in it, or its session waits
				return 0
			case x.turn != nil:
				out = 1
			}
		}
		return out
	}
	return slices.SortedStableFunc(slices.Values(p.Repos), func(a, b core.Repo) int {
		return cmp.Or(cmp.Compare(move(a), move(b)), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Dir, b.Dir))
	})
}

func openTrees(r core.Repo) Action {
	return Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefTrees, Name: r.Dir}}
}

// trees has a card for each project. In a pane for one column each worktree still has its rows.
func (s *sheet) trees() {
	list := byMove(s.v.Picture, s.signOf)
	if len(list) == 0 {
		return
	}
	s.heading("WORKTREES", 0, "")
	s.warnings(treeFailures(list))
	n := 1
	switch {
	case s.W >= 118:
		n = 3
	case s.W >= 90:
		n = 2
	}
	var cards []panel
	for _, r := range list {
		cards = append(cards, s.wood(r, n))
	}
	level(cards, n)
	s.panels(cards, n)
	s.gap()
}

// treeFailures says what about the worktrees could not be read.
func treeFailures(list []core.Repo) (out []string) {
	for _, r := range list {
		if err := r.Trees.Err; err != nil {
			out = append(out, r.Name+" not read"+since(r.Trees.At)+": "+err.Error())
		}
		if err := r.Stands.Err; err != nil && r.Trees.Err == nil {
			out = append(out, r.Name+": what is pushed and merged not read"+since(r.Stands.At)+": "+err.Error())
		}
		if err := r.Past.Err; err != nil && r.Pulls.Err == nil { // or that says it
			out = append(out, r.Name+": old pull requests not read"+since(r.Past.At)+": "+err.Error())
		}
	}
	return out
}

func openChanges(t core.Tree) Action {
	return Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefChanges, Name: t.Folder}}
}

// wood is the card of a project: its main checkout, the worktrees with something to say, those that are left over, and how
// many others there are. Its head opens the page of the project, and the rows of a worktree its changes.
func (s *sheet) wood(r core.Repo, n int) panel {
	c, w := panel{edge: rules, foot: none}, s.inside(n)
	add := func(do Action, l ...ends) {
		for _, l := range l {
			c.lines, c.each = append(c.lines, l), append(c.each, do)
		}
	}
	many := treeCount(r)
	if !r.Trees.Known() {
		add(openTrees(r), left(bit{r.Name, strong}), left(s.v.treeState(r)))
		return c
	}
	work := s.v.Picture.Work(r)
	over := leftOver(r, work.Left)
	for _, l := range wrap(oneLine(r.Name), w) {
		add(openTrees(r), left(bit{l, strong}))
	}
	head := &c.lines[len(c.lines)-1]
	if length(head.left)+2+Width(many) <= w {
		head.left = append(head.left, bit{"  " + many, soft})
	} else {
		add(openTrees(r), left(bit{many, soft}))
	}
	if last := &c.lines[len(c.lines)-1]; over != "" && length(last.left)+2+Width(over) <= w {
		last.right = []bit{{over, soft}}
	} else if over != "" {
		add(openTrees(r), inLines(over, soft, w, "")...)
	}
	part := func(do Action, l []ends) {
		add(openTrees(r), ends{})
		add(do, l...)
	}
	if work.Main != nil {
		part(openChanges(*work.Main), s.trunk(r, *work.Main, w))
	}
	for _, t := range work.Rows {
		part(openChanges(t), s.tree(r, t, w))
	}
	for _, t := range work.Left {
		part(openChanges(t), s.leftTree(r, t, w))
	}
	if work.Quiet > 0 {
		text := fmt.Sprintf("%d more, nothing changed", work.Quiet)
		if work.Main == nil && len(work.Rows)+len(work.Left) == 0 {
			text = "nothing changed"
		}
		add(openTrees(r), left(bit{" ", soft}), left(bit{inTree + text, soft})) // together, because one row alone cannot end a card
	}
	return c
}

// leftOver counts the worktrees that can go, with the room they take if all of them were measured.
func leftOver(r core.Repo, list []core.Tree) string {
	if len(list) == 0 {
		return ""
	}
	all := int64(0)
	for _, t := range list {
		n := r.Rooms[t.Folder].Bytes
		if n == 0 {
			return fmt.Sprintf("%d left over", len(list))
		}
		all += n
	}
	return fmt.Sprintf("%d left over · %s", len(list), roomText(all))
}

func roomText(n int64) string {
	switch {
	case n == 0:
		return ""
	case n < 1_000_000:
		return "less than 1 MB"
	case n < 100_000_000:
		return fmt.Sprintf("about %d MB", (n+500_000)/1_000_000)
	}
	return fmt.Sprintf("about %.1f GB", float64(n)/1e9)
}

// signOf is the sign of a worktree that has a row on the card of its project. The main folder is open only if something
// in it is not committed, not pushed or behind; the others have a row because something is open.
func (s *sheet) signOf(r core.Repo, t core.Tree) state {
	st := r.Standing(t)
	return s.whose(s.v.Picture.Within(t), len(st.Conflicts) > 0 || t.Err != nil, !t.Main || t.Changed+st.Unpushed+st.Late > 0)
}

// whose says whose move a worktree is: red if it does not merge or cannot be read, the state of its session if that works or
// waits, yellow if nobody has what is in it, and else grey.
func (s *sheet) whose(at []core.Session, stuck, open bool) state {
	if stuck {
		return state{still: "✗", FG: bad}
	}
	first := func(a, b core.Session) int { // one that waits, then one that is worth a look, then one that works
		rank := func(x core.Session) int {
			switch how := ofSession(x, s.v.Picture.Now); {
			case x.Waiting():
				return 0
			case how.look:
				return 1
			case how.turn != nil:
				return 2
			}
			return 3
		}
		return cmp.Compare(rank(a), rank(b))
	}
	switch {
	case len(at) > 0:
		return ofSession(slices.MinFunc(at, first), s.v.Picture.Now)
	case open:
		return state{still: "●", FG: warn}
	}
	return state{still: "○", Style: soft}
}

// inLines breaks a text into rows of a card.
func inLines(text string, look Style, w int, indent string) (out []ends) {
	if text == "" {
		return nil
	}
	for _, l := range wrap(oneLine(text), w-len(indent)) {
		out = append(out, left(bit{indent + l, look}))
	}
	return out
}

const inTree = "  " // before each row of a worktree but the first, as wide as its sign

// called is the first row of a worktree: its sign, its name in as many rows as that needs, and something at the right.
func called(sign bit, name bit, right string, w int) (out []ends) {
	room := w - len(inTree)
	if right != "" {
		room -= Width(right) + 1
	}
	for i, l := range wrap(oneLine(name.text), room) {
		if i > 0 {
			out = append(out, left(bit{inTree + l, name.Style}))
			continue
		}
		row := ends{left: []bit{sign, {l, name.Style}}}
		if right != "" {
			row.right = []bit{{right, soft}}
		}
		out = append(out, row)
	}
	return out
}

func packed(w int, between string, pieces ...bit) (out []ends) {
	for _, r := range pack(pieces, between, w-len(inTree), 0) {
		if len(r) > 0 {
			out = append(out, left(append([]bit{{inTree, soft}}, r...)...))
		}
	}
	return out
}

// written is how much is not committed.
func written(t core.Tree, st core.Standing) (out []bit) {
	out = append(out, bit{count(t.Changed, "file") + " ", Style{FG: softer}})
	if st.Added+st.Removed > 0 {
		out = append(out, bit{fmt.Sprintf("+%d", st.Added), Style{FG: good}}, bit{fmt.Sprintf("−%d", st.Removed), Style{FG: bad}})
	}
	return out
}

func (s *sheet) touched(st core.Standing) string {
	if st.Touched.IsZero() {
		return ""
	}
	return ago(s.v.Picture.Now, st.Touched)
}

// notPushed is grey if a session has the worktree, and else it is for the user.
func notPushed(st core.Standing, at []core.Session) bit {
	look := soft
	if len(at) == 0 {
		look = Style{FG: warn}
	}
	if text := count(st.Unpushed, "commit"); text != "" {
		return bit{text + " not pushed", look}
	}
	return bit{}
}

// trunk is the main checkout, where the user works.
func (s *sheet) trunk(r core.Repo, t core.Tree, w int) (out []ends) {
	st, at := r.Standing(t), s.v.Picture.Within(t)
	late := bit{}
	if st.Tracks {
		when := " at the last fetch"
		if f := r.Stands.Value.Fetched; !f.IsZero() {
			when = ", fetched " + ago(s.v.Picture.Now, f)
		}
		late = bit{"level with origin" + when, soft}
		if st.Late > 0 {
			late.text = fmt.Sprintf("behind origin by %d%s", st.Late, when)
			if len(at) == 0 {
				late.FG = warn
			}
		}
	}
	sign := s.signOf(r, t)
	when := ""
	if t.Changed > 0 {
		when = s.touched(st)
	}
	name := bit{t.Label(), strong}
	out = called(s.v.sign(sign), name, when, w)
	if last := &out[len(out)-1]; length(last.left)+length(last.right)+len("  where you work")+1 <= w {
		last.left = append(last.left, bit{"  where you work", soft})
	} else {
		out = append(out, left(bit{inTree + "where you work", soft}))
	}
	if t.Err != nil || t.Gone {
		return append(out, unreadTree(t, w)...)
	}
	if t.Changed == 0 {
		out = append(out, left(bit{inTree + "nothing changed", soft}))
	} else {
		out = append(out, packed(w, " ", written(t, st)...)...)
	}
	out = append(out, inLines(late.text, late.Style, w, inTree)...)
	return s.trouble(out, r, t, at, w)
}

func unreadTree(t core.Tree, w int) []ends {
	if t.Gone {
		return inLines("its folder is missing", soft, w, inTree)
	}
	return inLines("not read: "+t.Err.Error(), Style{FG: bad}, w, inTree)
}

// tree is a worktree with something to say.
func (s *sheet) tree(r core.Repo, t core.Tree, w int) (out []ends) {
	st, at := r.Standing(t), s.v.Picture.Within(t)
	sign := s.signOf(r, t)
	if t.Gone {
		sign = state{still: "○", Style: soft}
	}
	out = called(s.v.sign(sign), bit{t.Label(), strong}, s.touched(st), w)
	if on := t.Also(); on != "" {
		out = append(out, inLines("on "+on, soft, w, inTree)...)
	}
	if t.Err != nil || t.Gone {
		return append(out, unreadTree(t, w)...)
	}
	if t.Changed > 0 {
		out = append(out, packed(w, " ", written(t, st)...)...)
	}
	return s.trouble(out, r, t, at, w)
}

// someFiles is how many files a sentence names. The others are counted.
const someFiles = 2

// inWay is a sentence and the files that it is about, each in rows of its own.
func inWay(text string, look Color, files []string, w int) (out []ends) {
	out = inLines(text+":", Style{FG: look}, w, inTree)
	for _, f := range files {
		out = append(out, inLines(f, normal, w, inTree)...)
	}
	return out
}

func others(n, w int) []ends {
	if n <= 0 {
		return nil
	}
	return inLines(fmt.Sprintf("and %d more", n), soft, w, inTree)
}

// trouble adds what else there is to know about a worktree: its commits, the files that are in the way, and what belongs
// to it.
func (s *sheet) trouble(out []ends, r core.Repo, t core.Tree, at []core.Session, w int) []ends {
	st, behind := r.Standing(t), bit{}
	if st.Behind > 0 {
		behind = bit{fmt.Sprintf("behind %s by %d", r.Stands.Value.Main, st.Behind), soft}
	}
	out = append(out, packed(w, " · ", notPushed(st, at), behind)...)
	if len(st.Conflicts) > 0 {
		out = append(out, inWay("will not merge cleanly into "+r.Stands.Value.Main, bad, st.Conflicts[:min(someFiles, len(st.Conflicts))], w)...)
		out = append(out, others(len(st.Conflicts)-someFiles, w)...)
	}
	room, more := someFiles, 0
	for _, x := range st.Shared {
		n := min(room, len(x.Files))
		if room, more = room-n, more+len(x.Files)-n; n == 0 {
			continue
		}
		var names []string
		for _, o := range x.With {
			names = append(names, o.Label())
		}
		out = append(out, inWay("also changed in "+strings.Join(names, ", "), warn, x.Files[:n], w)...)
	}
	out = append(out, others(more, w)...)
	if st.Err != nil {
		out = append(out, inLines("not all of it read: "+st.Err.Error(), Style{FG: bad}, w, inTree)...)
	}

	var chips, signs []bit
	for _, x := range at {
		look := softer
		switch {
		case x.Waiting():
			look = warm
		case isWorking(x):
			look = calm
		}
		chips = append(chips, pill(oneLine(x.Name), look, chipBG))
	}
	signs = make([]bit, len(chips))
	for b, k := range s.v.Picture.TasksIn(t) {
		chip, sign := s.v.taskChip(b, k)
		chips, signs = append(chips, chip), append(signs, sign)
	}
	if q, ok := r.Pull(t.Branch); ok {
		chip, sign := s.v.pullChip(q)
		chips, signs = append(chips, chip), append(signs, sign)
	}
	if len(at) == 0 && !t.Main {
		text := "no session"
		if len(chips) == 0 {
			text = "no session, no task"
		}
		chips = append(chips, bit{text, Style{FG: warn}})
	}
	signs = append(signs, make([]bit, len(chips)-len(signs))...)
	for _, r := range packed(w, " ", chips...) {
		out = append(out, left(led(r.left, chips, signs)...))
	}
	if t.Changed > 0 { // else it has none to show
		act := pill("diff ›", softer, chipBG)
		if length(out[len(out)-1].left)+1+Width(act.text) > w {
			out = append(out, ends{left: []bit{{inTree, soft}}})
		}
		out[len(out)-1].right = []bit{act}
	}
	return out
}

// leftTree is a worktree that can go.
func (s *sheet) leftTree(r core.Repo, t core.Tree, w int) (out []ends) {
	q := r.Standing(t).Left
	out = called(s.v.sign(s.whose(nil, false, false)), bit{t.Label(), Style{FG: softer}}, roomText(r.Rooms[t.Folder].Bytes), w)
	if on := t.Also(); on != "" {
		out = append(out, inLines("on "+on, soft, w, inTree)...)
	}
	how := "closed"
	if q.Merged {
		how = "merged"
	}
	return append(out, inLines(fmt.Sprintf("left over: #%d is %s", q.Number, how), soft, w, inTree)...)
}

func treeCount(r core.Repo) string {
	switch n := len(r.Trees.Value); {
	case !r.Trees.Known():
		return ""
	case n == 1:
		return "1 worktree"
	default:
		return fmt.Sprintf("%d worktrees", n)
	}
}

func (v View) treeState(r core.Repo) bit {
	changed, unread := 0, 0
	for _, t := range r.Trees.Value {
		if t.Changed > 0 {
			changed++
		}
		if t.Err != nil {
			unread++
		}
	}
	switch {
	case r.Trees.Err != nil:
		return bit{"✗ not read", Style{FG: bad}}
	case !r.Trees.Known():
		return bit{v.busy("looking…"), soft}
	case unread > 0 && changed > 0:
		return bit{fmt.Sprintf("± %d, %d not read", changed, unread), Style{FG: bad}}
	case unread > 0:
		return bit{fmt.Sprintf("✗ %d not read", unread), Style{FG: bad}}
	case changed > 0:
		return bit{fmt.Sprintf("± %d with changes", changed), Style{FG: warn}}
	}
	return bit{"✓ clean", normal}
}

// counts says how many worktrees there are and how many of them have changes.
func (v View) counts(r core.Repo) string {
	switch {
	case r.Trees.Known():
	case r.Trees.Err != nil:
		return "its worktrees are not known"
	default:
		return v.busy("looking…")
	}
	changed, unread := 0, 0
	for _, t := range r.Trees.Value {
		if t.Changed > 0 {
			changed++
		}
		if t.Err != nil {
			unread++
		}
	}
	said := fmt.Sprintf("%d worktrees", len(r.Trees.Value))
	if len(r.Trees.Value) == 1 {
		said = "1 worktree"
	}
	if said += fmt.Sprintf(" · %d with uncommitted changes", changed); unread > 0 {
		said += fmt.Sprintf(", %d not read", unread)
	}
	return said
}
