package screen

import (
	"cmp"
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
	folder := s.Folder
	if rest, ok := strings.CutPrefix(folder, v.Home); ok && v.Home != "" && (rest == "" || rest[0] == '/') {
		folder = "~" + rest
	}
	sub := does(s)
	if folder != "" {
		sub = folder + " · " + sub
	}
	f.head(s.Name, sub, failed)

	goTo := option{title: "Go to pane", do: Action{Kind: GoToPane, Session: s.ID}, short: true}
	if s.State == core.Asking {
		f.question(v, s, goTo)
		return
	}
	text, scroll := said(s), v.Scroll
	if s.NoTyping != "" {
		text += "\n\nNo answers: " + s.NoTyping
	}
	if v.Fresh && s.Question() != "" {
		scroll = 1 << 30 // it asks at the end
	}
	f.choices(text, scroll, f.only(v, s, goTo), v.Chosen)
}

func said(s core.Session) string { return cmp.Or(s.Last, "It has not said anything yet.") }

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
	way := f.only(v, s, goTo)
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
			if len(way) > 0 {
				list = append(list, option{title: r, more: "goes to that pane", do: goTo.do})
				continue
			}
			if i == 0 {
				text.WriteString("\n\nOnly in its own pane:")
			}
			text.WriteString("\n- " + r)
		}
		if f.fits(list) {
			f.choices(text.String(), v.Scroll, list, v.Chosen)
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
	f.choices(text+"No answers: "+why, scroll, way, "")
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
}

// lines is all that the button says, never cut.
func (o option) lines(w int, chosen string) (out []line) {
	mark, look := "○ ", dim
	if o.do.Kind == Choose && o.do.Answer == chosen {
		mark, look = "● ", Style{}
	}
	for i, l := range wrap(oneLine(o.title), w-4) {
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
func (f *Frame) choices(text string, scroll int, list []option, chosen string) {
	var ps []core.Paragraph
	for l := range strings.SplitSeq(core.Readable(text), "\n") {
		ps = append(ps, core.Paragraph{Spans: []core.Span{{Text: l}}})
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

func (f *Frame) option(y, h int, o option, chosen string) {
	bg := tileBG
	if o.do.Kind == Choose && o.do.Answer == chosen {
		bg = hotBG
	}
	lines := o.lines(f.W-2, chosen)
	if o.short {
		f.block(1, y, f.W-2, h, bg, lines, true)
		f.Taps = append(f.Taps, Tap{X: 1, Y: y, W: f.W - 2, H: h, Do: o.do})
		return
	}
	f.tile(1, y, f.W-2, h, bg, lines, o.do)
}
