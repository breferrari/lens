package claude

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/breferrari/lens/internal/core"
)

// This file reads one page of a dialog that asks several questions, as far as the captures show it. Nothing uses it
// yet: Lens refuses such a dialog. What is still to be captured is in docs/reading-a-question.md.

// page is what is on screen while such a dialog is open.
type page struct {
	part      core.Part // the whole prompt, with the line of titles
	questions []tab     // all of the dialog, in their order

	// open says which question is on screen, from 1. The record names the first one only, so any other is 0: not known.
	// Then the lines of picks are not told apart either.
	open  int
	ask   string
	many  bool // it takes several answers
	picks []pick
	own   string // the key of the row for the user's own words
}

// tab is a question in the line of titles.
type tab struct {
	title    string
	answered bool // it has a mark. One that takes several answers has it from the first tick on
}

// pick is one answer. No capture shows where a label ends and its description begins, so both are in lines.
type pick struct {
	key            string
	lines          []string
	cursor, ticked bool
}

const done = "✔"

// several reads a page, or says why it cannot. The message is that of the record.
func several(screen []core.Line, msg string) (page, string) {
	d, why := find(screen, true)
	if why != "" {
		return page{}, why
	}
	p := page{part: d.part}
	switch d.keys {
	case "↑/↓ to navigate · ←/→ to switch · space to toggle · " + last:
		p.many = true
	case "↑/↓ to navigate · ←/→ to switch · enter to select · " + last:
	default:
		return page{}, unreadable
	}
	if len(d.above) < 3 || d.above[1] != "" || plain(d.above[2:]) == "" || !d.numbered() {
		return page{}, unreadable
	}
	if p.questions = titles(d.above[0]); p.questions == nil {
		return page{}, unreadable
	}

	rows := slices.Clone(d.rows)
	end := len(rows) - 1
	if p.many { // "Next" stands below the last row and has no number
		n := len(rows[end].lines) - 1
		if n != 1 || rows[end].lines[n] != "Next" {
			return page{}, unreadable
		}
		rows[end].lines = rows[end].lines[:n]
	}
	for i, r := range rows {
		x := pick{key: r.key, cursor: r.cursor, lines: slices.Clone(r.lines)}
		if p.many {
			label, ok := strings.CutPrefix(x.lines[0], "[ ] ")
			if !ok {
				label, ok = strings.CutPrefix(x.lines[0], "["+done+"] ")
				x.ticked = ok
			}
			if x.lines[0] = label; !ok {
				return page{}, unreadable
			}
			rows[i].lines = x.lines
		}
		if i < end {
			p.picks = append(p.picks, x)
			continue
		}
		if text := rows[i].text(); x.ticked || x.cursor || text != "Type something else" && text != "Type something" {
			return page{}, unreadable
		}
		p.own = x.key
	}

	p.ask = request(d.above[2:])
	if _, first := match(msg, d.above[2:], rows[:end]); first {
		p.open = 1
	}
	return p, ""
}

// titles reads the first line, "  Ask  Pages ✔   Colour   Submit", or gives nil.
func titles(l string) (out []tab) {
	l, ok := strings.CutPrefix(l, "  Ask  ")
	l, whole := strings.CutSuffix(l, "   Submit")
	if !ok || !whole {
		return nil
	}
	for t := range strings.SplitSeq(l, "   ") {
		title, answered := strings.CutSuffix(t, " "+done)
		words := strings.Fields(title)
		if len(words) == 0 || strings.TrimSpace(title) != title {
			return nil
		}
		if r, n := utf8.DecodeRuneInString(words[len(words)-1]); n == len(words[len(words)-1]) && unicode.IsSymbol(r) {
			return nil // it may be another mark
		}
		out = append(out, tab{title, answered})
	}
	if len(out) < 2 || len(out) > 4 {
		return nil
	}
	return out
}
