package screen

import (
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/reader"
)

const (
	goods = "What the shop sells:\n\n| Good | Price | Shelf |\n|:-----|--:|:-:|\n| Bread | 2 | left |\n| Olive oil | 14 | [[cellar]] |\n\nThat is all."
	long  = "| Step | What happens |\n|---|---|\n| Order | The baker reads the note, weighs the flour and lights the oven before the first guest comes in |\n| Pay | At the door |"
	bare  = "| | |\n|---|---|\n| Bread | 2 |\n| Olive oil | 14 |"
)

func marked(text string) *core.Document {
	return &core.Document{Title: "a title", Text: reader.Markdown(text)}
}

// body is the rows of a page below its title, without the bar.
func body(f *Frame) string {
	return strings.TrimRight(strings.Join(strings.Split(f.String(), "\n")[f.top:f.floor()], "\n"), "\n")
}

func TestATableIsDrawnAsOne(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		text string
		w, h int
		want string
	}{
		"as wide as it needs": {goods, 104, 40, `
  What the shop sells:

  Good      │ Price │   Shelf
  ──────────┼───────┼───────────
  Bread     │     2 │    left
  Olive oil │    14 │ [[cellar]]

  That is all.`},
		"nothing in the head": {bare, 50, 40, `
  Bread     │ 2
  Olive oil │ 14`},
		"a long cell": {long, 50, 40, `
  Step  │ What happens
  ──────┼───────────────────────────────────────
  Order │ The baker reads the note, weighs the
        │ flour and lights the oven before the
        │ first guest comes in
  ──────┼───────────────────────────────────────
  Pay   │ At the door`},
		"a long name in the head": {"|The name of the good|n|\n|-|-|\n|Bread|2|", 20, 40, `
  The name of  │ n
  the good     │
  ─────────────┼──
  Bread        │ 2`},
		"no room beside the edges": {"|a|b|c|d|e|f|\n|-|-|-|-|-|-|\n|g|h|i|j|k|l|", 16, 40, `
  a│b│c│d│e│f
  ─┼─┼─┼─┼─┼─
  g│h│i│j│k│l`},
		"more columns than there is room for": {"|a|b|c|d|e|f|\n|-|-|-|-|-|-|\n|g|h|i|j|k|l|", 12, 40, `
  a │ b │
  c │ d │
  e │ f
  g │ h │
  i │ j │
  k │ l`},
		"in a list": {"- one\n  | a | b |\n  |---|---|\n  | c | d |", 50, 40, `
  - one
    a │ b
    ──┼──
    c │ d`},
		"in a pane of a few rows": {bare, 50, 16, `
  Bread     │ 2
  Olive oil │ 14`},
	} {
		f := Draw(View{Doc: marked(c.text)}, c.w, c.h)
		if got := body(f); got != c.want[1:] {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got, c.want[1:])
		}
	}
}

func TestTheHeadOfATableStandsOut(t *testing.T) {
	t.Parallel()
	f := Draw(View{Doc: marked(goods)}, 50, 40)
	for y, want := range map[int]Style{5: {FG: textFG, Bold: true}, 6: {FG: rules}, 7: {FG: textFG}} {
		if got := f.Rows[y][2].Style; got != want {
			t.Errorf("row %d looks like %+v, want %+v:\n%s", y, got, want, f)
		}
	}
}

func TestANameInATableCanBeTapped(t *testing.T) {
	t.Parallel()
	d := marked("| Good | Where |\n|---|---|\n| Bread | in shelves/bakery/bread.md |")
	want := openFile(file("shelves/bakery/bread.md"))
	for w, rows := range map[int]int{50: 1, 24: 2} { // in a narrow pane it is broken in its cell
		f, n := Draw(View{Doc: d}, w, 40), 0
		for _, a := range f.Taps {
			if a.Do != want {
				continue
			}
			n++
			var there strings.Builder
			for _, c := range f.Rows[a.Y][a.X : a.X+a.W] {
				there.WriteString(c.Text)
			}
			if !strings.Contains("shelves/bakery/bread.md", there.String()) {
				t.Errorf("at %d a tap on %q opens it:\n%s", w, there.String(), f)
			}
		}
		if n < rows {
			t.Errorf("at %d the name can be tapped in %d places, want %d:\n%s", w, n, rows, f)
		}
	}
}

// A table is there whole wherever Lens draws markdown, on a phone too.
func TestATableIsDrawnWhereverThereIsMarkdown(t *testing.T) {
	t.Parallel()
	text := reader.Markdown(goods)
	pull := paperView(core.Ready, "can be merged", func(p *core.Paper, _ *core.Session) { p.Text = text })
	task := onTask(web, web.Tasks[2])
	task.Doc.Text = text
	task.Doc.Brief = &core.Brief{Criteria: make([]core.Paragraph, len(task.Doc.Task.Criteria)), Text: text}
	said := View{Picture: picture(rests), Session: rests.ID, Said: text}
	for name, v := range map[string]View{"pull request": pull, "task": task, "session": said} {
		for _, w := range []int{46, 50, 104, 160} {
			s := Draw(v, w, 120).String()
			for _, l := range []string{" Good      │ Price │   Shelf", " ──────────┼───────┼───────────", " Bread     │     2 │    left", " Olive oil │    14 │ [[cellar]]"} {
				if !strings.Contains(s, l) {
					t.Errorf("%s at %d: %q is not there:\n%s", name, w, l, s)
				}
			}
			if strings.Contains(s, "|") || strings.Contains(s, "--:") {
				t.Errorf("%s at %d: the source is there:\n%s", name, w, s)
			}
		}
	}
	for name, v := range map[string]View{"task": task, "session": said} { // a pane of a few rows
		if s := Draw(v, 50, 17).String(); !strings.Contains(s, "Good      │ Price │") {
			t.Errorf("%s in a low pane:\n%s", name, s)
		}
	}
}

// Every letter is there and every edge is in one column, whatever the width.
func TestTheGridOfATableHolds(t *testing.T) {
	t.Parallel()
	d := marked("| 日本の店 | Good | |\n|---|:-:|--:|\n| 長い長い長い長い | 🙂 e\u0301 averyveryverylongwordwithoutaspace | 1 |\n| a | b | ❤\ufe0f and more of it |")
	letters := func(s string) string {
		list := strings.Split(strings.Map(func(r rune) rune {
			if strings.ContainsRune(" \n│─┼", r) {
				return -1
			}
			return r
		}, s), "")
		slices.Sort(list)
		return strings.Join(list, "")
	}
	want := letters(body(Draw(View{Doc: d}, 120, 200)))
	for w := 14; w < 120; w++ {
		f := Draw(View{Doc: d}, w, 200)
		if got := letters(body(f)); got != want {
			t.Fatalf("at %d there is %q, want %q:\n%s", w, got, want, f)
		}
		edges := func(y int, signs string) (out []int) {
			for x, c := range f.Rows[y] {
				if c.Text != "" && strings.Contains(signs, c.Text) {
					out = append(out, x)
				}
			}
			return out
		}
		first := edges(f.top, "│")
		for y := range strings.Split(body(f), "\n") {
			if got := edges(f.top+y, "│┼"); len(got) != 2 || !slices.Equal(got, first) {
				t.Fatalf("at %d the edges of row %d are at %v, not %v:\n%s", w, y, got, first, f)
			}
		}
	}
	for w := range 14 { // it does not have to be read there, but nothing breaks
		Draw(View{Doc: d}, w, 40)
	}
}
