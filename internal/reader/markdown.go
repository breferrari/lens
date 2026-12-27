package reader

import (
	"regexp"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

var (
	link    = core.Style{FG: palette(6)}
	heading = core.Style{FG: palette(6), Bold: true}
	code    = core.Style{FG: palette(3)}
	block   = core.Style{FG: palette(2)}

	front   = regexp.MustCompile(`^---\n(?s:.*?)\n---\n`)
	comment = regexp.MustCompile(`(?s)<!--.*?-->`)
	fence   = regexp.MustCompile("^\\s*```")
	head    = regexp.MustCompile(`^#+\s+(.*)`)
	marker  = regexp.MustCompile(`^\s*(?:(?:[-*]|\d+\.|>)\s+)?`)
	marks   = regexp.MustCompile("`([^`]+)`|\\*\\*([^*]+)\\*\\*|(\\[\\[[^\\]]+\\]\\])|(?:^|[\\s(])(#\\d+)\\b")
)

// Markdown makes lines of a text from outside. Like the prototype it leaves the marks of lists and quotes in place.
func Markdown(text string) (out []core.Paragraph) {
	text = comment.ReplaceAllString(front.ReplaceAllString(core.Readable(text), ""), "")
	inside := false
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		if fence.MatchString(l) {
			inside = !inside
			continue
		}
		if inside {
			out = append(out, core.Paragraph{Spans: []core.Span{{Text: "  " + l, Style: block}}, Cut: true})
			continue
		}
		if p, n := table(lines[i:]); n > 0 {
			out = append(out, p)
			i += n - 1
			continue
		}
		if h := head.FindStringSubmatch(l); h != nil {
			out = append(out, core.Paragraph{}, core.Paragraph{Spans: []core.Span{{Text: h[1], Style: heading}}})
			continue
		}
		out = append(out, core.Paragraph{Spans: ink(nil, l, core.Style{}), Indent: len(marker.FindString(l))})
	}
	return out
}

// ink takes the marks out of a line and gives what they stood for.
func ink(out []core.Span, l string, st core.Style) []core.Span {
	add := func(text string, st core.Style) {
		if text != "" {
			out = append(out, core.Span{Text: text, Style: st})
		}
	}
	at := 0
	for _, m := range marks.FindAllStringSubmatchIndex(l, -1) {
		switch {
		case m[2] >= 0:
			add(l[at:m[0]], st)
			add(l[m[2]:m[3]], core.Style{FG: code.FG, Bold: st.Bold})
			at = m[1]
		case m[4] >= 0:
			add(l[at:m[0]], st)
			out = ink(out, l[m[4]:m[5]], core.Style{Bold: true})
			at = m[1]
		default:
			i := max(m[6], m[8]) // a note, or the number of an issue
			add(l[at:i], st)
			add(l[i:m[1]], core.Style{FG: link.FG, Bold: st.Bold})
			at = m[1]
		}
	}
	add(l[at:], st)
	return out
}
