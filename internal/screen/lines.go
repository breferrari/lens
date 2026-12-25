package screen

import (
	"cmp"
	"slices"
	"strings"
)

// row is one thing of a list without boxes. It takes one row in a wide pane, and two in a narrow one if there is more to
// say than its name.
type row struct {
	sign   bit
	name   bit
	path   bool   // the end of the name matters most
	kind   string // in a word or two: a narrow pane has it only if there is nothing else to say
	what   string
	state  bit    // how it stands, in a word or two
	from   string // the session that it comes from
	when   string
	act    bit // at the end, in place of the arrow
	do     Action
	inWhat bool // what it is says how it stands too
}

const (
	wideRows = 90 // columns from which all of one stands in one row
	nameRoom = 28 // for a name there, at least, before it is cut
	fromRoom = 16 // for the name of a session in a narrow pane
)

// rows puts them below each other. All of each can be tapped.
func (s *sheet) rows(list []row) {
	most := func(of func(r row) string) (n int) {
		for _, r := range list {
			n = max(n, Width(oneLine(of(r))))
		}
		return n
	}
	names := min(max(nameRoom, s.W/4), most(func(r row) string { return r.name.text }))
	kinds, acts := most(func(r row) string { return r.kind }), most(func(r row) string { return r.act.text })
	states, from, when := most(func(r row) string { return r.state.text }), most(func(r row) string { return r.from }), most(func(r row) string { return r.when })
	pad := func(text string, w int) string { return text + strings.Repeat(" ", max(0, w-Width(oneLine(text)))) }
	for _, r := range list {
		top, last := s.y, bit{" ›", soft}
		if r.act.text != "" {
			last = r.act
		}
		if s.W >= wideRows {
			var right []bit
			if states > 0 {
				right = append(right, bit{pad(r.state.text, states) + "  ", r.state.Style})
			}
			switch {
			case r.from != "":
				right = append(right, pill(r.from, calm, chipBG), bit{strings.Repeat(" ", from-Width(oneLine(r.from))), soft})
			case from > 0:
				right = append(right, bit{strings.Repeat(" ", from+2), soft})
			}
			if when > 0 {
				right = append(right, bit{strings.Repeat(" ", 2+when-Width(r.when)) + r.when, soft})
			}
			if n := acts - Width(last.text); n > 0 { // the times stay below each other
				right = append(right, bit{strings.Repeat(" ", n), soft})
			}
			l := []bit{r.sign, {" ", soft}, {pad(r.short(names), names) + "  ", r.name.Style}}
			if kinds > 0 {
				l = append(l, bit{pad(r.kind, kinds) + "  ", soft})
			}
			s.line(2, ends{left: append(l, bit{r.what, Style{FG: softer}}), right: append(right, last)})
		} else {
			right := []bit{{r.when, soft}, last}
			if r.act.text != "" && r.when != "" {
				right[0].text += " "
			}
			s.line(2, ends{left: []bit{r.sign, {" ", soft}, {r.short(s.W - 7 - length(right)), r.name.Style}}, right: right})
			r.what = cmp.Or(r.what, r.kind)
			if r.what != "" || r.state.text != "" || r.from != "" {
				right = nil
				if r.state.text != "" && !r.inWhat {
					right = append(right, bit{r.state.text, r.state.Style})
				}
				if r.from != "" {
					right = append(right, bit{" ", soft}, pill(clip(r.from, fromRoom), calm, chipBG))
				}
				s.line(4, ends{left: []bit{{r.what, Style{FG: softer}}}, right: right})
			}
		}
		s.blocks = append(s.blocks, block{top, s.y, nil})
		s.Taps = append(s.Taps, Tap{X: 1, Y: top, W: s.W - 2, H: s.y - top, Do: r.do})
	}
}

// inOne is what a pane that is very small has room for.
func (r row) inOne() string {
	if text := cmp.Or(r.what, r.kind); text != "" {
		return r.sign.text + " " + r.name.text + ": " + text
	}
	return r.sign.text + " " + r.name.text
}

// short is the name in so many columns. A path is cut at its start: the file is at its end.
func (r row) short(w int) string {
	text := oneLine(r.name.text)
	if !r.path || Width(text) <= w {
		return clip(text, w)
	}
	var all []string
	for p := range parts(text) {
		all = append(all, p)
	}
	n := 1
	for i, p := range slices.Backward(all) {
		if n += Width(p); n > w {
			return "…" + strings.Join(all[i+1:], "")
		}
	}
	return text
}

const labels = 15 // columns before the chips, for what they have in common

// labelled puts chips behind a word that says what they are, in at most so many rows, and tells how many had no room.
func (s *sheet) labelled(label string, list []chip, most int) (over int) {
	if len(list) == 0 {
		return 0
	}
	in := labels
	if s.W < 2*labels+10 {
		if label != "" {
			s.line(2, left(bit{label, soft}))
		}
		in = 2
	} else {
		s.grow(1)
		s.put(2, s.y, label, soft)
	}
	x, used := in, 1
	s.grow(1)
	for i, c := range list {
		w := min(s.W-in-2, c.width(s.W))
		if x > in && x+w >= s.W {
			if used == most {
				s.y++
				return len(list) - i
			}
			used++
			s.y++
			s.grow(1)
			x = in
		}
		s.fill(x, s.y, w, chipBG, line{c.text, c.Style}, false)
		if c.sign.text != "" {
			look := c.Style
			look.FG, look.BG = c.sign.FG, chipBG
			s.put(x+1, s.y, c.sign.text, look)
		}
		s.Taps = append(s.Taps, Tap{X: x, Y: s.y, W: w + 1, H: 1, Do: c.do})
		x += w + 1
	}
	s.y++
	return 0
}
