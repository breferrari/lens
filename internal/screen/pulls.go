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

// ready counts those that can be merged. As long as nobody answered, no number is known.
func ready(p core.Picture) (n int, known bool) {
	for _, r := range p.Repos {
		known = known || r.Pulls.Known()
		for _, q := range r.Pulls.Value {
			if q.Stage == core.Ready {
				n++
			}
		}
	}
	return n, known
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
	last := ends{left: []bit{{indent, soft}}, right: []bit{act}}
	room := w - 1 - Width(act.text)
	if q.Stage == core.Running && q.Checks > 0 {
		full, moving := s.v.Filled[q.Ref]
		if !moving {
			full = float64(q.Done) / float64(q.Checks)
		}
		far := fmt.Sprintf("%d of %d", q.Done, q.Checks)
		if !q.Since.IsZero() {
			far = fits(room, far+" · "+lasting(s.v.Picture.Now, q.Since), far) // the bar takes what is left, if anything is
		}
		last.right, last.bar, last.full = []bit{{far + " ", soft}, act}, true, full
		if s.v.Moves {
			last.beat = s.v.Beat
		}
	} else {
		last.left = append(last.left, s.known(q, room)...)
	}
	return panel{edge: rules, side: look.FG, foot: 2, lines: append(lines, last), do: Action{Kind: OpenRef, Ref: q.Ref}}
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

// known is what else there is to say, on one line: why it stands where it does, and then its checks.
func (s *sheet) known(q core.RepoPull, w int) []bit {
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
	case q.Stage == core.Unsettled:
		why = fits(w, "GitHub is still checking it", "GitHub checks it")
	case q.Stage == core.Draft && q.Conflicts:
		why = "has conflicts"
	}
	switch running := q.Checks - q.Done; {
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
		}{{running, " · %d running"}, {cancelled, " · %d cancelled"}} {
			const least = 8 // of the name, or it says nothing
			if text := rest + fmt.Sprintf(more.text, more.n); more.n > 0 && w-Width(text) >= least {
				rest = text
			}
		}
		return []bit{{clip(q.Failed, w-Width(rest)), Style{FG: bad}}, {rest, soft}}
	case q.Stage == core.Failing:
		return []bit{{fits(w, "a check did not pass", "a check failed"), soft}}
	case running > 0:
		sign := s.v.sign(howFull(q.Done, q.Checks, true))
		return []bit{sign, {fits(w-Width(sign.text), fmt.Sprintf("%d of %d checks done", q.Done, q.Checks), fmt.Sprintf("%d of %d done", q.Done, q.Checks)), soft}}
	case q.Checks == 0:
		return []bit{{"no checks", soft}}
	case q.Checks == 1:
		return []bit{{"its check passed", soft}}
	}
	sign := s.v.sign(howFull(q.Checks, q.Checks, false))
	return []bit{sign, {fits(w-Width(sign.text), fmt.Sprintf("all %d checks passed", q.Checks), fmt.Sprintf("all %d passed", q.Checks)), soft}}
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
