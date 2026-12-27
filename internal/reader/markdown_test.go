package reader

import (
	"reflect"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

func TestMarkdown(t *testing.T) {
	t.Parallel()
	p := func(indent int, s ...core.Span) core.Paragraph { return core.Paragraph{Spans: s, Indent: indent} }
	s := func(text string, st core.Style) core.Span { return core.Span{Text: text, Style: st} }
	plain := core.Style{}
	bold := core.Style{Bold: true}
	for in, want := range map[string][]core.Paragraph{
		"---\nstatus: draft\n---\na":   {p(0, s("a", plain))},
		"a <!-- not\nshown -->b":       {p(0, s("a b", plain))},
		"## A `b`":                     {p(0), p(0, s("A `b`", heading))},
		"- a `b` c":                    {p(2, s("- a ", plain), s("b", code), s(" c", plain))},
		"  12. a":                      {p(6, s("  12. a", plain))},
		"> a":                          {p(2, s("> a", plain))},
		"**a** b":                      {p(0, s("a", bold), s(" b", plain))},
		"**a `b` c**":                  {p(0, s("a ", bold), s("b", core.Style{Bold: true, FG: code.FG}), s(" c", bold))},
		"[[a note]] and (#12) a#3":     {p(0, s("[[a note]]", link), s(" and (", plain), s("#12", link), s(") a#3", plain))},
		"```ts\n- **a**\n```\nb":       {{Spans: []core.Span{s("  - **a**", block)}, Cut: true}, p(0, s("b", plain))},
		"a ` b ** c [[ d":              {p(0, s("a ` b ** c [[ d", plain))},
		"":                             {p(0)},
		"a\n\nb\n":                     {p(0, s("a", plain)), p(0), p(0, s("b", plain)), p(0)},
		"--- \nno front matter\n---\n": {p(0, s("--- ", plain)), p(0, s("no front matter", plain)), p(0, s("---", plain)), p(0)},
	} {
		if got := Markdown(in); !reflect.DeepEqual(got, want) {
			t.Errorf("%q:\n got %+v\nwant %+v", in, got, want)
		}
	}
}

func TestMarkdownTable(t *testing.T) {
	t.Parallel()
	bold := core.Style{Bold: true}
	cell := func(text string, st core.Style) []core.Span {
		if text == "" {
			return nil
		}
		return []core.Span{{Text: text, Style: st}}
	}
	row := func(st core.Style, cells ...string) (out [][]core.Span) {
		for _, c := range cells {
			out = append(out, cell(c, st))
		}
		return out
	}
	table := func(head [][]core.Span, columns []core.Align, rows ...[][]core.Span) core.Paragraph {
		return core.Paragraph{Table: &core.Table{Head: head, Rows: rows, Columns: columns}}
	}
	text := func(l string) core.Paragraph { return core.Paragraph{Spans: cell(l, core.Style{})} }
	plain, two := core.Style{}, make([]core.Align, 2)
	small := table(row(bold, "a", "b"), two, row(plain, "c", "d"))
	for name, c := range map[string]struct {
		in   string
		want []core.Paragraph
	}{
		"between texts":             {"x\n| a | b |\n|---|---|\n| c | d |\n\ny", []core.Paragraph{text("x"), small, text(""), text("y")}},
		"no pipes at the ends":      {"a | b\n- | :-\nc | d", []core.Paragraph{text("a | b"), {Spans: cell("- | :-", plain), Indent: 2}, text("c | d")}},
		"none, with longer rules":   {"a | b\n--- | ---\nc | d", []core.Paragraph{small}},
		"alignment":                 {"|a|b|c|\n|:-|:-:|-:|", []core.Paragraph{table(row(bold, "a", "b", "c"), []core.Align{core.AlignLeft, core.AlignMiddle, core.AlignRight})}},
		"nothing in the head":       {"| | |\n|---|---|\n| c | d |", []core.Paragraph{table(nil, two, row(plain, "c", "d"))}},
		"too few and too many":      {"|a|b|\n|---|---|\n|c|\n|c|d|e|", []core.Paragraph{table(row(bold, "a", "b"), two, row(plain, "c", ""), row(plain, "c", "d"))}},
		"a pipe in a cell":          {"|a|b|\n|---|---|\n|c \\| `x\\|y`|d\\||", []core.Paragraph{table(row(bold, "a", "b"), two, [][]core.Span{{{Text: "c | "}, {Text: "x|y", Style: code}}, cell("d|", plain)})}},
		"one column":                {"|a|\n|---|\n|c|", []core.Paragraph{table(row(bold, "a"), make([]core.Align, 1), row(plain, "c"))}},
		"moved in":                  {"  |a|b|\n  |---|---|\n  |c|d|", []core.Paragraph{{Table: small.Table, Indent: 2}}},
		"a list ends it":            {"|a|b|\n|---|---|\n|c|d|\n- e | f", []core.Paragraph{small, {Spans: cell("- e | f", plain), Indent: 2}}},
		"a heading ends it":         {"|a|b|\n|---|---|\n|c|d|\n# e", []core.Paragraph{small, {}, {Spans: cell("e", heading)}}},
		"a line ends it":            {"|a|b|\n|---|---|\n|c|d|\n---", []core.Paragraph{small, text("---")}},
		"a tag ends it":             {"|a|b|\n|---|---|\n|c|d|\n</details>", []core.Paragraph{small, text("</details>")}},
		"other counts are no table": {"|a|b|\n|---|\n|c|d|", []core.Paragraph{text("|a|b|"), text("|---|"), text("|c|d|")}},
		"no rule is no table":       {"|a|b|\n|c|d|", []core.Paragraph{text("|a|b|"), text("|c|d|")}},
		"a rule alone is no table":  {"|---|---|\n\na\n---", []core.Paragraph{text("|---|---|"), text(""), text("a"), text("---")}},
		"code is no table":          {"```\n|a|b|\n|---|---|\n```", []core.Paragraph{{Spans: cell("  |a|b|", block), Cut: true}, {Spans: cell("  |---|---|", block), Cut: true}}},
		"nor is it four columns in": {"    |a|\n    |---|", []core.Paragraph{{Spans: cell("    |a|", plain), Indent: 4}, {Spans: cell("    |---|", plain), Indent: 4}}},
	} {
		if got := Markdown(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", name, got, c.want)
		}
	}
}

func TestReadStyles(t *testing.T) {
	t.Parallel()
	red := core.Color{Kind: core.Palette, R: 1}
	for in, want := range map[string][]core.Span{
		"a":                              {{Text: "a"}},
		"\x1b[31ma\x1b[31mb\x1b[0mc":     {{Text: "ab", FG: red}, {Text: "c"}},
		"\x1b[1;4;3;2ma\x1b[22;23;24mb":  {{Text: "a", Bold: true, Dim: true, Italic: true, Underline: true}, {Text: "b"}},
		"\x1b[38;2;1;2;3ma\x1b[39mb":     {{Text: "a", FG: core.Color{Kind: core.Exact, R: 1, G: 2, B: 3}}, {Text: "b"}},
		"\x1b[48;5;200;1ma\x1b[49;22mb":  {{Text: "a", BG: core.Color{Kind: core.Palette, R: 200}, Bold: true}, {Text: "b"}},
		"\x1b[91;41ma\x1b[mb":            {{Text: "a", FG: core.Color{Kind: core.Palette, R: 9}, BG: red}, {Text: "b"}},
		"\x1b[38;5ma\x1b[38;5;999mb":     {{Text: "ab"}},
		"\x1b[38;2;1mc\x1b[38m\x1b[99md": {{Text: "cd"}},
		"\x1b[2Ja\x1b]0;x\x07b\x1b[1":    {{Text: "ab"}},
	} {
		if got := styled(in); !reflect.DeepEqual(got, want) {
			t.Errorf("%q:\n got %+v\nwant %+v", in, got, want)
		}
	}
}
