package core

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Task is one task of a project, with every text safe to show.
type Task struct {
	Key       string // says which one it is on its board: the id, and the file too if several have that id
	ID        string // in capitals
	File      string // its name
	Path      string // where that is, not cleaned. If several worktrees have the task, it is the one with this text
	Title     string // on one line, or the id if it has none
	Status    string
	Priority  string
	Milestone string // its id
	Parent    string
	Assignees []string
	Labels    []string
	Needs     []string // the tasks that come first
	Order     *float64 // its place on the board, if it has one
	Created   time.Time
	Updated   time.Time // when its text changed last
	Moved     time.Time // when its status changed last
	Given     time.Time // when it was given to somebody last

	Criteria  []Check
	Finishing []Check // the definition of done
	Parts     []Passage
	Asks      []Question // those that have no answer: the next step is with who can give one
}

// Question is one that somebody asked on a task.
type Question struct {
	Number int // that Backlog.md knows it by, or 0 if it says none, or one that another question has too
	Text   string
	By     string    // who asked, or "" if the file does not say it
	At     time.Time // when, or zero
}

// Check is one line of a list with boxes.
type Check struct {
	Number  int // as it is written
	Place   int // as Backlog.md counts, from 1. It is 0 for a line that Backlog.md does not take for one of the list
	Text    string
	Checked bool
}

// Passage is a piece of the text under its heading. What stands before the first heading has no name.
type Passage struct{ Name, Text string }

// Passage gives the text of the piece with a name, or "". If several have it, that is all of them.
func (t Task) Passage(name string) string {
	var all []string
	for _, s := range t.Parts {
		if strings.EqualFold(s.Name, name) {
			all = append(all, s.Text)
		}
	}
	return strings.Join(all, "\n\n")
}

// Met is how many of its criteria are.
func (t Task) Met() int { return Met(t.Criteria) }

// Met counts the lines that have a mark in their box.
func Met(list []Check) (n int) {
	for _, c := range list {
		if c.Checked {
			n++
		}
	}
	return n
}

// Unread is something that is not shown, and why.
type Unread struct {
	Name  string // safe to show
	File  string // if it is a task: the name of its file
	Whole bool   // no task of a worktree could be read
	Err   error
}

// is says whether it can be the file of a task. The file may have got another name since the task was read.
func (u Unread) is(t Task) bool {
	rest, ok := strings.CutPrefix(strings.ToUpper(u.File), t.ID)
	return u.File != "" && (u.File == t.File || ok && ends(rest))
}

// Phase is what a status means, whatever its name is.
type Phase string

// The phases. NoPhase is that of a status which the settings do not name.
const (
	NoPhase Phase = ""
	ToDo    Phase = "to do"
	Doing   Phase = "in progress"
	Done    Phase = "done"
	// ToVerify is built, and only somebody's own try is missing. Few projects have a status for that.
	ToVerify Phase = "to verify"
)

// Ground is where projects are looked for: a repository with its worktrees, or a folder that is in none.
type Ground struct {
	Dir     string   // says which one it is
	Name    string   // of its folder
	Folders []string // where somebody works
	Trees   []Tree   // none: the folders are looked at alone
	Err     error    // why some of its worktrees may be missing
	Boards  Source[[]Board]
}

// Copy is what one folder of a project holds. A worktree in which it is not has no Statuses.
type Copy struct {
	Tree     Tree
	Works    []string // the folders of sessions and panes in it, as those are called
	Beside   bool     // it has no tasks itself, but the project is around it
	Name     string
	Statuses []string
	Tasks    []Task
	Away     []string // the ids of what was completed or archived
	Unread   []Unread
	Err      error // why its settings or its tasks could not be read
}

// Board is the tasks of one project, from all its worktrees.
type Board struct {
	Dir      string // its folder in the main worktree, which says which one it is
	Name     string
	Statuses []string // the columns, in their order
	Tasks    []Task   // in the order of the board
	Trees    []Site   // where Lens looked
	Projects []string // the folders of the projects that it names as a workspace, in full
	Unread   []Unread
	Away     []string // the ids of what was completed or archived in any worktree
	Err      error    // why there is no board: its settings could not be read
}

// Site is a worktree of a project, and the tasks that belong to it.
type Site struct {
	Folder string
	Works  []string // see Copy
	Beside bool     // see Copy
	Named  []string // the keys of the tasks that its branch names
	Newest []string // of those in progress whose newest status is only here
}

// Looked is in how many folders Lens looked.
func (b Board) Looked() (n int) {
	for _, w := range b.Trees {
		if !w.Beside {
			n++
		}
	}
	return n
}

// Tasks is the keys of all that belong to it.
func (p Site) Tasks() []string {
	out := slices.Clone(p.Named)
	for _, k := range p.Newest {
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out
}

// Join makes one board of the copies of a project. The first one is that of the main worktree.
func Join(dir, name string, copies []Copy) Board {
	b := Board{Dir: dir, Name: name}
	from := slices.IndexFunc(copies, func(c Copy) bool { return len(c.Statuses) > 0 || c.Err != nil })
	if from < 0 {
		return b
	}
	settings := copies[from]
	if b.Name, b.Statuses = cmp.Or(settings.Name, name), settings.Statuses; settings.Err != nil && len(settings.Statuses) == 0 {
		b.Err = settings.Err
	}
	seen := map[string]bool{}
	for i, c := range copies {
		at := ""
		if i != from {
			at = " in " + Readable(base(c.Tree.Folder))
		}
		if c.Err != nil && (i != from || b.Err == nil) {
			c.Unread = append([]Unread{{Name: "the tasks", Whole: true, Err: c.Err}}, c.Unread...)
		}
		for _, u := range c.Unread { // the same broken file is in every worktree after a merge
			if once := u.Name + "\n" + u.Err.Error(); !seen[once] {
				seen[once] = true
				u.Name += at
				b.Unread = append(b.Unread, u)
			}
		}
		b.Away = append(b.Away, c.Away...)
	}
	if b.Err != nil {
		b.Unread = nil
		return b
	}
	b.Tasks, b.Trees = joined(b, copies)
	return b
}

func base(folder string) string { return folder[strings.LastIndexByte(folder, '/')+1:] }

// same is the copies of one task.
type same struct {
	task Task         // what counts of all of them
	of   map[int]Task // by the number of the copy
}

// can says whether a task of a copy may be this one. Two agents can take the same number in two worktrees, so the time
// when it was created counts too, if both say it.
func (s same) can(copy int, t Task) bool {
	if _, taken := s.of[copy]; taken {
		return false
	}
	for _, o := range s.of {
		if !o.Created.IsZero() && !t.Created.IsZero() && !o.Created.Equal(t.Created) {
			return false
		}
	}
	return true
}

func (s same) file(name string) bool {
	for _, o := range s.of {
		if o.File == name {
			return true
		}
	}
	return false
}

// add takes what changed last in a copy. A tie goes to the first one.
func (s *same) add(copy int, t Task) {
	s.of[copy] = t
	was := s.task
	if len(s.of) == 1 {
		s.task = t
		return
	}
	if t.Updated.After(was.Updated) {
		s.task = t
	}
	s.task.Status, s.task.Moved = was.Status, was.Moved
	if t.Moved.After(was.Moved) {
		s.task.Status, s.task.Moved = t.Status, t.Moved
	}
	s.task.Assignees, s.task.Given = was.Assignees, was.Given
	if t.Given.After(was.Given) {
		s.task.Assignees, s.task.Given = t.Assignees, t.Given
	}
}

// joined finds the copies of each task, and says whose it is.
func joined(b Board, copies []Copy) (tasks []Task, trees []Site) {
	all := map[string][]*same{} // by the id
	var away []string
	for i, c := range copies {
		if i == 0 {
			for _, id := range c.Away {
				if !slices.ContainsFunc(c.Tasks, func(t Task) bool { return t.ID == id }) {
					away = append(away, id)
				}
			}
		}
		put := func(like func(*same, Task) bool) func(Task) bool {
			return func(t Task) bool {
				j := slices.IndexFunc(all[t.ID], func(s *same) bool { return s.can(i, t) && like(s, t) })
				if j >= 0 {
					all[t.ID][j].add(i, t)
				}
				return j >= 0
			}
		}
		left := slices.DeleteFunc(slices.Clone(c.Tasks), func(t Task) bool { return slices.Contains(away, t.ID) })
		left = slices.DeleteFunc(left, put(func(s *same, t Task) bool { return s.file(t.File) }))
		left = slices.DeleteFunc(left, put(func(*same, Task) bool { return true })) // its title changed, and so did the name of the file
		for _, t := range left {
			s := &same{of: map[int]Task{}}
			s.add(i, t)
			all[t.ID] = append(all[t.ID], s)
		}
	}
	newest := map[string]int{} // the only copy that has the newest status of a task, or -1
	for id, list := range all {
		for _, s := range list {
			t := &s.task
			if t.Key = id; len(list) > 1 {
				t.Key += " " + t.File
			}
			at := -1
			for i, o := range s.of {
				if o.Moved.Equal(t.Moved) && strings.EqualFold(o.Status, t.Status) {
					if at >= 0 {
						at = -1
						break
					}
					at = i
				}
			}
			newest[t.Key] = at
			tasks = append(tasks, *t)
		}
	}
	slices.SortFunc(tasks, func(x, y Task) int { return cmp.Or(before(x, y), cmp.Compare(x.Key, y.Key)) })
	for i, c := range copies {
		p := Site{Folder: c.Tree.Folder, Works: c.Works, Beside: c.Beside}
		for _, t := range tasks {
			if names(c.Tree.Branch, t.ID) && meant(all[t.ID], i, t.Key) {
				p.Named = append(p.Named, t.Key)
			}
			if at := newest[t.Key]; at == i && b.Phase(t.Status) == Doing {
				p.Newest = append(p.Newest, t.Key)
			}
		}
		trees = append(trees, p)
	}
	for _, p := range trees { // the branch says more than the folder around it
		for i := range trees {
			if o := &trees[i]; p.Beside && len(p.Named) > 0 && !o.Beside {
				o.Works = slices.DeleteFunc(slices.Clone(o.Works), func(f string) bool { return slices.Contains(p.Works, f) })
			}
		}
	}
	return tasks, trees
}

// meant says whether a branch with the id of several tasks is about this one: it is not if its worktree only has another.
func meant(list []*same, copy int, key string) bool {
	other := false
	for _, s := range list {
		_, here := s.of[copy]
		if here && s.task.Key == key {
			return true
		}
		other = other || here
	}
	return !other
}

// names says whether a branch holds the id of a task as a whole word: web-12-keep-the-basket is about WEB-12, but not
// about WEB-1, nor about WEB-12.1.
func names(branch, id string) bool {
	branch, id = strings.ToLower(branch), strings.ToLower(id)
	if id == "" || strings.HasPrefix(branch, "at ") { // a commit
		return false
	}
	for from := 0; ; {
		i := strings.Index(branch[from:], id)
		if i < 0 {
			return false
		}
		i += from
		from = i + 1
		if (i == 0 || branch[i-1] == '_' || !word(branch[i-1])) && ends(branch[i+len(id):]) {
			return true
		}
	}
}

// ends says whether an id ends before this. A point goes on with the number of a part, and "_" stands between words.
func ends(rest string) bool {
	return rest == "" || rest[0] == '_' || !word(rest[0]) && (rest[0] != '.' || len(rest) == 1 || rest[1] < '0' || rest[1] > '9')
}

// before is the order of a board: by the place that somebody gave a task, then by its number.
func before(a, b Task) int {
	switch {
	case a.Order != nil && b.Order != nil && *a.Order != *b.Order:
		return cmp.Compare(*a.Order, *b.Order)
	case (a.Order == nil) != (b.Order == nil):
		if a.Order != nil {
			return -1
		}
		return 1
	}
	return slices.Compare(numbers(a.ID), numbers(b.ID))
}

func numbers(id string) (out []int) {
	_, id, _ = strings.Cut(id, "-")
	for n := range strings.SplitSeq(id, ".") {
		i, _ := strconv.Atoi(n) // one that is too long is the largest
		out = append(out, i)
	}
	return out
}

// place is the number of a status in Statuses, or -1. Backlog.md does not care about its capitals either.
func (b Board) place(status string) int {
	return slices.IndexFunc(b.Statuses, func(s string) bool { return strings.EqualFold(s, strings.TrimSpace(status)) })
}

// Phase follows the rule of Backlog.md: work begins after the first status and ends with the last one. Backlog.md has no
// word for what is built and waits for somebody's try. So a status between those two means that only if it is called so.
func (b Board) Phase(status string) Phase {
	switch b.place(status) {
	case -1:
		return NoPhase
	case 0:
		return ToDo
	case len(b.Statuses) - 1:
		return Done
	}
	if strings.EqualFold(strings.TrimSpace(status), string(ToVerify)) {
		return ToVerify
	}
	return Doing
}

// AfterTry is the status that a task to verify goes back to when it does not work, and the one that it gets when it does.
// Back is In Progress, or the one before "to verify" if the project has none with that name.
func (b Board) AfterTry() (back, done string) {
	n := b.place(string(ToVerify))
	if n < 1 || n == len(b.Statuses)-1 {
		return "", ""
	}
	if i := b.place(string(Doing)); i >= 0 {
		n = i + 1
	}
	return b.Statuses[n-1], b.Statuses[len(b.Statuses)-1]
}

// In is the tasks in a phase, in the order of the board.
func (b Board) In(p Phase) (out []Task) {
	for _, t := range b.Tasks {
		if b.Phase(t.Status) == p {
			out = append(out, t)
		}
	}
	return out
}

// Column is the tasks with one status.
type Column struct {
	Name  string
	Phase Phase
	Tasks []Task
}

// Columns are those of the board, and one more for what has a status that the settings do not name.
func (b Board) Columns() (out []Column) {
	for _, s := range b.Statuses {
		out = append(out, Column{Name: s, Phase: b.Phase(s)})
	}
	other := Column{Name: "Other"}
	for _, t := range b.Tasks {
		if i := b.place(t.Status); i >= 0 {
			out[i].Tasks = append(out[i].Tasks, t)
		} else {
			other.Tasks = append(other.Tasks, t)
		}
	}
	for _, c := range out {
		if c.Phase == Done { // what was done last comes first
			slices.SortStableFunc(c.Tasks, func(a, b Task) int { return b.Moved.Compare(a.Moved) })
		}
	}
	if len(other.Tasks) > 0 {
		out = append(out, other)
	}
	return out
}

// Task finds one by its key.
func (b Board) Task(key string) (Task, bool) {
	i := slices.IndexFunc(b.Tasks, func(t Task) bool { return t.Key == key })
	if i < 0 {
		return Task{}, false
	}
	return b.Tasks[i], true
}

// Again finds a task that was seen before, also if another one got the same id since then, or its file another name.
func (b Board) Again(was Task) (Task, bool) {
	var list []Task
	for _, t := range b.Tasks {
		if t.ID == was.ID && (t.Created.IsZero() || was.Created.IsZero() || t.Created.Equal(was.Created)) {
			list = append(list, t)
		}
	}
	if i := slices.IndexFunc(list, func(t Task) bool { return t.File == was.File }); i >= 0 {
		return list[i], true
	}
	if len(list) == 1 {
		return list[0], true
	}
	return Task{}, false
}

// Lost says why a task that was seen before may be missing, or nil if it was read that it is not there.
func (b Board) Lost(was Task) error {
	if b.Err != nil {
		return b.Err
	}
	for _, u := range b.Unread {
		if u.is(was) {
			return u.Err
		}
	}
	for _, u := range b.Unread {
		if u.Whole {
			return u.Err
		}
	}
	return nil
}

// Wait is a task that has to be done first.
type Wait struct {
	Task
	Missing bool // it was not read, so all that is known is the id
	Away    bool // it was moved off the board, so it is done, and all that is known is the id too
}

// Needed gives all the tasks that have to be done before this one, also those that are.
func (b Board) Needed(t Task) (out []Wait) {
	var known []string
	for _, x := range b.Tasks {
		if slices.Contains(t.Needs, x.ID) {
			known, out = append(known, x.ID), append(out, Wait{Task: x})
		}
	}
	for _, id := range t.Needs {
		if !slices.Contains(known, id) {
			away := slices.Contains(b.Away, id)
			known, out = append(known, id), append(out, Wait{ID: id, Missing: !away, Away: away})
		}
	}
	return out
}

// Waits gives the tasks that have to be done before this one and are not. What was moved off the board is done. What
// cannot be found is not: Lens does not know it.
func (b Board) Waits(t Task) (out []Wait) {
	if b.Phase(t.Status) == Done {
		return nil
	}
	return slices.DeleteFunc(b.Needed(t), func(x Wait) bool { return x.Away || b.Phase(x.Status) == Done })
}

// Ref opens the board, and TaskRef one of its tasks. They name no file, so a page stays the same when that is renamed.
func (b Board) Ref() Ref { return Ref{Kind: RefBoard, Name: b.Dir} }

// TaskRef opens a task of the board.
func (b Board) TaskRef(t Task) Ref { return Ref{Kind: RefTask, Name: t.Key, In: b.Dir} }

// Boards are those of all grounds, each once, in an order that does not change with who works. A workspace without tasks
// of its own is only a way to its projects.
func (p Picture) Boards() (out []Board) {
	for _, g := range p.Grounds {
		for _, b := range g.Boards.Value {
			i := slices.IndexFunc(out, func(o Board) bool { return o.Dir == b.Dir })
			if i < 0 {
				out = append(out, b)
				continue
			}
			if len(b.Trees) > len(out[i].Trees) { // found alone, before git told of its worktrees
				out[i], b = b, out[i]
			}
			out[i].Trees = slices.Clone(out[i].Trees)
			for k := range out[i].Trees {
				at := &out[i].Trees[k]
				if j := slices.IndexFunc(b.Trees, func(o Site) bool { return o.Folder == at.Folder }); j >= 0 {
					at.Works = slices.Concat(at.Works, b.Trees[j].Works)
				}
			}
			for _, w := range b.Trees { // several repositories can be in one project
				if w.Beside && !slices.ContainsFunc(out[i].Trees, func(o Site) bool { return o.Folder == w.Folder }) {
					out[i].Trees = append(out[i].Trees, w)
				}
			}
		}
	}
	out = slices.DeleteFunc(out, func(b Board) bool {
		return len(b.Projects) > 0 && len(b.Tasks)+len(b.Unread) == 0 && b.Err == nil
	})
	slices.SortStableFunc(out, func(a, b Board) int { return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Dir, b.Dir)) })
	return out
}

// Board finds one by its folder.
func (p Picture) Board(dir string) (Board, bool) {
	for _, b := range p.Boards() {
		if b.Dir == dir {
			return b, true
		}
	}
	return Board{}, false
}

// At gives the sessions in the worktrees that a task belongs to.
func (p Picture) At(b Board, t Task) (out []Session) {
	for _, w := range b.Trees {
		if !slices.Contains(w.Named, t.Key) && !slices.Contains(w.Newest, t.Key) {
			continue
		}
		for _, s := range p.Sessions.Value {
			if slices.Contains(w.Works, s.Folder) {
				out = append(out, s)
			}
		}
	}
	return out
}

// TasksOf gives what a session works on, as far as its worktree says it: the tasks that its branch names, or else all
// those in progress that belong to it.
func (p Picture) TasksOf(s Session) (Board, []Task) {
	for _, b := range p.Boards() {
		for _, w := range b.Trees {
			if !slices.Contains(w.Works, s.Folder) {
				continue
			}
			keys := w.Named
			if len(keys) == 0 {
				keys = w.Newest
			}
			var out []Task
			for _, k := range keys {
				if t, ok := b.Task(k); ok {
					out = append(out, t)
				}
			}
			if len(out) > 0 {
				return b, out
			}
		}
	}
	return Board{}, nil
}

// PullFor is the open pull request of a branch that a task belongs to.
func (p Picture) PullFor(b Board, t Task) (Pull, bool) {
	for _, w := range b.Trees {
		if !slices.Contains(w.Tasks(), t.Key) {
			continue
		}
		for _, r := range p.Repos {
			for _, at := range r.Trees.Value {
				if at.Folder != w.Folder {
					continue
				}
				if q, ok := r.Pull(at.Branch); ok {
					return q, true
				}
			}
		}
	}
	return Pull{}, false
}

// DoneOn is what was done on the day of a time, the newest first.
func (b Board) DoneOn(day time.Time) (out []Task) {
	y, m, d := day.Date()
	for _, t := range b.In(Done) {
		if ty, tm, td := t.Moved.In(day.Location()).Date(); ty == y && tm == m && td == d {
			out = append(out, t)
		}
	}
	slices.SortStableFunc(out, func(a, b Task) int { return b.Moved.Compare(a.Moved) })
	return out
}
