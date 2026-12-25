package core

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Mention is something that another pane names, with what can be said about it without the rest of the Picture.
type Mention struct {
	Text   string // as it was written, to be shown
	Ref    Ref
	Pane   PaneID    // that names it
	Folder string    // of that pane
	Seen   time.Time // when Lens first saw it there, or zero if it can have been there before
	Commit Commit    // if it is one
	Lost   string    // the whole path of a file that is not where it should be, or cannot be looked at
}

// Commit is what git says about one.
type Commit struct {
	Hash    string   // its whole id
	In      []string // the folders whose repository has it
	Subject string
	On      string // the main branch, if it is on that
}

// Named is a mention with what the rest of the Picture says about it.
type Named struct {
	Mention
	From string  // the session that named it, or ""
	Pull *Pull   // if it is a pull request that is open
	Says *Number // or what else GitHub said about a number

	Trees []Tree // for a file, the worktrees in which it is not as it was committed
	How   How    // and what happened to it there
	Tree  *Tree  // for a folder, the worktree that it is
}

// Listed says whether Lens knows more than the name.
func (n Named) Listed() bool {
	return n.Pull != nil || n.Says != nil || n.Tree != nil || len(n.Trees) > 0 || n.Commit.Subject != ""
}

// Named gives what the other panes mention, each thing once: what came last is first, and then what was there before Lens
// looked, in the order of the panes. A number that GitHub does not have is left out.
func (p Picture) Named() (out []Named) {
	list := slices.Clone(p.Mentions.Value)
	slices.SortStableFunc(list, func(a, b Mention) int { return b.Seen.Compare(a.Seen) })
	var of []string // for each of them, the repository of a number, or the place of a file in its repository
	for _, m := range list {
		var whose *Number // the pull request of a commit
		if q, known := p.pullOf(m); known {
			m.Text = fmt.Sprintf("#%d", q.Number)
			m.Ref, m.Folder, m.Commit = Ref{Kind: RefIssue, Name: m.Text, In: m.Ref.In}, m.Ref.In, Commit{}
			whose = &q
		}
		n, at := Named{Mention: m}, ""
		if i := slices.IndexFunc(p.Sessions.Value, func(s Session) bool { return m.Pane != "" && s.Pane == m.Pane }); i >= 0 {
			n.From = p.Sessions.Value[i].Name
		}
		switch m.Ref.Kind {
		case RefIssue:
			if at, n.Pull, n.Says = p.number(m); n.Pull == nil && n.Says == nil {
				n.Says = whose
			}
			if n.Says != nil && n.Says.Missing {
				continue
			}
		case RefFile:
			at = p.file(&n)
		}
		same := -1
		for i, o := range out {
			number := m.Ref.Kind == RefIssue && o.Ref.Kind == RefIssue
			if o.Ref == n.Ref || m.Commit.Hash != "" && m.Commit.Hash == o.Commit.Hash ||
				!number && strings.EqualFold(o.Text, n.Text) && (of[i] == at || !o.Listed() && !n.Listed()) ||
				number && digits(o.Ref) == digits(m.Ref) && (of[i] == "" || at == "" || sameRepo(of[i], at)) {
				same = i
				break
			}
		}
		switch {
		case same < 0:
			out, of = append(out, n), append(of, at)
		case m.Ref.Kind == RefIssue && of[same] == "" && at != "": // a number of nobody knows what gives way to one with its repository
			out[same], of[same] = n, at
		}
	}
	short := map[string][]int{} // the files that were written with their whole path, by the name that they get
	for i, n := range out {
		twin := func(o Named) bool { return o.Ref.Kind == RefIssue && o.Ref.Name == n.Ref.Name && o.Ref != n.Ref }
		if n.Ref.Kind == RefIssue && of[i] != "" && slices.ContainsFunc(out, twin) {
			out[i].Text = path.Base(of[i]) + " " + n.Text
		}
		if whole(n) {
			name := p.short(n)
			out[i].Text, short[name] = name, append(short[name], i)
		}
	}
	for name, list := range short {
		for _, i := range list {
			if len(list) > 1 && out[i].Ref.Kind == RefFile { // two with one name have the folder that they are in too
				out[i].Text = path.Base(path.Dir(out[i].Ref.Name)) + "/" + path.Base(name)
			}
		}
	}
	return out
}

// whole says whether a file is written with its whole path. That is no name to show.
func whole(n Named) bool {
	return (n.Ref.Kind == RefFile || n.Ref.Kind == RefChanges) && (path.IsAbs(n.Text) || strings.HasPrefix(n.Text, "~/"))
}

// short is the place of a file in its worktree, or its own name if it is in none.
func (p Picture) short(n Named) string {
	at := cmp.Or(n.Lost, n.Ref.Name)
	line := ""
	if n.Ref.Line > 0 {
		line = fmt.Sprintf(":%d", n.Ref.Line)
	}
	if _, t, ok := p.treeOf(Session{Folder: at}); ok && at != t.Folder && n.Ref.Kind == RefFile {
		return strings.TrimPrefix(at, t.Folder+"/") + line
	}
	return path.Base(n.Text)
}

// pullOf is the pull request that a commit belongs to, as its head, one of its commits or its merge commit.
func (p Picture) pullOf(m Mention) (Number, bool) {
	if m.Ref.Kind != RefCommit || m.Commit.Hash == "" {
		return Number{}, false
	}
	r, _, ok := p.treeOf(Session{Folder: m.Ref.In})
	q := r.Of[m.Commit.Hash]
	return q, ok && q.Number > 0
}

func digits(r Ref) string {
	_, number, _ := strings.Cut(r.Name, "#")
	return number
}

// sameRepo compares two names, of which one can be without its owner.
func sameRepo(a, b string) bool {
	if strings.Contains(a, "/") && strings.Contains(b, "/") {
		return strings.EqualFold(a, b)
	}
	return strings.EqualFold(path.Base(a), path.Base(b))
}

// number tells the repository that a number belongs to, or "", and what is known about it: its pull request, if that is
// open, or else what GitHub said when it was asked about the number.
func (p Picture) number(m Mention) (repo string, open *Pull, says *Number) {
	r, name := p.repoOf(m)
	if r == nil {
		return name, nil, nil
	}
	for _, q := range r.Pulls.Value {
		if strconv.Itoa(q.Number) == digits(m.Ref) {
			return name, &q, nil
		}
	}
	for _, n := range r.Numbers.Value {
		if strconv.Itoa(n.Number) == digits(m.Ref) {
			return name, nil, &n
		}
	}
	return name, nil, nil
}

// repoOf finds the repository of a number, and its name on GitHub or as well as it is known. A number alone means the
// repository of the pane.
func (p Picture) repoOf(m Mention) (*Repo, string) {
	name, _, _ := strings.Cut(m.Ref.Name, "#")
	name = strings.TrimSpace(name)
	for i, r := range p.Repos {
		on := r.on()
		switch {
		case name == "" && !p.within(r, m.Folder):
			continue
		case strings.Contains(name, "/") && !strings.EqualFold(name, on):
			continue
		case name != "" && !strings.Contains(name, "/") && name != r.Name && !slices.ContainsFunc(r.Trees.Value, func(t Tree) bool { return path.Base(t.Folder) == name }):
			continue
		}
		return &p.Repos[i], cmp.Or(on, r.Name)
	}
	if i := p.other(name); i >= 0 {
		return &p.Others[i], cmp.Or(p.Others[i].On, name)
	}
	return nil, name
}

func (p Picture) other(name string) int {
	return slices.IndexFunc(p.Others, func(r Repo) bool { return strings.EqualFold(r.Name, name) })
}

func (p Picture) within(r Repo, folder string) bool {
	in, _, ok := p.treeOf(Session{Folder: folder})
	return folder != "" && (slices.Contains(r.Folders, folder) || ok && in.Dir == r.Dir)
}

// file finds the worktrees in which a file is not as it was committed, its own first, and what a tap on it opens: the
// file as it is there, or the changes if it was deleted. It tells the place of the file in its repository.
func (p Picture) file(n *Named) (place string) {
	at := n.Ref.Name
	if n.Lost != "" {
		at = n.Lost
	}
	r, own, ok := p.treeOf(Session{Folder: at})
	if !ok {
		return ""
	}
	if at == own.Folder {
		n.Tree = &own
		return r.Dir
	}
	in := strings.TrimPrefix(at, own.Folder+"/")
	for _, t := range r.Trees.Value {
		how := t.changed(in)
		if how == "" {
			continue
		}
		if n.How == "" {
			n.How = how
		} else if n.How != how {
			n.How = Edited
		}
		if n.Trees = append(n.Trees, t); t.Folder == own.Folder {
			copy(n.Trees[1:], n.Trees)
			n.Trees[0] = t
		}
	}
	if n.How == Deleted {
		n.Ref = Ref{Kind: RefChanges, Name: n.Trees[0].Folder}
	} else if i := slices.IndexFunc(n.Trees, func(t Tree) bool { return t.changed(in) != Deleted }); i >= 0 {
		n.Ref.Name = path.Join(n.Trees[i].Folder, in)
	}
	return r.Dir + "/" + in
}

// changed says what happened to a file, or "".
func (t Tree) changed(file string) How {
	for _, c := range t.Files {
		if c.Path == file || strings.HasSuffix(c.Path, "/") && strings.HasPrefix(file+"/", c.Path) {
			return c.How
		}
	}
	return ""
}

// About is what the Picture says about something that a page showed.
func (p Picture) About(r Ref) Named {
	n := Named{Text: r.String(), Ref: r}
	switch r.Kind {
	case RefIssue:
		_, n.Pull, n.Says = p.number(n.Mention)
	case RefDiff:
		_, n.Pull, n.Says = p.number(Mention{Ref: Ref{Kind: RefIssue, Name: r.In}})
	case RefFile:
		p.file(&n)
	case RefChanges:
		if _, t, ok := p.treeOf(Session{Folder: r.Name}); ok && t.Folder == r.Name {
			n.Tree = &t
		}
	}
	return n
}

// WasDeleted says whether the file with this path was committed and is not there any more.
func (p Picture) WasDeleted(file string) bool {
	_, t, ok := p.treeOf(Session{Folder: file})
	return ok && t.changed(strings.TrimPrefix(file, t.Folder+"/")) == Deleted
}

// Beside gives the panes that are read for what they name: those in the terminal's session that Lens is in, or in the
// one that watch names. Those in the window of Lens come first. Lens itself is not among them.
func Beside(panes []Pane, own PaneID, watch string) ([]Pane, error) {
	group, err := GroupOf(panes, own, watch)
	if err != nil {
		return nil, err
	}
	window := ""
	if o := slices.IndexFunc(panes, func(p Pane) bool { return p.ID == own }); o >= 0 {
		window = panes[o].Window
	}
	var near, far []Pane
	for _, p := range panes {
		switch {
		case p.Group != group || p.ID == own:
		case p.Window == window:
			near = append(near, p)
		default:
			far = append(far, p)
		}
	}
	return append(near, far...), nil
}

// GroupOf is the terminal's session that Lens is in, or the one that watch names.
func GroupOf(panes []Pane, own PaneID, watch string) (string, error) {
	is := func(p Pane) bool { return p.ID == own }
	if watch != "" {
		is = func(p Pane) bool { return p.Group == watch || p.Label == watch }
	}
	i := slices.IndexFunc(panes, is)
	switch {
	case watch != "" && i < 0:
		return "", fmt.Errorf("LENS_WATCH: no session %s", Readable(watch))
	case i < 0 || own == "" && watch == "":
		return "", errors.New("the pane of Lens is not certain")
	}
	return panes[i].Group, nil
}
