package screen

import (
	"fmt"
	"slices"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// counted is how many things of a section stand in one way, for the header. It wears the sign and the colour of its section.
type counted struct {
	state
	n    int
	says [3]string // from all of its words to the number alone
}

const between = "  " // two counts. Each begins with a sign, so that is enough

// shorter is the three ways to say a number: with all words, with few, and alone.
func shorter(n int, long, short string) [3]string {
	return [3]string{long, fmt.Sprintf("%d %s", n, short), fmt.Sprint(n)}
}

// tallied puts counts beside each other, and leaves out what is zero. With less room they have fewer words, from the
// first way to say them to the last one: the last counts give way first, but either all of them have words or none has. If
// that is still too long, the last counts are not there, because half a number is wrong.
func (v View) tallied(list []counted, look *Style, first, last, room int) []bit {
	list = slices.DeleteFunc(slices.Clone(list), func(x counted) bool { return x.n == 0 })
	row := func(way, less int) (out []bit) { // so many of the last ones have fewer words
		for i, x := range list {
			if i > 0 {
				out = append(out, bit{between, soft})
			}
			said := bit{x.says[way], Style{FG: x.FG}}
			if i >= len(list)-less {
				said.text = x.says[way+1]
			}
			if look != nil {
				said.Style = *look
			}
			out = append(out, v.sign(x.state), said)
		}
		return out
	}
	for ; len(list) > 0; list = list[:len(list)-1] {
		for way := first; way <= last; way++ {
			less := 0
			if way == 0 && last > 0 {
				less = len(list) - 1
			}
			for n := range less + 1 {
				if out := row(way, n); length(out) <= room {
					return out
				}
			}
		}
	}
	return nil
}

// most is the state that says most of several: one that is worth a look, then one that runs.
func most(list []state) state {
	return slices.MaxFunc(list, func(a, b state) int {
		rank := func(x state) int { return 2*btoi(x.look) + btoi(x.turn != nil) }
		return rank(a) - rank(b)
	})
}

// sessions counts those that do the same.
func (v View) sessions(list []core.Session, doing string) counted {
	if len(list) == 0 {
		return counted{}
	}
	var all []state
	for _, x := range list {
		all = append(all, ofSession(x, v.Picture.Now))
	}
	n := len(list)
	return counted{most(all), n, shorter(n, count(n, "session")+" "+doing, doing)}
}

// goesOn is what goes on: the pull requests by how they stand, and the sessions that work.
func (v View) goesOn(others []core.Session) (out []counted) {
	stands := map[core.Stage]int{}
	for _, q := range v.Picture.Pulls() {
		stands[q.Stage]++
	}
	for _, x := range []struct {
		stage       core.Stage
		long, short string
	}{{core.Failing, "failing", "failing"}, {core.Ready, "ready to merge", "ready"}, {core.Running, "with checks running", "running"}} {
		n := stands[x.stage]
		out = append(out, counted{ofPull(core.Pull{Stage: x.stage}), n, shorter(n, fmt.Sprintf("%d %s", n, x.long), x.short)})
	}
	return append(out, v.sessions(in(others, core.Working), "working"))
}

// quiet is what nobody has to look at now.
func (v View) quiet(others []core.Session) []counted {
	p, over := v.Picture, 0
	tasks := func(which core.Phase) counted {
		var all []state
		for _, b := range p.Boards() {
			for _, t := range b.In(which) {
				t.Asks = nil // its question is not what is counted here
				all = append(all, ofTask(p, b, t))
			}
		}
		n := len(all)
		if n == 0 {
			return counted{}
		}
		return counted{most(all), n, shorter(n, count(n, "task")+" "+string(which), string(which))}
	}
	for _, r := range p.Repos {
		for _, t := range r.Trees.Value {
			over += btoi(r.LeftOver(t))
		}
	}
	return []counted{
		v.sessions(in(others, core.AtRest), "finished"), tasks(core.ToVerify), tasks(core.Doing),
		{state{still: "○", Style: soft}, over, shorter(over, count(over, "worktree")+" left over", "left over")},
	}
}

func in(list []core.Session, does core.State) (out []core.Session) {
	for _, x := range list {
		if x.State == does {
			out = append(out, x)
		}
	}
	return out
}

// whoWaits is a session or a task that waits on the user, and since when, or zero.
type whoWaits struct {
	name  string
	since time.Time
}

// allWaiting is all that waits on the user: these sessions, and then the tasks with a question, by their numbers.
func (v View) allWaiting(sessions []core.Session) (out []whoWaits) {
	for _, x := range sessions {
		out = append(out, whoWaits{oneLine(x.Name), x.Since})
	}
	for _, x := range allAsking(v.Picture) {
		out = append(out, whoWaits{oneLine(x.task.ID), x.task.Asks[0].At})
	}
	return out
}

// who says who waits and for how long, in the order of their cards, as many as there is room for. How many
// there are stands before it. The first one is there in any case, with a shorter name if need be.
func (v View) who(waiting []whoWaits, room int) (out []bit) {
	for i, x := range waiting {
		long, gap := "", bit{between, soft}
		if !x.since.IsZero() {
			long = " " + lasting(v.Picture.Now, x.since)
		}
		name := x.name
		if i == 0 {
			name = clip(name, room-Width(gap.text+long))
		} else {
			gap.text = " · "
		}
		next := []bit{gap, {name, normal}, {long, soft}}
		if name == "" || length(out)+length(next) > room {
			break
		}
		out = append(out, next...)
	}
	return out
}
