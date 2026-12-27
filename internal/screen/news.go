package screen

import (
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// News is a page with what releases bring: before one of them is installed, or after it was.
type News struct {
	Version  string
	This     string // the Lens that it replaces or replaced, in words
	Install  bool   // the page has the button that installs it
	Releases []core.News
}

// Came says on Home that an update started this Lens.
type Came struct {
	Version  string
	Headline string // or "" if Lens does not know it
	News     bool   // there are notes to read
}

var done = bit{"✓ ", Style{FG: good, Bold: true}}

func nowIs(version string) string { return "Updated to " + version }

// behindName is a headline as it stands behind the name of its release.
func behindName(headline string) string {
	if headline = oneLine(headline); headline != "" {
		return " · " + headline
	}
	return ""
}

// headed is the name of a release behind a sign, and its headline if it has one. Together they take at most two rows.
func headed(sign bit, name, headline string, w int) (out []ends) {
	if headline = behindName(headline); headline == "" {
		return []ends{left(sign, bit{name, strong})}
	}
	name = oneLine(name)
	for i, l := range inTwo(name+headline, w-Width(sign.text)) {
		row := []bit{sign, {l, normal}}
		if rest, whole := strings.CutPrefix(l, name); whole && i == 0 {
			row = []bit{sign, {name, strong}, {rest, normal}}
		}
		out = append(out, left(row...))
		sign.text = strings.Repeat(" ", Width(sign.text))
	}
	return out
}

func (n News) acts() []act {
	if !n.Install {
		return nil
	}
	u := core.Update{Version: n.Version}
	return []act{{name: oneLine(installs(u)), do: Action{Kind: InstallUpdate, Version: n.Version}, main: true}}
}

// news draws that page. The button stays below it while the notes scroll.
func (f *Frame) news(v View) {
	n := *v.News
	s := &sheet{Frame: *blank(f.W, 0), v: v}
	sign, name, says := done, nowIs(n.Version), "It was "+n.This+" before."
	if n.Install {
		sign, name, says = newer, "Install Lens "+n.Version+"?", replaces(core.Update{Version: n.Version, This: n.This})
	}
	if barHeight(f.H) == 1 { // no room for a card
		s.line(1, left(sign, bit{name, strong}))
		for _, l := range wrap(oneLine(says), s.W-4) {
			s.line(2, left(bit{l, normal}))
		}
	} else {
		const indent = "  " // as wide as the sign
		card := panel{edge: rules, side: sign.FG, foot: none, lines: []ends{left(sign, bit{name, strong})}}
		card.lines = append(card.lines, inLines(says, normal, s.inside(1), indent)...)
		s.panels([]panel{card}, 1)
	}
	for _, r := range n.Releases {
		s.gap()
		s.release(r)
	}
	end := max(0, f.floor()-f.taken)
	f.show(s, 0, end)
	if list := n.acts(); len(list) > 0 {
		f.acts(list, 1, "", end)
	}
}

// parts of a release are in the order of the changelog. What the user has to do comes first, whatever its kind is.
var partsOfNews = []struct{ kind, name string }{{"new", "NEW"}, {"better", "BETTER"}, {"fixed", "FIXED"}, {"", "ALSO"}}

// release has what one release says: its headline and its notes by kind.
func (s *sheet) release(r core.News) {
	s.heading(oneLine(r.Version), 0, "")
	w := min(s.W, lastRead)
	for _, l := range wrap(oneLine(r.Headline), w-2) {
		if l != "" {
			s.line(1, left(bit{l, strong}))
		}
	}
	part := func(name string, head Style, sign bit, look Style, list []core.Note) {
		if len(list) == 0 {
			return
		}
		s.gap()
		s.under(name, head)
		for _, n := range list {
			from, sign := s.y, sign
			for _, l := range wrap(oneLine(n.Text), w-4) { // as wide as a note may be, on a phone
				s.grow(1)
				s.put(s.put(1, s.y, sign.text, sign.Style), s.y, l, look)
				s.y++
				sign.text = "  "
			}
			s.blocks = append(s.blocks, block{from, s.y, nil})
		}
	}
	of := func(is func(core.Note) bool) []core.Note {
		return slices.DeleteFunc(slices.Clone(r.Notes), func(n core.Note) bool { return !is(n) })
	}
	known := func(kind string) bool {
		return slices.ContainsFunc(partsOfNews, func(p struct{ kind, name string }) bool { return p.kind == kind })
	}
	part("YOU HAVE TO DO SOMETHING", Style{FG: warm, Bold: true}, bit{"● ", Style{FG: warm}}, strong, of(func(n core.Note) bool { return n.You }))
	for _, p := range partsOfNews {
		part(p.name, Style{FG: quiet, Bold: true}, bit{"· ", soft}, normal, of(func(n core.Note) bool {
			return !n.You && (n.Kind == p.kind || p.kind == "" && !known(n.Kind))
		}))
	}
}

// under is the name of a part of a list. It never ends a page alone.
func (s *sheet) under(name string, look Style) {
	if s.headings == nil {
		s.headings = map[int]bool{}
	}
	s.headings[s.y] = true
	s.line(1, left(bit{name, look}))
}

const hide = " dismiss "

// came is the line that says that Lens was updated, in the place of the tile. A tap on it opens what is new, and the button
// at its end puts it away.
func (s *sheet) came() {
	c := s.v.Came
	if c == nil {
		return
	}
	const in = 2
	w, top, name, headline := s.W-2-in, s.y, nowIs(oneLine(c.Version)), behindName(c.Headline)
	button := bit{hide, Style{FG: softer, BG: chipBG}}
	right := []bit{button}
	if c.News && Width(done.text+name)+1+Width("read › "+hide) <= w {
		right = []bit{{"read › ", Style{FG: softer}}, button}
	}
	switch room := w - 1 - length(right); {
	case Width(done.text+name+headline) <= room:
		s.line(in, ends{left: []bit{done, {name, strong}, {headline, normal}}, right: right})
		headline = ""
	case Width(done.text+name) <= room:
		s.line(in, ends{left: []bit{done, {name, strong}}, right: right})
	default: // the button is below, so that the version is whole
		s.line(in, left(done, bit{name, strong}))
		s.line(in, ends{right: right})
	}
	at := s.y - 1
	if headline != "" {
		for _, l := range inTwo(c.Headline, w-2) {
			s.line(in+2, left(bit{l, normal}))
		}
	}
	s.blocks = append(s.blocks, block{top, s.y, nil})
	if c.News {
		s.Taps = append(s.Taps, Tap{X: 1, Y: top, W: s.W - 2, H: s.y - top, Do: Action{Kind: ReadNews, Version: c.Version}})
	}
	s.Taps = append(s.Taps, Tap{X: s.W - 3 - len(hide), Y: at, W: len(hide) + 2, H: 2, Do: Action{Kind: HideNews, Version: c.Version}})
}

// shortCame is the same in a low pane, in one row. If that has no room for two buttons, its only one reads what is new.
func (s *sheet) shortCame() {
	c := s.v.Came
	if c == nil {
		return
	}
	w, do := s.W-2, Action{Kind: HideNews, Version: c.Version}
	s.grow(1)
	if s.W >= 40 || !c.News {
		w -= len(hide) + 1
		s.tile(2+w, s.y, len(hide), 1, chipBG, []line{{strings.TrimSpace(hide), Style{FG: softer}}}, do)
	}
	text := line{done.text + nowIs(c.Version) + behindName(c.Headline), Style{Bold: true, FG: good}}
	if c.News {
		s.tile(1, s.y, w, 1, chipBG, []line{text}, Action{Kind: ReadNews, Version: c.Version})
	} else {
		s.block(1, s.y, w, 1, chipBG, []line{text}, false)
	}
	s.y++
}
