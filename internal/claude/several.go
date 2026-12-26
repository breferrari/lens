package claude

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/breferrari/lens/internal/core"
)

// This file reads one page of a dialog that asks several questions, by the rules in docs/reading-a-question.md. The
// record names the first question only, so for the others the colours have to say which one is open, and what of it is a
// label. What no capture shows is refused: the page if its titles are certain, and otherwise the dialog.

const (
	severalTitles = "  Ask  "
	oneTitle      = "  Ask · "
	mark          = "✔"

	// The keys that a page names while a digit chooses and an arrow turns the page. A narrow pane names fewer.
	selects = "↑/↓ to navigate · ←/→ to switch · enter to select · " + last
	toggles = "↑/↓ to navigate · ←/→ to switch · space to toggle · " + last
	narrow  = "enter to select · " + last
	ticks   = "space to toggle · " + last // the same as toggles, in a narrow pane
	// The same on the last row of a question that is alone and takes several answers.
	confirms = "enter to confirm · " + last
)

// page reads it. What is certain of a page that is refused comes with the reason.
func (d dialog) page(seen core.Seen, msg string) (p core.Prompt, why string) {
	at := d.part.From + 1 // the line of the screen that the first of above is
	empty := slices.Index(d.above, "")
	if empty < 1 {
		return p, unreadable
	}
	steps, open, why := titles(seen.Lines[at : at+empty])
	if why != "" {
		return p, why
	}
	turns := d.keys == selects || d.keys == narrow || d.ticks()
	p = core.Prompt{Steps: steps, At: open, Part: d.part, Moves: turns && d.numbered() && (open > len(steps) || !d.rows[len(d.rows)-1].cursor)}
	text, rows := d.above[empty+1:], seen.Lines[at+len(d.above):]
	if p.Last() {
		why = d.review(&p, text, seen.Lines[at+empty+1:], rows)
		return p, why
	}
	if why = d.one(&p, seen, text, rows); why != "" {
		if why == typed && d.ticks() || why == onFreeText || why == onNext { // an arrow would move in the text there
			p.Moves = false
		}
		if why == onFreeText {
			if _, first := match(msg, text, d.rows[:len(d.rows)-1]); first != (p.At == 1) {
				return core.Prompt{}, whichOpen
			}
		}
		return p, why
	}
	switch same, first := match(msg, text, stripped(p)); {
	case first != (p.At == 1):
		return core.Prompt{}, whichOpen
	case first && !slices.EqualFunc(same, p.Answers, func(a, b core.Answer) bool { return a.Text == b.Text && a.More == b.More }):
		return core.Prompt{}, mismatch
	}
	return p, ""
}

// ticks says whether a digit ticks an answer here, so that the page takes several.
func (d dialog) ticks() bool { return d.keys == toggles || d.keys == ticks }

// alone reads one question that is alone and takes several answers. For Lens it is a dialog with one question: its last
// row is "Submit", and the cursor on that is the page that submits. A way back from there was not captured.
func (d dialog) alone(seen core.Seen, msg string) (p core.Prompt, why string) {
	part, on := d.part, len(d.above)-1
	submits := strings.HasSuffix(d.keys, confirms) && len(d.rows) == 0 && d.above[on] == "  "+sign+"    Submit"
	if submits { // the rows stand above it, and are read as if the cursor were on the first
		seen.Lines = slices.Clone(seen.Lines)
		seen.Lines[part.From+1+on].Text = "       Submit"
		if d, why = find(seen.Lines, true); why != "" || len(d.rows) == 0 || d.rows[0].cursor {
			return core.Prompt{}, unreadable
		}
		d.rows[0].cursor = true
	} else if !strings.HasSuffix(d.keys, ticks) {
		return core.Prompt{}, pickMany
	}
	title := strings.TrimSpace(strings.TrimPrefix(d.above[0], oneTitle))
	if title == "" || !d.numbered() {
		return core.Prompt{}, pickMany
	}
	d.keys = ticks
	answered := slices.ContainsFunc(d.rows, func(r row) bool { return strings.HasPrefix(r.lines[0], "["+mark+"] ") })
	p = core.Prompt{Steps: []core.Step{{Title: title, Answered: answered}}, At: 1, Part: part, Moves: !d.rows[len(d.rows)-1].cursor}
	if why = d.one(&p, seen, d.above[2:], seen.Lines[part.From+1+len(d.above):]); why != "" {
		return core.Prompt{}, why
	}
	if same, ok := match(msg, d.above[2:], stripped(p)); !ok || !slices.EqualFunc(same, p.Answers, func(a, b core.Answer) bool { return a.Text == b.Text && a.More == b.More }) {
		return core.Prompt{}, mismatch
	}
	if !submits {
		return p, ""
	}
	var given []string
	for _, a := range p.Answers {
		if a.Given {
			given = append(given, a.Text)
		}
	}
	p = core.Prompt{Steps: p.Steps, At: 2, Part: part, Review: []string{strings.Join(given, ", ")}}
	if len(given) == 0 {
		return p, notAll
	}
	p.Answers = []core.Answer{{Key: core.Enter, Text: "Submit"}}
	return p, ""
}

// stripped is the answers as rows without their marks, to compare them with the record.
func stripped(p core.Prompt) (out []row) {
	for _, a := range p.Answers {
		r := row{key: a.Key, lines: []string{a.Text}}
		if a.More != "" {
			r.lines = append(r.lines, a.More)
		}
		out = append(out, r)
	}
	return out
}

// titles reads the lines above the question: "Ask", a title for each question, and "Submit". A narrow pane breaks them
// between two titles. The open one is bold and inverse, together with a space on both sides.
func titles(lines []core.Line) (steps []core.Step, open int, why string) {
	var opened, inverse, n int
	for i, l := range lines {
		c := cells(l.Raw)
		if text(c) != strings.TrimRight(l.Text, " ") {
			return nil, 0, unreadable
		}
		at := len(severalTitles)
		if i > 0 {
			at = 3
		}
		for k, x := range c {
			if x.inverse {
				inverse++
			}
			if i > 0 && k < at && x.r != ' ' {
				return nil, 0, unreadable
			}
		}
		if len(c) <= at || c[at].r == ' ' {
			return nil, 0, unreadable
		}
		for t := range strings.SplitSeq(text(c[at:]), "   ") {
			from, to := at, at+len([]rune(t))
			at = to + 3
			title, answered := strings.CutSuffix(t, " "+mark)
			words := strings.Fields(title)
			if len(words) == 0 || strings.TrimSpace(title) != title || cut(title) {
				return nil, 0, unreadable
			}
			if r := []rune(words[len(words)-1]); len(r) == 1 && unicode.IsSymbol(r[0]) {
				return nil, 0, unreadable // it may be another mark
			}
			steps = append(steps, core.Step{Title: title, Answered: answered})
			whole := true
			for k := from - 1; k <= to; k++ {
				whole = whole && k < len(c) && c[k].inverse && c[k].bold
			}
			if whole {
				open, opened, n = len(steps), opened+1, to-from+2
			}
		}
	}
	end := len(steps) - 1
	switch {
	case end < 2 || end > 4 || steps[end] != core.Step{Title: "Submit"}:
		return nil, 0, unreadable
	case opened != 1 || inverse != n:
		return nil, 0, whichOpen
	}
	return steps[:end], open, ""
}

// one reads the page of a question. The rows of the screen begin with its first answer.
func (d dialog) one(p *core.Prompt, seen core.Seen, asks []string, rows []core.Line) string {
	if strings.HasSuffix(strings.Join(d.above, "\n"), "\n  "+sign+"    Next") {
		return onNext
	}
	n := len(d.rows) - 1
	many, answered := d.ticks(), p.Steps[p.At-1].Answered
	if n < 1 || !slices.ContainsFunc(asks, func(l string) bool { return l != "" }) {
		return unreadable
	}
	if !p.Moves {
		empty := d.numbered() && !answered && d.rows[n].cursor && submits.MatchString(d.keys)
		if empty {
			if p.Blank = d.blank(seen); p.Blank.Ready {
				return onFreeText
			}
		}
		if d.rows[n].cursor {
			return typed
		}
		if strings.Contains(d.keys, "space to toggle") { // with other keys than the captures have
			return pickMany
		}
		return unreadable
	}
	given := 0
	for i, r := range d.rows {
		from := len("  > 1. ")
		var ticked bool
		if many {
			ticked = strings.HasPrefix(r.lines[0], "["+mark+"] ")
			if !ticked && !strings.HasPrefix(r.lines[0], "[ ] ") {
				return unreadable
			}
			from += len("[ ] ")
		}
		lines := rows[:len(r.lines)]
		rows = rows[len(r.lines):]
		if i == n && many { // "Next" stands below the last row and has no number
			if len(lines) != 2 || !slices.Contains([]string{"Next", "Submit"}, strings.TrimSpace(lines[1].Text)) {
				return unreadable
			}
			lines = lines[:1]
		}
		label, more, chosen, ok := labelled(lines, from)
		switch {
		case !ok:
			return unreadable
		case i < n:
			if label == "" || chosen && many {
				return unreadable
			}
			if chosen || ticked {
				given++
			}
			p.Answers = append(p.Answers, core.Answer{Key: r.key, Text: label, More: more, Given: chosen || ticked})
		case label == "" && (more == "Type something else" || more == "Type something") && !ticked:
			p.ByHand = append(p.ByHand, more)
		case ticked: // what is typed now goes into the row
			return typed
		case label == "": // such as "Chat about this"
			return unreadable
		case chosen && more == "" && !many:
			given++
			p.Own, p.ByHand = label, append(p.ByHand, label)
		default:
			return typed
		}
	}
	if answered != (given > 0) || given > 1 && !many {
		return unreadable
	}
	p.Many, p.Request = many, request(asks)
	if !many && !answered {
		p.Blank = d.blank(seen)
	}
	return ""
}

// labelled reads what stands in a row from a column on: a label, and below it a description, which looks like the number
// of the row. The answer that was chosen before has a mark behind its label, in a look of its own.
func labelled(lines []core.Line, from int) (label, more string, chosen, ok bool) {
	var labels, mores []string
	var number style
	for i, l := range lines {
		c := cells(l.Raw)
		if t := text(c); t != strings.TrimRight(l.Text, " ") || len([]rune(t)) <= from {
			return "", "", false, false
		}
		if i == 0 {
			number = c[len("  > ")].style
		} else if strings.TrimSpace(text(c[:from])) != "" {
			return "", "", false, false
		}
		c = c[from:]
		is, seen := style{}, false
		said := strings.TrimSpace(text(c))
		if t, marked := strings.CutSuffix(said, " "+mark); marked && c[len([]rune(text(c)))-1].style != number {
			if chosen {
				return "", "", false, false
			}
			said, chosen, c = t, true, c[:len([]rune(text(c)))-1]
		} else if chosen && len(mores) == 0 { // the mark is at the end of the label
			marked = c[firstOf(c)].style != number
			if marked {
				return "", "", false, false
			}
		}
		for _, x := range c {
			if x.r == ' ' {
				continue
			}
			if seen && x.style != is {
				return "", "", false, false
			}
			is, seen = x.style, true
		}
		switch {
		case is == number:
			mores = append(mores, said)
		case len(mores) > 0:
			return "", "", false, false
		default:
			labels = append(labels, said)
		}
	}
	return strings.Join(labels, " "), strings.Join(mores, " "), chosen, true
}

func firstOf(c []cell) int {
	return max(0, slices.IndexFunc(c, func(x cell) bool { return x.r != ' ' }))
}

// review reads the last page: each question with its answer, and the two rows. Whether a question has an answer is said
// twice, by its title and here, and both have to agree.
func (d dialog) review(p *core.Prompt, asks []string, lines, rows []core.Line) string {
	for len(asks) > 0 && asks[len(asks)-1] == "" {
		asks = asks[:len(asks)-1]
	}
	switch {
	case !p.Moves || d.ticks() || len(d.rows) != 2 || !d.rows[0].cursor || d.rows[0].text() != "Submit answers" || d.rows[1].text() != "Cancel":
		return unreadable
	}
	none := cells(rows[0].Raw)[len("  > ")].style // as faint as the number of a row
	var all, notes []string
	for _, s := range p.Steps {
		if len(asks) == 0 {
			return unreadable
		}
		c, name := cells(lines[0].Raw), "  "+s.Title+":  "
		n := len([]rune(name))
		if text(c) != asks[0] || !strings.HasPrefix(asks[0], name) || !c[2].bold || c[len(c)-1].bold {
			return unreadable
		}
		said := strings.TrimSpace(text(c[n:]))
		at := n + firstOf(c[n:])
		more := 1 // a title begins in the third column, and what goes on below it further right
		for more < len(asks) && strings.HasPrefix(asks[more], "   ") {
			more++
		}
		note := ""
		if more > 1 {
			next := cells(lines[1].Raw)
			if word, _, _ := strings.Cut(text(next[firstOf(next):]), " "); firstOf(next) == at && word == noted {
				var whole bool
				if note, whole = d.note(c, asks[1:more], lines[1:more], at); !whole {
					return aNote
				}
			} else if more > 2 || text(next) != asks[1] || !d.goesOn(c, next, at) {
				return longAnswer
			} else {
				said += " " + text(next[at:])
			}
		}
		asks, lines = asks[more:], lines[more:]
		switch empty := said == "Not answered" && c[at].style == none; {
		case said == "" || empty == s.Answered:
			return unreadable
		case cut(said):
			return longAnswer
		case empty:
			said = ""
		}
		all, notes = append(all, said), append(notes, note)
	}
	if len(asks) > 0 {
		return unreadable
	}
	p.Review, p.Notes = all, notes
	if len(p.Unanswered()) > 0 {
		return notAll
	}
	p.Answers = []core.Answer{{Key: d.rows[0].key, Text: d.rows[0].text()}}
	return ""
}

// goesOn says whether an answer that begins in a column goes on in the row below, with a space between the two. The
// program leaves two columns free at the right edge and breaks between two words. If it had room for the next word, the
// row is something else, and if no column is left, one long word may be cut in two.
func (d dialog) goesOn(c, next []cell, at int) bool {
	row, below := text(c), text(next)
	if firstOf(next) != at || next[at].style != c[at].style || next[len(next)-1].bold || strings.ContainsFunc(row+below, maybeWide) {
		return false
	}
	word, _, _ := strings.Cut(below[at:], " ")
	room := d.width - 2 - columns(row)
	return word != noted && room > 0 && room < 1+columns(word)
}

// noted is what stands before own words that were replaced by a listed answer.
const noted = "Note:"

// note reads the rows below an answer that begin with that. The program sends them with the answer, so it says false if it
// is not certain that this is all of them, or if the answer had no room for the first word: then it may go on there.
func (d dialog) note(answer []cell, asks []string, lines []core.Line, at int) (said string, whole bool) {
	row := cells(lines[0].Raw)
	if len(lines) > 2 || text(row) != asks[0] || row[at].style != answer[at].style || row[len(row)-1].bold ||
		strings.ContainsFunc(text(answer)+text(row), maybeWide) || d.width-2-columns(text(answer)) < 1+columns(noted) {
		return "", false
	}
	said = strings.TrimSpace(strings.TrimPrefix(text(row[at:]), noted))
	if said != "" && len(lines) == 2 {
		next := cells(lines[1].Raw)
		if text(next) != asks[1] || !d.goesOn(row, next, at) {
			return "", false
		}
		said += " " + text(next[at:])
	}
	return said, said != "" && !cut(said)
}

// maybeWide says whether a sign may take two columns. The terminal decides that, so more are named here than do.
func maybeWide(r rune) bool { return r >= 0x1100 && (r < 0x2000 || r >= 0x231a) }

// ends finds what the screen says about dialogs that are over, in their order.
func ends(seen core.Seen) (out []bool) {
	for _, l := range seen.Lines {
		switch strings.TrimSpace(l.Text) {
		case "⏺ Answered Claude's questions:":
			out = append(out, true)
		case "⏺ Declined to answer Claude's questions:":
			out = append(out, false)
		}
	}
	return out
}

// cell is one letter of a line with its look.
type cell struct {
	r rune
	style
}

type style struct {
	colour               string
	bold, faint, inverse bool
}

func text(c []cell) string {
	var b strings.Builder
	for _, x := range c {
		b.WriteRune(x.r)
	}
	return strings.TrimRight(b.String(), " ")
}

var codes = regexp.MustCompile(`\x1b\[([0-9;:]*)([A-Za-z])`)

// cells reads a line as the terminal gave it. Cells that the program left empty are spaces without a look.
func cells(raw string) (out []cell) {
	var st style
	at := 0
	put := func(s string) {
		for _, r := range s {
			out = append(out, cell{r, st})
		}
	}
	for _, m := range codes.FindAllStringSubmatchIndex(raw, -1) {
		put(raw[at:m[0]])
		at = m[1]
		switch args := raw[m[2]:m[3]]; raw[m[4]:m[5]] {
		case "C":
			for range max(1, min(number(args), 1000)) {
				out = append(out, cell{r: ' '})
			}
		case "m":
			st = st.after(args)
		}
	}
	put(raw[at:])
	return out
}

func number(s string) (n int) {
	for _, r := range s {
		if r < '0' || r > '9' || n > 1000 {
			return n
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func (s style) after(args string) style {
	list := strings.Split(args, ";")
	for i := 0; i < len(list); i++ {
		switch x := list[i]; x {
		case "", "0":
			s = style{}
		case "1":
			s.bold = true
		case "2":
			s.faint = true
		case "7":
			s.inverse = true
		case "22":
			s.bold, s.faint = false, false
		case "27":
			s.inverse = false
		case "39":
			s.colour = ""
		case "38", "48", "58":
			n := 2
			if i+1 < len(list) && list[i+1] == "2" {
				n = 4
			}
			end := min(i+n+1, len(list))
			if x == "38" {
				s.colour = strings.Join(list[i:end], ";")
			}
			i = end - 1
		default:
			if len(x) == 2 && (x[0] == '3' || x[0] == '9') {
				s.colour = x
			}
		}
	}
	return s
}
