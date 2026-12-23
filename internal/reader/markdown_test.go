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
