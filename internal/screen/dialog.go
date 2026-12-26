package screen

import (
	"fmt"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// This file draws what only a dialog has that asks several questions: where it stands, the way to the question beside the
// one that is open, and its last page.

const submit = "Submit" // the title that Claude Code gives the last page

func titleOf(p core.Prompt, at int) string {
	if at > len(p.Steps) {
		return submit
	}
	return oneLine(p.Steps[at-1].Title)
}

// stages draws the titles below the head, or only says how many rows they take with the gap below them. They are no
// buttons: a title is too small for a finger.
func (f *Frame) stages(p core.Prompt, y int, draw bool) int {
	if p.At == 0 {
		return 0
	}
	from, x := y, 2
	for at := 1; at <= len(p.Steps)+1; at++ {
		mark, look := "○ ", soft
		done := at <= len(p.Steps) && p.Steps[at-1].Answered
		if done {
			mark, look = "✓ ", Style{FG: good}
		}
		if at == p.At {
			look = Style{FG: calm, Bold: true}
			if !done {
				mark = "● "
			}
		}
		text := clip(mark+titleOf(p, at), f.W-4)
		if x > 2 && x+Width(text) > f.W-2 {
			x, y = 2, y+1
		}
		if draw {
			f.put(x, y, text, look)
		}
		x += Width(text) + 2
	}
	if barHeight(f.H) > 1 {
		y++
	}
	return y + 1 - from
}

// besides gives the ways to the questions next to the one that is open, and to the pane.
func besides(p core.Prompt, s core.Session, way []option) []option {
	var out []option
	turn := func(name string, to core.Press) {
		out = append(out, option{title: name, short: true, do: Action{Kind: Choose, Session: s.ID, Prompt: p.Page(), Answer: string(to)}})
	}
	if p.Moves && p.At > 1 {
		turn("‹ "+titleOf(p, p.At-1), core.Left)
	}
	if p.Moves && !p.Last() {
		turn(titleOf(p, p.At+1)+" ›", core.Right)
	}
	if out = append(out, way...); len(out) == 0 {
		return nil
	}
	return []option{{short: true, row: out}}
}

// chooseIt is what the button says that sends an answer, where the answer itself has no room.
const chooseIt = "Choose it"

// step says what the button does that confirms a choice in such a dialog.
func step(p core.Prompt, chosen string) string {
	to := 0
	switch core.Press(chosen) {
	case core.Left:
		to = p.At - 1
	case core.Right:
		to = p.At + 1
	}
	switch {
	case p.At == 0:
		return chooseIt
	case to > len(p.Steps):
		return "Open the last step"
	case to > 0 && p.Steps[to-1].Answered:
		return "Open " + titleOf(p, to) + " again"
	case to > 0:
		return "Open " + titleOf(p, to)
	case p.Last() && len(p.Steps) == 1:
		return "Submit this answer"
	case p.Last():
		return fmt.Sprintf("Submit %d answers", len(p.Steps))
	case !p.Many:
		return chooseIt
	}
	var on, off []string
	for key := range strings.FieldsSeq(chosen) {
		for _, a := range p.Answers {
			switch {
			case a.Key != key:
			case a.Given:
				off = append(off, oneLine(a.Text))
			default:
				on = append(on, oneLine(a.Text))
			}
		}
	}
	var said []string
	if len(on) > 0 {
		said = append(said, "tick "+and(on))
	}
	if len(off) > 0 {
		said = append(said, "untick "+and(off))
	}
	text := strings.Join(said, ", ")
	return strings.ToUpper(text[:min(1, len(text))]) + text[min(1, len(text)):]
}

func and(list []string) string {
	if len(list) < 2 {
		return strings.Join(list, "")
	}
	return strings.Join(list[:len(list)-1], ", ") + " and " + list[len(list)-1]
}

// review is the text of the last page. The view says for each answer and each note what the user has to know about it, if
// anything.
func review(p core.Prompt, s core.Session, v View) (ps []core.Paragraph) {
	add := func(text string, look core.Style, indent string) {
		for _, x := range plain(text) {
			x.Spans[0].Text, x.Spans[0].Style = indent+x.Spans[0].Text, look
			x.Indent = len(indent)
			ps = append(ps, x)
		}
	}
	says := func(all []string, i int) {
		if i < len(all) && all[i] != "" {
			add(all[i], core.Style{Bold: true}, "  ")
		}
	}
	add("These answers go to "+s.Name+":", core.Style{Bold: true}, "")
	for i, said := range p.Review {
		add("", core.Style{}, "")
		add(titleOf(p, i+1), core.Style{Dim: true}, "")
		if said == "" {
			add("no answer yet", core.Style{Dim: true}, "  ")
			continue
		}
		add(said, core.Style{}, "  ")
		says(v.Elsewhere, i)
		if i < len(p.Notes) && p.Notes[i] != "" { // the session gets this too
			add("Note: "+p.Notes[i], core.Style{}, "  ")
			says(v.OtherNotes, i)
		}
	}
	if none := p.Unanswered(); len(none) > 0 {
		add("\nIt can be submitted once "+and(none)+with(none), core.Style{}, "")
	}
	return ps
}

func with(list []string) string {
	if len(list) == 1 {
		return " has an answer."
	}
	return " have an answer."
}

// rowsOf puts small buttons beside each other, as many in a row as their whole names allow.
func (f *Frame) rowsOf(list []option) (rows [][]option) {
	for len(list) > 0 {
		n := len(list)
		for n > 1 && !f.whole(list[:n]) {
			n--
		}
		rows, list = append(rows, list[:n]), list[n:]
	}
	return rows
}

func (f *Frame) whole(list []option) bool {
	at := f.columns(list)
	for i, o := range list {
		if Width(o.title)+2 > at[i].w || at[i].x+at[i].w > f.W-1 {
			return false
		}
	}
	return true
}

// several draws such rows into the place of one button.
func (f *Frame) several(y, h int, list []option, chosen string) {
	rows := f.rowsOf(list)
	h /= len(rows)
	for i, r := range rows {
		for k, at := range f.columns(r) {
			f.small(at, y+i*h, h, r[k], chosen)
		}
	}
}
