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

var (
	id     = regexp.MustCompile(`^[A-Z]+-\d+(?:\.\d+)*$`)
	begins = regexp.MustCompile(`^<!-- ([A-Z_:]+):BEGIN -->$`)
	counts = regexp.MustCompile(`^- \[[ xX]\] `)       // what Backlog.md takes for a line of a list
	asked  = regexp.MustCompile(`^### Q(\d{1,6})\s*$`) // the heading of a question
	remark = regexp.MustCompile(`^\s*<!--.*-->\s*$`)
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
	t.Updated, t.Moved, t.Given = all, all, all
	if own := h.under("field_updated_at"); own != nil {
		t.Moved, t.Given = own.time("status"), own.time("assignee")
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
	if t.Given.IsZero() {
		t.Given = t.Moved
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
	criteria, finishing := 0, 0 // how many of them Backlog.md counts: also if there are two lists, they are one for it
	var part []string
	ends := map[string]int{} // the last row that is the end of each piece, so that nobody looks for one that is not there
	for i, l := range all {
		if strings.HasSuffix(l, ":END -->") {
			ends[l] = i
		}
	}
	flush := func() {
		var boxes []core.Check
		switch strings.ToLower(name) {
		case "acceptance criteria":
			boxes, part = items(part, &criteria)
			t.Criteria = append(t.Criteria, boxes...)
		case "definition of done":
			boxes, part = items(part, &finishing)
			t.Finishing = append(t.Finishing, boxes...)
		case "questions & answers":
			t.Asks = append(t.Asks, asks(part)...)
		}
		if text := core.Readable(strings.Trim(strings.Join(part, "\n"), "\n")); text != "" {
			t.Parts = append(t.Parts, core.Passage{Name: name, Text: text})
		}
		part = nil
	}
	for from < len(all) {
		l := all[from]
		if m := begins.FindStringSubmatch(strings.TrimSpace(l)); m != nil && !code {
			from++ // one without an end says nothing
			if end := "<!-- " + m[1] + ":END -->"; ends[end] >= from {
				n := slices.Index(all[from:], end)
				part = append(part, all[from:from+n]...)
				from += n + 1
			}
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

// asks gives the questions that have no answer. All that somebody wrote is quoted, so it is not taken for a row of the
// form.
func asks(rows []string) (out []core.Question) {
	var said []string
	var q core.Question
	answered := false
	times := map[int]int{} // how many have each number
	flush := func() {
		if text := line(strings.Join(said, " ")); text != "" && !answered {
			q.Text = text
			out = append(out, q)
		}
		q, said, answered = core.Question{}, nil, false
	}
	for _, l := range rows {
		quoted, is := strings.CutPrefix(l, ">")
		switch {
		case strings.HasPrefix(l, "### Q"):
			flush()
			if m := asked.FindStringSubmatch(l); m != nil {
				q.Number, _ = strconv.Atoi(m[1]) // at most six digits
				times[q.Number]++
			}
		case strings.HasPrefix(l, "Asked ") && len(said) == 0:
			at, by, _ := strings.Cut(strings.TrimPrefix(l, "Asked "), " by ")
			q.At, _ = time.Parse(time.RFC3339, strings.TrimSpace(at)) // without one, nobody says when
			q.By = line(by)
		case strings.HasPrefix(l, "Answered "):
			answered = true
		case is && !answered:
			said = append(said, quoted)
		}
	}
	flush()
	for i, q := range out {
		if times[q.Number] > 1 {
			out[i].Number = 0
		}
	}
	return out
}

// items reads a list with boxes, and gives the rows that are not in it. A row that is moved in goes on with the one above
// it. So many lines were counted before.
func items(rows []string, counted *int) (out []core.Check, rest []string) {
	var said []string // all of the open one
	flush := func() {
		if said != nil {
			out[len(out)-1].Text = strings.Join(said, " ")
		}
		said = nil
	}
	for _, l := range rows {
		m := item.FindStringSubmatch(l)
		switch {
		case m != nil:
			flush()
			n, err := strconv.Atoi(m[2])
			if err != nil {
				n = len(out) + 1
			}
			place := 0
			if counts.MatchString(l) {
				*counted++
				place = *counted
			}
			out, said = append(out, core.Check{Number: n, Place: place, Checked: m[1] != " "}), []string{line(m[3])}
		case said != nil && strings.HasPrefix(l, " ") && strings.TrimSpace(l) != "":
			said = append(said, line(l))
		default:
			flush()
			if !remark.MatchString(l) {
				rest = append(rest, l)
			}
		}
	}
	flush()
	return out, rest
}

// line makes a text from outside one safe line.
func line(s string) string { return strings.Join(strings.Fields(core.Readable(s)), " ") }
