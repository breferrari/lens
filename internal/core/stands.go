package core

import (
	"cmp"
	"iter"
	"maps"
	"path"
	"slices"
	"strings"
	"time"
)

// Stands is how the worktrees of a repository stand to what is on its server, as far as it was fetched.
type Stands struct {
	Main    string    // the main branch on origin, or "" if nothing says which one it is
	Fetched time.Time // when the branch of the main checkout was fetched last, or zero if nothing says it
	Trees   map[string]Standing
}

// Standing is what is known about one worktree beside its changes. A number that nobody knows is 0, and none of them is
// shown when it is 0.
type Standing struct {
	Touched        time.Time         // when it was last worked in
	Added, Removed int               // lines that are not committed, without those of files that have none
	Unpushed       int               // commits that are on no branch of a server
	Behind         int               // commits of the main branch that it does not have
	Conflicts      []string          // the files that keep its commits from merging into the main branch
	Files          map[string]string // all that it changed since the main branch, each with a name for its content, or "" if that is not committed
	Shared         []Shared
	Tracks         bool // it is known how far it is behind its own branch on origin
	Late           int  // and that is how many commits
	Left           Past // the pull request that it is left over from, if it has a number
	Err            error
}

// Past is a pull request that is not open any more.
type Past struct {
	Ref    Ref
	Number int
	Merged bool // or closed without that
	Branch string
	Head   string // its last commit
}

// Room is what a folder takes on the disk. It is 0 if that could not be measured.
type Room struct {
	Bytes int64
	At    time.Time
}

// Shared is files that other worktrees changed too.
type Shared struct {
	Files []string
	With  []Tree
}

// Standing is what is known about one of its worktrees.
func (r Repo) Standing(t Tree) Standing { return r.Stands.Value.Trees[t.Folder] }

// LeftOver says whether nothing is left to do in a worktree, because its pull request is merged or closed. What it says
// about the changes is newer than what was found out about the pull request.
func (r Repo) LeftOver(t Tree) bool {
	_, open := r.Pull(t.Branch)
	return r.Standing(t).Left.Number > 0 && t.Changed == 0 && t.Err == nil && !t.Gone && !t.Main && !open
}

// Finished are the branches of the worktrees that may be left over, so that GitHub is asked only about those.
func (r Repo) Finished() (out []string) {
	for _, t := range r.Trees.Value {
		_, open := r.Pull(t.Branch)
		if on := t.Branch != "" && !strings.Contains(t.Branch, " "); on && !open && !t.Main && !t.Gone && t.Err == nil && t.Changed == 0 {
			out = append(out, t.Branch)
		}
	}
	return out
}

// Share finds the files that several of these worktrees changed, and notes them on each. Those that the same others
// changed are together. A file with the same content in two of them is not changed twice: one branch was made from the
// other. A left-over worktree takes no part.
func Share(list []Tree, stands map[string]Standing) {
	by := map[string][]Tree{}
	for _, t := range list {
		if st := stands[t.Folder]; st.Left.Number == 0 {
			for file := range st.Files {
				by[file] = append(by[file], t)
			}
		}
	}
	for _, file := range slices.Sorted(maps.Keys(by)) {
		for _, t := range by[file] {
			st := stands[t.Folder]
			var with []Tree
			for _, o := range by[file] {
				if is := stands[o.Folder].Files[file]; o.Folder != t.Folder && (is == "" || is != st.Files[file]) {
					with = append(with, o)
				}
			}
			if len(with) == 0 {
				continue
			}
			same := func(s Shared) bool {
				return slices.EqualFunc(s.With, with, func(a, b Tree) bool { return a.Folder == b.Folder })
			}
			if i := slices.IndexFunc(st.Shared, same); i >= 0 {
				st.Shared[i].Files = append(st.Shared[i].Files, file)
			} else {
				st.Shared = append(st.Shared, Shared{[]string{file}, with})
			}
			stands[t.Folder] = st
		}
	}
}

// Work is the worktrees of a repository as its card lists them.
type Work struct {
	Main  *Tree  // the main checkout, if it has files
	Rows  []Tree // those with something to say, by how much they need the user
	Left  []Tree // over from a pull request
	Quiet int    // how many have nothing changed
}

// Work sorts the worktrees of a repository.
func (p Picture) Work(r Repo) (w Work) {
	rank := map[string]int{}
	for _, t := range r.Trees.Value {
		st := r.Standing(t)
		switch {
		case t.Main:
			w.Main = &t
			continue
		case r.LeftOver(t):
			w.Left = append(w.Left, t)
			continue
		case t.Err != nil || t.Gone:
			rank[t.Folder] = 4
		case t.Changed == 0 && st.Unpushed == 0 && len(st.Conflicts) == 0 && st.Err == nil:
			w.Quiet++
			continue
		case len(st.Conflicts) > 0:
			rank[t.Folder] = 0
		case len(st.Shared) > 0:
			rank[t.Folder] = 1
		case len(p.Within(t)) == 0:
			rank[t.Folder] = 2
		default:
			rank[t.Folder] = 3
		}
		w.Rows = append(w.Rows, t)
	}
	slices.SortStableFunc(w.Rows, func(a, b Tree) int {
		return cmp.Or(cmp.Compare(rank[a.Folder], rank[b.Folder]), r.Standing(b).Touched.Compare(r.Standing(a).Touched))
	})
	return w
}

// Within are the sessions that are open in a worktree, whatever they do.
func (p Picture) Within(t Tree) (out []Session) {
	for _, s := range p.Sessions.Value {
		if at, ok := p.TreeOf(s); ok && at.Folder == t.Folder {
			out = append(out, s)
		}
	}
	return out
}

// TasksIn are the tasks that belong to a worktree: those that its branch names, or else those in progress whose newest
// status is only there.
func (p Picture) TasksIn(t Tree) iter.Seq2[Board, Task] {
	return func(yield func(Board, Task) bool) {
		for _, b := range p.Boards() {
			for _, w := range b.Trees {
				if w.Folder != t.Folder {
					continue
				}
				for _, k := range w.Tasks() {
					if x, ok := b.Task(k); ok && !yield(b, x) {
						return
					}
				}
			}
		}
	}
}

// Label is what a worktree is called: its folder, and the main checkout by its branch.
func (t Tree) Label() string {
	if t.Main {
		return t.Branch
	}
	return Readable(path.Base(t.Folder))
}

// Also is the branch of a worktree, or "" if its name says it already.
func (t Tree) Also() string {
	if t.Main || strings.HasSuffix(t.Label(), strings.ReplaceAll(t.Branch, "/", "-")) {
		return ""
	}
	return t.Branch
}
