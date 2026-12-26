package core

import (
	"cmp"
	"fmt"
	"slices"
	"time"
)

// Repo is a repository that somebody works in, with its open pull requests.
type Repo struct {
	Dir     string   // what all its worktrees share, so it says which one it is
	Name    string   // of its folder
	Folders []string // those of the panes and sessions that belong to it
	Pulls   Source[[]Pull]
	Trees   Source[[]Tree]
	Stands  Source[Stands]
	Past    Source[[]Past]
	Rooms   map[string]Room // that left-over worktrees take, by their folder

	On      string            // its name on GitHub, if an answer about its numbers said it
	Numbers Source[[]Number]  // what else GitHub said about the numbers that other panes name. It may have a value and an error
	Of      map[string]Number // the pull request of each commit that other panes name, or none, by the whole id of the commit
}

// Pull is an open pull request.
type Pull struct {
	Ref    Ref // opens it
	Number int
	Title  string
	Stage  Stage
	State  string // in words
	Checks int    // how many there are
	Done   int    // and how many of them have ended

	Failing, Cancelled int
	Failed             string    // the name of the first that failed or was cancelled
	Since              time.Time // when the oldest that still runs began, if GitHub says so
	Conflicts          bool
	Runs               []Run // each of its checks, in GitHub's order

	Branch string // or "" if its name says nothing about the branches here
}

// Messages are what Lens offers to say about it to a session of its repository. Lens merges nothing itself.
func (q Pull) Messages() (out []Message) {
	switch q.Stage {
	case Ready:
		merge := fmt.Sprintf("Merge #%d", q.Number)
		out = append(out, Message{Name: merge, Words: merge + ".", Target: merge, Main: true})
	case Failing:
		out = append(out, Message{Name: "Ask it to fix this", Words: fmt.Sprintf("The checks of #%d fail. Find out why, fix it and push. Do not merge.", q.Number), Main: true})
	}
	return append(out, Message{Name: "What's left?", Asks: true, Words: fmt.Sprintf("What is left before #%d can merge? Short answer.", q.Number)})
}

// Stage says what can be done with a pull request. They are in the order in which Home lists them.
type Stage int

const (
	Failing Stage = iota + 1
	Conflicts
	Ready
	Running   // its checks are
	Unsettled // GitHub has not decided yet
	Behind    // its base branch
	Blocked
	Draft
)

// RepoPull is a pull request with its repository.
type RepoPull struct {
	Pull
	Repo Repo
}

// Pulls is every known pull request, what fails first, because that is what somebody has to look at. Those that are alike stay in one order, whoever works
// or waits at the moment.
func (p Picture) Pulls() (out []RepoPull) {
	for _, r := range p.Repos {
		for _, q := range r.Pulls.Value {
			out = append(out, RepoPull{q, r})
		}
	}
	slices.SortStableFunc(out, func(a, b RepoPull) int {
		return cmp.Or(cmp.Compare(a.Stage, b.Stage), cmp.Compare(a.Repo.Name, b.Repo.Name), cmp.Compare(a.Repo.Dir, b.Repo.Dir))
	})
	return out
}

// Repo finds the repository that has a name on GitHub, if it is known to have an open pull request.
func (p Picture) Repo(name string) (Repo, bool) {
	for _, r := range p.Repos {
		if slices.ContainsFunc(r.Pulls.Value, func(q Pull) bool { return q.Ref.In == name }) {
			return r, true
		}
	}
	return Repo{}, false
}

// In gives the sessions that are open in a repository.
func (p Picture) In(r Repo) (out []Session) {
	for _, s := range p.Sessions.Value {
		if slices.Contains(r.Folders, s.Folder) {
			out = append(out, s)
		}
	}
	return out
}
