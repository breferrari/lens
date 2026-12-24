package screen

import (
	"cmp"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// session is the page of one session: what it asks, or what it last said.
func (f *Frame) session(v View) {
	failed := ""
	if err := v.Picture.Sessions.Err; err != nil {
		failed = "Could not read the sessions: " + err.Error()
	}
	s, there := v.Picture.Session(v.Session)
	if !there {
		f.head("This session has ended", "", failed)
		return
	}
	elsewhere := s.NoTyping == core.NoPane && s.State != core.Asking
	f.head(s.Name, where(v, s), failed)

	goTo := option{title: "Go to pane", do: Action{Kind: GoToPane, Session: s.ID}, short: true}
	if s.State == core.Asking && (v.Writing == nil || f.inside(v)) {
		f.question(v, s, goTo)
		return
	}
	text, scroll := v.Said, v.Scroll
	if len(text) == 0 {
		text = plain(said(s))
	}
	if p := v.Picture.Prompts[s.ID]; s.State == core.Asking && v.Answers == nil && p.Request != "" { // it asked while the user wrote
		text = plain(whole(p))
	}
	if s.NoTyping != "" && !elsewhere {
		text = append(slices.Clone(text), plain("\nNothing can be sent: "+s.NoTyping)...)
	}
	if v.Fresh && s.Question() != "" {
		scroll = 1 << 30 // it asks at the end
	}
	var list []option
	if v.Answers != nil {
		text = plain(whole(*v.Answers))
	}
	if v.Writing != nil { // the field and its two buttons are all that counts
		f.choices(text, scroll, nil, "")
		return
	}
	if s.Pane != "" {
		for _, m := range s.Messages() {
			list = append(list, option{title: m.Name, do: Action{Kind: Choose, Session: s.ID, Answer: m.Words}, short: true, off: s.NoMessage() != ""})
		}
		list = append(list, option{title: "Write", do: Action{Kind: Write, Session: s.ID}, short: true, off: v.Can.Why(core.Send) != ""})
	}
	f.choices(text, scroll, slices.Concat(list, f.only(v, s, goTo), aims(v, s)), v.Chosen)
}

// where is where a session works and what it does.
func where(v View, s core.Session) string {
	sub := does(s)
	if folder := short(s.Folder, v.Home); folder != "" {
		sub = folder + " · " + sub
	}
	if s.NoTyping == core.NoPane && s.State != core.Asking {
		sub += " · not in a pane here"
	}
	return sub
}

func short(folder, home string) string {
	if rest, ok := strings.CutPrefix(folder, home); ok && home != "" && (rest == "" || rest[0] == '/') {
		return "~" + rest
	}
	return folder
}

func said(s core.Session) string { return cmp.Or(s.Last, "It has not said anything yet.") }

// whole is a question with its answers, to read while the user writes another one.
func whole(p core.Prompt) string {
	var text strings.Builder
	text.WriteString(flush(p.Request))
	for _, a := range p.Answers {
		text.WriteString("\n- " + a.Text)
		if a.More != "" {
			text.WriteString(": " + a.More)
		}
	}
	return text.String()
}

// own gives the row for the user's own words, if Lens can type into it.
func own(v View, s core.Session, p core.Prompt) []option {
	if p.Blank.Name == "" || s.Pane == "" || !s.MayType() || v.Can.Why(core.Send) != "" {
		return nil
	}
	if v.Writing != nil {
		return []option{{title: p.Blank.Name, field: v.Writing, marked: true}}
	}
	return []option{{title: p.Blank.Name, more: "write it here", do: Action{Kind: Write, Session: s.ID, Prompt: p.Page(), Answer: p.Blank.Key}}}
}

// only gives the button if the terminal can do it.
func (f *Frame) only(v View, s core.Session, goTo option) []option {
	if s.Pane == "" || v.Can.Why(core.Focus) != "" {
		return nil
	}
	return []option{goTo}
}

// question shows what is asked with its answers, or with the reason why there are none.
func (f *Frame) question(v View, s core.Session, goTo option) {
	p, why := v.Picture.Asked(s)
	way, write, aim := f.only(v, s, goTo), own(v, s, p), aims(v, s)
	if v.Writing != nil {
		aim = nil
	}
	if p.At > 0 && len(way) > 0 { // there it is one of the small buttons in the last row
		way, aim = append(way, aim...), nil
	}
	f.top += f.stages(p, f.top, true)
	if p.Review != nil && s.MayType() {
		var list []option
		if why == "" {
			list = append(list, option{title: p.Answers[0].Text, after: true, do: Action{Kind: Choose, Session: s.ID, Prompt: p.Page(), Answer: p.Answers[0].Key}})
		}
		f.choices(review(p, s, v.Elsewhere), v.Scroll, append(list, besides(p, s, way)...), v.Chosen)
		return
	}
	if why == "" {
		text, list := f.offer(p, s, way, write, goTo, v.Chosen)
		if f.fits(list) {
			list = f.join(list, aim)
			f.choices(loud(plain(text)), v.Scroll, list, v.Chosen)
			return
		}
		why = "this pane is too small to show each answer whole"
	}
	var seen []string
	for _, l := range p.Seen.Lines {
		seen = append(seen, strings.TrimRight(l.Text, " "))
	}
	text, scroll := strings.Trim(strings.Join(seen, "\n"), "\n"), v.Scroll
	if text == "" {
		text = said(s)
	}
	if p.Refusal == "" && p.Request != "" {
		text = flush(p.Request)
	}
	if text != "" {
		text += "\n\n"
	}
	if v.Fresh {
		scroll = 1 << 30 // the question and the reason are at the end
	}
	ps := plain(text + "No answers: " + why)
	for i, p := range ps { // the pane there may be wider, and a broken line looks like two
		l := p.Spans[0].Text
		ps[i].Cut = l != "" && strings.Trim(l, "─━╌") == ""
	}
	if p.At > 0 && s.MayType() {
		way = besides(p, s, way)
	}
	f.choices(ps, scroll, f.join(append(write, way...), aim), v.Chosen)
}

// offer is the text of a question and a card for each answer.
func (f *Frame) offer(p core.Prompt, s core.Session, way, write []option, goTo option, chosen string) (string, []option) {
	var list []option
	for _, a := range p.Answers {
		o := option{title: a.Text, more: a.More, do: Action{Kind: Choose, Session: s.ID, Prompt: p.Page(), Answer: a.Key}}
		if p.Many {
			o.marked = slices.Contains(strings.Fields(chosen), a.Key)
		}
		if a.Given {
			o.given = "✓ your answer"
			if p.Many {
				o.given = "✓ ticked"
			}
		}
		if a.Lasting {
			o.title = "Yes, " + a.Rule
		}
		list = append(list, o)
	}
	var text strings.Builder
	text.WriteString(flush(p.Request))
	for i, r := range p.ByHand {
		if r == p.Blank.Name && write != nil {
			list = append(list, write...)
			continue
		}
		if len(way) > 0 {
			o := option{title: r, more: "goes to that pane", do: goTo.do}
			if r == p.Own {
				o.given = "✓ your answer"
			}
			list = append(list, o)
			continue
		}
		if i == 0 {
			text.WriteString("\n\nOnly in its own pane:")
		}
		text.WriteString("\n- " + r)
	}
	if p.At > 0 {
		return text.String(), append(list, besides(p, s, way)...)
	}
	if write != nil && !slices.ContainsFunc(list, func(o option) bool { return o.do == goTo.do }) && f.fits(append(slices.Clone(list), way...)) {
		list = append(list, way...)
	}
	return text.String(), list
}

// inside says whether the user writes in the card of the question itself, because all of it can be seen at once.
// Otherwise the field is below the text.
func (f *Frame) inside(v View) bool {
	s, there := v.Picture.Session(v.Session)
	if barHeight(f.H) == 1 || v.Writing == nil || v.Answers == nil || !there || s.State != core.Asking {
		return false
	}
	p, why := v.Picture.Asked(s)
	write := own(v, s, p)
	if why != "" || p.Page() != v.Answers.Page() || write == nil {
		return false
	}
	goTo := option{title: "Go to pane", do: Action{Kind: GoToPane, Session: s.ID}, short: true}
	text, list := f.offer(p, s, f.only(v, s, goTo), write, goTo, "")
	_, all := f.tall(list)
	button := foot{name: []string{""}}.rows(f.H)
	top := under(f.titled(s.Name, where(v, s)))
	return top+f.stages(p, top, false)+len(f.lay(plain(text)))+1+all+button <= f.floor()
}

// join puts a button beside the small one that stands below the answers, so that it takes no room from them. Without
// that one it stands there itself.
func (f *Frame) join(list, aim []option) []option {
	n := len(list) - 1
	if len(aim) == 0 || n < 0 || list[n].row != nil || barHeight(f.H) == 1 || !apart(list, list[n]) || Width(list[n].title)+6+1+Width(aim[0].title)+6 > f.W-2 {
		return append(list, aim...)
	}
	list = slices.Clone(list)
	list[n].next = &aim[0]
	return list
}

// flush moves a text to the left edge without changing how its lines stand to each other.
func flush(s string) string {
	lines, least := strings.Split(s, "\n"), -1
	for _, l := range lines {
		if n := len(l) - len(strings.TrimLeft(l, " ")); l != "" && (least < 0 || n < least) {
			least = n
		}
	}
	for i, l := range lines {
		if l != "" {
			lines[i] = l[least:]
		}
	}
	return strings.Join(lines, "\n")
}

// option is a button below a text.
type option struct {
	title, more string
	do          Action
	short       bool     // its name says it all, so it may be small, in the middle
	off         bool     // a tap only says why
	marked      bool     // it is the one that was chosen
	field       *Field   // the user writes in it
	given       string   // a line of its own: that the question has this answer already
	after       bool     // it stands below the whole text and scrolls with it, so that nobody can tap it before that was there
	row         []option // small buttons that share the place of this one
	next        *option  // stands beside it, in place of a row of its own
}

func (o option) on(chosen string) bool {
	return o.marked || o.do.Kind == Choose && o.do.Answer == chosen && !o.off
}

// lines is all that the button says, never cut.
func (o option) lines(w int, chosen string) (out []line) {
	mark, look := "○ ", dim
	if o.on(chosen) {
		mark, look = "● ", Style{}
	}
	wide := w - 4
	if o.short { // it stands alone in the middle
		wide = w - 2
	}
	for i, l := range wrap(oneLine(o.title), max(1, wide)) {
		if i > 0 {
			mark = "  "
		}
		out = append(out, line{mark + l, Style{Bold: true}})
	}
	if o.field != nil {
		rows, _, _ := o.field.lay(w - 4)
		for _, r := range rows {
			out = append(out, line{r, Style{}})
		}
	}
	if o.more != "" {
		for _, l := range wrap(oneLine(o.more), w-2) {
			out = append(out, line{l, look})
		}
	}
	if o.given != "" {
		out = append(out, line{o.given, Style{FG: good}})
	}
	return out
}

// tall is the rows of each button, and of all with the gaps between them. They are as tall as there is room for.
func (f *Frame) tall(list []option) (each []int, all int) {
	n := len(list)
	if n == 0 {
		return nil, 0
	}
	if barHeight(f.H) > 1 {
		for i, o := range list {
			if o.row != nil {
				each = append(each, 3*len(f.rowsOf(o.row)))
			} else {
				each = append(each, len(o.lines(f.W-4, ""))+2)
			}
			all += each[len(each)-1]
			if i > 0 && apart(list, o) {
				all++
			}
		}
		return each, all
	}
	h := min(3, max(1, min(n*4, f.room()-5)/n-1))
	for _, o := range list {
		if o.row != nil {
			each = append(each, h*len(f.rowsOf(o.row)))
		} else {
			each = append(each, max(h, len(o.lines(f.W-2, ""))))
		}
		all += each[len(each)-1] + 1
	}
	return each, all - 1
}

// fits says whether every button can be seen whole at some scroll.
func (f *Frame) fits(list []option) bool {
	each, _ := f.tall(list)
	for _, h := range each {
		if h > f.room() {
			return false
		}
	}
	return f.W > 8
}

// choices draws a text with buttons below it. They stay in place if that leaves room for the text. Otherwise they
// scroll with it, and one that is not there whole is not there at all.
func (f *Frame) choices(ps []core.Paragraph, scroll int, list []option, chosen string) {
	if len(list) == 1 && list[0].row != nil && f.whole(list[0].row) && f.beside(list[0].row) {
		list = list[0].row
	}
	if f.beside(list) {
		f.row(ps, scroll, list, chosen)
		return
	}
	each, all := f.tall(list)
	rows, room := f.lay(ps), f.room()
	stay := room // rows for the text alone
	if len(list) > 0 {
		stay -= all + 1
	}
	y, gap := f.top+stay+1, 1
	if barHeight(f.H) > 1 {
		gap = 0
	}
	var blocks []block // where each button is, from the first one on
	for i, o := range list {
		at := 0
		if i > 0 {
			at = blocks[i-1].to + gap
			if gap == 0 && apart(list, o) {
				at++
			}
		}
		blocks = append(blocks, block{from: at, to: at + each[i]})
	}
	from, to := 0, room
	if gap == 0 && len(list) > 0 && len(rows)+1+all <= room { // all of it is there, one below the other
		f.paint(ps, rows, 0, f.scrolled(0, len(rows), room, room), room)
		y = f.top + len(rows) + 1
		f.end = y + all
	} else if stay >= min(len(rows), 5) && !slices.ContainsFunc(list, func(o option) bool { return o.after }) {
		f.paint(ps, rows, 0, f.words(ps, rows, scroll, stay), stay)
	} else {
		at, hollow := len(rows)+1, hollow(ps, rows)
		p := layout{rows: at + all, empty: func(y int) bool {
			if y < len(rows) {
				return hollow(y)
			}
			return !slices.ContainsFunc(blocks, func(b block) bool { return b.from <= y-at && y-at < b.to })
		}}
		for _, b := range blocks {
			p.blocks = append(p.blocks, block{from: at + b.from, to: at + b.to})
		}
		from, to = f.window(p, scroll, room, room-2)
		f.paint(ps, rows, 0, from, to-from)
		y = f.top + at - from
	}
	for i, o := range list {
		at := y + blocks[i].from
		if at < f.top || at+each[i] > f.top+to-from { // one that is not there whole is not there at all
			continue
		}
		if o.row != nil {
			f.several(at, each[i], o.row, chosen)
		} else if gap == 0 && apart(list, o) {
			place := span{1, min(f.W-2, Width(o.title)+6)}
			f.small(place, at, each[i], o, chosen)
			if o.next != nil {
				f.small(span{place.x + place.w + 1, Width(o.next.title) + 6}, at, each[i], *o.next, chosen)
			}
		} else {
			f.option(at, each[i], o, chosen)
		}
	}
}

// apart says whether a button is no answer although it stands below some, so that it must not look like one.
func apart(list []option, o option) bool {
	return o.short && slices.ContainsFunc(list, func(o option) bool { return !o.short })
}

// beside says whether small buttons fit next to each other with their whole names.
func (f *Frame) beside(list []option) bool { return len(list) > 0 && f.room() >= 8 && f.abreast(list) }

// abreast says whether one row has room for the names of all of them.
func (f *Frame) abreast(list []option) bool {
	room := 0 // for the outline
	mark := "○ "
	if barHeight(f.H) > 1 {
		room, mark = 2, ""
	}
	for i, at := range f.columns(list) {
		if !list[i].short || list[i].row != nil || Width(mark+list[i].title)+room > at.w || at.x+at.w > f.W {
			return false
		}
	}
	return true
}

func (f *Frame) columns(list []option) []span {
	var lengths []int
	for _, o := range list {
		lengths = append(lengths, Width(o.title))
	}
	if barHeight(f.H) == 1 {
		return spread(len(list), f.W, lengths)
	}
	spare, x := f.W-1-len(list), 1 // each is as wide as its name needs, and what is left is shared
	for _, n := range lengths {
		spare -= n + 2
	}
	out := make([]span, len(list))
	for i, n := range lengths {
		more := max(0, spare) / len(list)
		if i < max(0, spare)%len(list) {
			more++
		}
		out[i] = span{x, n + 2 + more}
		x += out[i].w + 1
	}
	return out
}

func (f *Frame) row(ps []core.Paragraph, scroll int, list []option, chosen string) {
	const h = 3
	rows, room := f.lay(ps), f.room()-h-1
	f.paint(ps, rows, 0, f.words(ps, rows, scroll, room), room)
	for i, at := range f.columns(list) {
		f.small(at, f.top+room+1, h, list[i], chosen)
	}
}

func (f *Frame) small(at span, y, h int, o option, chosen string) {
	if barHeight(f.H) > 1 {
		f.outlined(at, y, h, o, chosen)
		return
	}
	bg, look := tileBG, Style{Bold: true}
	if o.on(chosen) {
		bg = hotBG
	}
	if o.off {
		bg, look = offBG, dim
	}
	lines := o.lines(at.w, chosen)
	for i := range lines {
		lines[i].Style = look
	}
	f.block(at.x, y, at.w, h, bg, lines, true)
	f.Taps = append(f.Taps, Tap{X: at.x, Y: y, W: at.w, H: h, Do: o.do})
}

// outlined is an outline with a name in the middle, which has as many rows as there are.
func (f *Frame) outlined(at span, y, h int, o option, chosen string) {
	edge, look := rules, strong
	if o.on(chosen) {
		edge, look = calm, Style{FG: calm, Bold: true}
	}
	if o.off {
		look = Style{FG: offFG}
	}
	f.outline(at.x, y, at.w, h, edge)
	names := []string{o.title}
	if h > 3 {
		names = wrap(o.title, at.w-2)
		names = names[:min(len(names), h-2)]
	}
	for i, name := range names {
		name = clip(name, at.w-2)
		f.put(at.x+(at.w-Width(name))/2, y+(h-len(names)+1)/2+i, name, look)
	}
	f.Taps = append(f.Taps, Tap{X: at.x, Y: y, W: at.w, H: h, Do: o.do})
}

// loud makes the last line of a question stand out: that is what the answers are for.
func loud(ps []core.Paragraph) []core.Paragraph {
	for i, p := range slices.Backward(ps) {
		if t := p.Spans[0].Text; strings.HasSuffix(strings.TrimSpace(t), "?") || i == 0 {
			p.Spans[0].Style.Bold = true
			break
		}
	}
	return ps
}

func plain(text string) (ps []core.Paragraph) {
	for l := range strings.SplitSeq(core.Readable(text), "\n") {
		ps = append(ps, core.Paragraph{Spans: []core.Span{{Text: l}}})
	}
	return ps
}

func (f *Frame) option(y, h int, o option, chosen string) {
	if barHeight(f.H) > 1 && !o.short {
		edge, more := rules, soft
		if o.on(chosen) {
			edge, more = calm, Style{FG: blue}
		}
		f.outline(1, y, f.W-2, h, edge)
		n := len(wrap(oneLine(o.title), f.W-8))
		for i, l := range o.lines(f.W-4, chosen) {
			look, x := strong, 3
			if i >= n {
				look, x = more, 5
				if o.field != nil {
					look = normal
				}
			}
			if o.off {
				look = Style{FG: offFG}
			}
			if o.given != "" && l.text == o.given {
				look = l.Style
			}
			f.put(x, y+1+i, l.text, look)
			if i == 0 && !o.off {
				f.put(x, y+1, string([]rune(l.text)[:1]), Style{FG: edge})
			}
		}
		if o.field != nil {
			if o.field.Before+o.field.After == "" {
				f.put(6, y+1+n, "write it here", soft)
			}
			_, cy, cx := o.field.lay(f.W - 8)
			if x := 5 + cx; x < f.W {
				f.Rows[y+1+n+cy][x].Style = Style{FG: ink, BG: calm}
			}
			return
		}
		f.Taps = append(f.Taps, Tap{X: 1, Y: y, W: f.W - 2, H: h, Do: o.do})
		return
	}
	bg := tileBG
	if o.on(chosen) {
		bg = hotBG
	}
	lines := o.lines(f.W-2, chosen)
	if o.short {
		f.small(span{1, f.W - 2}, y, h, o, chosen)
		return
	}
	if o.off {
		bg = offBG
		for i := range lines {
			lines[i].Style = dim
		}
	}
	f.tile(1, y, f.W-2, h, bg, lines, o.do)
}
