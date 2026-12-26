package screen

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// motion is what a sign does in some seconds: the characters that it shows, and whether its brightness changes.
func motion(st state, change func(*View)) (shows string, breathes bool) {
	var seen []string
	var first Color
	for beat := range 6 * Beats {
		v := View{Beat: beat, Moves: true}
		change(&v)
		b := v.sign(st)
		if beat == 0 {
			first = b.FG
		}
		breathes = breathes || b.FG != first
		if c := strings.TrimSuffix(b.text, " "); !slices.Contains(seen, c) {
			seen = append(seen, c)
		}
	}
	return strings.Join(seen, ""), breathes
}

func alive(*View) {}

// Turning says that something runs, breathing says look here, and what does neither stands still.
func TestWhatASignDoes(t *testing.T) {
	t.Parallel()
	const half = "◐◓◑◒"
	session := func(change func(*core.Session)) state {
		x := core.Session{State: core.Working, Since: now}
		change(&x)
		return ofSession(x, now)
	}
	task := func(status string, asks bool, at ...core.Session) state {
		k := job("A-1", status, "One", 0, 0)
		if asks {
			k.Asks = []core.Question{{Text: "Now?"}}
		}
		b := board("shop", "a-1", k)
		for i := range at {
			at[i].Folder = "/work"
		}
		return ofTask(withBoards(picture(at...), b), b, b.Tasks[0])
	}
	pull := func(stage core.Stage, checks, done int) state {
		return ofPull(core.Pull{Stage: stage, Checks: checks, Done: done})
	}
	busy, asking, rested := core.Session{State: core.Working}, core.Session{State: core.Asking}, core.Session{State: core.AtRest}
	for name, c := range map[string]struct {
		st       state
		shows    string
		breathes bool
	}{
		"a session that works":        {session(func(*core.Session) {}), half, false},
		"that asks":                   {session(func(x *core.Session) { x.State = core.Asking }), "●", true},
		"that asked in words":         {session(func(x *core.Session) { x.State, x.Last = core.AtRest, "Now?" }), "●", true},
		"that finished":               {session(func(x *core.Session) { x.State = core.AtRest }), "○", false},
		"of which nobody knows":       {session(func(x *core.Session) { x.State = core.Unknown }), "○", false},
		"with 89 percent":             {session(func(x *core.Session) { x.Full = 89 }), half, false},
		"with 90 percent":             {session(func(x *core.Session) { x.Full = 90 }), half, true},
		"finished with 95 percent":    {session(func(x *core.Session) { x.State, x.Full = core.AtRest, 95 }), "○", false},
		"that waits on a command":     {session(func(x *core.Session) { x.Slow = now }), half, true},
		"with a command not yet long": {session(func(x *core.Session) { x.Slow = now.Add(time.Second) }), half, false},

		"a task to do":                      {task("To Do", false), "○", false},
		"in progress":                       {task("In Progress", false), "◐", false},
		"in progress, its session finished": {task("In Progress", false, rested), "◐", false},
		"in progress, its session asks":     {task("In Progress", false, asking), "◐", false},
		"in progress, its session works":    {task("In Progress", false, busy), half, false},
		"to do, a session works on it":      {task("To Do", false, busy), half, false},
		"to verify":                         {ofTask(core.Picture{}, tried("shop"), job("A-1", "To verify", "One", 1, 2)), "○", false},
		"with a question":                   {task("In Progress", true, busy), "●", true},
		"to do, with a question":            {task("To Do", true), "●", true},
		"done, with a question":             {task("Done", true, busy), "✓", false},

		"a pull request that is ready":   {pull(core.Ready, 3, 3), "✓", false},
		"ready while another check runs": {pull(core.Ready, 3, 2), "✓", false},
		"its checks run":                 {pull(core.Running, 9, 6), half, false},
		"one failed":                     {pull(core.Failing, 9, 9), "✗", false},
		"one failed while others run":    {pull(core.Failing, 9, 6), "✗", true},
		"in conflict":                    {pull(core.Conflicts, 9, 9), "✗", false},
		"behind":                         {pull(core.Behind, 9, 9), "!", false},
		"a draft":                        {pull(core.Draft, 9, 9), "○", false},

		"a check that runs": {ofCheck(core.Runs), half, false},
		"that failed":       {ofCheck(core.Broken), "✗", false},
		"that passed":       {ofCheck(core.Passed), "✓", false},
		"cancelled":         {ofCheck(core.GivenUp), "○", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if shows, breathes := motion(c.st, alive); shows != c.shows || breathes != c.breathes {
				t.Errorf("it shows %q and breathes: %v, want %q and %v", shows, breathes, c.shows, c.breathes)
			}
			if turns := len([]rune(c.shows)) > 1; c.st.moves() != (turns || c.breathes) {
				t.Errorf("whoever draws hears that it moves: %v", c.st.moves())
			}
			if shows, breathes := motion(c.st, func(v *View) { v.Few = true }); shows != c.shows || breathes {
				t.Errorf("with few colours it shows %q and breathes: %v", shows, breathes)
			}
			if shows, breathes := motion(c.st, func(v *View) { v.Moves = false }); len([]rune(shows)) != 1 || breathes {
				t.Errorf("without motion it shows %q and breathes: %v", shows, breathes)
			}
			if b := (View{Moves: true, Few: true}).sign(c.st); b.FG != c.st.FG || Width(b.text) != 2 {
				t.Errorf("with few colours it is %+v, and its colour %+v", b, c.st.FG)
			}
		})
	}
}

// How far something is stands before its number: never yellow, and a tick when all of it is there.
func TestTheSignThatFills(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		done, of int
		want     string
	}{{0, 7, "○"}, {1, 40, "◔"}, {2, 7, "◔"}, {3, 9, "◔"}, {4, 7, "◑"}, {5, 9, "◑"}, {6, 7, "◕"}, {7, 9, "◕"}, {39, 40, "◕"}, {7, 7, "✓"}, {1, 1, "✓"}} {
		for _, moves := range []bool{false, true} {
			st := howFull(c.done, c.of, moves)
			shows, breathes := motion(st, alive)
			if shows != c.want || breathes != (moves && c.done < c.of) {
				t.Errorf("%d of %d, moves %v: %q, breathes %v, want %q", c.done, c.of, moves, shows, breathes, c.want)
			}
			if st.FG == warm || st.FG == warn || (st.FG == good) != (c.done == c.of) {
				t.Errorf("%d of %d: the colour is %+v", c.done, c.of, st.FG)
			}
		}
	}
}

// signsIn is the characters that stand right before a text while Lens draws for a second, and whether their colour changes.
func signsIn(t *testing.T, v View, w int, text string) (shows string, breathes bool) {
	t.Helper()
	var seen []string
	var first, still Color
	v.Moves = true
	for beat := 0; beat < Beats; beat += Beats / 10 { // no sign turns faster
		v.Beat = beat
		c, word, there := cellBefore(Draw(v, w, 160), text)
		if !there {
			t.Fatalf("at %d columns there is no %q:\n%s", w, text, Draw(v, w, 160))
		}
		if beat == 0 {
			first, still = c.FG, word.FG
		}
		if word.FG != still {
			t.Fatalf("at %d columns %q moves with its sign", w, text)
		}
		breathes = breathes || c.FG != first
		if !slices.Contains(seen, c.Text) {
			seen = append(seen, c.Text)
		}
	}
	return strings.Join(seen, ""), breathes
}

// cellBefore is the sign two columns before a text, and how that begins.
func cellBefore(f *Frame, text string) (sign, word Cell, there bool) {
	want := strings.Split(text, "")
	for _, row := range f.Rows {
		for x := 2; x+len(want) <= len(row); x++ {
			if slices.EqualFunc(row[x:x+len(want)], want, func(c Cell, s string) bool { return c.Text == s }) && row[x-1].Text == " " && !strings.ContainsAny(row[x-2].Text, " │┃abcdefghijklmnopqrstuvwxyz") {
				return row[x-2], row[x], true
			}
		}
	}
	return Cell{}, Cell{}, false
}

// The same thing has the same sign wherever it stands: its card, a chip, a tile, a line, and beside a number.
func TestEverySignMoves(t *testing.T) {
	t.Parallel()
	const half = "◐◓◑◒"
	x := core.Session{ID: "s", Name: "docs", Folder: "/work", State: core.Working, Since: now, Began: now}
	k := job("A-1", "In Progress", "Keep the cart", 4, 7)
	b := board("shop", "a-1", k)
	k = b.Tasks[0]
	ref := core.Ref{Kind: core.RefIssue, Name: "acme/web#87", In: "acme/web"}
	q := core.Pull{Ref: ref, Number: 87, Title: "Show dates", Stage: core.Running, State: "2 checks running", Checks: 9, Done: 7, Branch: "a-1"}
	failing := q
	failing.Stage, failing.Failing, failing.Failed = core.Failing, 1, "lint"
	with := func(q core.Pull) core.Picture {
		p := withBoards(picture(x), b)
		r := repo("web", q)
		r.Folders = []string{"/work"}
		r.Trees.Set([]core.Tree{{Folder: "/work", Branch: "a-1"}, {Folder: "/shop.x", Branch: "a-1"}}, nil, now)
		p.Repos = append(p.Repos, r)
		return p
	}
	page := func(q core.Pull, d *core.Document) View { d.Pull = &q; return View{Picture: with(q), Doc: d} }
	paper := &core.Paper{Title: "Show dates", State: "OPEN", Repo: "acme/web", Number: 87}
	for i := range 9 {
		how := core.Passed
		if i > 6 {
			how = core.Runs
		}
		paper.Checks = append(paper.Checks, core.Run{Name: []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7", "slow check", "slower check"}[i], How: how, Began: now.Add(-time.Minute)})
	}
	of := func() View { return page(q, &core.Document{Ref: ref, Paper: paper}) }
	job1 := View{Picture: with(q), Doc: &core.Document{Ref: b.TaskRef(k), Board: &b, Task: &k, Brief: &core.Brief{Criteria: make([]core.Paragraph, 7)}}}
	for name, c := range map[string]struct {
		v        View
		text     string
		shows    string
		breathes bool
	}{
		"the card of a session":           {View{Picture: with(q)}, "docs  working", half, false},
		"the pull request in its card":    {View{Picture: with(q)}, "#87 ", "◕", true},
		"one that failed, in its card":    {View{Picture: with(failing)}, "#87 ", "✗", true},
		"the card of a pull request":      {View{Picture: with(q)}, "Show dates", half, false},
		"a task in the card of a session": {View{Picture: with(q)}, "A-1 ", "◑", true},
		"its card if one failed":          {View{Picture: with(failing)}, "Show dates", "✗", true},
		"the card of a task":              {View{Picture: with(q)}, "A-1 Keep", half, false},
		"a task on its board":             {View{Picture: with(q), Doc: &core.Document{Ref: b.Ref(), Board: &b, Column: 1}}, "A-1 ", half, false},
		"the page of a task":              {job1, "A-1 Keep", half, false},
		"its session":                     {job1, "docs", half, false},
		"its pull request":                {job1, "#87 Show", half, false},
		"the number of that":              {job1, "7 of 9", "◕", true},
		"the page of a session":           {View{Picture: with(q), Session: "s"}, "docs", half, false},
		"the page of a pull request":      {of(), "Show dates", half, false},
		"a check that runs":               {of(), "slow check", half, false},
		"a page that was opened earlier":  {View{Picture: with(q), Earlier: []Earlier{{Session: "s", Title: "docs", Opened: now}}}, "docs  session", half, false},
		"a pull request opened earlier":   {View{Picture: with(q), Earlier: []Earlier{{Ref: ref, Kind: "pull request", Title: "#87 Show dates", Opened: now}}}, "#87  pull request", half, false},
		"a task that was opened earlier":  {View{Picture: with(q), Earlier: []Earlier{{Ref: b.TaskRef(k), Kind: "task", Title: "A-1 Keep the cart", Opened: now}}}, "A-1  task", half, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for _, w := range []int{46, 47, 137, 288} {
				if w < 90 && len(c.v.Earlier) > 0 {
					continue // there the word is not beside the name
				}
				if shows, breathes := signsIn(t, c.v, w, c.text); shows != c.shows || breathes != c.breathes {
					t.Errorf("at %d columns it shows %q and breathes: %v, want %q and %v", w, shows, breathes, c.shows, c.breathes)
				}
			}
		})
	}
}

// Beside a task the name of its session stands still, and its sign breathes.
func TestTheSessionBesideItsTask(t *testing.T) {
	t.Parallel()
	x := core.Session{ID: "s", Name: "docs", Folder: "/work", State: core.Working, Full: 95}
	b := board("shop", "a-1", job("A-1", "In Progress", "Keep the cart", 4, 7))
	for _, w := range []int{40, 130} {
		signs, names := map[Color]bool{}, map[Color]bool{}
		for beat := range 3 * Beats {
			s := &sheet{v: View{Picture: withBoards(picture(x), b), Beat: beat, Moves: true}}
			rows, _ := s.criteria(b, b.Tasks[0], w, true)
			for _, row := range rows {
				for i, p := range row.left {
					if p.text == "docs" {
						signs[row.left[i-1].FG], names[p.FG] = true, true
					}
				}
			}
		}
		if len(signs) < 5 || len(names) != 1 {
			t.Errorf("in %d columns the sign has %d colours and the name %d", w, len(signs), len(names))
		}
	}
}

// In a pane that is so low that each thing has one row, a session has the sign that it has on its card.
func TestTheSignsInALowPane(t *testing.T) {
	t.Parallel()
	named := func(name string, s core.State) core.Session {
		return core.Session{ID: name, Name: name, State: s, Since: now}
	}
	v := View{Picture: picture(named("asks", core.Asking), named("works", core.Working), named("rests", core.AtRest))}
	for _, w := range []int{46, 47, 137, 288} {
		has(t, Draw(v, w, 12), "● asks: ", "◐ works: ", "○ rests: ")
	}
}

// Lens draws a page again and again only while a sign on it moves.
func TestWhichPagesMove(t *testing.T) {
	t.Parallel()
	x := core.Session{ID: "s", Name: "docs", Folder: "/work", State: core.AtRest, Since: now, Last: "Done."}
	k := job("A-1", "In Progress", "Keep the cart", 4, 7)
	ref := core.Ref{Kind: core.RefIssue, Name: "acme/web#87", In: "acme/web"}
	for name, c := range map[string]struct {
		change                   func(*core.Session, *core.Pull, *core.Task)
		session, board, task, pr bool
	}{
		"nothing runs":            {func(*core.Session, *core.Pull, *core.Task) {}, false, false, false, false},
		"the session works":       {func(x *core.Session, _ *core.Pull, _ *core.Task) { x.State = core.Working }, true, true, true, true},
		"the session asks":        {func(x *core.Session, _ *core.Pull, _ *core.Task) { x.State = core.Asking }, true, false, true, true},
		"the checks run":          {func(_ *core.Session, q *core.Pull, _ *core.Task) { q.Stage, q.Done = core.Running, 7 }, true, false, true, true},
		"a draft is checked":      {func(_ *core.Session, q *core.Pull, _ *core.Task) { q.Stage, q.Done = core.Draft, 7 }, false, false, false, false},
		"the task has a question": {func(_ *core.Session, _ *core.Pull, k *core.Task) { k.Asks = []core.Question{{Text: "Now?"}} }, false, true, true, false},
	} {
		x, q, k := x, core.Pull{Ref: ref, Number: 87, Stage: core.Ready, Checks: 9, Done: 9, Branch: "a-1"}, k
		c.change(&x, &q, &k)
		b := board("shop", "a-1", k)
		k = b.Tasks[0]
		p := withBoards(picture(x), b)
		r := repo("web", q)
		r.Folders = []string{"/work"}
		r.Trees.Set([]core.Tree{{Folder: "/work", Branch: "a-1"}, {Folder: "/shop.x", Branch: "a-1"}}, nil, now)
		p.Repos = append(p.Repos, r)
		for page, is := range map[string]struct {
			got, want bool
		}{
			"session":      {SignsMove(p, "s", nil), c.session},
			"board":        {SignsMove(p, "", &core.Document{Ref: b.Ref(), Board: &b, Column: 1}), c.board},
			"task":         {SignsMove(p, "", &core.Document{Ref: b.TaskRef(k), Board: &b, Task: &k}), c.task},
			"pull request": {SignsMove(p, "", &core.Document{Ref: ref, Pull: &q, Paper: &core.Paper{}}), c.pr},
			"check":        {SignsMove(p, "", &core.Document{Ref: ref, Paper: &core.Paper{Checks: checked("pw")}}), true},
			"old list":     {SignsMove(p, "", &core.Document{Ref: ref, Paper: &core.Paper{Checks: checked("pp")}}), c.session && x.State != core.AtRest},
			"nothing yet":  {SignsMove(p, "", nil), false},
		} {
			if is.got != is.want {
				t.Errorf("%s: the page of the %s moves: %v", name, page, is.got)
			}
		}
	}
}

// A worktree has the sign of its session, and its button that of its pull request. What nobody has stands still.
func TestTheSignsOfAWorktree(t *testing.T) {
	t.Parallel()
	const half = "◐◓◑◒"
	at := func(name string, state core.State, full int) core.Session {
		return core.Session{ID: name, Name: name, Folder: "/shop.oven", State: state, Since: now, Began: now, Full: full}
	}
	works, rests := at("busy", core.Working, 40), at("idle", core.AtRest, 40)
	for name, c := range map[string]struct {
		in       []core.Session
		stuck    bool
		text     string
		shows    string
		breathes bool
	}{
		"one works":                {[]core.Session{rests, works}, false, "shop.oven", half, false},
		"its context is full":      {[]core.Session{works, at("full", core.Working, 95)}, false, "shop.oven", half, true},
		"one waits, another works": {[]core.Session{works, at("asks", core.Asking, 40)}, false, "shop.oven", "●", true},
		"all are at rest":          {[]core.Session{rests}, false, "shop.oven", "○", false},
		"nobody has it":            {nil, false, "shop.oven", "●", false},
		"it does not merge":        {[]core.Session{works}, true, "shop.oven", "✗", false},
		"its pull request":         {nil, false, "#87 ", "◕", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := repo("shop", core.Pull{Number: 87, Title: "Bake", Stage: core.Running, Checks: 9, Done: 7, Branch: "oven"})
			tree := core.Tree{Folder: "/shop.oven", Branch: "oven", Changed: 1}
			r.Trees.Set([]core.Tree{tree}, nil, now)
			if c.stuck {
				r.Stands.Set(core.Stands{Main: "main", Trees: map[string]core.Standing{tree.Folder: {Conflicts: []string{"a.go"}}}}, nil, now)
			}
			p := picture(c.in...)
			p.Repos = []core.Repo{r}
			for _, w := range []int{46, 47, 137, 288} {
				if shows, breathes := signsIn(t, View{Picture: p}, w, c.text); shows != c.shows || breathes != c.breathes {
					t.Errorf("at %d columns it shows %q and breathes: %v, want %q and %v", w, shows, breathes, c.shows, c.breathes)
				}
			}
		})
	}
}

// That Lens itself is busy has a sign of its own, before words. It is never where a thing of the user has one.
func TestLensSaysThatItIsBusy(t *testing.T) {
	t.Parallel()
	const dots = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"
	q := core.Pull{Number: 87, Title: "Show dates", Stage: core.Running, Checks: 9, Done: 7}
	home := View{Picture: picture(core.Session{ID: "s", Name: "docs", State: core.Working, Since: now})}
	r := repo("web", q)
	r.Trees.Set([]core.Tree{{Folder: "/web", Main: true}}, nil, now)
	home.Picture.Repos = []core.Repo{r}
	first := home
	r.Pulls = core.Source[[]core.Pull]{}
	first.Picture.Repos = []core.Repo{r}
	opens, sends := home, asking()
	opens.Looking, sends.Sending = true, true
	for name, c := range map[string]struct {
		v     View
		words string
	}{
		"it opens a page":             {opens, "looking…"},
		"it sends an answer":          {sends, "sending…"},
		"it asks GitHub at first":     {first, "asking GitHub…"},
		"it asks again, for a while":  {func() View { v := home; v.Asking = 1; return v }(), "as of "},
		"it reads the sessions again": {func() View { v := home; v.Reading = 1; return v }(), "sessions read "},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for _, w := range []int{46, 137, 288} {
				if w < 90 && c.v.Reading > 0 {
					continue // on a phone the header does not say it
				}
				seen := map[string]bool{}
				for beat := Beats; beat < 2*Beats; beat++ {
					c.v.Moves, c.v.Beat = true, beat
					text := Draw(c.v, w, 60).String()
					before, _, there := strings.Cut(text, c.words)
					if !there {
						t.Fatalf("%q is not there at %d columns:\n%s", c.words, w, text)
					}
					sign := []rune(strings.TrimRight(before, " "))
					seen[string(sign[len(sign)-1])] = true
					if n := strings.Count(text, string(sign[len(sign)-1])); n != 1 {
						t.Fatalf("its sign is there %d times at %d columns:\n%s", n, w, text)
					}
				}
				for _, c := range dots {
					if !seen[string(c)] || len(seen) != len([]rune(dots)) {
						t.Fatalf("at %d columns it shows %v", w, seen)
					}
				}
				c.v.Moves = false
				if text := Draw(c.v, w, 60).String(); strings.ContainsAny(text, dots) {
					t.Errorf("without motion there is a sign:\n%s", text)
				}
			}
		})
	}

	// What is over at once has none.
	home.Moves, home.Asking, home.Beat = true, 10, 10+Beats/4-1
	if text := Draw(home, 137, 60).String(); strings.ContainsAny(text, dots) {
		t.Errorf("it comes too early:\n%s", text)
	}
}

// The sign on the small button of a task fills with its criteria. Only a task that is done has a tick.
func TestTheSmallButtonOfATask(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		status   string
		met, all int
		want     string
	}{{"In Progress", 0, 3, " ○ A-1 "}, {"In Progress", 1, 3, " ◔ A-1 "}, {"In Progress", 3, 3, " ● A-1 "}, {"To Do", 3, 3, " ● A-1 "}, {"Done", 3, 3, " ✓ A-1 "}, {"Done", 1, 3, " ✓ A-1 "}, {"In Progress", 0, 0, " A-1 "}} {
		b := board("shop", "a-1", job("A-1", c.status, "One", c.met, c.all))
		chip, sign := View{Picture: withBoards(picture(), b)}.taskChip(b, b.Tasks[0])
		if chip.text != c.want || sign.FG == warm {
			t.Errorf("%s with %d of %d: %q %+v", c.status, c.met, c.all, chip.text, sign)
		}
	}
}
