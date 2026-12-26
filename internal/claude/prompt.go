package claude

import (
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/breferrari/lens/internal/core"
)

// This file decides whether an answer may be offered, by the rules in docs/reading-a-question.md.
// It knows only what the captures of the real program show. Everything else is refused.

// Why a prompt is not offered. Each stands for one kind of reason, and is shown to the user as it is.
const (
	notAsking     = "the terminal does not say that it is asking something"
	twoAtOnce     = "more than one question is open in that pane"
	changed       = "the question changed while Lens was reading it"
	otherProgram  = "the question belongs to another program in that pane"
	unknownKind   = "Lens does not know this kind of question"
	plan          = "a plan has to be read and answered in its own pane"
	notWhole      = "the question is not on screen from its first line to its last"
	notLast       = "something else is on screen below the question"
	hidden        = "part of the question is hidden, or the pane is too small for it"
	doesNotFit    = "part of it is hidden, and what is above does not fit: the pane may have changed its size"
	manyQuestions = "it asks several questions in one"
	pickMany      = "it takes several answers at once"
	whichOpen     = "Lens cannot tell which of its questions is open"
	notAll        = "not every question has an answer yet"
	longAnswer    = "an answer does not fit into its line on the last page, so Lens cannot read it"
	aNote         = "words you replaced are still on the last page as a note, so submit it in its pane"
	onFreeText    = "the cursor is on a row for typing, where a key would be typed as text"
	onNext        = "the cursor is on Next, where Lens does not know what a key does"
	typed         = "something has already been typed into the question"
	mismatch      = "what is on screen is not what the terminal says is being asked"
	unreadable    = "Lens cannot read this question: this version of Claude Code may draw it in another way"
	unsafe        = "the question holds characters that cannot be shown"
)

// Prompt reads what a session asks. It offers answers only if the terminal's record and the screen agree.
func (Agent) Prompt(s core.Session, seen core.Seen) core.Prompt {
	p, why := prompt(s, seen)
	if why != "" {
		p = core.Prompt{Refusal: why, Blank: p.Blank, Above: p.Above, Part: p.Part, Steps: p.Steps, At: p.At, Moves: p.Moves, Review: p.Review, Notes: p.Notes}
		if !p.Moves { // nothing may be typed for it
			p.Part = core.Part{}
		}
	}
	p.Seen, p.Short, p.Ends = seen, short(seen), ends(seen)
	return p
}

func prompt(s core.Session, seen core.Seen) (core.Prompt, string) {
	r, why := asked(s.PID, seen)
	if why != "" {
		return core.Prompt{}, why
	}
	if core.Clean(r.Msg) != r.Msg || strings.ContainsFunc(r.Msg, invisible) {
		return core.Prompt{}, unsafe
	}
	var k kind
	switch {
	case r.Kind == "question" && strings.HasPrefix(r.Msg, "answer:"):
	case r.Kind == "permission":
		if k, why = permission(r.Msg, s.Folder); why != "" {
			return core.Prompt{}, why
		}
	default:
		return core.Prompt{}, unknownKind
	}
	screen, above := seen.Lines, 0
	if r.Kind == "permission" {
		screen, above = unfold(seen.Lines)
	}
	if above != seen.Above {
		if seen.Above == 0 && above <= most {
			return core.Prompt{Above: above}, hidden
		}
		return core.Prompt{}, doesNotFit
	}
	d, why := find(screen, r.Kind == "question")
	if above > 0 && (why == notWhole || why == "" && d.part.From != 0) {
		why = doesNotFit
	}
	if why != "" {
		return core.Prompt{}, why
	}
	if r.Kind == "question" && len(d.above) > 0 && strings.HasPrefix(d.above[0], severalTitles) {
		return d.page(seen, r.Msg)
	}
	if r.Kind == "question" && len(d.above) > 2 && strings.HasPrefix(d.above[0], oneTitle) && d.above[1] == "" && (strings.HasSuffix(d.keys, ticks) || strings.HasSuffix(d.keys, confirms)) {
		return d.alone(seen, r.Msg)
	}
	p := core.Prompt{Part: d.part, Request: request(d.above)}
	if r.Kind == "question" {
		p.Answers, p.ByHand, why = d.question(r.Msg)
		if why == "" || why == onFreeText {
			p.Blank = d.blank(seen)
		}
	} else {
		p.Answers, p.ByHand, why = d.permission(k)
	}
	return p, why
}

// short is what the record says, without the words that are the same for all.
func short(seen core.Seen) string {
	r, _ := seen.Record()
	msg := core.Readable(r.Msg)
	if q, ok := strings.CutPrefix(msg, "answer: "); ok {
		if i := strings.LastIndex(q, "? ("); i >= 0 { // its answers follow
			q = q[:i+1]
		}
		return q
	}
	return strings.TrimPrefix(strings.TrimPrefix(msg, "approve "), "Bash: ")
}

// asked gives the one record that asks. Others may stand beside it: while a subagent asks, the session has one that
// works. They say nothing about the prompt, so only the one that asks has to be the same before and after the look.
func asked(pid int, seen core.Seen) (core.Record, string) {
	asks := func(r core.Record) bool { return r.State == core.Asking }
	before, after := slices.IndexFunc(seen.Before, asks), slices.IndexFunc(seen.After, asks)
	switch {
	case before < 0 && after < 0:
		return core.Record{}, notAsking
	case before < 0 || after < 0:
		return core.Record{}, changed
	case slices.ContainsFunc(seen.Before[before+1:], asks) || slices.ContainsFunc(seen.After[after+1:], asks):
		return core.Record{}, twoAtOnce
	case seen.Before[before] != seen.After[after] || seen.Before[before].ID == "":
		return core.Record{}, changed
	case pid <= 0 || seen.Before[before].PID != pid:
		return core.Record{}, otherProgram
	}
	return seen.Before[before], ""
}

// dialog is a prompt on screen, taken apart by how it is drawn only.
type dialog struct {
	part  core.Part
	width int      // of its top line
	above []string // between the top line and the first answer
	rows  []row
	keys  string // the last line, which names the keys that work now
}

// row is one numbered row. A description under it looks the same as a label that goes on, so both are in lines.
type row struct {
	key    string
	cursor bool
	lines  []string
}

func (r row) text() string { return strings.Join(r.lines, " ") }

const (
	last   = "esc to cancel" // how the last line of every prompt ends
	around = 4               // how many lines of a status line may follow. More than that is something else
)

// most is how many lines above the visible ones are read. A longer prompt has to be read in its own pane.
const most = 2000

var hiddenAbove = regexp.MustCompile(`^ ↑ ([1-9][0-9]{0,5}) more lines?$`)

// unfold finds the line that says how many lines of a prompt are above the visible ones. It stands where an empty line is
// otherwise, below the answers, so that is what it becomes. The count begins at the first line of the prompt. If the
// pane changed its size, the scrollback has the lines of both sizes and the count leads somewhere else.
func unfold(screen []core.Line) ([]core.Line, int) {
	for i, l := range slices.Backward(screen) {
		m := hiddenAbove.FindStringSubmatch(strings.TrimRight(l.Text, " "))
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			return screen, 0
		}
		screen = slices.Clone(screen)
		screen[i].Text = ""
		return screen, n
	}
	return screen, 0
}

// find takes the lowest prompt on screen. An older one can stand above it, also a complete one.
func find(screen []core.Line, question bool) (d dialog, why string) {
	lines := make([]string, len(screen))
	top, end := -1, -1
	for i, l := range screen {
		lines[i] = strings.TrimRight(l.Text, " ")
		switch {
		case rule(lines[i], '─'):
			top, end = i, -1
		case strings.HasSuffix(lines[i], last), i > 0 && lines[i] != "" && lines[i-1] != "" && strings.HasSuffix(lines[i-1]+" "+strings.TrimSpace(lines[i]), " "+last): // a narrow pane breaks it
			end = i
		}
	}
	if top < 0 || end < 0 {
		return d, notWhole
	}
	for _, l := range screen[top : end+1] {
		if core.Clean(l.Text) != l.Text || strings.Contains(l.Text, "\n") || strings.ContainsFunc(l.Text, invisible) {
			return d, unsafe
		}
	}
	in := lines[top+1 : end]
	for _, l := range lines[top+1 : end+1] {
		if l != "" && l[0] != ' ' && !rule(l, '╌') {
			return d, notWhole // everything in a prompt is indented, so this is from somewhere else
		}
	}
	if slices.ContainsFunc(in, folded) {
		return d, hidden
	}
	d.width = columns(lines[top])
	if slices.ContainsFunc(in, func(l string) bool { return columns(l) > d.width }) {
		return d, notWhole
	}
	n := 0
	for _, l := range lines[end+1:] {
		if l = strings.TrimSpace(l); l != "" {
			n++
		}
		if n > around || strings.HasPrefix(l, "❯") || strings.HasPrefix(l, "⏺") || strings.HasPrefix(l, "╌") {
			return d, notLast
		}
	}

	// From the end up: the keys, an empty line, the rows.
	k := len(in)
	for k > 0 && in[k-1] != "" && len(in)-k < 2 {
		k--
	}
	d.part = core.Part{From: top, To: end + 1}
	d.keys = strings.Join(strings.Fields(strings.Join(lines[top+1+k:end+1], " ")), " ")
	if k == 0 || in[k-1] != "" || strings.Count(d.keys, last) != 1 {
		return d, notWhole
	}
	for k > 0 && in[k-1] == "" {
		k--
	}
	indent := 1
	if question {
		indent = 2
	}
	first := k
	for first > 0 {
		if _, ok := option(in[first-1], indent); !ok && !strings.HasPrefix(in[first-1], strings.Repeat(" ", indent+5)) {
			break
		}
		first--
	}
	for _, l := range in[first:k] {
		if r, ok := option(l, indent); ok {
			d.rows = append(d.rows, r)
		} else if n := len(d.rows); n > 0 {
			d.rows[n-1].lines = append(d.rows[n-1].lines, strings.TrimSpace(l))
		} else {
			return d, unreadable
		}
	}
	d.above = in[:first]
	return d, ""
}

// numbered says whether the rows are counted from 1 and exactly one has the cursor.
func (d dialog) numbered() bool {
	cursors := 0
	for i, r := range d.rows {
		if r.key != string(rune('1'+i)) {
			return false
		}
		if r.cursor {
			cursors++
		}
	}
	return len(d.rows) > 1 && cursors == 1
}

func (d dialog) question(msg string) (answers []core.Answer, byHand []string, why string) {
	ticks := func(r row) bool { l := []rune(r.lines[0]); return len(l) > 2 && l[0] == '[' && l[2] == ']' }
	above := d.above
	if len(above) > 0 && strings.HasPrefix(above[0], "  Planning: ") { // in plan mode the file of the plan is named first
		title := slices.IndexFunc(above, func(l string) bool { return strings.HasPrefix(l, "  Ask · ") })
		if title > 1 && slices.Index(above, "") == title-1 && !slices.ContainsFunc(above[:title], func(l string) bool { return rule(l, '╌') }) {
			above = above[title:]
		}
	}
	switch {
	case strings.Contains(d.keys, "space to toggle") || slices.ContainsFunc(d.rows, ticks):
		return nil, nil, pickMany
	case strings.Contains(d.keys, "to switch"):
		return nil, nil, manyQuestions
	case !d.numbered() || len(above) < 2 || !strings.HasPrefix(above[0], "  Ask · ") || above[1] != "":
		return nil, nil, unreadable
	}
	rows := d.rows
	if n := len(rows); rows[n-1].text() == "Chat about this" {
		rows = rows[:n-1]
	}
	if n := len(rows); n > 0 && (rows[n-1].text() == "Type something else" || rows[n-1].text() == "Type something") {
		rows = rows[:n-1]
	} else {
		if _, ok := match(msg, above[2:], rows); ok {
			return nil, nil, unreadable // the free text row is gone
		}
		if _, ok := match(msg, above[2:], rows[:max(0, n-1)]); ok {
			return nil, nil, typed
		}
		return nil, nil, mismatch
	}
	for _, r := range d.rows[len(rows):] {
		if r.cursor {
			if _, ok := match(msg, above[2:], rows); !ok {
				return nil, nil, mismatch
			}
			return nil, nil, onFreeText
		}
		byHand = append(byHand, r.text())
	}
	if d.keys != "enter to select · "+last && d.keys != "↑/↓ to navigate · enter to select · "+last {
		return nil, nil, unreadable
	}
	answers, ok := match(msg, above[2:], rows)
	if !ok {
		return nil, nil, mismatch
	}
	return answers, byHand, ""
}

var submits = regexp.MustCompile(`^(↑/↓ to navigate · )?enter to submit · (ctrl\+g to edit in [^·]+ · )?` + last + `$`)

// blank finds the row for the user's own words, by the rules in docs/reading-a-question.md. Only the last row was ever
// tried, so one with "Chat about this" below it is left to the pane.
func (d dialog) blank(seen core.Seen) core.Blank {
	r := d.rows[len(d.rows)-1]
	if len(r.lines) != 1 || !strings.HasPrefix(r.text(), "Type something") {
		return core.Blank{}
	}
	b, at := core.Blank{Name: r.text(), Key: r.key, Ready: r.cursor, Part: d.part}, -1
	var before strings.Builder
	for i := d.part.From + 1; i < d.part.To-1; i++ {
		text := strings.TrimRight(seen.Lines[i].Text, " ")
		x, row := option(text, 2)
		switch {
		case at >= 0:
			b.After += squash(text)
		case row && x.key == r.key && x.text() == b.Name:
			at = i
		case row && x.cursor:
			before.WriteString(squash(strings.Replace(text, sign, "", 1)))
		default:
			before.WriteString(squash(text))
		}
	}
	mark := sign + r.key + "."
	b.Before = before.String() + mark
	if at < 0 || r.cursor && (!submits.MatchString(d.keys) || squash(loud(seen.Lines[at].Raw)) != mark || seen.Cursor != core.Cell{Row: at + 1, Col: 8}) {
		return core.Blank{}
	}
	return b
}

// match compares the question and its answers with the record, which joins them: "answer: Say? (A · B)".
// An answer may hold the same signs, so the record is never split. The screen says what has to come next in it.
func match(msg string, asks []string, rows []row) ([]core.Answer, bool) {
	q := plain(asks)
	left, ok := strings.CutPrefix(squash(msg), "answer:"+q+"(")
	if !ok || q == "" || len(rows) == 0 {
		return nil, false
	}
	var out []core.Answer
	for i, r := range rows {
		end := "·"
		if i == len(rows)-1 {
			end = ")"
		}
		label, next := 0, ""
		for j, l := range r.lines {
			if left, ok = strings.CutPrefix(left, squash(l)); !ok {
				break
			}
			if after, ends := strings.CutPrefix(left, end); ends && (end == "·" || after == "") {
				if label > 0 {
					return nil, false // the label could end here or before
				}
				label, next = j+1, after
			}
		}
		if label == 0 || squash(r.lines[0]) == "" {
			return nil, false
		}
		left = next
		out = append(out, core.Answer{Key: r.key, Text: strings.Join(r.lines[:label], " "), More: strings.Join(r.lines[label:], " ")})
	}
	return out, true
}

// kind is one kind of permission: what its prompt has to say when it asks for what the record names.
type kind struct {
	titles, asks []string                            // a title goes with the question at the same place, or with all if there is one title
	no           string                              // how "no" is written
	grants       []grant                             // the lasting answers it can have
	keys         string                              // how the last line begins
	note         *regexp.Regexp                      // what may stand between the content and the question
	less         bool                                // it can have no answer for a folder
	file         bool                                // it shows the lines of a file, with their numbers
	same         func(head, body, end []string) bool // compares the parts between the title and the question
	rule         func(text string) string            // the whole rule of a lasting answer, or "" if it is not known
}

func permission(msg, folder string) (kind, string) {
	what, ok := strings.CutPrefix(msg, "approve ")
	if !ok {
		return kind{}, unknownKind
	}
	if what == "plan" {
		return kind{}, plan
	}
	k := kind{titles: []string{"Tool use"}, asks: []string{"Do you want to proceed?"}, grants: []grant{dontAsk}, no: "No", keys: "tab to amend · "}
	if x, ok := strings.CutPrefix(what, "Bash: "); ok {
		k.titles, k.grants, k.rule = []string{"Bash command"}, []grant{accessTo, autoMode}, shellRule(folder)
		k.same = func(_, body, _ []string) bool { return is(body, x) }
		k.note, k.less = unchecked, strings.Contains(x, "$")
		return k, ""
	}
	if x, ok := strings.CutPrefix(what, "Write: "); ok {
		k.titles, k.asks = []string{"Create file", "Overwrite file"}, nil
		for _, name := range names(x, folder) {
			k.asks = append(k.asks, "Do you want to create "+name+"?", "Do you want to overwrite "+name+"?")
		}
		k.same, k.grants, k.rule = sameFile(x, folder), []grant{editMode}, editRule
		k.file = true
		return k, ""
	}
	if x, ok := strings.CutPrefix(what, "Update: "); ok {
		k.titles, k.asks = []string{"Edit file"}, nil
		for _, name := range names(x, folder) {
			k.asks = append(k.asks, "Do you want to make this edit to "+name+"?")
		}
		k.same, k.grants, k.rule = sameFile(x, folder), []grant{editMode}, editRule
		k.file = true
		return k, ""
	}
	if x, ok := strings.CutPrefix(what, "Read: "); ok {
		k.titles, k.grants = []string{"Read file"}, []grant{readingOf}
		k.same = func(head, body, _ []string) bool { return plain(head) == "" && is(body, "Read("+x+")") }
		k.rule = exactly("Yes, allow reading from " + filepath.Dir(x) + " during this session")
		return k, ""
	}
	if x, ok := strings.CutPrefix(what, "Fetch: "); ok {
		return fetch(k, x)
	}
	if what == "Web Search" {
		k.same = func(head, body, end []string) bool {
			x, ok := strings.CutPrefix(plain(head), squash("Claude wants to search the web for:"))
			return ok && x != "" && plain(body) == `WebSearch("`+x+`")` && (plain(end) == "" || is(end, "This tool: Web Search"))
		}
		k.rule = toolRule(what, folder, func(shown string) bool { return shown == what })
		return k, ""
	}
	if x, ok := strings.CutSuffix(what, " (MCP)"); ok {
		server, tool, ok := strings.Cut(x, " - ")
		if !ok || squash(server) == "" || loose(squash(tool)) == "" {
			return kind{}, unknownKind
		}
		k.same = func(head, body, end []string) bool { return sameTool(server, tool, head, body, end) }
		k.rule = toolRule(what, folder, func(shown string) bool {
			by, title, ok := strings.Cut(shown, " — ")
			return ok && by == server && loose(squash(title)) == loose(squash(tool))
		})
		return k, ""
	}
	return kind{}, unknownKind
}

func (d dialog) permission(k kind) (answers []core.Answer, byHand []string, why string) {
	if slices.ContainsFunc(d.above, cut) {
		return nil, nil, hidden
	}
	// The title, what it is about, a line, the content, a line, more about it, the question.
	var lines []int
	for i, l := range d.above {
		if rule(l, '╌') {
			lines = append(lines, i)
		}
	}
	if len(lines) != 2 || columns(d.above[lines[0]]) != d.width || columns(d.above[lines[1]]) != d.width || lines[0] == 0 || !d.numbered() || !strings.HasPrefix(d.keys, k.keys) {
		return nil, nil, unreadable
	}
	title, _, _ := strings.Cut(strings.TrimSpace(strings.TrimSuffix(d.above[0], report)), " · from the ")
	head, body, end := d.above[1:lines[0]], d.above[lines[0]+1:lines[1]], d.above[lines[1]+1:]
	ask := len(end)
	for ask > 0 && end[ask-1] != "" && !strings.HasPrefix(end[ask-1], " │") {
		ask--
	}
	t := slices.Index(k.titles, title)
	a := slices.IndexFunc(k.asks, func(s string) bool { return is(end[ask:], s) })
	switch {
	case t < 0:
		return nil, nil, mismatch
	case a < 0 && len(k.asks) == 1:
		return nil, nil, unreadable
	case k.titles[0] != "Tool use" && plain(end[:ask]) != "" && !(k.note != nil && k.note.MatchString(plain(end[:ask]))):
		return nil, nil, unreadable
	case a < 0 || a%len(k.titles) != t || plain(body) == "" || !k.same(head, body, end[:ask]):
		return nil, nil, mismatch
	}
	if k.file && !counted(body, title == "Create file") {
		return nil, nil, hidden
	}
	if slices.ContainsFunc(d.rows, func(r row) bool { return strings.Contains(r.text(), "for this tool") }) && !strings.Contains(plain(end[:ask]), "Thistool:") {
		return nil, nil, mismatch // nothing says which tool
	}
	n := len(d.rows) - 1
	if n == 2 && k.less && plain(end[:ask]) == noFolder && strings.HasPrefix(d.rows[1].text(), autoMode.from) {
		k.grants = []grant{autoMode}
	}
	if n != len(k.grants)+1 { // with a row less, "3. No" may be from another prompt, where the real 3 grants something
		return nil, nil, unreadable
	}
	if d.rows[0].text() != "Yes" || d.rows[n].text() != k.no {
		return nil, nil, unreadable
	}
	if d.rows[n].cursor && k.no != "No" {
		return nil, nil, onFreeText // it asks for words, and no capture shows what a key does there
	}
	for i, r := range d.rows {
		x := core.Answer{Key: r.key, Text: r.text()}
		if i > 0 && i < n {
			x.Lasting, x.Rule = true, k.rule(x.Text)
			if !strings.HasPrefix(x.Text, "Yes, ") {
				return nil, nil, unreadable
			}
			if x.Rule == "" && k.torn(x.Text) {
				return nil, nil, mismatch
			}
			if x.Rule == "" || strings.ContainsAny(x.Rule, "…\n") || core.Clean(x.Rule) != x.Rule || strings.ContainsFunc(x.Rule, invisible) {
				byHand = append(byHand, x.Text)
				continue
			}
		}
		answers = append(answers, x)
	}
	return answers, byHand, ""
}

// grant is how a lasting answer begins and ends.
type grant struct{ from, to string }

var (
	accessTo  = grant{"Yes, and always allow access to", "from this project"}
	autoMode  = grant{"Yes, and switch to auto mode", "for you"}
	editMode  = grant{"Yes, and switch to accept edits", "(shift+tab)"}
	readingOf = grant{"Yes, allow reading from", "during this session"}
	dontAsk   = grant{"Yes, and don't ask again for", ""}
)

var line = regexp.MustCompile(`^( *([0-9]+))(?: (.?)|$)`) // an empty line of a file has nothing behind its number

// counted says whether no line of a file is missing, as far as its numbers tell. In a change, removed and added lines have
// their own numbers, so only lines of the same sort that follow each other are compared.
func counted(body []string, whole bool) bool {
	gutter, last, sort := 0, 0, ""
	for i, l := range body {
		m := line.FindStringSubmatch(l)
		if i == 0 && m != nil {
			gutter = len(m[1])
		}
		if m == nil || len(m[1]) != gutter {
			if i == 0 {
				return false
			}
			continue // a long line goes on
		}
		n, err := strconv.Atoi(m[2])
		if whole {
			m[3] = ""
		} else if m[3] == "" {
			m[3] = " " // neither removed nor added
		}
		if err != nil || (i > 0 || whole) && m[3] == sort && n != last+1 {
			return false
		}
		last, sort = n, m[3]
	}
	return true
}

// torn says whether an answer belongs to another kind of prompt, or lost its end. Then two are drawn over each other.
func (k kind) torn(text string) bool {
	return slices.ContainsFunc([]grant{accessTo, autoMode, editMode, readingOf, dontAsk}, func(g grant) bool {
		return strings.HasPrefix(text, g.from) && !(slices.Contains(k.grants, g) && strings.HasSuffix(text, g.to))
	})
}

const report = "ctrl+x r to report unwanted prompt" // stands beside some titles

// names gives the ways a file can be named on screen.
func names(path, folder string) []string {
	out := []string{path}
	if rel, err := filepath.Rel(folder, path); err == nil && filepath.IsAbs(folder) && filepath.IsAbs(path) {
		out = append(out, rel)
	}
	return append(out, filepath.Base(path))
}

func sameFile(path, folder string) func(head, body, end []string) bool {
	full := names(path, folder)
	full = full[:len(full)-1] // the name alone does not say which file it is
	return func(head, _, _ []string) bool {
		return slices.ContainsFunc(full, func(s string) bool { return is(head, s) })
	}
}

func fetch(k kind, address string) (kind, string) {
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" {
		return kind{}, unknownKind
	}
	k.titles, k.asks = []string{"Fetch"}, []string{"Do you want to allow Claude to fetch this content?"}
	k.no, k.keys = "No, and tell Claude what to do differently", "enter to confirm · "
	bare := squash(strings.TrimSuffix(address, "/"))
	k.same = func(head, body, _ []string) bool {
		b := plain(body)
		return is(head, "Claude wants to fetch content from "+u.Host) &&
			(begins(b, "url:"+bare+"prompt:") || begins(b, "url:"+bare+"/prompt:"))
	}
	k.rule = exactly("Yes, and don't ask again for " + u.Host)
	return k, ""
}

// begins says whether a text starts like this and goes on.
func begins(s, with string) bool { return len(s) > len(with) && strings.HasPrefix(s, with) }

// sameTool compares a tool with its record. The record has its name, "set_price", and the screen its title, "Set Price".
func sameTool(server, tool string, head, body, end []string) bool {
	x, ok := strings.CutPrefix(plain(head), squash(server)+"—")
	title, ends := strings.CutSuffix(x, "Tool:(MCP)")
	if !ok || !ends || title == "" || loose(title) != loose(squash(tool)) {
		return false
	}
	name := squash(server) + "—" + title
	i := len(end) - 1
	for i >= 0 && !strings.HasPrefix(end[i], " │ This tool: ") {
		i--
	}
	if i < 0 {
		i = len(end) // in a wide pane the answer itself names the tool
	} else if plain(end[i:]) != "Thistool:"+name {
		return false
	}
	// Above it is what the server says about its tool, with a bar on each line. The rest has to be what Claude Code says.
	var own []string
	for _, l := range end[:i] {
		if !strings.HasPrefix(l, " │") {
			own = append(own, l)
		}
	}
	return plain(own) == "" || plain(own) == "Aboutthe"+name+"Tool:"
}

func loose(s string) string { return strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(s)) }

// shellRule knows a folder only if it is the one the session works in, as in every capture. The record does not name it, and
// a folder that lost a part on screen looks like another folder.
func shellRule(folder string) func(string) string {
	access, auto := exactly(accessTo.from+" "+folder+" "+accessTo.to), exactly("Yes, and switch to auto mode · auto mode handles these prompts for you")
	return func(text string) string {
		if rule := access(text); rule != "" && filepath.IsAbs(folder) {
			return rule
		}
		return auto(text)
	}
}

var editRule = exactly("Yes, and switch to accept edits (auto-approve file edits and common file commands) for this session (shift+tab)")

// exactly knows one answer. Its rule is what follows the yes, written as it was before the pane broke it.
func exactly(answer string) func(string) string {
	return func(text string) string {
		if squash(text) != squash(answer) {
			return ""
		}
		return strings.TrimPrefix(strings.TrimPrefix(answer, "Yes, "), "and ")
	}
}

// toolRule puts the name of the tool where the screen says "this tool". In a wide pane the screen says it all by itself,
// and then the tool and the folder have to be the right ones.
func toolRule(tool, folder string, is func(shown string) bool) func(string) string {
	known := exactly("Yes, and don't ask again for this tool in this project")
	return func(text string) string {
		if rule := known(text); rule != "" {
			return strings.Replace(rule, "this tool", tool, 1)
		}
		shown, ok := strings.CutPrefix(text, "Yes, and don't ask again for ")
		shown, where, there := strings.Cut(shown, " commands in ")
		if !ok || !there || !is(shown) || !filepath.IsAbs(folder) || squash(where) != squash(folder) {
			return ""
		}
		return "don't ask again for " + shown + " commands in " + folder
	}
}

// noFolder is the one note that was seen without an answer for a folder.
const noFolder = "Avariableinthiscommandcan'tbecheckedbeforeitruns"

// unchecked is what Claude Code says above the question when it cannot tell what a command will do. Any other note is
// from something that Lens does not know.
var unchecked = regexp.MustCompile(`^[A-Z][^?❯]{0,200}can'tbecheckedbeforeitruns$`)

// request is what stands above the answers, as it was drawn.
func request(lines []string) string {
	var out []string
	for i, l := range lines {
		if i == 0 {
			l = strings.TrimSuffix(l, report)
		}
		if rule(l, '╌') {
			l = ""
		}
		if l = strings.TrimRight(l, " "); l == "" && (len(out) == 0 || out[len(out)-1] == "") {
			continue
		}
		out = append(out, l)
	}
	indent := -1
	for _, l := range out {
		if n := len(l) - len(strings.TrimLeft(l, " ")); l != "" && (indent < 0 || n < indent) {
			indent = n
		}
	}
	for i, l := range out {
		out[i] = l[min(max(indent, 0), len(l)):]
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n")
}

// rule says whether a line is only this sign, from the left edge on. Eleven of them is no word.
func rule(l string, sign rune) bool {
	return strings.HasPrefix(l, strings.Repeat(string(sign), 11)) && strings.Trim(l, string(sign)) == ""
}

// cut says whether a line seems to go on where nobody sees it.
func cut(l string) bool { return strings.HasSuffix(strings.TrimRight(l, `"')]}`), "…") }

// folded says whether a line tells that others are not shown.
func folded(l string) bool {
	l = strings.TrimSpace(l)
	return strings.HasPrefix(l, "↑ ") || strings.HasPrefix(l, "↓ ") || strings.HasPrefix(l, "…") || l == "..." || strings.Contains(l, "ctrl+o to expand")
}

// invisible is what a person cannot see but a computer reads. What emoji are made with is left alone.
func invisible(r rune) bool {
	switch r {
	case '\u200d', '\ufe0e', '\ufe0f':
		return false
	case '\u2800': // an empty braille sign, which looks like a space
		return true
	}
	return unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// columns is how wide a text is at least. Some signs take two columns, and are counted as one.
func columns(s string) int {
	n := 0
	for _, r := range s {
		if !unicode.In(r, unicode.M, unicode.Cf) {
			n++
		}
	}
	return n
}

func option(l string, indent int) (row, bool) {
	l, ok := strings.CutPrefix(l, strings.Repeat(" ", indent))
	rest, cursor := strings.CutPrefix(l, "❯ ")
	if !cursor {
		if rest, ok = strings.CutPrefix(l, "  "); !ok {
			return row{}, false
		}
	}
	if !ok || len(rest) < 4 || rest[0] < '1' || rest[0] > '9' || rest[1:3] != ". " {
		return row{}, false
	}
	return row{key: rest[:1], cursor: cursor, lines: []string{strings.TrimSpace(rest[3:])}}, true
}

func is(lines []string, want string) bool {
	want = squash(want)
	return want != "" && plain(lines) == want
}

// plain is a text without its spaces and the bars at its left edge, because a pane breaks a text at any place.
func plain(lines []string) string {
	var b strings.Builder
	for _, l := range lines {
		l = strings.TrimLeft(l, " ")
		b.WriteString(squash(strings.TrimPrefix(l, "│")))
	}
	return b.String()
}

func squash(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}
