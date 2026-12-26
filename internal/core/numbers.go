package core

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Number is what GitHub says about an issue or a pull request that another pane names.
type Number struct {
	Ref     Ref // opens it
	Number  int
	Title   string
	State   string // "open", "closed" or "merged"
	Missing bool   // GitHub says that there is none
	Pull    bool   // it is a pull request
}

// Merged says that it stays as it is.
func (n Number) Merged() bool { return n.State == "merged" }

// Told is one answer of GitHub about the numbers of a repository.
type Told struct {
	On      string // the name of the repository there, or "" if it did not say
	Numbers []Number
	Of      map[string]Number // the pull request of each commit that it was asked about, or none
}

// Lookup is what to ask GitHub about one repository: all its numbers and commits at once.
type Lookup struct {
	Repo    Repo
	Numbers []int
	Commits []string // their whole ids
}

// on is the name of the repository on GitHub, or "".
func (r Repo) on() string {
	if len(r.Pulls.Value) > 0 {
		return r.Pulls.Value[0].Ref.In
	}
	return r.On
}

// Same says whether both are one repository.
func (r Repo) Same(o Repo) bool {
	return r.Dir == o.Dir && (r.Dir != "" || strings.EqualFold(r.Name, o.Name))
}

// Lookups gives the numbers and the commits that the other panes name, by their repositories. An open pull request is known
// from the list, and what is merged stays so. A number whose repository is not known cannot be asked for.
func (p Picture) Lookups() (out []Lookup) {
	of := func(r Repo) *Lookup {
		i := slices.IndexFunc(out, func(q Lookup) bool { return q.Repo.Same(r) })
		if i < 0 {
			i, out = len(out), append(out, Lookup{Repo: r})
		}
		return &out[i]
	}
	for _, m := range p.Mentions.Value {
		if m.Ref.Kind == RefCommit && m.Commit.Hash != "" {
			r, _, ok := p.treeOf(Session{Folder: m.Ref.In})
			known := r.Of[m.Commit.Hash]
			listed := slices.ContainsFunc(r.Pulls.Value, func(q Pull) bool { return q.Number == known.Number })
			if !ok || known.Merged() || listed {
				continue
			}
			if q := of(r); !slices.Contains(q.Commits, m.Commit.Hash) {
				q.Commits = append(q.Commits, m.Commit.Hash)
			}
			continue
		}
		n, err := strconv.Atoi(digits(m.Ref))
		if m.Ref.Kind != RefIssue || err != nil {
			continue
		}
		r, name := p.repoOf(m)
		switch _, open, says := p.number(m); {
		case open != nil, says != nil && says.Merged(), name == "":
			continue
		case r == nil:
			r = &Repo{Name: name}
		}
		if q := of(*r); !slices.Contains(q.Numbers, n) {
			q.Numbers = append(q.Numbers, n)
		}
	}
	for _, q := range out {
		slices.Sort(q.Numbers)
	}
	return out
}

// Tell takes the answer to a question. What GitHub did not answer for stays as it was.
func (p *Picture) Tell(q Lookup, t Told, err error, at time.Time) {
	i := slices.IndexFunc(p.Repos, q.Repo.Same)
	var r *Repo
	switch j := p.other(q.Repo.Name); {
	case i >= 0:
		r = &p.Repos[i]
	case q.Repo.Dir != "": // nobody works there any more
		return
	case j >= 0:
		r = &p.Others[j]
	default:
		p.Others = append(p.Others, Repo{Name: q.Repo.Name})
		r = &p.Others[len(p.Others)-1]
	}
	if t.On != "" {
		r.On = t.On
	}
	now := slices.DeleteFunc(slices.Clone(r.Numbers.Value), func(old Number) bool {
		return slices.ContainsFunc(t.Numbers, func(n Number) bool { return n.Number == old.Number })
	})
	r.Numbers.Value = append(now, t.Numbers...)
	if len(t.Of) > 0 {
		all := maps.Clone(r.Of)
		if all == nil {
			all = map[string]Number{}
		}
		maps.Copy(all, t.Of)
		r.Of = all
	}
	if r.Numbers.Err = err; err == nil {
		r.Numbers.At = at
	}
}

// Forget drops what GitHub said about numbers that nobody names any more. It is not asked about them again, so it would
// get old. What is merged stays so, also for a commit.
func (p *Picture) Forget() {
	asked, commits := p.Lookups(), map[string]bool{}
	for _, m := range p.Mentions.Value {
		commits[m.Commit.Hash] = true
	}
	named := func(r Repo) (q Lookup) {
		if i := slices.IndexFunc(asked, func(q Lookup) bool { return q.Repo.Same(r) }); i >= 0 {
			q = asked[i]
		}
		return q
	}
	tidy := func(list []Repo) []Repo {
		list = slices.Clone(list)
		for i, r := range list {
			list[i].Of = maps.Clone(r.Of)
			maps.DeleteFunc(list[i].Of, func(hash string, n Number) bool { return !n.Merged() && !commits[hash] })
			now := named(r)
			if len(now.Numbers)+len(now.Commits) == 0 {
				list[i].Numbers.Err = nil // nothing is asked, so nothing fails
			}
			list[i].Numbers.Value = slices.DeleteFunc(slices.Clone(r.Numbers.Value), func(n Number) bool {
				return !n.Merged() && !slices.Contains(now.Numbers, n.Number)
			})
		}
		return list
	}
	p.Repos = tidy(p.Repos)
	p.Others = slices.DeleteFunc(tidy(p.Others), func(r Repo) bool { return len(named(r).Numbers)+len(r.Numbers.Value) == 0 })
}
