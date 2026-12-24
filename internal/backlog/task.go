package backlog

import (
	"cmp"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

var (
	id     = regexp.MustCompile(`^[A-Z]+-\d+(?:\.\d+)*$`)
	begins = regexp.MustCompile(`^<!-- ([A-Z_:]+):BEGIN -->$`)
	item   = regexp.MustCompile(`^\s*[-*+] \[([ xX])\]\s+(?:#(\d{1,6})\s+)?(.*)$`)

	errConflict = errors.New("it has a merge conflict")
)

// ParseTask reads the file of a task.
func ParseTask(text []byte) (core.Task, error) {
	all := rows(text)
	if conflict(all) {
		return core.Task{}, errConflict
	}
	if len(all) == 0 || strings.TrimRight(all[0], " ") != "---" {
		return core.Task{}, errors.New("it has no header")
	}
	end := slices.IndexFunc(all[1:], func(l string) bool { return strings.TrimRight(l, " ") == "---" }) + 1
	if end == 0 {
		return core.Task{}, errors.New("its header has no end")
	}
	h, err := fields(all[1:end], 2)
	if err != nil {
		return core.Task{}, err
	}
	t := core.Task{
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
	times(&t, h)
	if h.failed != nil {
		return core.Task{}, h.failed
	}
	if !id.MatchString(t.ID) {
		return core.Task{}, errors.New("it has no id")
	}
	t.Title = cmp.Or(t.Title, t.ID)
	body(&t, all[end+1:])
	return t, nil
}

// times follows Backlog.md, which keeps a time for each field that changed on its own. A task that has such times, but
// none for its status, never moved. One of an older version has only a time for all of it.
func times(t *core.Task, h *header) {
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
func body(t *core.Task, all []string) {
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
				t.Parts = append(t.Parts, core.Passage{Name: name, Text: text})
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
func items(rows []string) (out []core.Check) {
	open := false
	for _, l := range rows {
		m := item.FindStringSubmatch(l)
		switch {
		case m != nil:
			n, err := strconv.Atoi(m[2])
			if err != nil {
				n = len(out) + 1
			}
			out, open = append(out, core.Check{Number: n, Text: line(m[3]), Checked: m[1] != " "}), true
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
