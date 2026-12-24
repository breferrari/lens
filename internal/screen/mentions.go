package screen

import (
	"fmt"

	"github.com/breferrari/lens/internal/core"
)

// AllMentions shows also what did not fit into the rows for what other panes mention.
const AllMentions ActionKind = "show all that is mentioned"

const fewMentions = 6 // on a pane so small that each takes a row

// chip is a small button. Several of them share a row.
type chip struct {
	text string
	do   Action
}

func (c chip) width(w int) int { return min(w-3, max(12, Width(oneLine(c.text))+4)) }

func moreMentions(n int) chip { return chip{fmt.Sprintf("%d more", n), Action{Kind: AllMentions}} }

func opens(m core.Mention) chip { return chip{m.Text, Action{Kind: OpenRef, Ref: m.Ref}} }

// chipLines puts what is mentioned into lines. If they are too many, the last button says how many are left.
func chipLines(v View, w, most int) (lines [][]chip) {
	list := v.Picture.Mentions.Value
	x := w
	for _, m := range list {
		c := opens(m)
		if x+c.width(w) >= w {
			lines, x = append(lines, nil), 1
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], c)
		x += c.width(w) + 1
	}
	if v.AllMentions || len(lines) <= most {
		return lines
	}
	lines = lines[:most]
	shown := 0
	for _, l := range lines {
		shown += len(l)
	}
	last := lines[most-1]
	for {
		more := moreMentions(len(list) - shown)
		x = 1
		for _, c := range last {
			x += c.width(w) + 1
		}
		if len(last) == 0 || x+more.width(w) < w {
			lines[most-1] = append(last, more)
			return lines
		}
		last, shown = last[:len(last)-1], shown-1
	}
}

func mentionFailures(p core.Picture) []string {
	if p.Mentions.Err == nil {
		return nil
	}
	return []string{"Not all read" + since(p.Mentions.At) + ": " + p.Mentions.Err.Error()}
}

// mentionRows lists what the other panes mention. As in the prototype the place for it has one height, so what is below
// does not move with every new name.
func mentionRows(v View, w, h int) []row {
	p := v.Picture
	rows := []row{heading("MENTIONED IN YOUR OTHER PANES")}
	for _, text := range mentionFailures(p) {
		rows = append(rows, note(text, w, bad))
	}
	most := 1
	if h >= 36 && w < 120 {
		most = 2
	}
	lines := chipLines(v, w, most)
	draw := func(f *Frame, y int, chips []chip) {
		x := 1
		for _, c := range chips {
			f.block(x, y, c.width(w), 3, tileBG, []line{{c.text, Style{Bold: true, FG: Color{Kind: Palette, R: 6}}}}, true)
			f.Taps = append(f.Taps, Tap{X: x, Y: y, W: c.width(w), H: 3, Do: c.do})
			x += c.width(w) + 1
		}
	}
	if len(lines) > most { // all of them, and each line can be scrolled to
		for _, l := range lines {
			rows = append(rows, row{4, false, func(f *Frame, y int) { draw(f, y, l) }})
		}
		return rows
	}
	return append(rows, row{most * 4, false, func(f *Frame, y int) {
		for i, l := range lines {
			draw(f, y+i*4, l)
		}
		switch {
		case len(lines) > 0 || p.Mentions.Err != nil:
		case p.Mentions.Known():
			f.put(2, y+1, clip("Nothing recognisable in the other panes yet.", w-4), dim)
		default:
			f.put(2, y+1, clip("Not looked yet.", w-4), dim)
		}
	}})
}

// smallMentions is the same with one row for each.
func smallMentions(v View) (out []chip) {
	list := v.Picture.Mentions.Value
	for i, m := range list {
		if i == fewMentions && !v.AllMentions {
			return append(out, moreMentions(len(list)-i))
		}
		out = append(out, opens(m))
	}
	return out
}
