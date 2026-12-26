package screen

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// talk is the page of a session, before it is drawn.
type talk struct {
	core.Session
	p      core.Prompt // what it asks, if asks
	why    string      // why that has no answers here
	asks   bool
	press  bool   // the answers are buttons below the page, as those of a permission are
	inside bool   // the user writes in the card of the question, and not below the page
	failed string // why the sessions could not be read
	acts   []act
	under  int // rows that the buttons take straight under what it said, because it waits and the page has room; or 0
	// beside says that the cards of its work stand in a column at the right of what was said, because the page is wider
	// than a text is read.
	beside bool
}

const (
	lastRead = 94           // columns of a text that is read from its first line to its last
	read     = lastRead + 2 // with its margins: the column of what was said, where cards stand beside it
	tileRoom = 40           // columns that a card of its work needs beside the text, with the gap
	askedRow = 3            // rows of what the user asked: they know the rest
)

// talkOf says whether the page of a session is what is open, and what it has. A pane of a few rows has no room for
// cards, and shows it as session does.
func (f *Frame) talkOf(v View) (t talk, there bool) {
	x, there := v.Picture.Session(v.Session)
	if !there || v.Ask != nil || v.Doc != nil || barHeight(f.H) == 1 {
		return t, false
	}
	t.Session, t.inside = x, f.inside(v)
	if err := v.Picture.Sessions.Err; err != nil {
		t.failed = "Could not read the sessions: " + err.Error()
	}
	switch {
	case v.Writing != nil && !t.inside: // the field and its button are all that counts
		if t.p, _ = v.Picture.Asked(x); v.Answers != nil {
			t.p = *v.Answers
		}
	case x.State != core.Asking:
		if tiles := (&sheet{Frame: *blank(f.W-read+1, 0), v: v}); v.Writing == nil && f.W >= read+tileRoom {
			t.beside = len(tiles.places(x)) > 0
		}
		if t.acts = f.says(v, x); x.Waiting() && len(t.acts) > 0 && v.Writing == nil {
			// The page says that it waits on the user, so the answer is where it says so. A page without the room for
			// all of it keeps the buttons at its end, where they are always in sight.
			in := f.column(t)
			_, rows := in.shelves(t.acts, in.abreastOf(len(t.acts)))
			s := &sheet{Frame: *blank(f.W, 0), v: v}
			t.under = rows
			if s.talk(v, t); s.H > f.floor()-f.taken {
				t.under = 0
			}
		}
	default:
		return f.asking(v, t), true
	}
	return t, true
}

// asking adds what a session asks, and the buttons for it.
func (f *Frame) asking(v View, t talk) talk {
	t.p, t.why = v.Picture.Asked(t.Session)
	t.asks = true
	if t.press = t.why == "" && t.Want == core.WantsPermission; t.press {
		t.acts = f.answers(v, t)
		_, all := f.shelves(append(slices.Clone(t.acts), act{name: chooseIt, alone: true}), f.abreastOf(len(t.acts)))
		if t.press = all <= f.H/2; t.press { // or the text would have no room
			return t
		}
	}
	if t.acts = f.answers(v, t); t.why != "" || t.p.Review != nil {
		return t
	}
	s := &sheet{Frame: *blank(f.W, 0), v: v}
	_, all := f.shelves(t.acts, f.abreastOf(len(t.acts)))
	for _, c := range s.cardsFor(v, t) {
		if len(c.lines)+2 > f.floor()-all {
			t.why = "this pane is too small to show each answer whole"
			t.acts = f.answers(v, t)
			break
		}
	}
	return t
}

// abreastOf is how many buttons may stand beside each other below a session.
func (f *Frame) abreastOf(n int) int {
	switch {
	case f.W >= 110:
		return max(1, n)
	case f.W >= 70, 4*n > f.H/3: // on a phone each has a row, unless they would take the page
		return 2
	}
	return 1
}

// says are the buttons for a session that asks nothing: what can be said to it, and the way to its pane.
func (f *Frame) says(v View, x core.Session) (out []act) {
	if x.MayType() && v.Can.Why(core.Send) == "" {
		if write := (act{name: "Write to it", do: Action{Kind: Write, Session: x.ID}}); x.NoWords() == "" {
			if x.Waiting() { // it asked, so what is written is the answer, and that is the thing to do
				write.name, write.main = "Answer it", true
			}
			out = append(out, write)
		}
		for _, m := range x.Messages() {
			if x.Not(m) == "" {
				out = append(out, act{name: m.Name, do: Action{Kind: Choose, Session: x.ID, Answer: m.Words}})
			}
		}
	}
	return append(out, f.paneOf(v, x)...)
}

// paneOf is the button that shows the pane of a session, if the terminal can do that.
func (f *Frame) paneOf(v View, x core.Session) []act {
	if x.Pane == "" || v.Can.Why(core.Focus) != "" {
		return nil
	}
	return []act{{name: "Go to its pane", do: Action{Kind: GoToPane, Session: x.ID}}}
}

// answers are the buttons for a session that asks. The one that confirms stands first, so that the others stay where
// they are when it comes.
func (f *Frame) answers(v View, t talk) (out []act) {
	can := t.why == "" && len(t.p.Answers) > 0
	turns := t.p.Moves && t.MayType()
	send := act{main: true, do: Action{Kind: Confirm, Session: t.ID, Prompt: t.p.Page(), Answer: v.Chosen}, alone: t.press, off: v.NotYet != ""}
	switch {
	case v.Writing != nil:
		send.name, send.do.Answer = "Choose what you wrote", v.Writing.Words()
		send.off = send.off || send.do.Answer == ""
	case v.Chosen != "":
		send.name = f.chooses(t.p, v.Chosen)
	case t.press:
	case can && t.p.Review == nil:
		send.name, send.off = "Pick an answer", true
	case can || turns:
		send.name, send.off = "Pick what to do", true
	}
	if send.name != "" {
		if v.Sending {
			send.name, send.off = v.busy("sending…"), true
		}
		send.main = !send.off
		out = append(out, send)
	}
	if t.press {
		for i, a := range t.p.Answers {
			name := oneLine(a.Text)
			if a.Lasting {
				name = "Yes, " + oneLine(a.Rule)
			}
			out = append(out, act{name: name, do: Action{Kind: Choose, Session: t.ID, Prompt: t.p.Page(), Answer: a.Key},
				main: i == 0 && v.Chosen == "" && strings.HasPrefix(name, "Yes"), picked: a.Key == v.Chosen})
		}
	}
	if turns && v.Writing == nil {
		for _, o := range besides(t.p, t.Session, nil) {
			for _, b := range o.row {
				out = append(out, act{name: b.title, do: b.do, picked: b.do.Answer == v.Chosen})
			}
		}
	}
	return append(out, f.paneOf(v, t.Session)...)
}

// chooses is what the button says that confirms: the answer in its own words, or what happens.
func (f *Frame) chooses(p core.Prompt, chosen string) string {
	name := step(p, chosen)
	if name != chooseIt {
		return name
	}
	for _, a := range p.Answers {
		if a.Key == chosen {
			said := oneLine(a.Text)
			if a.Lasting {
				said = "Yes, " + oneLine(a.Rule)
			}
			return "Choose “" + said + "”"
		}
	}
	return name
}

// inside says whether the user writes in the card of the question itself, because all of it can be seen at once.
// Otherwise the field is below the page.
func (f *Frame) inside(v View) bool {
	x, there := v.Picture.Session(v.Session)
	if barHeight(f.H) == 1 || v.Writing == nil || v.Answers == nil || !there || x.State != core.Asking {
		return false
	}
	p, why := v.Picture.Asked(x)
	if why != "" || p.Page() != v.Answers.Page() || own(v, x, p) == nil {
		return false
	}
	t := talk{Session: x, p: p, asks: true, inside: true}
	_, all := f.shelves(f.answers(v, t), f.abreastOf(3))
	s := &sheet{Frame: *blank(f.W, 0), v: v}
	return s.talk(v, t) <= f.floor()-all
}

// talk draws the page of a session: its card from Home, what the user asked it, what it asks or does or said, and where
// its work is.
func (f *Frame) talk(v View, t talk) {
	s := &sheet{Frame: *blank(f.W, 0), v: v, choice: true}
	end := s.talk(v, t)
	room := max(0, f.floor()-f.taken)
	switch {
	case t.inside:
		s.v.Scroll = 0 // the field is there
	case v.Fresh && (t.asks && t.why != "" || !t.asks && t.Question() != ""): // the question and the reason are at the end
		s.v.Scroll = max(0, end-room)
	}
	f.show(s, 0, room)
	whole := map[Action]int{}
	for _, b := range s.Taps {
		if b.Do.Kind == Choose {
			whole[b.Do] = b.H
		}
	}
	f.Taps = slices.DeleteFunc(f.Taps, func(b Tap) bool { return b.Do.Kind == Choose && b.H < whole[b.Do] }) // nobody chooses what they cannot read
	switch in := f.column(t); {
	case len(t.acts) == 0:
	case t.under > 0 && in != f: // under the text, as wide as it
		in.acts(t.acts, in.abreastOf(len(t.acts)), v.Chosen, end)
		for y := end; y < min(end+t.under, f.H); y++ {
			copy(f.Rows[y], in.Rows[y])
		}
		f.Taps = append(f.Taps, in.Taps...)
	case t.under > 0:
		f.acts(t.acts, f.abreastOf(len(t.acts)), v.Chosen, end)
	default:
		f.acts(t.acts, f.abreastOf(len(t.acts)), v.Chosen, room)
	}
}

// column is the page as wide as the buttons under what was said are: the column of the text if cards stand beside it,
// and else all of it.
func (f *Frame) column(t talk) *Frame {
	if !t.beside {
		return f
	}
	return blank(read, f.H)
}

// talk puts the page on the sheet and gives the row after what is asked or said, before the tiles.
func (s *sheet) talk(v View, t talk) int {
	if t.failed != "" {
		s.warnings([]string{t.failed})
	}
	s.panels([]panel{s.about(t.Session)}, 1)
	s.gap()
	if t.beside {
		return s.besides(v, t)
	}
	s.request(t.Session)
	switch {
	case t.asks:
		s.asks(v, t)
	case v.Writing != nil && (v.Answers != nil || t.State == core.Asking): // also if it began to ask while the user writes
		s.label("IT ASKS", nil, nil)
		s.words(plain(whole(t.p)), s.W)
	default:
		s.does(v, t.Session)
	}
	end := s.y
	if t.under > 0 { // the buttons stand here
		s.grow(t.under)
		s.y += t.under
	}
	s.gap()
	if tiles := s.places(t.Session); len(tiles) > 0 {
		s.panels(tiles, s.placed(len(tiles)))
	}
	return end
}

// besides puts what was said in a column as wide as a text is read, and the cards of the session's work in a column at
// its right, from the same row on. The page is wide, and a text is not: so the room beside it is used.
func (s *sheet) besides(v View, t talk) int {
	left, right := &sheet{Frame: *blank(read, 0), v: v}, &sheet{Frame: *blank(s.W-read+1, 0), v: v}
	left.request(t.Session)
	left.does(v, t.Session)
	end := s.y + left.y
	if t.under > 0 { // the buttons stand here
		left.grow(t.under)
		left.y += t.under
	}
	right.panels(right.places(t.Session), 1)
	top := s.y
	s.grow(max(left.y, right.y))
	for _, part := range []struct {
		*sheet
		x int
	}{{left, 0}, {right, read - 1}} {
		for y := range part.y {
			copy(s.Rows[top+y][part.x:], part.Rows[y])
		}
		for _, b := range part.Taps {
			b.X, b.Y = b.X+part.x, b.Y+top
			s.Taps = append(s.Taps, b)
		}
		for _, b := range part.blocks {
			b.from, b.to = b.from+top, b.to+top
			s.blocks = append(s.blocks, b)
		}
		s.cards += part.cards
	}
	s.y = top + max(left.y, right.y)
	return end
}

// label is the name of a part, with what belongs to it beside it.
func (s *sheet) label(name string, more, right []bit) {
	s.line(1, ends{left: append([]bit{{name, Style{FG: quiet, Bold: true}}, {"  ", soft}}, more...), right: right})
}

// about is the card of the session with all that is known about it.
func (s *sheet) about(x core.Session) panel {
	const indent = "  " // as wide as the sign
	w, now := s.inside(1)-len(indent), s.v.Picture.Now
	out := panel{edge: rules, side: quiet, foot: none}
	sign, state, word := s.v.sign(ofSession(x, now)), bit{does(x), soft}, bit{}
	switch {
	case x.Waiting():
		state.Style = Style{FG: blue}
		word = pill("waits on you "+lasting(now, x.Since), ink, warm)
		out.edge, out.side = mix(darker(warm, 0.35), warm, pulse(s.v.Beat)), warm
	case x.State == core.Working:
		state.Style, out.side = Style{FG: calm}, calm
		word = tinted("working", calm)
		if state.text = "last prompt " + agoText(now, x.Since); !x.Began.IsZero() {
			state.text = "for " + lasting(now, x.Began)
		}
	case x.State == core.AtRest:
		state.text = agoText(now, x.Since)
		word = pill("finished", softer, chipBG)
	}
	facts := []bit{state, {oneLine(short(x.Folder, s.v.Home)), Style{FG: softer}}}
	if tree, known := s.v.Picture.TreeOf(x); known {
		facts = append(facts, bit{oneLine(tree.Branch), soft})
	}
	facts = append(facts, bit{oneLine(x.Model), soft})
	if x.NoTyping == core.NoPane && x.State != core.Asking {
		facts = append(facts, bit{"not in a pane here", soft})
	}
	names := wrap(oneLine(x.Name), max(12, w-Width(word.text)-1))
	if len(names) == 0 {
		names = []string{""}
	}
	for i, l := range names {
		e := left(bit{indent, soft}, bit{l, strong})
		if i == 0 {
			e.left[0] = sign
			if word.text != "" {
				e.right = []bit{word}
			}
		}
		out.lines = append(out.lines, e)
	}
	// What it does stands beside its name if there is room.
	if first := &out.lines[len(names)-1]; length(first.left)+2+Width(state.text)+1+length(first.right) <= w+len(indent) {
		first.left = append(first.left, bit{"  ", soft}, state)
		facts = facts[1:]
	}
	full := s.context(x)
	for _, r := range pack(facts, " · ", w, 0) {
		if len(r) > 0 {
			out.lines = append(out.lines, left(append([]bit{{indent, soft}}, r...)...))
		}
	}
	if last := &out.lines[len(out.lines)-1]; len(full) > 0 && len(out.lines) > len(names) && length(last.left)+2+length(full) <= w+len(indent) {
		last.right = full
	} else if len(full) > 0 {
		out.lines = append(out.lines, left(append([]bit{{indent, soft}}, full...)...))
	}
	return out
}

// context is a bar that says how full the context of a session is, or nothing if that is not known.
func (s *sheet) context(x core.Session) []bit {
	if x.Full <= 0 {
		return nil
	}
	look := Style{FG: quiet}
	switch {
	case x.Full >= fullContext:
		look = Style{FG: bad, Bold: true}
	case x.Full >= 75:
		look = Style{FG: warn, Bold: true}
	}
	const long = 16
	n := max(1, min(long, x.Full*long/100))
	return []bit{{"context ", soft}, {strings.Repeat("▄", n), Style{FG: look.FG}}, {strings.Repeat("▄", long-n), Style{FG: track}}, {fmt.Sprintf(" %d%%", x.Full), look}}
}

// request is what the user wrote to it last, if that is known.
func (s *sheet) request(x core.Session) {
	text := oneLine(x.Asked)
	if text == "" {
		return
	}
	var when []bit
	if !x.AskedAt.IsZero() {
		when = []bit{{agoText(s.v.Picture.Now, x.AskedAt), soft}}
	}
	if Width("YOU SAID")+2+Width(text)+2+length(when) <= s.W-3 {
		s.label("YOU SAID", []bit{{text, Style{FG: softer}}}, when)
	} else {
		s.label("YOU SAID", nil, when)
		for _, l := range inRows(text, s.W-4, askedRow) {
			s.line(2, left(bit{l, Style{FG: softer}}))
		}
	}
	s.gap()
}

// asks is the question or the permission.
func (s *sheet) asks(v View, t talk) {
	p := t.p
	var more []bit
	switch {
	case p.Last():
		more = []bit{{"all " + count(len(p.Steps), "question"), soft}}
	case p.At > 0:
		more = []bit{{fmt.Sprintf("question %d of %d", p.At, len(p.Steps)), soft}}
	}
	if t.why == "" && t.Want == core.WantsPermission {
		s.permission(t)
	} else {
		s.label("IT ASKS", more, nil)
	}
	if p.At > 0 {
		f := blank(s.W, 40)
		n := f.stages(p, 0, true)
		s.grow(n)
		for y := range n {
			copy(s.Rows[s.y+y], f.Rows[y])
		}
		s.y += n
	}
	switch {
	case p.Review != nil && t.MayType():
		s.words(review(p, t.Session, v), s.W)
	case t.why != "":
		s.words(refusal(t), s.W)
	case t.Want != core.WantsPermission:
		s.words(loud(plain(s.offered(v, t))), s.W)
	}
	cards := s.cardsFor(v, t)
	if len(cards) == 0 {
		return
	}
	s.gap()
	s.panels(cards, s.across())
}

// across is how many answers stand beside each other.
func (s *sheet) across() int {
	if s.W >= 110 {
		return 2
	}
	return 1
}

// offered is the text above the answers.
func (s *sheet) offered(v View, t talk) string {
	text, _ := s.offer(t.p, t.Session, s.only(v, t.Session, option{}), own(v, t.Session, t.p), option{}, v.Chosen)
	return text
}

// cardsFor has a card for each answer that is no button below the page, for the user's own words, and for what is
// only possible in the pane of the session.
func (s *sheet) cardsFor(v View, t talk) (out []panel) {
	x, write := t.Session, own(v, t.Session, t.p)
	goTo := option{title: "Go to its pane", do: Action{Kind: GoToPane, Session: x.ID}, short: true}
	list := write
	switch {
	case t.p.Review != nil && x.MayType():
		list = nil
		if t.why == "" {
			a := t.p.Answers[0]
			list = []option{{title: a.Text, do: Action{Kind: Choose, Session: x.ID, Prompt: t.p.Page(), Answer: a.Key}}}
		}
	case t.why == "":
		_, list = s.offer(t.p, x, s.only(v, x, goTo), write, goTo, v.Chosen)
	}
	for _, o := range list {
		if o.short || o.row != nil || t.press && o.do.Kind == Choose { // it is a button
			continue
		}
		out = append(out, s.card(o, v.Chosen))
	}
	return out
}

// card is an answer. All of it can be read, however long it is.
func (s *sheet) card(o option, chosen string) panel {
	const indent = "  " // as wide as the mark
	w := s.inside(s.across()) - len(indent)
	out, sign, more := panel{edge: rules, foot: none, do: o.do}, bit{"○ ", soft}, soft
	if o.on(chosen) {
		out.edge, out.side, sign, more = calm, calm, bit{"● ", Style{FG: calm, Bold: true}}, Style{FG: blue}
	}
	if o.do.Kind == Write || o.field != nil {
		sign.text = "✎ "
	}
	for i, l := range wrap(oneLine(o.title), w) {
		if i > 0 {
			sign.text = indent
		}
		out.lines = append(out.lines, left(sign, bit{l, strong}))
	}
	add := func(text string, look Style) {
		for _, l := range wrap(oneLine(text), w) {
			out.lines = append(out.lines, left(bit{indent + l, look}))
		}
	}
	if o.field != nil {
		out.do = Action{}
		out.lines = append(out.lines, typing(*o.field, w)...)
	}
	if o.more != "" {
		add(o.more, more)
	}
	if o.given != "" {
		add(o.given, Style{FG: good})
	}
	return out
}

// typing is the rows of a field with the cursor in it.
func typing(field Field, w int) (out []ends) {
	const indent = "  "
	at := Style{FG: ink, BG: calm}
	if field.Before+field.After == "" {
		return []ends{left(bit{indent, soft}, bit{" ", at}, bit{"write it here", soft})}
	}
	rows, y, x := field.lay(w)
	for i, r := range rows {
		if i != y {
			out = append(out, left(bit{indent + r, normal}))
			continue
		}
		used, from, on := 0, 0, ""
		for p, n := range parts(r) {
			if used >= x {
				on = p
				break
			}
			used, from = used+n, from+len(p)
		}
		out = append(out, left(bit{indent + r[:from], normal}, bit{cmp.Or(on, " "), at}, bit{r[from+len(on):], normal}))
	}
	return out
}

// refusal is what is on the screen of a session, or what it asks, and why that has no answers here.
func refusal(t talk) []core.Paragraph {
	var seen []string
	for _, l := range t.p.Seen.Lines {
		seen = append(seen, strings.TrimRight(l.Text, " "))
	}
	text := strings.Trim(strings.Join(seen, "\n"), "\n")
	if text == "" {
		text = said(t.Session)
	}
	if t.p.Refusal == "" && t.p.Request != "" {
		text = flush(t.p.Request)
	}
	if text != "" {
		text += "\n\n"
	}
	ps := plain(text + "No answers: " + t.why)
	for i, p := range ps { // the pane there may be wider, and a broken line looks like two
		l := p.Spans[0].Text
		ps[i].Cut = l != "" && strings.Trim(l, "─━╌") == ""
	}
	return ps
}

// permission is what a session wants to do, in a box, and what it said before. All that the dialog says is there. Of a
// command it gives first what the command does, and that stands below the box.
func (s *sheet) permission(t talk) {
	lines := strings.Split(core.Readable(strings.Trim(flush(t.p.Request), "\n")), "\n")
	question := ""
	if n := len(lines) - 1; strings.HasSuffix(strings.TrimSpace(lines[n]), "?") {
		question, lines = strings.TrimSpace(lines[n]), lines[:n]
	}
	name, more, does, command := "IT ASKS FOR A PERMISSION", []bit(nil), "", 0
	if len(lines) > 0 {
		if rest, is := strings.CutPrefix(lines[0], "Bash command"); is {
			end := slices.Index(lines, "")
			if name = "IT WANTS TO RUN"; rest != "" {
				more = []bit{{strings.TrimPrefix(rest, " · "), soft}}
			}
			if lines = lines[1:]; end > 0 {
				does, lines = strings.Join(lines[:end-1], " "), lines[end:]
			}
			if command = slices.Index(lines, ""); command < 0 {
				command = len(lines)
			}
		}
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	s.label(name, more, nil)
	var box []core.Paragraph
	for i, l := range lines {
		look := core.Style{Bold: i < command || command == 0 && i == 0}
		box = append(box, core.Paragraph{Spans: []core.Span{{Text: l, Style: look}}})
	}
	if t.Folder != "" {
		for _, l := range []string{"", "session folder: " + short(t.Folder, s.v.Home)} {
			box = append(box, core.Paragraph{Spans: []core.Span{{Text: l, Dim: true}}})
		}
	}
	s.boxed(box, warm)
	if does != "" {
		s.beside("WHAT IT DOES", does)
	}
	if last := lastWords(t.Session); last != "" {
		s.beside("IT LAST SAID", last)
	}
	if question != "" {
		s.gap()
		for _, l := range wrap(question, s.W-3) {
			s.line(1, left(bit{l, strong}))
		}
	}
	var rest []string
	for _, r := range t.p.ByHand {
		rest = append(rest, "- "+oneLine(r))
	}
	if len(rest) > 0 {
		s.gap()
		s.words(plain("Only in its own pane:\n"+strings.Join(rest, "\n")), s.W)
	}
}

// beside is a line with its name in front of it, or as many rows as it needs.
func (s *sheet) beside(name, text string) {
	for i, l := range wrap(oneLine(text), max(8, s.W-3-Width(name)-2)) {
		first := bit{name, Style{FG: quiet, Bold: true}}
		if i > 0 {
			first.text = strings.Repeat(" ", Width(name))
		}
		s.line(1, left(first, bit{"  ", soft}, bit{l, Style{FG: softer}}))
	}
}

// boxed is a text with an edge around it.
func (s *sheet) boxed(list []core.Paragraph, edge Color) {
	in := &sheet{Frame: *blank(s.W-3, 0), v: s.v}
	in.words(list, s.W-3)
	s.grow(in.y + 2)
	s.outline(1, s.y, s.W-2, in.y+2, edge)
	for y := range in.y {
		for x := 2; x < min(in.W, s.W-4); x++ {
			s.Rows[s.y+1+y][x+1] = in.Rows[y][x]
		}
	}
	for _, b := range in.Taps {
		b.X, b.Y = b.X+1, b.Y+s.y+1
		s.Taps = append(s.Taps, b)
	}
	s.y += in.y + 2
}

// does is what a session does now, if it works, and what it said last.
func (s *sheet) does(v View, x core.Session) {
	text := v.Said
	if len(text) == 0 {
		text = plain(said(x))
	}
	var when []bit
	switch x.State {
	case core.Working:
		doing := []bit{{cmp.Or(oneLine(x.Now), "working"), strong}}
		if x.Agents > 0 {
			doing = append(doing, bit{count(x.Agents, "agent"), Style{FG: calm}})
		}
		name := bit{"NOW", Style{FG: quiet, Bold: true}}
		first := []bit{name, {"  ", soft}}
		if letters := s.letters(10); len(letters) > 0 {
			first = append(append(first, letters...), bit{"  ", soft})
		}
		used := length(first)
		for i, r := range pack(doing, " · ", max(12, s.W-3-used), 0) {
			if i > 0 {
				first = []bit{{strings.Repeat(" ", used), soft}}
			}
			s.line(1, left(append(first, r...)...))
		}
		s.gap()
	case core.AtRest:
		when = []bit{{agoText(s.v.Picture.Now, x.Since), soft}}
	}
	s.label("IT LAST SAID", nil, when)
	s.gap()
	s.words(text, min(s.W, lastRead))
	if x.NoTyping != "" && x.NoTyping != core.NoPane {
		s.gap()
		s.words(plain("Nothing can be sent: "+x.NoTyping), s.W)
	}
}

// letters change all the time while a session works, each one from a moment of its own on, in the colours of the name.
func (s *sheet) letters(n int) (out []bit) {
	if !s.v.Moves {
		return nil
	}
	const signs = "0123456789abcdefABCDEF~!@#$%^&*()+=_"
	at := s.v.Beat * 20 / Beats // each of them stays for three steps of a twentieth of a second
	for i := range n {
		if s.v.Beat%(8*Beats) < (i*7%11)*Beats/11 {
			out = append(out, bit{".", Style{FG: track}})
			continue
		}
		own := at - (at+i)%3
		k := (own*(i+3)*31 + i*17) % len(signs)
		out = append(out, bit{signs[max(0, k):][:1], Style{FG: shade(i, n, s.v.Beat)}})
	}
	return out
}

// placed is how many tiles stand beside each other.
func (s *sheet) placed(n int) int {
	switch {
	case s.W >= 110:
		return min(3, max(1, n))
	case s.W >= 70:
		return min(2, max(1, n))
	}
	return 1
}

// places are where the work of a session is: its pull request, its tasks and its worktree.
func (s *sheet) places(x core.Session) (out []panel) {
	p := s.v.Picture
	board, tasks := p.TasksOf(x)
	pull, pulls := p.PullOf(x)
	tree, trees := p.TreeOf(x)
	w := s.inside(s.placed(min(1, len(tasks)) + btoi(pulls) + btoi(trees)))
	if pulls {
		out = append(out, s.pullTile(pull, w))
	}
	switch len(tasks) {
	case 0:
	case 1:
		out = append(out, s.taskTile(board, tasks[0], w))
	default:
		t := panel{edge: rules, foot: none, do: openBoard(board), lines: []ends{leads(strings.ToUpper(count(len(tasks), "task")), "board ›")}}
		for _, x := range tasks {
			for i, l := range wrap(x.ID+" "+oneLine(x.Title), w) {
				t.lines = append(t.lines, taskLine(x.ID, l, i))
			}
		}
		out = append(out, t)
	}
	if trees {
		state := bit{"nothing that is not committed", soft}
		switch {
		case tree.Err != nil:
			state = bit{"✗ not read", Style{FG: bad}}
		case tree.Changed > 0:
			state = bit{"± " + count(tree.Changed, "file") + " not committed", Style{FG: warn}}
		}
		t := panel{edge: rules, foot: none, do: Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefChanges, Name: tree.Folder}}, lines: []ends{leads("WORKTREE", "open ›")}}
		for _, b := range []bit{{oneLine(tree.Branch), normal}, state} {
			for _, l := range wrap(b.text, w) {
				t.lines = append(t.lines, left(bit{l, b.Style}))
			}
		}
		out = append(out, t)
	}
	return out
}

// pullTile leads to an open pull request.
func (s *sheet) pullTile(pull core.Pull, w int) panel {
	look, t := tone(pull.Stage), panel{edge: rules, foot: none, do: Action{Kind: OpenRef, Ref: pull.Ref}, lines: []ends{leads("PULL REQUEST", "open ›")}}
	for i, l := range wrap(fmt.Sprintf("#%d %s", pull.Number, oneLine(pull.Title)), w-2) {
		sign := bit{"  ", look}
		if i == 0 {
			sign = s.v.sign(ofPull(pull))
		}
		t.lines = append(t.lines, left(sign, bit{l, normal}))
	}
	facts, signs := []bit{{stands(pull), Style{FG: look.FG}}}, []bit{{}, {}}
	if pull.Checks > 0 && pull.Stage == core.Running {
		signs[1] = s.v.sign(howFull(pull.Done, pull.Checks, true))
		facts = append(facts, bit{signs[1].text + fmt.Sprintf("%d of %d", pull.Done, pull.Checks), soft})
	}
	for _, r := range pack(facts, " · ", w-2, 0) {
		t.lines = append(t.lines, left(append([]bit{{"  ", soft}}, led(r, facts, signs)...)...))
	}
	return t
}

// leads is the first line of a tile: what it is, and that a tap leads there.
func leads(name, to string) ends {
	return ends{left: []bit{{name, Style{FG: quiet, Bold: true}}}, right: []bit{{to, Style{FG: softer}}}}
}

// taskTile leads to a task.
func (s *sheet) taskTile(b core.Board, t core.Task, w int) panel {
	out := panel{edge: rules, foot: none, do: openTask(b, t), lines: []ends{leads("TASK", "open ›")}}
	for i, l := range wrap(t.ID+" "+oneLine(t.Title), w) {
		out.lines = append(out.lines, taskLine(t.ID, l, i))
	}
	far, next := s.criteria(b, t, w, false)
	out.lines = append(append(out.lines, far...), next...)
	return out
}

// taskLine is a row of the name of a task, which begins with its number.
func taskLine(id, l string, row int) ends {
	if row == 0 && strings.HasPrefix(l, id) {
		return left(bit{id, Style{FG: calm, Bold: true}}, bit{l[len(id):], normal})
	}
	return left(bit{l, normal})
}
