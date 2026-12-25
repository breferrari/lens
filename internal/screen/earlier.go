package screen

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Earlier is a page that Home offers to open again.
type Earlier struct {
	Page    int // its number, for the action
	Title   string
	Session string    // its id, if it is the page of one
	Ref     core.Ref  // or what it shows
	Kind    string    // what that is, in a word or two
	Sub     string    // and what else was known about it when it was read
	Merged  bool      // it is a pull request that was merged, which stays so
	Opened  time.Time // or zero if the user has not opened it yet

	New   bool   // not seen yet
	Asked bool   // it is a question of an agent
	Waits bool   // and has no answer
	Who   string // the session that asked, if it is known
}

// again says all that is known about one now. How something stood when it was read says nothing about now, so that is left
// out if Lens does not look at it.
func (s *sheet) again(e Earlier) row {
	p := s.v.Picture
	r := row{sign: bit{"·", soft}, name: bit{e.Title, strong}, kind: e.Kind, what: e.Sub, do: Action{Kind: OpenEarlier, Page: e.Page}}
	if !e.Opened.IsZero() {
		r.when = ago(p.Now, e.Opened)
	}
	signed := func(m bit) bit { m.text = strings.TrimSpace(m.text); return m }
	switch {
	case e.Asked:
		who := cmp.Or(e.Who, "an agent")
		r.name.text, r.kind, r.what = who+" asks", "question", e.Title
		if !e.Waits {
			r.name.text, r.state = who+" asked", bit{"answered", soft}
			return r
		}
		r.name.FG, r.sign, r.inWhat = warm, signed(s.waits()), true
		r.state, r.act = bit{"waits for you", Style{FG: warm}}, pill("answer ›", ink, warm)
		return r
	case e.New:
		r.sign, r.state = signed(s.waits()), bit{"waits for you", Style{FG: warm}}
		return r
	case e.Session != "":
		r.kind = "session"
		x, there := p.Session(e.Session)
		switch {
		case there:
			r.name.text, r.what = x.Name, asked(p, x)
			r.sign, r.state = bit{"○", soft}, bit{does(x), soft}
			if x.Waiting() {
				r.sign, r.state.Style = signed(s.waits()), Style{FG: warm}
			} else if x.State == core.Working {
				r.sign, r.state.Style = signed(s.works()), Style{FG: calm}
			}
		case p.Sessions.Known() && p.Sessions.Err == nil:
			r.state = bit{"has ended", soft}
		}
		return r
	}
	n := p.About(e.Ref)
	changed := Style{FG: warn}
	switch e.Ref.Kind {
	case core.RefIssue, core.RefDiff:
		if e.Ref.Kind == core.RefIssue {
			if number, title, ok := strings.Cut(e.Title, " "); ok {
				r.name.text, r.what = number, title
			}
		}
		if n.Pull != nil {
			look := Style{FG: tone(n.Pull.Stage).FG}
			r.sign, r.state = bit{mark(n.Pull.Stage), look}, bit{stands(*n.Pull), look}
		} else if n.Says != nil && !n.Says.Missing {
			r.sign, r.state = onGitHub(*n.Says)
		} else if e.Merged {
			r.sign, r.state = onGitHub(core.Number{State: "merged"})
		}
	case core.RefFile:
		r.path = true
		if n.Tree != nil {
			r.what = "a worktree, " + n.Tree.Branch
			r.sign, r.state = treeSign(*n.Tree)
		} else if len(n.Trees) > 0 {
			r.sign, r.state, r.inWhat = bit{"±", changed}, bit{string(n.How), changed}, true
			r.what = changedIn(n)
		}
	case core.RefChanges:
		if n.Tree != nil {
			r.sign, r.state = treeSign(*n.Tree)
		}
		r.what = "in " + path.Base(e.Ref.Name)
	case core.RefTrees:
		if i := slices.IndexFunc(p.Repos, func(o core.Repo) bool { return o.Dir == e.Ref.Name }); i >= 0 {
			r.what, r.state = treeCount(p.Repos[i]), treeState(p.Repos[i])
			if mark, says, ok := strings.Cut(r.state.text, " "); ok && Width(mark) == 1 {
				r.sign, r.state.text = bit{mark, r.state.Style}, says
			}
		}
	case core.RefBoard:
		if b, there := p.Board(e.Ref.Name); there {
			r.what = stages(b).text
		}
	case core.RefTask:
		if id, title, ok := strings.Cut(e.Title, " "); ok {
			r.name.text, r.what = id, title
		}
		if b, there := p.Board(e.Ref.In); there {
			if t, there := b.Task(e.Ref.Name); there {
				r.sign, r.state = signed(s.mark(b, t)), bit{t.Status, soft}
			}
		}
	}
	return r
}

// treeSign says how a worktree stands.
func treeSign(t core.Tree) (sign, state bit) {
	switch {
	case t.Err != nil: // the section of the worktrees says why
		return bit{"·", soft}, bit{}
	case t.Changed > 0:
		return bit{"±", Style{FG: warn}}, bit{fmt.Sprintf("%d changed", t.Changed), Style{FG: warn}}
	}
	return bit{"○", soft}, bit{"clean", soft}
}

// changedIn says where a file is not as it was committed.
func changedIn(n core.Named) string {
	switch len(n.Trees) {
	case 1:
		return string(n.How) + " in " + path.Base(n.Trees[0].Folder)
	case 2:
		return string(n.How) + " in two worktrees"
	}
	return fmt.Sprintf("%s in %d worktrees", n.How, len(n.Trees))
}

// allAgain is a line for each page that was open.
func (s *sheet) allAgain() (list []row) {
	for _, e := range s.v.Earlier {
		r := s.again(e)
		if e.Ref.Kind == core.RefFile {
			r.name.text = s.apart(e)
		}
		list = append(list, r)
	}
	return list
}

// apart is the title of a file, with as many of its folders as it takes to tell it from another one with that title.
func (s *sheet) apart(e Earlier) string {
	up := func(ref core.Ref, n int) string {
		all := strings.Split(path.Dir(ref.Name), "/")
		return path.Join(all[max(0, len(all)-n):]...)
	}
	for n := range strings.Count(e.Ref.Name, "/") + 1 {
		alike := func(o Earlier) bool {
			return o.Title == e.Title && o.Ref.Kind == core.RefFile && o.Ref.Name != e.Ref.Name && up(o.Ref, n) == up(e.Ref, n)
		}
		if !slices.ContainsFunc(s.v.Earlier, alike) {
			if n == 0 {
				return e.Title
			}
			return up(e.Ref, n) + "/" + e.Title
		}
	}
	return e.Title
}

// earlier ends Home with what was opened before, and with what an agent sent while something was being answered.
func (s *sheet) earlier() {
	if len(s.v.Earlier) == 0 {
		return
	}
	s.heading("OPENED EARLIER", 0, "")
	s.gap()
	s.rows(s.allAgain())
	s.gap()
}
