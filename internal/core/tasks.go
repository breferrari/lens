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

	Criteria  []Check
	Finishing []Check // the definition of done
	Parts     []Passage
}

// Check is one line of a list with boxes.
type Check struct {
	Number  int
	Text    string
	Checked bool
}

// Passage is a piece of the text under its heading. What stands before the first heading has no name.
type Passage struct{ Name, Text string }

// Passage gives the text of the piece with a name, or "".
func (t Task) Passage(name string) string {
	for _, s := range t.Parts {
		if strings.EqualFold(s.Name, name) {
			return s.Text
		}
	}
	return ""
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
	Name string // safe to show
	Err  error
}

// Phase is what a status means, whatever its name is.
type Phase string

// The phases. NoPhase is that of a status which the settings do not name.
const (
	NoPhase Phase = ""
	ToDo    Phase = "to do"
	Doing   Phase = "in progress"
	Done    Phase = "done"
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
	Err      error // why there is no board: its settings could not be read
}

// Site is a worktree of a project, and the tasks that belong to it.
type Site struct {
	Folder string
	Works  []string // see Copy
	Named  []string // the keys of the tasks that its branch names
	Newest []string // of those in progress whose newest status is only here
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
		add := func(what string, err error) { // the same broken file is in every worktree after a merge
			if once := what + "\n" + err.Error(); !seen[once] {
				seen[once] = true
				b.Unread = append(b.Unread, Unread{what + at, err})
			}
		}
		if c.Err != nil && (i != from || b.Err == nil) {
			add("the tasks", c.Err)
		}
		for _, u := range c.Unread {
			add(u.Name, u.Err)
		}
	}
	if b.Err != nil {
		b.Unread = nil
		return b
	}
	b.Tasks, b.Trees = joined(b, copies)
	return b
}

func base(folder string) string { return folder[strings.LastIndexByte(folder, '/')+1:] }

// joined takes for each task the status that changed last and the text that changed last. A tie goes to the first copy.
func joined(b Board, copies []Copy) (tasks []Task, trees []Site) {
	twins := map[string]bool{} // ids that several tasks of one folder have
	for _, c := range copies {
		ids := map[string]bool{}
		for _, t := range c.Tasks {
			twins[t.ID] = twins[t.ID] || ids[t.ID]
			ids[t.ID] = true
		}
	}
	key := func(t Task) string {
		if twins[t.ID] {
			return t.ID + " " + t.File
		}
		return t.ID
	}
	var away []string
	if len(copies) > 0 {
		for _, id := range copies[0].Away {
			if !slices.ContainsFunc(copies[0].Tasks, func(t Task) bool { return t.ID == id }) {
				away = append(away, id)
			}
		}
	}
	at := map[string]int{} // where each task is in tasks
	var text []time.Time   // of each task so far
	for _, c := range copies {
		for _, t := range c.Tasks {
			t.Key = key(t)
			i, known := at[t.Key]
			switch {
			case slices.Contains(away, t.ID):
				continue
			case !known:
				at[t.Key] = len(tasks)
				tasks, text = append(tasks, t), append(text, t.Updated)
				continue
			}
			was := tasks[i]
			now := was
			if t.Updated.After(text[i]) {
				now, text[i] = t, t.Updated
			}
			now.Status, now.Assignees, now.Moved = was.Status, was.Assignees, was.Moved
			if t.Moved.After(was.Moved) {
				now.Status, now.Assignees, now.Moved = t.Status, t.Assignees, t.Moved
			}
			tasks[i] = now
		}
	}
	slices.SortStableFunc(tasks, before)

	newest := map[string][]int{} // the copies that have the newest status of a task
	for i, c := range copies {
		for _, t := range c.Tasks {
			k := key(t)
			j := slices.IndexFunc(tasks, func(x Task) bool { return x.Key == k })
			if j >= 0 && t.Moved.Equal(tasks[j].Moved) && strings.EqualFold(t.Status, tasks[j].Status) {
				newest[k] = append(newest[k], i)
			}
		}
	}
	for i, c := range copies {
		p := Site{Folder: c.Tree.Folder, Works: c.Works}
		for _, t := range tasks {
			if names(c.Tree.Branch, t.ID) {
				p.Named = append(p.Named, t.Key)
			}
			if b.Phase(t.Status) == Doing && slices.Equal(newest[t.Key], []int{i}) {
				p.Newest = append(p.Newest, t.Key)
			}
		}
		trees = append(trees, p)
	}
	return tasks, trees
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
		if i > 0 && word(branch[i-1]) {
			continue
		}
		rest := branch[i+len(id):]
		if rest == "" || !word(rest[0]) && !(rest[0] == '.' && len(rest) > 1 && rest[1] >= '0' && rest[1] <= '9') {
			return true
		}
	}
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

// Phase follows the rule of Backlog.md: work begins after the first status and ends with the last one.
func (b Board) Phase(status string) Phase {
	switch b.place(status) {
	case -1:
		return NoPhase
	case 0:
		return ToDo
	case len(b.Statuses) - 1:
		return Done
	}
	return Doing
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

// Waits gives the tasks that have to be done before this one and are not. What was moved off the board is done.
func (b Board) Waits(t Task) (out []Task) {
	for _, x := range b.Tasks {
		if slices.Contains(t.Needs, x.ID) && b.Phase(x.Status) != Done {
			out = append(out, x)
		}
	}
	return out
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
