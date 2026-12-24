package claude

import (
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

// visible is a capture as the first look has it, without the lines above.
func (c capture) visible() capture {
	c.seen.Lines, c.seen.Above = c.seen.Lines[c.seen.Above:], 0
	return c
}

func TestALongPromptAsksForTheLinesAbove(t *testing.T) {
	t.Parallel()
	for name, n := range map[string]int{"long-file": 87, "long-change": 50, "long-file-resized": 27} {
		p := load(t)[name].visible().read()
		if p.Above != n || p.Refusal != hidden || len(p.Answers) > 0 {
			t.Errorf("%s: it asks for %d lines, with %q and %d answers", name, p.Above, p.Refusal, len(p.Answers))
		}
	}
	p := load(t)["long-file"].read()
	if !strings.HasPrefix(p.Request, "Create file\nplants.md\n") || !strings.Contains(p.Request, " 1 # Plants\n") || !strings.Contains(p.Request, "62 60. Marigolds") || strings.Contains(p.Request, "more lines") {
		t.Errorf("the request is not whole:\n%s", p.Request)
	}
	if lines, ok := p.Part.Of(p.Seen); !ok || !strings.HasPrefix(lines[0].Text, "────") || !strings.Contains(texts(lines), "↑ 87 more lines") {
		t.Error("what is compared before typing is not all of the prompt")
	}
}

// The ways to get the wrong lines: too many, too few, one gone, one twice, the beginning of another prompt.
func TestInvariant2LinesAboveThatDoNotFitAreNotOffered(t *testing.T) {
	t.Parallel()
	all := load(t)
	for _, name := range []string{"long-file", "long-change"} {
		c := all[name]
		try := func(what string, i int, lines []core.Line, above int) {
			t.Helper()
			x := c
			x.seen.Lines, x.seen.Above = lines, above
			if p := x.read(); p.Refusal == "" || len(p.Answers) > 0 || p.Part != (core.Part{}) || p.Above != 0 {
				t.Errorf("%s, %s at %d: got %q with %v, and it asks for %d lines", name, what, i, p.Refusal, offered(p), p.Above)
			}
		}
		l, n, other := c.seen.Lines, c.seen.Above, []core.Line{{}}
		try("fewer lines than asked for", 0, l[1:], n-1)
		try("more lines than asked for", 0, slices.Concat(other, l), n+1)
		for i := range n {
			try("a line is gone, and one more above", i, slices.Concat(other, l[:i], l[i+1:]), n)
			if i > 0 {
				try("a line is there twice, and the first is gone", i, slices.Concat(l[1:i+1], l[i:]), n)
			}
		}
	}
	c := all["long-file"]
	c.seen.Lines = slices.Concat(all["long-change"].seen.Lines[:20], c.seen.Lines[20:])
	if p := c.read(); p.Refusal == "" {
		t.Error("the beginning of another prompt was taken")
	}
}
