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
	sub := does(s)
	if folder := short(s.Folder, v.Home); folder != "" {
		sub = folder + " · " + sub
	}
	elsewhere := s.NoTyping == core.NoPane && s.State != core.Asking
	if elsewhere {
		sub += " · not in a pane here"
	}
	f.head(s.Name, sub, failed)

	goTo := option{title: "Go to pane", do: Action{Kind: GoToPane, Session: s.ID}, short: true}
	if s.State == core.Asking && v.Writing == nil {
		f.question(v, s, goTo)
		return
	}
	text, scroll := v.Said, v.Scroll
	if len(text) == 0 {
		text = plain(said(s))
	}
	if s.NoTyping != "" && !elsewhere {
		text = append(slices.Clone(text), plain("\nNo answers: "+s.NoTyping)...)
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
	f.choices(text, scroll, append(list, f.only(v, s, goTo)...), v.Chosen)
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
	return []option{{title: p.Blank.Name, more: "write it here", do: Action{Kind: Write, Session: s.ID, Prompt: p.ID(), Answer: p.Blank.Key}}}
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
	way, write := f.only(v, s, goTo), own(v, s, p)
	var list []option
	if why == "" {
		for _, a := range p.Answers {
			o := option{title: a.Text, more: a.More, do: Action{Kind: Choose, Session: s.ID, Prompt: p.ID(), Answer: a.Key}}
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
				list = append(list, option{title: r, more: "goes to that pane", do: goTo.do})
				continue
			}
			if i == 0 {
				text.WriteString("\n\nOnly in its own pane:")
			}
			text.WriteString("\n- " + r)
		}
		if write != nil && !slices.ContainsFunc(list, func(o option) bool { return o.do == goTo.do }) && f.fits(append(slices.Clone(list), way...)) {
			list = append(list, way...)
		}
		if f.fits(list) {
			f.choices(plain(text.String()), v.Scroll, list, v.Chosen)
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
	f.choices(plain(text+"No answers: "+why), scroll, append(write, way...), "")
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
	short       bool // its name says it all, so it may be small, in the middle
	off         bool // a tap only says why
	marked      bool // it is the one that was chosen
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
	for i, l := range wrap(oneLine(o.title), wide) {
		if i > 0 {
			mark = "  "
		}
		out = append(out, line{mark + l, Style{Bold: true}})
	}
	if o.more != "" {
		for _, l := range wrap(oneLine(o.more), w-2) {
			out = append(out, line{l, look})
		}
	}
	return out
}

// tall is the rows of each button, and of all with the gaps between them. They are as tall as there is room for.
func (f *Frame) tall(list []option) (each []int, all int) {
	n := len(list)
	if n == 0 {
		return nil, 0
	}
	h := min(3, max(1, min(n*4, f.room()-5)/n-1))
	for _, o := range list {
		each = append(each, max(h, len(o.lines(f.W-2, ""))))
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
	y := bodyTop + stay + 1
	if stay >= min(len(rows), 5) {
		f.paint(ps, rows, 0, f.scrolled(scroll, len(rows), stay, stay-2), stay)
	} else {
		from := f.scrolled(scroll, len(rows)+1+all, room, room-2)
		f.paint(ps, rows, 0, from, room)
		y = bodyTop + len(rows) + 1 - from
	}
	for i, o := range list {
		if y >= bodyTop && y+each[i] <= bodyTop+room {
			f.option(y, each[i], o, chosen)
		}
		y += each[i] + 1
	}
}

// beside says whether small buttons fit next to each other with their whole names.
func (f *Frame) beside(list []option) bool {
	if len(list) == 0 || f.room() < 8 {
		return false
	}
	for i, at := range f.columns(list) {
		if !list[i].short || Width("○ "+list[i].title) > at.w {
			return false
		}
	}
	return true
}

func (f *Frame) columns(list []option) []span {
	var lengths []int
	for _, o := range list {
		lengths = append(lengths, len(o.title))
	}
	return spread(len(list), f.W, lengths)
}

func (f *Frame) row(ps []core.Paragraph, scroll int, list []option, chosen string) {
	const h = 3
	rows, room := f.lay(ps), f.room()-h-1
	f.paint(ps, rows, 0, f.scrolled(scroll, len(rows), room, room-2), room)
	for i, at := range f.columns(list) {
		f.small(at, bodyTop+room+1, h, list[i], chosen)
	}
}

func (f *Frame) small(at span, y, h int, o option, chosen string) {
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

func plain(text string) (ps []core.Paragraph) {
	for l := range strings.SplitSeq(core.Readable(text), "\n") {
		ps = append(ps, core.Paragraph{Spans: []core.Span{{Text: l}}})
	}
	return ps
}

func (f *Frame) option(y, h int, o option, chosen string) {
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
