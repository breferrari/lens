package reader

import (
	"regexp"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

var (
	underHead = regexp.MustCompile(`^ {0,3}\|?\s*:?-+:?\s*(?:\|\s*:?-+:?\s*)*\|?\s*$`)
	// begins is a line that is something else, whatever stands before it: a heading, a quote, a list, code, a rule or a tag.
	begins = regexp.MustCompile("^\\s*(?:#{1,6}\\s|>|[-*+]\\s|\\d+[.)]\\s|```|~~~|(?:-\\s*){3,}$|(?:\\*\\s*){3,}$|(?:_\\s*){3,}$|(?i:</?(?:details|summary|div|p|table|h[1-6]|ul|ol|hr)\\b))")
)

// table reads the table that a text begins with, by the rule of GitHub, and says how many lines it has. It has none if that
// is no table.
func table(lines []string) (p core.Paragraph, n int) {
	if len(lines) < 2 || !underHead.MatchString(lines[1]) || !strings.ContainsAny(lines[1], "|:") || begins.MatchString(lines[0]) || begins.MatchString(lines[1]) {
		return p, 0
	}
	in := len(lines[0]) - len(strings.TrimLeft(lines[0], " "))
	head, under := cells(lines[0]), cells(lines[1])
	if in > 3 || strings.TrimSpace(lines[0]) == "" || len(head) != len(under) { // further in it is code
		return p, 0
	}
	t := &core.Table{}
	for _, c := range under {
		side := core.AlignLeft
		switch {
		case strings.HasPrefix(c, ":") && strings.HasSuffix(c, ":"):
			side = core.AlignMiddle
		case strings.HasSuffix(c, ":"):
			side = core.AlignRight
		}
		t.Columns = append(t.Columns, side)
	}
	inked := func(list []string, st core.Style) [][]core.Span {
		out := make([][]core.Span, len(under)) // a cell too many is left out, as on GitHub
		for i := range min(len(out), len(list)) {
			out[i] = ink(nil, list[i], st)
		}
		return out
	}
	if slices.ContainsFunc(head, func(c string) bool { return c != "" }) {
		t.Head = inked(head, core.Style{Bold: true})
	}
	n = 2
	for ; n < len(lines) && strings.TrimSpace(lines[n]) != "" && !begins.MatchString(lines[n]); n++ {
		t.Rows = append(t.Rows, inked(cells(lines[n]), core.Style{}))
	}
	return core.Paragraph{Table: t, Indent: in}, n
}

// cells takes a row apart. A pipe with a backslash before it is one that is read.
func cells(l string) (out []string) {
	l = strings.TrimPrefix(strings.TrimSpace(l), "|")
	from := 0
	add := func(to int) {
		out = append(out, strings.TrimSpace(strings.ReplaceAll(l[from:to], `\|`, "|")))
		from = to + 1
	}
	for i := range len(l) {
		if l[i] == '|' && (i == 0 || l[i-1] != '\\') {
			add(i)
		}
	}
	if from < len(l) || len(out) == 0 {
		add(len(l))
	}
	return out
}
