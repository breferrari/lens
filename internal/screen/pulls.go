package screen

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// AllPulls shows the pull requests that Home left out.
const AllPulls ActionKind = "all pull requests"

// Which leads to the sessions to choose from. Answer is what to say, or empty to go to one.
const Which ActionKind = "which session"

const firstPulls = 8 // more would push the sessions far down

var (
	good = rgb(166, 227, 161)
	warn = rgb(249, 226, 175)
)

func tone(s core.Stage) Style {
	switch s {
	case core.Ready:
		return Style{Bold: true, FG: good}
	case core.Running: // like a session that works. Yellow is only for what waits on the user
		return Style{Bold: true, FG: calm}
	case core.Failing, core.Conflicts:
		return Style{Bold: true, FG: bad}
	}
	return Style{Bold: true, FG: quiet}
}

// pulls gives those that Home shows, and how many it leaves out.
func pulls(v View) (list []core.RepoPull, more int) {
	list = v.Picture.Pulls()
	if n := len(list) - firstPulls; n > 0 && !v.AllPulls {
		return list[:firstPulls], n
	}
	return list, 0
}

func morePulls(n int) string {
	if n == 1 {
		return "1 more pull request"
	}
	return fmt.Sprintf("%d more pull requests", n)
}

// pulls shows the pull requests, or nothing if everybody answered and there are none.
func (s *sheet) pulls() {
	p := s.v.Picture
	list, more := pulls(s.v)
	failed := pullFailures(p)
	asking, stamp := false, time.Time{}
	for _, r := range p.Repos {
		at := r.Pulls.At
		asking = asking || at.IsZero() && r.Pulls.Err == nil
		if !at.IsZero() && (stamp.IsZero() || at.Before(stamp)) {
			stamp = at
		}
	}
	if len(list) == 0 && len(failed) == 0 && !asking {
		return
	}
	const name = "PULL REQUESTS"
	right, as := "", "as of "+stamp.Format("15:04")
	switch {
	case slices.ContainsFunc(p.Repos, func(r core.Repo) bool { return r.Pulls.Err != nil }):
		right = "GitHub did not answer"
		if full := right + ", " + as; !stamp.IsZero() && Width(name+full) <= s.W-6 { // the lines below have the time too
			right = full
		}
	case asking:
		right = s.v.busy("asking GitHub…")
	case !stamp.IsZero():
		right = s.v.again(s.v.Asking, as)
	}
	s.heading(name, 0, right)
	s.warnings(failed)
	n := 1
	switch { // so many that nothing which is known about the checks has to go
	case s.W >= 118:
		n = 3
	case s.W >= 90:
		n = 2
	}
	var cards []panel
	for _, q := range list {
		cards = append(cards, s.pull(q, n))
	}
	if more > 0 {
		cards = append(cards, panel{edge: rules, lines: []ends{left(bit{morePulls(more), strong}), {right: []bit{pill("show all ›", softer, chipBG)}}}, do: Action{Kind: AllPulls}})
	}
	s.panels(cards, n)
	s.gap()
}

// mark says the stage without its colour.
func mark(s core.Stage) string {
	switch s {
	case core.Ready:
		return "✓"
	case core.Running:
		return "◐"
	case core.Failing, core.Conflicts:
		return "✗"
	case core.Behind, core.Blocked:
		return "!"
	}
	return "○"
}

// pull is the card of one: a sign for how it stands and its title, where it is from, and what is known about its checks.
// All rows line up with the title.
func (s *sheet) pull(q core.RepoPull, n int) panel {
	const indent = "  " // as wide as the sign
	w, look := s.inside(n)-len(indent), tone(q.Stage)
	title, act := strong, pill("open ›", softer, chipBG)
	switch q.Stage {
	case core.Draft:
		title = soft
	case core.Failing, core.Conflicts:
		act = tinted("open ›", look.FG)
	}
	var lines []ends
	for i, l := range inTwo(q.Title, w) {
		sign := bit{indent, look}
		if i == 0 {
			sign = s.v.sign(ofPull(q.Pull))
		}
		lines = append(lines, left(sign, bit{l, title}))
	}
	state := bit{stands(q.Pull), look}
	number := fmt.Sprintf(" #%d", q.Number)
	name := give(q.Repo.Name, w-1-Width(state.text), number)
	lines = append(lines, ends{left: []bit{{indent, soft}, {name, Style{FG: softer, Bold: true}}, {number, soft}}, right: []bit{state}})
	add := func(row ...bit) { lines = append(lines, left(append([]bit{{indent, soft}}, row...)...)) }
	why := s.why(q, w)
	if len(why) > 0 {
		add(why...)
	}
	for _, r := range s.checked(q, w, len(why) > 0) {
		add(r...)
	}
	lines = append(lines, ends{right: []bit{act}})
	return panel{edge: rules, side: look.FG, foot: 1, lines: lines, do: Action{Kind: OpenRef, Ref: q.Ref}}
}

// besideBar is how many columns the words beside a bar have: as many on every card, so that all bars are equally long and
// all counts begin at one place. In a narrow card they are fewer, and the words shorter. With still less room the bar has a
// row of its own, and so have the words.
func besideBar(w int) int {
	const long, short, least = 22, 17, 8 // "✓ all 70 checks passed", "70 of 70 · 59 min", and of a bar
	switch {
	case w-2-long >= 2*long:
		return long
	case w-2-short >= least:
		return short
	}
	return 0
}

// checked is the bar of the checks with the count and the minutes. The bar is as long at the end as before, whatever the
// words say.
func (s *sheet) checked(q core.RepoPull, w int, explained bool) [][]bit {
	n, words, bar := q.Checks, besideBar(w), w
	if words > 0 {
		bar = w - 2 - words
	}
	placed := func(b []bit, said ...bit) [][]bit {
		switch {
		case len(said) == 0:
			return [][]bit{b}
		case words == 0:
			return [][]bit{b, said}
		}
		return [][]bit{slices.Concat(b, []bit{{"  ", soft}}, said)}
	}
	if words == 0 {
		words = w
	}
	switch {
	case n > 0:
	case q.Stage == core.Unsettled:
		return placed(s.v.comet(bar)) // that it is not settled stands above it
	case q.Stage == core.Running:
		return placed(s.v.comet(bar), bit{clip("no count yet", words), soft})
	case explained:
		return nil
	default:
		return [][]bit{{{"no checks", soft}}}
	}

	list, known := q.Runs, len(q.Runs) == n
	if !known {
		list = nameless(q.Pull)
	}
	g := s.v.gauge(Bar{Ref: q.Ref}, list, true)
	passed := 0
	for _, c := range list {
		passed += btoi(c.How == core.Passed)
	}
	said := []string{fmt.Sprintf("%d of %d", q.Done, n)}
	switch {
	case q.Done < n && !q.Since.IsZero():
		long := lasting(s.v.Picture.Now, q.Since)
		said = []string{said[0] + " · " + long, said[0] + " · " + strings.TrimSuffix(long, " min"), said[0]}
		if !strings.Contains(long, " h ") { // minutes alone need their word
			said = slices.Delete(said, 1, 2)
		}
	case q.Done == n && q.Failing+q.Cancelled > 0:
		said[0] = fmt.Sprintf("%d of %d passed", passed, n)
	}
	row := g.smooth
	if known {
		row = g.bar
	}
	if g.crossed >= 0.5 && q.Done == n && q.Failing+q.Cancelled == 0 {
		last := []string{allOf(list, " checks"), allOf(list, "")}
		if n == 1 && passed == 1 {
			last = []string{"its check passed", "it passed"}
		}
		if passed < n { // one that was skipped did not fail, and "8 of 9 passed" would sound like it
			last = append(last, fmt.Sprintf("%d ok, %d skipped", passed, n-passed))
		}
		return placed(row(bar), g.said(bit{}, bit{"✓ " + fits(words-2, last...), Style{FG: good}}))
	}
	return placed(row(bar), bit{fits(words, said...), soft})
}

// nameless makes a list of checks of which only the numbers are known.
func nameless(q core.Pull) (out []core.Run) {
	for i := range q.Checks {
		how := core.Runs
		switch {
		case i < q.Failing:
			how = core.Broken
		case i < q.Failing+q.Cancelled:
			how = core.GivenUp
		case i < q.Done:
			how = core.Passed
		}
		out = append(out, core.Run{How: how})
	}
	return out
}

// stands says how one stands, in a word or two.
func stands(q core.Pull) string {
	switch q.Stage {
	case core.Ready:
		return "ready"
	case core.Running:
		return fmt.Sprintf("%d running", q.Checks-q.Done)
	case core.Failing:
		switch {
		case q.Failing > 0:
			return fmt.Sprintf("%d failing", q.Failing)
		case q.Cancelled > 0:
			return fmt.Sprintf("%d cancelled", q.Cancelled)
		}
		return "not passed"
	case core.Conflicts:
		return "conflicts"
	case core.Behind:
		return "behind"
	case core.Blocked:
		return "blocked"
	case core.Draft:
		return "draft"
	}
	return "not settled"
}

// why is what else there is to say about where it stands, on one line, or nothing.
func (s *sheet) why(q core.RepoPull, w int) []bit {
	why := ""
	switch {
	case q.Stage == core.Ready:
		if text := still(s.v.Picture.In(q.Repo), w); text != "" {
			return []bit{{text, Style{FG: calm}}}
		}
	case q.Stage == core.Behind:
		why = fits(w, "behind its base branch", "its base moved on")
	case q.Stage == core.Blocked:
		why = fits(w, "by the repository rules", "repository rules")
	case q.Stage == core.Unsettled && q.Checks > 0:
		why = fits(w, "GitHub is still checking it", "GitHub checks it")
	case q.Stage == core.Draft && q.Conflicts:
		why = "has conflicts"
	}
	switch {
	case why != "":
		return []bit{{why, soft}}
	case q.Failing+q.Cancelled > 0:
		cancelled := q.Cancelled
		if q.Failing == 0 {
			cancelled = 0 // the words above count these already
		}
		rest := ""
		for _, more := range []struct {
			n    int
			text string
		}{{q.Checks - q.Done, " · %d running"}, {cancelled, " · %d cancelled"}} {
			const least = 8 // of the name, or it says nothing
			if text := rest + fmt.Sprintf(more.text, more.n); more.n > 0 && w-Width(text) >= least {
				rest = text
			}
		}
		return []bit{{clip(q.Failed, w-Width(rest)), Style{FG: bad}}, {rest, soft}}
	case q.Stage == core.Failing:
		return []bit{{fits(w, "a check did not pass", "a check failed"), soft}}
	}
	return nil
}

// fits gives the first text that has room, or else the last one.
func fits(w int, texts ...string) string {
	for _, t := range texts {
		if Width(t) <= w {
			return t
		}
	}
	return texts[len(texts)-1]
}

// lasting is how long something goes on already.
func lasting(now, since time.Time) string {
	if now.Sub(since) < time.Minute {
		return "<1 min"
	}
	return strings.TrimSuffix(agoText(now, since), " ago")
}

// still says that one that can be merged may change yet.
func still(open []core.Session, w int) string {
	n := 0
	for _, s := range open {
		if s.State == core.Working {
			n++
		}
	}
	switch {
	case n == 0:
		return ""
	case len(open) == 1:
		return fits(w, "its session is still working", "its session works")
	}
	return fits(w, fmt.Sprintf("%d of its %d sessions still working", n, len(open)), fmt.Sprintf("%d of %d sessions work", n, len(open)))
}

// pullFailures says which repositories did not answer, since when, and why. Those with the same reason share a line.
func pullFailures(p core.Picture) (out []string) {
	if p.NoRepos != nil {
		out = append(out, "Some repositories may be missing: "+p.NoRepos.Error())
	}
	return append(out, silent(p.Repos, func(r core.Repo) (time.Time, error) { return r.Pulls.At, r.Pulls.Err })...)
}

// silent says of which repositories something could not be asked.
func silent(repos []core.Repo, failed func(core.Repo) (time.Time, error)) (out []string) {
	var reasons []string
	names, since := map[string][]string{}, map[string]time.Time{}
	for _, r := range repos {
		at, err := failed(r)
		if err == nil {
			continue
		}
		why := err.Error()
		if names[why] == nil {
			reasons = append(reasons, why)
		}
		names[why] = append(names[why], r.Name)
		if !at.IsZero() && (since[why].IsZero() || at.Before(since[why])) {
			since[why] = at
		}
	}
	for _, why := range reasons {
		who := strings.Join(names[why], ", ")
		if n := len(names[why]); n > 2 {
			who = fmt.Sprintf("%d repositories", n)
		}
		if at := since[why]; !at.IsZero() {
			who += " since " + at.Format("15:04")
		}
		out = append(out, who+": "+strings.TrimPrefix(why, "GitHub did not answer: ")) // the heading says that much
	}
	return out
}

// about is the line below the title. For an open pull request it says where it stands and who works in its repository.
func about(v View) string {
	d := v.Doc
	if d.Pull == nil {
		return d.Sub
	}
	repo, known := v.Picture.Repo(d.Ref.In)
	if !known {
		return d.Pull.State + " · " + d.Sub
	}
	who := "no session open for it"
	switch open := v.Picture.In(repo); {
	case len(open) == 1 && open[0].State == core.Working:
		who = "its session " + open[0].Name + " is still working"
	case len(open) == 1:
		who = "its session is " + open[0].Name
	case len(open) > 1:
		var names []string
		for _, s := range open {
			names = append(names, s.Name)
		}
		who = "its sessions are " + strings.Join(names, ", ")
	}
	return d.Pull.State + " · " + who + " · " + d.Sub
}

// asks gives the buttons that say something to a session of the repository, or go to it. With more than one session the
// first tap only chooses what to say, and then the sessions are the buttons.
func (f *Frame) asks(v View) (list []option) {
	repo, _ := v.Picture.Repo(v.Doc.Ref.In)
	var open []core.Session
	for _, s := range v.Picture.In(repo) {
		if s.Pane != "" {
			open = append(open, s)
		}
	}
	if len(open) == 0 {
		return nil
	}
	if v.Which != nil {
		for _, s := range open {
			o := option{title: s.Name, more: does(s) + " · " + short(s.Folder, v.Home), do: Action{Kind: GoToPane, Session: s.ID}}
			if *v.Which != "" {
				o.do = Action{Kind: Choose, Session: s.ID, Answer: *v.Which}
				for _, m := range v.Doc.Pull.Messages() {
					if m.Words == *v.Which {
						o.off = s.Not(m) != ""
					}
				}
				o.marked = v.For == s.ID
			}
			list = append(list, o)
		}
		return list
	}
	do := func(alone Action) Action {
		if len(open) > 1 {
			return Action{Kind: Which, Answer: alone.Answer}
		}
		return alone
	}
	for _, m := range v.Doc.Pull.Messages() {
		list = append(list, option{title: m.Name, short: true, do: do(Action{Kind: Choose, Session: open[0].ID, Answer: m.Words}), off: len(open) == 1 && open[0].Not(m) != ""})
	}
	if v.Can.Why(core.Focus) == "" {
		list = append(list, option{title: "Go to pane", short: true, do: do(Action{Kind: GoToPane, Session: open[0].ID})})
	}
	return list
}
