package screen

import (
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// The actions of a document and of what was opened before.
const (
	OpenRef     ActionKind = "open what is named"
	OpenEarlier ActionKind = "open again"
)

const (
	bodyTop = 3   // rows of the title, the line below it, and the rule
	reading = 110 // columns: a longer line is hard to follow
	entry   = 4   // rows of an entry in a list, with the gap below it
	near    = 4   // columns that a tap may be beside a name; a row counts for two
)

// titled is the rows at the top of a page: the title, and the place beside it if both fit on one row. Nothing is cut
// while there is room for it on the page.
func (f *Frame) titled(title, sub string) (titles, subs []string, beside bool) {
	title, sub = oneLine(title), oneLine(sub)
	if Width(title)+2+Width(sub) <= f.W-4 {
		return []string{title}, []string{sub}, true
	}
	most := min(6, f.H/4) // the page needs the rest
	titles = wrap(title, f.W-4)
	if sub != "" {
		subs = wrap(sub, f.W-4)
	}
	cut := func(rows []string, n int) []string {
		if len(rows) > n {
			rows = append(rows[:n-1:n-1], clip(strings.Join(rows[n-1:], " "), f.W-4))
		}
		return rows
	}
	titles = cut(titles, max(1, most-min(len(subs), most/2)))
	return titles, cut(subs, max(1, most-len(titles))), false
}

// under is the first row below such a title, its rule and a row of air.
func under(titles, subs []string, beside bool) int {
	if beside {
		return bodyTop
	}
	return len(titles) + len(subs) + 2
}

// head draws what every page has at the top.
func (f *Frame) head(title, sub, failed string) {
	if barHeight(f.H) > 1 {
		look := soft
		if failed != "" {
			sub, look = failed, Style{FG: bad}
		}
		titles, subs, beside := f.titled(title, sub)
		x, y := 2, 0
		for ; y < len(titles); y++ {
			x = f.put(2, y, titles[y], strong)
		}
		if beside {
			x, y = x+2, 0
		} else {
			x = 2
		}
		for i, l := range subs {
			f.put(x, y+i, l, look)
		}
		f.top = under(titles, subs, beside)
		f.put(1, f.top-2, strings.Repeat("─", max(0, f.W-2)), Style{FG: rules})
		return
	}
	f.put(1, 0, clip(title, f.W-2), Style{Bold: true})
	look := dim
	if failed != "" {
		sub, look = failed, Style{FG: bad}
	}
	f.put(1, 1, clip(sub, f.W-2), look)
	f.put(0, 2, strings.Repeat("─", f.W), dim)
}

// line is how wide a text may be, with the same margin on both sides.
func (f *Frame) line() int {
	if barHeight(f.H) > 1 {
		return f.W - 4
	}
	return f.W - 3
}

// room is how many rows a page has for what is in it.
func (f *Frame) room() int { return max(0, f.floor()-f.top-1-f.taken) }

func (f *Frame) document(v View) {
	d := v.Doc
	if f.papered(v) {
		f.paper(v)
		return
	}
	if f.briefed(v) {
		f.brief(v)
		return
	}
	f.head(d.Title, about(v), v.Failed)
	if d.Pull != nil && v.Failed == "" && barHeight(f.H) > 1 { // where it stands has the colour that it has on Home
		for y := range f.top - 2 {
			for x := range max(0, f.W-Width(d.Pull.State)) {
				if at := f.Rows[y][x:]; at[0].FG == quiet && said1(at, d.Pull.State) {
					f.put(x, y, d.Pull.State, tone(d.Pull.Stage))
					break
				}
			}
		}
	}
	switch {
	case d.Task != nil:
		f.choices(d.Text, v.Scroll, ways(v), "")
		return
	case d.Board != nil:
		f.board(v)
		return
	case d.Gallery:
		f.gallery(v)
		return
	case d.Image != nil:
		f.place(v, d.Image, 1, f.top, f.W-2, f.room())
		return
	case len(d.Items) > 0:
		f.list(d.Items, v.Scroll)
		return
	}
	if d.Pull != nil {
		if list := f.asks(v); len(list) > 0 {
			chosen := v.Chosen
			if v.Which != nil {
				chosen = "" // all of them would say it, so the session is what is marked
			}
			f.choices(d.Text, v.Scroll, list, chosen)
			return
		}
	}
	start := -1
	if v.Fresh {
		start = d.Start
	}
	f.text(d.Text, d.Mark, start, v.Scroll)
}

// said1 says whether a row begins with a text.
func said1(row []Cell, text string) bool {
	for _, c := range row {
		rest, ok := strings.CutPrefix(text, c.Text)
		if !ok || text == "" {
			break
		}
		text = rest
	}
	return text == ""
}

// list draws the entries that fit whole.
func (f *Frame) list(items []core.Item, scroll int) {
	if barHeight(f.H) > 1 {
		f.card(items, scroll)
		return
	}
	fit := max(1, (f.room()+1)/entry)
	first := f.steps(scroll, len(items), fit, entry)
	for i, it := range items[first:min(first+fit, len(items))] {
		y := f.top + i*entry
		if y+entry-1 > f.floor()+1 {
			return
		}
		lines := []line{{it.Title, Style{Bold: true}}}
		if it.Sub != "" {
			lines = append(lines, line{it.Sub, dim})
		}
		f.tile(1, y, f.W-2, entry-1, tileBG, lines, Action{Kind: OpenRef, Ref: it.Open})
	}
}

// card draws the entries in one card. Each has one row, or its name, all that is said about it and a gap, if one of them
// needs that.
func (f *Frame) card(items []core.Item, scroll int) {
	w, room := f.W-6, f.room()-2
	subs, each := make([][]string, len(items)), make([]int, len(items))
	one := !slices.ContainsFunc(items, func(it core.Item) bool {
		return it.Sub != "" && Width(oneLine(it.Title))+2+Width(oneLine(it.Sub)) > w
	})
	high, gap := 1, 0
	for i, it := range items {
		if each[i] = 1; !one {
			subs[i], gap = wrap(oneLine(it.Sub), w), 1
			subs[i] = subs[i][:min(len(subs[i]), max(1, room-1))]
			each[i] = 2 + len(subs[i])
		}
		high = max(high, each[i])
	}
	fit, rows := 0, -gap // as many as the end of the list has room for
	for i := len(items) - 1; i >= 0 && rows+each[i] <= room; i-- {
		rows, fit = rows+each[i], fit+1
	}
	if fit == 0 {
		return
	}
	first := f.steps(scroll, len(items), fit, high)
	f.Page = min(f.Page, max(1, (room+gap)/high)*high) // no entry is passed over
	last, tall := first, -gap
	for ; last < len(items) && tall+each[last] <= room; last++ {
		tall += each[last]
	}
	end := f.top + tall + 1 // the row of the lower edge
	if open := f.floor() - f.taken; last < len(items) && f.top+1+tall+gap < open {
		// The next entry does not fit whole. It is there as far as it fits, and the card has no lower edge: it goes on.
		end = open
		f.outline(1, f.top, f.W-2, end-f.top, rules)
		f.put(1, end-1, border.Left, Style{FG: rules})
		f.put(2, end-1, strings.Repeat(" ", f.W-4), Style{})
		f.put(f.W-2, end-1, border.Right, Style{FG: rules})
		last = len(items)
	} else {
		f.outline(1, f.top, f.W-2, tall+2, rules)
	}
	y := f.top + 1
	for i, it := range items[:last] {
		if i < first {
			continue
		}
		if y >= end {
			break
		}
		x := f.put(3, y, clip(oneLine(it.Title), w), strong)
		if one {
			sub := oneLine(it.Sub)
			f.put(max(x+2, 3+w-Width(sub)), y, sub, soft)
		}
		for k, l := range subs[i] {
			if y+1+k < end {
				f.put(3, y+1+k, l, soft)
			}
		}
		f.Taps = append(f.Taps, Tap{X: 1, Y: y, W: f.W - 2, H: min(each[i]-gap, end-y), Do: Action{Kind: OpenRef, Ref: it.Open}})
		y += each[i]
	}
}

// piece is one row of a paragraph: which bytes of it stand there.
type piece struct {
	in, from, to int
	row          []slot // instead of those bytes, if it is a table
}

// text draws the paragraphs from a row on, or from the start of one of them if that is not negative.
func (f *Frame) text(list []core.Paragraph, mark, start, scroll int) {
	rows, room := f.lay(list), f.room()
	if start >= 0 {
		for i, r := range rows {
			if r.in == start {
				scroll = i
				break
			}
		}
	}
	f.paint(list, rows, mark, f.words(list, rows, scroll, room), room)
}

// words is where the rows of a text begin that are shown. An empty row between two paragraphs is not the first of them,
// but one of a file is.
func (f *Frame) words(list []core.Paragraph, rows []piece, scroll, room int) int {
	first, _ := f.window(layout{rows: len(rows), empty: hollow(list, rows)}, scroll, room, room-2)
	return first
}

func hollow(list []core.Paragraph, rows []piece) func(int) bool {
	return func(y int) bool {
		p := list[rows[y].in]
		return !p.Cut && p.Table == nil && strings.TrimSpace(joined(p)[rows[y].from:rows[y].to]) == ""
	}
}

// lay breaks paragraphs into rows.
func (f *Frame) lay(list []core.Paragraph) (rows []piece) {
	w := f.line()
	if w < 1 {
		return nil
	}
	wrapped := min(w, reading)
	for i, p := range list {
		if p.Cut {
			rows = append(rows, piece{in: i})
			continue
		}
		if p.Table != nil {
			for _, r := range f.grid(*p.Table, wrapped-indent(p, wrapped)) {
				rows = append(rows, piece{in: i, row: r})
			}
			continue
		}
		for _, b := range breaks(joined(p), wrapped-indent(p, wrapped)) {
			rows = append(rows, piece{in: i, from: b[0], to: b[1]})
		}
	}
	return rows
}

// paint draws the rows that there is room for, from one on.
func (f *Frame) paint(list []core.Paragraph, rows []piece, mark, from, room int) {
	w := f.line()
	wrapped := min(w, reading)
	last := min(from+room, len(rows))
	for first := from; first < last; {
		p := list[rows[first].in]
		if p.Table != nil {
			for _, s := range rows[first].row {
				text := joined(s.p)
				f.part(2+indent(p, wrapped)+s.x, f.top+first-from, s.p, text, core.FindRefs(text), s.from, s.to)
			}
			first++
			continue
		}
		text, end := joined(p), first+1
		for end < last && rows[end].in == rows[first].in {
			end++
		}
		if p.Cut {
			rows[first].to = cutAt(text, f.W-3)              // each column of code counts
			text = text[:min(len(text), rows[first].to+256)] // a name may go on after the edge, but a line can be very long
		}
		found := core.FindRefs(text)
		if p.Open.Kind != core.NoRef {
			found = []core.Found{{Ref: p.Open, From: 0, To: len(text)}}
		}
		for i := first; i < end; i++ {
			r, y, x := rows[i], f.top+i-from, 2
			if r.from > 0 {
				x += indent(p, wrapped)
			}
			if r.from == 0 && mark == r.in+1 {
				f.put(1, y, "▌", Style{FG: Color{Kind: Palette, R: 3}})
			}
			f.part(x, y, p, text, found, r.from, r.to)
		}
		first = end
	}
}

// part draws the bytes of a paragraph between two places, and makes the names there something to tap.
func (f *Frame) part(x, y int, p core.Paragraph, text string, found []core.Found, from, to int) {
	f.spans(x, y, p.Spans, from, to)
	for _, n := range found {
		a, b := max(n.From, from), min(n.To, to)
		if a >= b {
			continue
		}
		t := Tap{X: x + Width(text[from:a]), Y: y, W: Width(text[a:b]), H: 1, Text: true}
		if n.Kind != core.NoRef {
			t.Do = tapped(n.Ref)
		}
		f.Taps = append(f.Taps, t)
	}
}

// tapped is what a tap on a name does.
func tapped(r core.Ref) Action {
	if r.Kind == core.RefTask {
		return Action{Kind: OpenTask, Ref: r}
	}
	return Action{Kind: OpenRef, Ref: r}
}

// indent leaves room for a few letters, however far a line is moved in.
func indent(p core.Paragraph, w int) int { return max(0, min(p.Indent, w-8)) }

func joined(p core.Paragraph) string {
	if len(p.Spans) == 1 {
		return p.Spans[0].Text
	}
	var b strings.Builder
	for _, s := range p.Spans {
		b.WriteString(s.Text)
	}
	return b.String()
}

// spans draws the bytes of a paragraph between two places.
func (f *Frame) spans(x, y int, list []core.Span, from, to int) {
	at := 0
	for _, s := range list {
		if a, b := max(from-at, 0), min(to-at, len(s.Text)); a < b {
			x = f.put(x, y, s.Text[a:b], f.ours(s.Style))
		}
		if at += len(s.Text); at >= to {
			return
		}
	}
}

// ours is the look of a text that has none of its own: in a pane with room for the look of Lens, it has the colours of it.
func (f *Frame) ours(s Style) Style {
	if barHeight(f.H) > 1 && s.FG.Kind == Default {
		s.FG = textFG
		if s.Dim {
			s.FG, s.Dim = quiet, false
		}
	}
	return s
}

// cutAt is how many bytes of a text fit in some columns.
func cutAt(s string, w int) int {
	n, end := 0, 0
	for p, c := range parts(s) {
		if n += c; n > w {
			break
		}
		end += len(p)
	}
	return end
}

// name finds the name in a text that a tap on or beside it means. A finger is not exact, so the nearest one wins.
func (f *Frame) name(x, y int) *Tap {
	var best *Tap
	least := near + 1
	for i := range f.Taps {
		t := &f.Taps[i]
		if rows := max(t.Y-y, y-t.Y); t.Text && rows <= 1 {
			if d := max(t.X-x, x-(t.X+t.W-1), 0) + rows*2; d < least {
				best, least = t, d
			}
		}
	}
	if best == nil || best.Do == (Action{}) {
		return nil
	}
	return best
}
