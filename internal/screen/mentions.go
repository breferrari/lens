package screen

import (
	"fmt"
	"path"
	"slices"
	"strings"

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

func (c chip) width(w int) int { return min(w-4, Width(oneLine(c.text))+2) }

func moreMentions(n int) chip { return chip{fmt.Sprintf("%d more", n), Action{Kind: AllMentions}} }

func opens(m core.Mention) chip { return chip{m.Text, Action{Kind: OpenRef, Ref: m.Ref}} }

// chipLines puts what is mentioned into lines. If they are too many, the last button says how many are left.
func chipLines(v View, w, most int) (lines [][]chip) {
	list := v.Picture.Mentions.Value
	x := w
	for _, m := range list {
		c := opens(m)
		if x+c.width(w) >= w {
			lines, x = append(lines, nil), 2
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
		x = 2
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

const mentionLines = 2 // before the last chip counts the rest

// mentions lists what the other panes mention, as chips coloured by what they are. The place for them has one height, so
// what is below does not move with every new name.
func (s *sheet) mentions() {
	p := s.v.Picture
	s.heading("MENTIONED IN YOUR OTHER PANES", 0, "")
	s.warnings(mentionFailures(p))
	s.gap()
	lines := chipLines(s.v, s.W, mentionLines)
	s.grow(2 * max(mentionLines, len(lines)))
	s.blocks = append(s.blocks, block{s.y - 1, s.y + 1, false}) // the gap and the first of them
	for i, l := range lines {
		x, y := 2, s.y+2*i
		for _, c := range l {
			w := c.width(s.W)
			s.fill(x, y, w, chipBG, line{c.text, Style{FG: s.colour(c)}}, false)
			s.Taps = append(s.Taps, Tap{X: x, Y: y - 1, W: w + 1, H: 2, Do: c.do}) // with the air above it, for a finger
			x += w + 1
		}
	}
	switch {
	case len(lines) > 0 || p.Mentions.Err != nil:
	case p.Mentions.Known():
		s.ends(2, s.y, s.W-4, left(bit{"Nothing recognisable in the other panes yet.", soft}))
	default:
		s.ends(2, s.y, s.W-4, left(bit{"Not looked yet.", soft}))
	}
	s.y += 2 * max(mentionLines, len(lines))
}

// colour is that of a pull request on Home if it is one of those, cyan for code, and plain for a text to read.
func (s *sheet) colour(c chip) Color {
	r := c.do.Ref
	if c.do.Kind != OpenRef {
		return softer
	}
	switch r.Kind {
	case core.RefIssue:
		for _, q := range s.v.Picture.Pulls() {
			if q.Ref == r || strings.HasSuffix(q.Ref.Name, r.Name) && (r.In == "" || slices.Contains(strings.Fields(r.In), q.Ref.In)) {
				return tone(q.Stage).FG
			}
		}
		return blue
	case core.RefFile:
		if r.Line == 0 && slices.Contains([]string{".md", ".txt", ".markdown"}, path.Ext(r.Name)) {
			return textFG
		}
		return calm
	case core.RefCommit:
		return lilac
	}
	return textFG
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
