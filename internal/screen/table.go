package screen

import (
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// slot is a piece of a text at a column, in a row of a table.
type slot struct {
	x        int
	p        core.Paragraph
	from, to int
}

// grid draws a table in so many columns: the head in bold above a rule, and an edge between the columns. It has no edge
// around it: that is what a card looks like, and a phone needs the columns. If a cell takes more than one row, rules keep
// the rows of the table apart.
//
// The table of the library is not used. It cuts a long name in the head instead of breaking it, counts columns in its own
// way and not in that of Rex, and gives a string, in which a name in a cell could not be tapped.
func (f *Frame) grid(t core.Table, w int) (out [][]slot) {
	list := t.Rows
	if t.Head != nil {
		list = append([][][]core.Span{t.Head}, list...)
	}
	n := len(t.Columns)
	widths, words, whole := make([]int, n), make([]int, n), make([]int, n) // the least there is room for, the longest word, and all of it
	for i := range n {
		widths[i] = 1
		for _, r := range list {
			text := joined(core.Paragraph{Spans: r[i]})
			whole[i] = max(whole[i], Width(text))
			for word := range strings.FieldsSeq(text) {
				words[i] = max(words[i], Width(word))
			}
		}
		widths[i] = max(1, min(2, whole[i])) // a character can be two wide
	}
	edge, rule := " │ ", "─┼─"
	room := w - sum(widths)
	if (n-1)*Width(edge) > room {
		edge, rule = "│", "┼"
	}
	if room -= (n - 1) * Width(edge); room < 0 {
		return loose(list, w)
	}
	for i := range words {
		words[i] = min(words[i], w/2) // or one long name would take the place of all others
	}
	room = widen(widths, words, room)
	widen(widths, whole, room)

	look := Style{FG: rules}
	if barHeight(f.H) == 1 {
		look = dim
	}
	drawn := func(text string) core.Paragraph { return core.Paragraph{Spans: []core.Span{{Text: text, Style: look}}} }
	var lines []string
	for _, c := range widths {
		lines = append(lines, strings.Repeat("─", c))
	}
	across := strings.Join(lines, rule)
	under := []slot{{p: drawn(across), to: len(across)}}

	var rows [][][]slot
	for _, r := range list {
		var row [][]slot
		x := 0
		for i, c := range widths {
			p := core.Paragraph{Spans: r[i]}
			text := joined(p)
			for y, b := range breaks(text, c) {
				if y == len(row) {
					row = append(row, nil)
				}
				at, free := x, c-Width(text[b[0]:b[1]])
				switch t.Columns[i] {
				case core.AlignMiddle:
					at += free / 2
				case core.AlignRight:
					at += free
				}
				row[y] = append(row[y], slot{at, p, b[0], b[1]})
			}
			x += c + Width(edge)
		}
		x = 0
		for _, c := range widths[:n-1] {
			for y := range row {
				row[y] = append(row[y], slot{x + c, drawn(edge), 0, len(edge)})
			}
			x += c + Width(edge)
		}
		rows = append(rows, row)
	}
	apart := slices.ContainsFunc(rows, func(r [][]slot) bool { return len(r) > 1 })
	for i, r := range rows {
		if i > 0 && (apart || i == 1 && t.Head != nil) {
			out = append(out, under)
		}
		out = append(out, r...)
	}
	if len(rows) == 1 && t.Head != nil {
		out = append(out, under)
	}
	return out
}

// widen shares out room, always to the narrowest column that needs more, and gives what is left.
func widen(widths, need []int, room int) int {
	for ; room > 0; room-- {
		at := -1
		for i, w := range widths {
			if w < need[i] && (at < 0 || w < widths[at]) {
				at = i
			}
		}
		if at < 0 {
			break
		}
		widths[at]++
	}
	return room
}

// loose is a table with more columns than there is room for: each row of it as a line of text.
func loose(list [][][]core.Span, w int) (out [][]slot) {
	for _, r := range list {
		var p core.Paragraph
		for i, c := range r {
			if i > 0 {
				p.Spans = append(p.Spans, core.Span{Text: " │ "})
			}
			p.Spans = append(p.Spans, c...)
		}
		for _, b := range breaks(joined(p), w) {
			out = append(out, []slot{{0, p, b[0], b[1]}})
		}
	}
	return out
}

func sum(list []int) (n int) {
	for _, x := range list {
		n += x
	}
	return n
}
