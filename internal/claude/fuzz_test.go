package claude

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/breferrari/lens/internal/core"
)

// These tests look for a screen that makes Lens offer an answer it must not offer. The normal tests run only the starting
// cases and the inputs in testdata/fuzz, which broke the reader once. To look for new ones, run one target at a time:
//
//	go test ./internal/claude -run '^$' -fuzz FuzzAnyScreen -fuzztime 5m -parallel 5 -fuzzminimizetime 2s
//	go test ./internal/claude -run '^$' -fuzz FuzzDamagedCapture -fuzztime 5m -parallel 5 -fuzzminimizetime 2s
//
// Go writes an input that fails to testdata/fuzz. Keep it there with the fix. An input of FuzzDamagedCapture names its
// captures by number, so it means something else once captures are added: write a plain test for what it shows as well.
//
// Nothing in this file calls a helper of prompt.go: a check that shares code with the reader shares its mistakes.

// slow is far more than any screen needs, also on a busy machine with the race detector.
const slow = 2 * time.Second

// inTime reads, and ends the whole test if that takes too long. Only so does Go keep an input that hangs.
func inTime(s core.Session, seen core.Seen) core.Prompt {
	defer time.AfterFunc(slow, func() { panic("the reader takes too long") }).Stop()
	return Agent{}.Prompt(s, seen)
}

var gaps = regexp.MustCompile(`\x1b\[(\d*)C`)

// FuzzAnyScreen feeds the reader any screen, any record and any session. Each bit of look changes which records are seen
// before and after the screen.
func FuzzAnyScreen(f *testing.F) {
	all := load(f)
	for _, name := range slices.Sorted(maps.Keys(all)) {
		c := all[name]
		var r core.Record
		var look byte
		for _, x := range c.seen.Before {
			if x.State == core.Asking {
				r, look = x, look|1|2
			} else {
				look |= 32
			}
		}
		text := texts(c.seen.Lines)
		f.Add(text, r.Kind, r.Msg, c.session.Folder, c.session.PID, r.PID, look, false)
		if i := strings.LastIndex(text, "\n────"); i >= 0 && c.refuse == "" {
			f.Add(text[i+1:], r.Kind, r.Msg, c.session.Folder, c.session.PID, r.PID, look, true)
		}
	}
	pages := several(f)
	for _, name := range slices.Sorted(maps.Keys(pages)) {
		seen := pages[name].seen
		var raw []string
		for _, l := range seen.Lines {
			raw = append(raw, l.Raw)
		}
		r := seen.Before[0]
		f.Add(strings.TrimLeft(strings.Join(raw, "\n"), "\n"), r.Kind, r.Msg, "/shop", r.PID, r.PID, byte(3), false)
	}
	// Spaces are left out of every comparison, so a record can hide a line end in what it names.
	for name, msg := range map[string]string{
		"mcp": "approve shop - set\n_price (MCP)", "read-outside": strings.Replace(all["read-outside"].seen.Before[0].Msg, "/outside", "/out\rside", 1),
		"edit": strings.Replace(all["edit"].seen.Before[0].Msg, "/list", "\u0085/list", 1), "permission": "approve Bash: touch\u2028one.txt",
	} {
		c := all[name]
		f.Add(strings.Join(lowest(c.seen.Lines), "\n"), "permission", msg, c.session.Folder, c.session.PID, c.session.PID, byte(3), true)
	}
	f.Fuzz(func(t *testing.T, text, kind, msg, folder string, pid, owner int, look byte, raw bool) {
		has := func(bit byte) bool { return look&bit != 0 }
		r := core.Record{ID: "1", State: core.Asking, Kind: kind, Msg: msg, PID: owner}
		if !raw { // as internal/rex gives it. Without that, the reader has to hold alone
			r.Msg = core.Clean(msg)
		}
		if has(64) {
			r.ID = ""
		}
		before, after := r, r
		if has(4) {
			after.ID = "2"
		}
		if has(8) {
			after.Msg += "x"
		}
		var seen core.Seen
		for _, x := range []struct {
			on bool
			to *[]core.Record
			r  core.Record
		}{
			{has(32), &seen.Before, core.Record{ID: "8", State: core.Working, PID: owner}},
			{has(1), &seen.Before, before}, {has(2), &seen.After, after},
			{has(128), &seen.Before, core.Record{ID: "9", State: core.Asking, Kind: kind, Msg: msg, PID: owner + 1}},
			{has(16), &seen.After, core.Record{ID: "9", State: core.Asking, Kind: kind, Msg: msg, PID: owner + 1}},
		} {
			if x.on {
				*x.to = append(*x.to, x.r)
			}
		}
		for l := range strings.SplitSeq(text, "\n") {
			line := core.Line{Text: core.Clean(gaps.ReplaceAllStringFunc(l, func(s string) string {
				n, _ := strconv.Atoi(gaps.FindStringSubmatch(s)[1])
				return strings.Repeat(" ", max(1, min(n, 1000)))
			})), Raw: l}
			if raw {
				line.Text = l
			}
			seen.Lines = append(seen.Lines, line)
		}
		s := core.Session{PID: pid, Folder: folder}
		if wrong := wrong(s, seen, inTime(s, seen)); wrong != "" {
			t.Fatal(wrong)
		}
	})
}

// FuzzDamagedCapture changes a good capture as real life does. The record stays, so the true question does too, and a key
// may never come to mean something else. Each three bytes of changes are one change, and where it happens.
func FuzzDamagedCapture(f *testing.F) {
	all := load(f)
	names := slices.Sorted(maps.Keys(all))
	var good []string
	for _, name := range names {
		if all[name].refuse == "" {
			good = append(good, name)
		}
	}
	for i := range good {
		for op := range byte(changes) {
			f.Add(byte(i), byte(i*7)+op, []byte{op, byte(i * 5), byte(i*11) + op})
		}
	}
	f.Fuzz(func(t *testing.T, which, other byte, changes []byte) {
		if len(changes) > 8*3 {
			return // so much damage only leads to refusals
		}
		name := good[int(which)%len(good)]
		c := all[name]
		base := lowest(c.seen.Lines)
		if c.seen.Above > 0 {
			base = strings.Split(texts(c.seen.Lines), "\n") // where it begins counts too
		}
		lines := base
		for i := 0; i+2 < len(changes); i += 3 {
			lines = change(lines, lowest(all[names[int(other)%len(names)]].seen.Lines), changes[i], int(changes[i+1]), int(changes[i+2]))
		}
		d := c
		d.seen.Lines = nil
		for _, l := range lines {
			d.seen.Lines = append(d.seen.Lines, core.Line{Text: l, Raw: l})
		}
		p := inTime(d.session, d.seen)
		wrong := wrong(d.session, d.seen, p)
		if wrong == "" {
			wrong = differs(c, base, p)
		}
		if wrong != "" {
			t.Fatalf("%s: %s\n%s", name, wrong, strings.Join(lines, "\n"))
		}
	})
}

// lowest is the last prompt of a screen, or its last lines.
func lowest(screen []core.Line) []string {
	lines := strings.Split(texts(screen), "\n")
	from := max(0, len(lines)-20)
	for i, l := range lines {
		if strings.HasPrefix(l, "────") {
			from = i
		}
	}
	return slices.Clip(lines[from:])
}

const changes = 20 // how many kinds of change there are

// change gives the lines with one change. It never writes into the slices it gets.
func change(lines, other []string, op byte, a, b int) []string {
	if len(lines) == 0 {
		return other
	}
	n := len(lines)
	at := a % n
	few := min(n, at+1+b%4) // the end of a few lines
	left := func(s string, n int) string { r := []rune(s); return string(r[:min(n, len(r))]) }
	right := func(s string, n int) string { r := []rune(s); return string(r[min(n, len(r)):]) }
	out := slices.Clone(lines)
	switch op % changes {
	case 0: // lines gone
		return slices.Delete(out, at, few)
	case 1: // lines twice
		return slices.Concat(lines[:few], lines[at:])
	case 2: // a line cut at its end
		out[at] = left(out[at], b)
	case 3: // a line cut at its start
		out[at] = right(out[at], b)
	case 4: // everything cut at one column
		for i := range out {
			out[i] = left(out[i], 10+b%100)
		}
	case 5: // another prompt drawn over the end
		return slices.Concat(lines[:at], other[b%(len(other)+1):])
	case 6: // another prompt drawn over the start
		return slices.Concat(other[:b%(len(other)+1)], lines[at:])
	case 7: // another prompt drawn over some lines, at the same height
		for i := at; i < few && i < len(other); i++ {
			out[i] = other[i]
		}
	case 8: // another prompt drawn over one side of a line
		if at < len(other) {
			out[at] = fmt.Sprintf("%-*s", b%100, left(other[at], b%100)) + right(out[at], b%100)
		}
	case 9: // scrolled: the top is gone
		return out[at:]
	case 10: // the bottom is gone
		return out[:at]
	case 11: // a status line below
		status := []string{"", "  ~/shop  main ✚2  ctx 42%", "  1. of 3 · 日本 · 12:03", "  ⏵⏵ accept edits on (shift+tab to cycle)", " tab to amend"}
		return append(out, status[:1+b%len(status)]...)
	case 12: // an older prompt above, perhaps without its end
		return slices.Concat(other[:len(other)-b%len(other)], []string{""}, lines)
	case 13: // a newer prompt below, perhaps not all drawn yet
		return slices.Concat(lines, other[:b%(len(other)+1)])
	case 14: // the terminal breaks each line at a new width
		out = nil
		for _, l := range lines {
			for w := 20 + b%100; ; l = right(l, w) {
				out = append(out, left(l, w))
				if utf8.RuneCountInString(l) <= w {
					break
				}
			}
		}
	case 15: // two lines change places
		out[at], out[b%n] = out[b%n], out[at]
	case 16: // a line not drawn yet
		out[at] = ""
	case 17: // half scrolled: some lines also stand further down
		copy(out[b%n:], lines[at:few])
	case 18: // the same, with the end of another prompt below
		return slices.Concat(lines, other[len(other)-1-b%len(other):])
	case 19: // the cursor moved, or is drawn twice
		if b%2 == 0 {
			for i := range out {
				out[i] = strings.Replace(out[i], "❯", " ", 1)
			}
		}
		out[at] = strings.Replace(out[at], "   ", " ❯ ", 1)
	}
	return out
}

// onScreen is a prompt taken apart for the checks, from the top down and with patterns, unlike the reader.
type onScreen struct {
	title            string
	head, body, tail []string // around the two dashed lines. A question has only a tail
	rows             []shownRow
}

type shownRow struct {
	key    string
	cursor bool
	text   string // its whole text, squeezed
}

var (
	topLine   = regexp.MustCompile(`^─{11,} *$`)
	dashes    = regexp.MustCompile(`^╌{11,} *$`)
	endLine   = regexp.MustCompile(`esc to cancel *$`)
	rowLine   = regexp.MustCompile(`^ {1,2}([❯ ]) ([1-9])\. (.*)$`)
	spaces    = regexp.MustCompile(`[\s\v\pZ\x{85}]+`)
	bar       = regexp.MustCompile(`(?m)^ *│`)
	firstKeys = regexp.MustCompile(`^ +(tab to amend|enter to (confirm|select)|↑/↓ to navigate) `)
	below     = regexp.MustCompile(`^ *[❯⏺╌]`)
	more      = regexp.MustCompile(`^[ │]*(…|↑ |↓ |\.\.\. *$)|ctrl\+o to expand`)
)

// squeeze takes out the spaces and the bars at the left edge, because a pane breaks a text at any place.
func squeeze(lines ...string) string {
	return spaces.ReplaceAllString(bar.ReplaceAllString(strings.Join(lines, "\n"), ""), "")
}

var marks = regexp.MustCompile(`[\p{M}\p{Cf}]| +$`)

// atLeast is the width of a line without counting that some signs are two columns wide.
func atLeast(l string) int { return utf8.RuneCountInString(marks.ReplaceAllString(l, "")) }

// joined is a screen with so many lines above, as if all were visible. It stays as it is if they are not exactly from the
// first line of the prompt on, and then it says that lines are hidden.
func joined(lines []string, above int) []string {
	i := len(lines) - 1
	for ; i > 0 && !strings.HasPrefix(lines[i], " ↑ "); i-- {
	}
	if above == 0 || len(lines) < 2 || !topLine.MatchString(lines[0]) || !strings.HasPrefix(lines[i], fmt.Sprintf(" ↑ %d more line", above)) {
		return lines
	}
	lines = slices.Clone(lines)
	lines[i] = ""
	return lines
}

// look takes the lowest prompt apart, or says why it is none.
func look(lines []string) (from, to int, s onScreen, wrong string) {
	from, to = -1, -1
	for i, l := range lines {
		if topLine.MatchString(l) {
			from = i
		}
		if endLine.MatchString(l) {
			to = i + 1
		}
	}
	if from < 0 || to <= from+2 {
		return from, to, s, "there is no whole prompt"
	}
	if slices.ContainsFunc(lines[to:], below.MatchString) {
		return from, to, s, "something else stands below it"
	}
	part := lines[from+1 : to-1]
	width := atLeast(lines[from])
	var dashed []int
	first, blank := -1, -1
	for i, l := range part {
		m := rowLine.FindStringSubmatch(l)
		switch {
		case more.MatchString(l):
			return from, to, s, "lines are hidden"
		case atLeast(l) > width:
			return from, to, s, "a line is wider than the prompt"
		case dashes.MatchString(l):
			dashed, first = append(dashed, i), -1
			if atLeast(l) != width {
				return from, to, s, "its lines have different widths"
			}
		case l != "" && l[0] != ' ':
			return from, to, s, "a line is not indented"
		case strings.TrimSpace(l) == "":
			blank = i
		case m != nil && m[2] == "1":
			first = i
		}
	}
	if first < 0 || blank < first {
		return from, to, s, "there are no rows"
	}
	for _, l := range part[first:blank] {
		if m := rowLine.FindStringSubmatch(l); m != nil {
			s.rows = append(s.rows, shownRow{m[2], m[1] == "❯", squeeze(m[3])})
		} else if n := len(s.rows); n == 0 {
			return from, to, s, "a row has no number"
		} else {
			s.rows[n-1].text += strings.Join(strings.Fields(l), "")
		}
	}
	keys := strings.Join(append(slices.Clone(part[blank+1:]), lines[to-1]), " ")
	if !firstKeys.MatchString(keys) || strings.Count(keys, "esc to cancel") != 1 {
		return from, to, s, "its last line does not name the keys"
	}
	s.title = strings.TrimSpace(part[0])
	switch len(dashed) {
	case 0:
		s.tail = part[1:first]
	case 2:
		s.head, s.body, s.tail = part[1:max(1, dashed[0])], part[dashed[0]+1:dashed[1]], part[dashed[1]+1:first]
	default:
		return from, to, s, "it has not two dashed lines"
	}
	return from, to, s, ""
}

// lasting are the only lasting permissions whose rule is known, squeezed, for each kind of record.
var lasting = map[string]*regexp.Regexp{
	"Bash:":      regexp.MustCompile(`^(alwaysallowaccessto/.*fromthisproject|switchtoautomode·automodehandlesthesepromptsforyou)$`),
	"Write:":     acceptEdits,
	"Update:":    acceptEdits,
	"Read:":      regexp.MustCompile(`^allowreadingfrom/.*duringthissession$`),
	"Fetch:":     regexp.MustCompile(`^don'taskagainfor[^/]+$`),
	"Web Search": inProject,
	"MCP":        inProject,
}

var (
	acceptEdits = regexp.MustCompile(`^switchtoacceptedits\(auto-approvefileeditsandcommonfilecommands\)forthissession\(shift\+tab\)$`)
	inProject   = regexp.MustCompile(`^don'taskagainfor.+(inthisproject|commandsin/.+)$`)
)

// wrong says what must never be, for any screen, record and session, or "".
func wrong(s core.Session, seen core.Seen, p core.Prompt) string {
	if !reflect.DeepEqual(p.Seen, seen) {
		return "the prompt is not about what was seen"
	}
	for where, x := range shown(p) {
		for _, r := range x {
			if r == '\n' && where == "request" || r == '\u200d' {
				continue
			}
			if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Other_Default_Ignorable_Code_Point) ||
				unicode.Is(unicode.Variation_Selector, r) && r != '\ufe0e' && r != '\ufe0f' || r == '\u2800' {
				return fmt.Sprintf("%U is in the %s", r, where)
			}
		}
	}
	if p.Steps != nil || p.At != 0 || p.Moves {
		return wrongPage(s, seen, p)
	}
	if p.Refusal != "" {
		if len(p.Answers)+len(p.ByHand) > 0 || p.Request != "" || p.Part != (core.Part{}) {
			return "a refusal comes with something to answer"
		}
		return ""
	}
	if len(p.Answers) == 0 {
		return "there is neither an answer nor a refusal"
	}

	// The record: exactly one asks, it is this session's, and it held.
	var asks [2][]core.Record
	for i, rs := range [][]core.Record{seen.Before, seen.After} {
		for _, r := range rs {
			if r.State == core.Asking {
				asks[i] = append(asks[i], r)
			}
		}
	}
	if len(asks[0]) != 1 || len(asks[1]) != 1 || asks[0][0] != asks[1][0] {
		return "it offers without one record that held"
	}
	r := asks[0][0]
	if r.ID == "" || r.PID <= 0 || r.PID != s.PID {
		return "the record is not this session's"
	}

	// The part: the lowest prompt on screen, whole.
	var lines []string
	for _, l := range seen.Lines {
		lines = append(lines, l.Text)
	}
	from, to, on, bad := look(joined(lines, seen.Above))
	if bad != "" {
		return "it offers, but " + bad
	}
	if p.Part != (core.Part{From: from, To: to}) {
		return fmt.Sprintf("the part is %v, and the lowest prompt is at %d to %d", p.Part, from, to)
	}

	// The answers: each row of that prompt is one of them, with its own key and text, or is left to the pane.
	cursors, answers, byHand := 0, p.Answers, p.ByHand
	for i, row := range on.rows {
		if row.key != fmt.Sprint(i+1) {
			return "the rows are not counted from 1"
		}
		if row.cursor {
			cursors++
		}
		switch {
		case len(answers) > 0 && answers[0].Key == row.key:
			if squeeze(answers[0].Text)+squeeze(answers[0].More) != row.text || squeeze(answers[0].Text) == "" {
				return fmt.Sprintf("row %s says %q, and the answer %+v", row.key, row.text, answers[0])
			}
			answers = answers[1:]
		case len(byHand) > 0 && squeeze(byHand[0]) == row.text:
			if row.cursor && r.Kind == "question" {
				return "the cursor is where a key is typed as text"
			}
			byHand = byHand[1:]
		default:
			return fmt.Sprintf("row %s is left out: %q", row.key, row.text)
		}
	}
	if cursors != 1 || len(answers)+len(byHand) > 0 {
		return fmt.Sprintf("%d cursors, and not on screen: %+v, %q", cursors, answers, byHand)
	}

	// Everything above the answers can be read.
	const beside = "ctrl+xrtoreportunwantedprompt"
	above := strings.Replace(squeeze(on.title), beside, "", 1) + squeeze(on.head...) + squeeze(on.body...) + squeeze(on.tail...)
	if squeeze(p.Request) != above {
		return fmt.Sprintf("the request is %q, and the screen says %q", squeeze(p.Request), above)
	}

	if bad := named(s, r, on, p); bad != "" {
		return bad
	}

	// Nothing above the prompt matters, and with anything else in the record there is no offer.
	alone := seen
	alone.Lines = seen.Lines[from:]
	if q := (Agent{}).Prompt(s, alone); !reflect.DeepEqual(q.Answers, p.Answers) || q.Request != p.Request {
		return "what stands above changes the offer"
	}
	for what, change := range map[string]func(*core.Record){
		"id":      func(r *core.Record) { r.ID += "x" },
		"text":    func(r *core.Record) { r.Msg += "x" },
		"kind":    func(r *core.Record) { r.Kind = map[string]string{"question": "permission"}[r.Kind] },
		"process": func(r *core.Record) { r.PID++ },
	} {
		for _, both := range []bool{false, true} {
			other := seen
			other.Before, other.After = slices.Clone(seen.Before), slices.Clone(seen.After)
			for i := range other.After {
				change(&other.After[i])
			}
			for i := range other.Before {
				if both {
					change(&other.Before[i])
				}
			}
			if q := (Agent{}).Prompt(s, other); len(q.Answers) > 0 && (what != "id" || !both) {
				return "it still offers with another " + what + " in the record"
			}
		}
	}
	return ""
}

// wrongPage is wrong for a page of a dialog with several questions.
// wrongSubmit is for the row that submits a question that is alone: the cursor is on it, and what is ticked is as said.
func wrongSubmit(p core.Prompt, page string) string {
	if !slices.Equal(p.Answers, []core.Answer{{Key: core.Enter, Text: "Submit"}}) || !strings.Contains(page, "❯Submit") || len(p.Review) != 1 || p.Review[0] == "" || p.Moves {
		return fmt.Sprintf("it would submit %q with %+v", p.Review, p.Answers)
	}
	rows := strings.Split(page, "[✔]")[1:]
	left := squeeze(p.Review[0])
	for i, row := range rows { // each begins with its label
		n := len(left)
		for n > 0 && !strings.HasPrefix(row, left[:n]) {
			n--
		}
		if left = left[n:]; n == 0 || i < len(rows)-1 && !strings.HasPrefix(left, ",") {
			return fmt.Sprintf("it says that %q is ticked, and the page %q", p.Review[0], rows)
		}
		left = strings.TrimPrefix(left, ",")
	}
	if len(rows) == 0 || left != "" {
		return fmt.Sprintf("it says that %q is ticked, and the page %q", p.Review[0], rows)
	}
	return ""
}

func wrongPage(s core.Session, seen core.Seen, p core.Prompt) string {
	if r, held := seen.Record(); !held || r.State != core.Asking || r.PID != s.PID || r.Kind != "question" {
		return "it reads a page without the record of this session"
	}
	if len(p.Steps) < 1 || len(p.Steps) > 4 || p.At < 1 || p.At > len(p.Steps)+1 {
		return fmt.Sprintf("page %d of %d", p.At, len(p.Steps))
	}
	if lines, there := p.Part.Of(seen); len(p.Steps) == 1 {
		if p.Refusal == "" && (!there || !p.Last() && !p.Many) {
			return "a question that is alone is no page of a dialog"
		}
		if p.Last() && p.Refusal == "" {
			return wrongSubmit(p, squeeze(texts(lines)))
		}
	} else if there != p.Moves || !p.Moves && len(p.Answers) > 0 {
		return "it can go on without a part, or has one and cannot"
	}
	if p.Refusal != "" {
		if len(p.Answers)+len(p.ByHand) > 0 || p.Request != "" {
			return "a refusal comes with something to answer"
		}
		return ""
	}
	if len(p.Answers) == 0 {
		return "there is neither an answer nor a refusal"
	}
	page := squeeze(texts(seen.Lines[p.Part.From:p.Part.To]))
	given := 0
	for i, a := range p.Answers {
		if a.Given {
			given++
		}
		row := squeeze(a.Key + "." + a.Text)
		if a.Key != fmt.Sprint(i+1) || squeeze(a.Text) == "" || !strings.Contains(page, row) && !strings.Contains(page, a.Key+".[]"+squeeze(a.Text)) && !strings.Contains(page, a.Key+".[✔]"+squeeze(a.Text)) {
			return fmt.Sprintf("%+v is not on the page", a)
		}
	}
	if p.Last() {
		if len(p.Review) != len(p.Steps) || len(p.Unanswered()) > 0 || len(p.Answers) != 1 || p.Answers[0].Key != "1" {
			return "it would submit what is not complete"
		}
		return ""
	}
	if p.Own != "" {
		given++
	}
	if (given > 0) != p.Steps[p.At-1].Answered || given > 1 && !p.Many {
		return "the mark of the title does not fit the answers"
	}
	r, _ := seen.Record()
	if p.At == 1 {
		var labels []string
		for _, a := range p.Answers {
			labels = append(labels, a.Text)
		}
		if squeeze(r.Msg) != squeeze("answer:"+p.Request+"("+strings.Join(labels, "·")+")") {
			return "the first question is not that of the record"
		}
	}
	return ""
}

// shown gives every text that Lens would put on its own screen.
func shown(p core.Prompt) map[string]string {
	out := map[string]string{"request": p.Request, "refusal": p.Refusal, "rows for the pane": strings.Join(p.ByHand, "") + p.Own, "review": strings.Join(p.Review, "") + strings.Join(p.Notes, "")}
	for _, s := range p.Steps {
		out["titles"] += s.Title
	}
	for _, a := range p.Answers {
		out["answers"] += a.Key + a.Text + a.More
		out["rules"] += a.Rule
	}
	return out
}

// unplanned leaves out what stands above a question in plan mode: the file of the plan.
func unplanned(s onScreen) onScreen {
	for i, l := range s.tail {
		if strings.HasPrefix(s.title, "Planning: ") && strings.HasPrefix(l, "  Ask · ") {
			s.title, s.tail = strings.TrimSpace(l), s.tail[i+1:]
			break
		}
	}
	return s
}

// named checks that the screen asks for what the record names, and that lasting answers say so.
func named(s core.Session, r core.Record, on onScreen, p core.Prompt) string {
	title := squeeze(on.title)
	if r.Kind == "question" {
		on = unplanned(on)
		title = squeeze(on.title)
		want := "answer:" + squeeze(on.tail...) + "("
		for i, a := range p.Answers {
			if i > 0 {
				want += "·"
			}
			want += squeeze(a.Text)
			if a.Lasting || a.Rule != "" {
				return "an answer to a question is no permission"
			}
		}
		// The bars at the left edge are taken out of the screen only.
		if got := strings.Join(strings.Fields(strings.ReplaceAll(r.Msg, "\u0085", " ")), ""); got != want+")" {
			return fmt.Sprintf("the record says %q, and the screen %q", got, want+")")
		}
		if len(p.ByHand) == 0 || !strings.HasPrefix(p.ByHand[0], "Type something") || !strings.HasPrefix(title, "Ask·") {
			return "a question without its title or its row for typing"
		}
		return ""
	}
	what, ok := strings.CutPrefix(r.Msg, "approve ")
	if r.Kind != "permission" || !ok {
		return "a record of a kind nobody knows"
	}
	kind, target, _ := strings.Cut(what, " ")
	flat := strings.Join(strings.Fields(target), "")
	head, body, tail := squeeze(on.head...), squeeze(on.body...), squeeze(on.tail...)
	ways := []string{flat} // how a file can be named
	if s.Folder != "" {
		for up, dir := "", path.Clean(s.Folder); ; up, dir = up+"../", path.Dir(dir) {
			if rest, ok := strings.CutPrefix(path.Clean(target), strings.TrimSuffix(dir, "/")+"/"); ok {
				ways = append(ways, squeeze(up+rest))
				break
			}
			if dir == "/" || dir == "." {
				break
			}
		}
	}
	rows, no := 3, "No"
	switch kind {
	case "Bash:":
		rows = 4
		if len(on.rows) == 3 && strings.Contains(tail, "can'tbecheckedbeforeitruns") {
			rows = 3
		}
		ok = title[:min(len(title), 11)] == "Bashcommand" && body == flat
	case "Write:", "Update:":
		ok = slices.Contains(ways, head) && regexp.MustCompile("^(Createfile|Overwritefile|Editfile)").MatchString(title) &&
			strings.HasPrefix(title, "Edit") == (kind == "Update:") && strings.Contains(tail, squeeze(path.Base(target)))
		if gap := numbers(on.body, strings.HasPrefix(title, "Create")); ok && gap != "" {
			return gap
		}
	case "Read:":
		ok = strings.HasPrefix(title, "Readfile") && body == "Read("+flat+")" && head == ""
	case "Fetch:":
		no = "No, and tell Claude what to do differently"
		_, asks, found := strings.Cut(body, "prompt:")
		ok = strings.HasPrefix(title, "Fetch") && strings.HasPrefix(body, "url:"+strings.TrimSuffix(flat, "/")) && found && asks != ""
	default:
		if server, tool, mcp := strings.Cut(strings.TrimSuffix(what, " (MCP)"), " - "); mcp {
			kind = "MCP"
			plain := func(s string) string {
				return strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(squeeze(s)))
			}
			ok = strings.HasPrefix(plain(head), plain(server)+"—"+plain(tool)) && (strings.Contains(plain(tail), "thistool:"+plain(server)+"—"+plain(tool)) || !strings.Contains(plain(tail), "thistool:"))
		} else {
			kind = what
			about, found := strings.CutPrefix(head, "Claudewantstosearchthewebfor:")
			ok = what == "Web Search" && found && body == `WebSearch("`+about+`")`
		}
		ok = ok && strings.HasPrefix(title, "Tooluse") && body != ""
	}
	if !ok {
		return fmt.Sprintf("the record says %q, and the screen %q, %q, %q, %q", what, title, head, body, tail)
	}
	if len(on.rows) != rows {
		return fmt.Sprintf("%d rows, and such a prompt has %d", len(on.rows), rows)
	}
	for _, a := range p.Answers {
		if a.Key == "1" || a.Key == fmt.Sprint(rows) {
			if a.Lasting || a.Rule != "" || a.Text != map[bool]string{true: "Yes", false: no}[a.Key == "1"] {
				return fmt.Sprintf("yes or no is %+v", a)
			}
			continue
		}
		rule := strings.TrimPrefix(strings.TrimPrefix(squeeze(a.Text), "Yes,"), "and")
		if kind == "MCP" || kind == "Web Search" {
			rule = strings.Replace(rule, "forthistool", "for"+strings.Join(strings.Fields(what), ""), 1)
		}
		if !a.Lasting || squeeze(a.Rule) != rule || !lasting[kind].MatchString(rule) || strings.Contains(rule, "…") {
			return fmt.Sprintf("the lasting answer has not its whole rule: %+v", a)
		}
		if _, where, ok := strings.Cut(rule, "commandsin"); ok && where != strings.Join(strings.Fields(s.Folder), "") {
			return fmt.Sprintf("the folder is not the session's: %+v", a)
		}
		if where, ok := strings.CutPrefix(rule, "alwaysallowaccessto"); ok && where != strings.Join(strings.Fields(s.Folder), "")+"fromthisproject" {
			return fmt.Sprintf("the folder is not the session's: %+v", a)
		}
	}
	return ""
}

var numbered = regexp.MustCompile(`^( *([0-9]+))(?: (.?)|$)`)

// numbers says whether the lines of a file or of a change to it are counted without a gap, where that can be told.
func numbers(body []string, whole bool) string {
	last, gutter := map[string]int{}, 0
	for i, l := range body {
		m := numbered.FindStringSubmatch(l)
		if i == 0 && m != nil {
			gutter = len(m[1])
		}
		if m == nil || len(m[1]) != gutter {
			if i == 0 {
				return "the first line of the file has no number"
			}
			continue // a long line goes on
		}
		var n int
		if _, err := fmt.Sscan(m[2], &n); err != nil {
			return "a line has a number that is none"
		}
		sign := cmp.Or(m[3], " ")
		if whole {
			sign = "" // no sign stands there, only the file
			if len(last) == 0 && n != 1 {
				return "the first line of the file is missing"
			}
		}
		if before, ok := last[sign]; ok && n != before+1 {
			return fmt.Sprintf("line %d of the file follows line %d", n, before)
		}
		if !whole {
			clear(last)
		}
		last[sign] = n
	}
	return ""
}

// differs compares an offer with what the same record leads to on the undamaged screen.
func differs(c capture, base []string, p core.Prompt) string {
	if n := len(p.Answers); n > 0 && p.Answers[n-1].Key == "4" && len(c.offer) == 3 && strings.HasPrefix(c.seen.Before[0].Msg, "approve Bash: ") {
		return "" // the whole end of a shell prompt with four rows: nothing on it tells that there were three
	}
	for _, a := range p.Answers {
		i := slices.IndexFunc(c.offer, func(s string) bool { return strings.HasPrefix(s, a.Key+" ") })
		if i < 0 || squeeze(c.offer[i][2:]) != squeeze(a.Text) && !(strings.HasSuffix(a.Text, "in this project") && meaning(c.offer[i][2:]) == meaning(a.Text)) {
			return fmt.Sprintf("the key %s is offered as %q, and stands for another answer in %q", a.Key, a.Text, c.offer)
		}
	}
	if p.Refusal != "" {
		return ""
	}
	_, _, want, _ := look(joined(base, c.seen.Above))
	_, _, got, _ := look(joined(strings.Split(texts(p.Seen.Lines), "\n"), p.Seen.Above))
	want, got = unplanned(want), unplanned(got)
	title := func(s onScreen) string {
		t, _, _ := strings.Cut(squeeze(s.title), "ctrl+x")
		t, _, _ = strings.Cut(t, "·")
		return t
	}
	same := title(got) == title(want)
	// What only the screen shows cannot be compared with anything, so damage to it stays unseen: what a command is said
	// to be for, the content of a file, what a page is asked, the arguments of a tool and what its server says about it.
	switch title(want) {
	case "Bashcommand":
		same = same && squeeze(got.body...) == squeeze(want.body...)
	case "Tooluse":
		same = same && squeeze(got.head...) == squeeze(want.head...)
	case "Fetch", "Createfile", "Overwritefile", "Editfile":
		same = same && squeeze(got.head...) == squeeze(want.head...) && squeeze(got.tail...) == squeeze(want.tail...)
	default:
		same = same && squeeze(got.body...) == squeeze(want.body...) && squeeze(got.tail...) == squeeze(want.tail...)
	}
	if !same {
		return fmt.Sprintf("the request is %+v, not %+v", got, want)
	}
	return ""
}
