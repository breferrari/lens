package backlog

import (
	"cmp"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Task is one task, with every text safe to show.
type Task struct {
	ID        string // in capitals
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

	Criteria  []Item
	Finishing []Item // the definition of done
	Sections  []Section
}

// Item is one line of a list with boxes.
type Item struct {
	Number  int
	Text    string
	Checked bool
}

// Section is a part of the text under its heading. What stands before the first heading has no name.
type Section struct{ Name, Text string }

// Section gives the text of the part with a name, or "".
func (t Task) Section(name string) string {
	for _, s := range t.Sections {
		if strings.EqualFold(s.Name, name) {
			return s.Text
		}
	}
	return ""
}

var (
	id     = regexp.MustCompile(`^[A-Z]+-\d+(?:\.\d+)*$`)
	begins = regexp.MustCompile(`^<!-- ([A-Z_:]+):BEGIN -->$`)
	item   = regexp.MustCompile(`^\s*[-*+] \[([ xX])\]\s+(?:#(\d{1,6})\s+)?(.*)$`)

	errConflict = errors.New("it has a merge conflict")
)

// ParseTask reads the file of a task.
func ParseTask(text []byte) (Task, error) {
	all := rows(text)
	if conflict(all) {
		return Task{}, errConflict
	}
	if len(all) == 0 || strings.TrimRight(all[0], " ") != "---" {
		return Task{}, errors.New("it has no header")
	}
	end := slices.IndexFunc(all[1:], func(l string) bool { return strings.TrimRight(l, " ") == "---" }) + 1
	if end == 0 {
		return Task{}, errors.New("its header has no end")
	}
	h, err := fields(all[1:end], 2)
	if err != nil {
		return Task{}, err
	}
	t := Task{
		ID: strings.ToUpper(h.text("id")), Title: h.text("title"), Status: h.text("status"), Priority: h.text("priority"),
		Milestone: h.text("milestone"), Parent: strings.ToUpper(h.text("parent_task_id")),
		Assignees: h.list("assignee"), Labels: h.list("labels"), Needs: h.list("dependencies"),
		Created: h.time("created_date"),
	}
	for i, n := range t.Needs {
		t.Needs[i] = strings.ToUpper(n)
	}
	if n, err := strconv.ParseFloat(h.raw("ordinal"), 64); err == nil {
		t.Order = &n
	}
	t.times(h)
	if h.failed != nil {
		return Task{}, h.failed
	}
	if !id.MatchString(t.ID) {
		return Task{}, errors.New("it has no id")
	}
	t.Title = cmp.Or(t.Title, t.ID)
	t.body(all[end+1:])
	return t, nil
}

// times follows Backlog.md, which keeps a time for each field that changed on its own. A task that has such times, but
// none for its status, never moved. One of an older version has only a time for all of it.
func (t *Task) times(h *header) {
	all := h.time("updated_date")
	t.Updated, t.Moved = all, all
	if own := h.under("field_updated_at"); own != nil {
		t.Moved = own.time("status")
		if at := own.time("content"); !at.IsZero() {
			t.Updated = at
		}
	}
	if t.Updated.IsZero() {
		t.Updated = t.Created
	}
	if t.Moved.IsZero() {
		t.Moved = t.Created
	}
}

func conflict(all []string) bool {
	next := 0
	for _, l := range all {
		if marks := []string{"<<<<<<< ", "=======", ">>>>>>> "}; strings.HasPrefix(l, marks[next]) {
			if next++; next == len(marks) {
				return true
			}
		}
	}
	return false
}

// body cuts the text into its parts. Between the marks that Backlog.md writes, a heading belongs to the text.
func (t *Task) body(all []string) {
	name, from, code := "", 0, false
	var part []string
	flush := func() {
		text := core.Readable(strings.Trim(strings.Join(part, "\n"), "\n"))
		switch strings.ToLower(name) {
		case "acceptance criteria":
			t.Criteria = append(t.Criteria, items(part)...)
		case "definition of done":
			t.Finishing = append(t.Finishing, items(part)...)
		default:
			if text != "" || name != "" {
				t.Sections = append(t.Sections, Section{name, text})
			}
		}
		part = nil
	}
	for from < len(all) {
		l := all[from]
		if m := begins.FindStringSubmatch(strings.TrimSpace(l)); m != nil && !code {
			end := slices.Index(all[from+1:], "<!-- "+m[1]+":END -->")
			if end >= 0 {
				part = append(part, all[from+1:from+1+end]...)
				from += end + 2
				continue
			}
			from++ // it has no end, so it says nothing
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			code = !code
		}
		if head, ok := strings.CutPrefix(l, "## "); ok && !code {
			flush()
			name = line(head)
		} else {
			part = append(part, l)
		}
		from++
	}
	flush()
}

// items reads a list with boxes. A row that is moved in goes on with the one above it.
func items(rows []string) (out []Item) {
	open := false
	for _, l := range rows {
		m := item.FindStringSubmatch(l)
		switch {
		case m != nil:
			n, err := strconv.Atoi(m[2])
			if err != nil {
				n = len(out) + 1
			}
			out, open = append(out, Item{n, line(m[3]), m[1] != " "}), true
		case open && strings.HasPrefix(l, " ") && strings.TrimSpace(l) != "":
			last := &out[len(out)-1]
			last.Text += " " + line(l)
		default:
			open = false
		}
	}
	return out
}

// line makes a text from outside one safe line.
func line(s string) string { return strings.Join(strings.Fields(core.Readable(s)), " ") }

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
