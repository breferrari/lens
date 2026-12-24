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
	return Style{Bold: true, Dim: true}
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

func pullTitle(q core.RepoPull) string { return fmt.Sprintf("● #%d %s", q.Number, q.State) }

func morePulls(n int) string {
	if n == 1 {
		return "1 more pull request"
	}
	return fmt.Sprintf("%d more pull requests", n)
}

// pullRows is the pull requests, or nothing if everybody answered and there are none.
func pullRows(v View, w int) (rows []row) {
	p := v.Picture
	list, more := pulls(v)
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
		return nil
	}

	name, as := "PULL REQUESTS", "as of "+stamp.Format("15:04")
	switch {
	case slices.ContainsFunc(p.Repos, func(r core.Repo) bool { return r.Pulls.Err != nil }):
		name += " · GitHub did not answer"
		if full := name + ", " + as; !stamp.IsZero() && Width(full) <= w-3 { // the notes below have the time too
			name = full
		}
	case asking:
		name += " · asking GitHub…"
	case !stamp.IsZero():
		name += " · " + as
	}
	rows = []row{heading(name)}
	for _, text := range failed {
		rows = append(rows, note(text, w, bad))
	}
	if len(list) == 0 && len(failed) == 0 {
		rows[0].h = 2
	}
	var c []card
	for _, q := range list {
		where := q.Repo.Name
		if q.Stage == core.Ready {
			where += still(p.In(q.Repo))
		}
		c = append(c, card{tileBG, []line{{pullTitle(q), tone(q.Stage)}, {q.Title, dim}, {where, Style{}}}, Action{Kind: OpenRef, Ref: q.Ref}})
	}
	rows = append(rows, cards(c, w)...)
	if more > 0 {
		rows = append(rows, tiles([]card{{tileBG, []line{{morePulls(more), Style{Bold: true}}, {"show all of them", dim}}, Action{Kind: AllPulls}}}, w, 2)...)
	}
	return rows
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
		return " · its session is still working"
	}
	return fmt.Sprintf(" · %d of its %d sessions still working", n, len(open))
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
