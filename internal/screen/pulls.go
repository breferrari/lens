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
	case core.Running, core.Behind, core.Blocked:
		return Style{Bold: true, FG: warn}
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
		right = "asking GitHub…"
	case !stamp.IsZero():
		right = as
	}
	s.heading(name, 0, right)
	s.warnings(failed)
	n := 1
	if s.W >= 90 {
		n = 3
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
		return "◌"
	case core.Failing, core.Conflicts:
		return "✗"
	case core.Behind, core.Blocked:
		return "!"
	}
	return "○"
}

func (s *sheet) pull(q core.RepoPull, n int) panel {
	look := tone(q.Stage)
	edge, act := darker(look.FG, 0.55), tinted("open ›", look.FG)
	if q.Stage == core.Ready { // quieter than "answer": that one is the first thing to do
		act = tinted("merge ›", look.FG)
	}
	if look.FG == quiet {
		edge, act = rules, pill("open ›", softer, chipBG)
	}
	lines := []ends{left(bit{fmt.Sprintf("%s #%d %s", mark(q.Stage), q.Number, q.State), look})}
	title := []string{q.Title}
	if n == 1 {
		title = inTwo(q.Title, s.W-6)
	}
	for _, l := range title {
		lines = append(lines, left(bit{l, soft}))
	}
	if q.Stage == core.Ready {
		if text := still(s.v.Picture.In(q.Repo)); text != "" {
			lines = append(lines, left(bit{text, Style{FG: warn}}))
		}
	}
	last := ends{left: []bit{{q.Repo.Name, Style{FG: softer}}}, right: []bit{act}}
	if q.Stage == core.Running && q.Checks > 0 {
		full, moving := s.v.Filled[q.Ref]
		if !moving {
			full = float64(q.Done) / float64(q.Checks)
		}
		last = ends{left: last.left, bar: true, full: full}
		if s.v.Moves {
			last.beat = s.v.Beat
		}
	}
	return panel{edge: edge, lines: append(lines, last), do: Action{Kind: OpenRef, Ref: q.Ref}}
}

// still says that one that can be merged may change yet.
func still(open []core.Session) string {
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
		return "its session is still working"
	}
	return fmt.Sprintf("%d of its %d sessions still working", n, len(open))
}

// pullFailures says which repositories did not answer, since when, and why. Those with the same reason share a line.
func pullFailures(p core.Picture) (out []string) {
	if p.NoRepos != nil {
		out = append(out, "Some repositories may be missing: "+p.NoRepos.Error())
	}
	var reasons []string
	names, since := map[string][]string{}, map[string]time.Time{}
	for _, r := range p.Repos {
		if r.Pulls.Err == nil {
			continue
		}
		why := r.Pulls.Err.Error()
		if names[why] == nil {
			reasons = append(reasons, why)
		}
		names[why] = append(names[why], r.Name)
		if at := r.Pulls.At; !at.IsZero() && (since[why].IsZero() || at.Before(since[why])) {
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
				o.off, o.marked = s.NoMessage() != "", v.For == s.ID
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
		list = append(list, option{title: m.Name, short: true, do: do(Action{Kind: Choose, Session: open[0].ID, Answer: m.Words}), off: len(open) == 1 && open[0].NoMessage() != ""})
	}
	if v.Can.Why(core.Focus) == "" {
		list = append(list, option{title: "Go to pane", short: true, do: do(Action{Kind: GoToPane, Session: open[0].ID})})
	}
	return list
}
