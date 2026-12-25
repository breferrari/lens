package screen

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

func file(name string) core.Ref  { return core.Ref{Kind: core.RefFile, Name: name} }
func openFile(r core.Ref) Action { return Action{Kind: OpenRef, Ref: r} }
func says(l ...string) core.Document {
	d := core.Document{Title: "a title", Sub: "~/a"}
	for _, t := range l {
		d.Text = append(d.Text, core.Paragraph{Spans: []core.Span{{Text: t}}})
	}
	return d
}

func numbered(n int, cut bool) core.Document {
	d := core.Document{Title: "a title"}
	for i := range n {
		d.Text = append(d.Text, core.Paragraph{Cut: cut, Spans: []core.Span{{Text: fmt.Sprintf("line %d.", i+1)}}})
	}
	return d
}

func TestADocumentKeepsItsLooksWhenItBreaks(t *testing.T) {
	t.Parallel()
	bold := Style{FG: textFG, Bold: true}
	d := core.Document{Title: "a title", Sub: "~/a", Text: []core.Paragraph{
		{Indent: 2, Spans: []core.Span{{Text: "- one two "}, {Text: "three four", Style: bold}, {Text: " five"}}},
		{Cut: true, Spans: []core.Span{{Text: strings.Repeat("x", 90)}}},
	}}
	f := Draw(View{Doc: &d}, 18, 30) // 14 columns for the text
	has(t, f, "a title", "~/a", "  - one two\n    three four\n    five\n  xxxxxxxxxxxxxxx\n")
	for x, want := range map[int]Style{6: bold, 13: bold} {
		if got := f.Rows[4][x].Style; got != want {
			t.Errorf("column %d looks like %+v, want %+v", x, got, want)
		}
	}
	has(t, Draw(View{Doc: &d, Failed: "it is gone"}, 50, 40), "a title", "it is gone")
}

func TestADocumentOpensWhereItSays(t *testing.T) {
	t.Parallel()
	d := numbered(100, true)
	d.Mark, d.Start = 30, 22
	f := Draw(View{Doc: &d, Fresh: true, Scroll: 3}, 50, 40)
	if f.Scroll != 22 || !strings.Contains(f.String(), "\n ▌line 30.\n") || !f.Up || !f.Down || f.Page != 29 {
		t.Errorf("scroll %d, page %d:\n%s", f.Scroll, f.Page, f)
	}
	if f := Draw(View{Doc: &d, Scroll: 3}, 50, 40); f.Scroll != 3 {
		t.Errorf("later it is at %d, want 3", f.Scroll)
	}
	// The line counts, not the row.
	d = says(strings.Repeat("word ", 40), "here", "after")
	d.Text = append(d.Text, numbered(60, true).Text...)
	d.Start = 1
	if f := Draw(View{Doc: &d, Fresh: true}, 50, 40); !strings.HasPrefix(strings.Split(f.String(), "\n")[3], "  here") {
		t.Errorf("it does not open at its line:\n%s", f)
	}
}

func TestAListScrollsByWholeEntries(t *testing.T) {
	t.Parallel()
	d := core.Document{Title: "a title"}
	for i := range 20 {
		n := fmt.Sprintf("entry%d", i+1)
		d.Items = append(d.Items, core.Item{Title: n, Open: file(n)})
	}
	d.Items[1].Sub = "about it"
	f := Draw(View{Doc: &d}, 50, 40)
	has(t, f, "entry1 ", "about it", "entry20 ")
	if l := content(f); len(l) != 20 || l[2].Do != openFile(file("entry3")) || f.Up || f.Down {
		t.Errorf("step %d, page %d, up %v, down %v, %d entries", f.Step, f.Page, f.Up, f.Down, len(l))
	}
	d.Items[4].Sub = strings.Repeat("a lot about it ", 6) // now each has its name and below it what is said about it
	if f = Draw(View{Doc: &d}, 50, 40); f.Up || !f.Down || !strings.Contains(f.String(), "entry5 ") {
		t.Errorf("up %v, down %v:\n%s", f.Up, f.Down, f)
	}
	seen := map[Action]bool{}
	for y := 0; y < 200; y += f.Page {
		f := Draw(View{Doc: &d, Scroll: y}, 50, 40)
		if len(content(f)) < 5 {
			t.Fatalf("at %d there are %d entries", y, len(content(f)))
		}
		for _, a := range content(f) {
			seen[a.Do] = true
		}
	}
	if len(seen) != 20 {
		t.Errorf("%d entries can be reached, want 20", len(seen))
	}
}

func TestTappingAName(t *testing.T) {
	t.Parallel()
	d := says("See src/cart.ts:30 or #42 [[c]]", "b.md", "", "", "a very long line so that this/name/is/broken/in/two.go")
	f := Draw(View{Doc: &d}, 40, 40)
	cart := openFile(core.Ref{Kind: core.RefFile, Name: "src/cart.ts", Line: 30})
	issue := openFile(core.Ref{Kind: core.RefIssue, Name: "#42"})
	long := openFile(file("this/name/is/broken/in/two.go"))
	for _, c := range []struct {
		x, y int
		want Action
	}{
		{6, 3, cart}, {19, 3, cart}, // its first and last letter
		{34, 8, long}, {35, 8, Action{}}, // four columns beside it, and five
		{2, 3, openFile(file("b.md"))}, // the one below is nearer
		{24, 3, issue}, {26, 3, issue},
		{25, 4, issue}, // below it
		{28, 3, openFile(core.Ref{Kind: core.RefNote, Name: "c"})}, // though a number stands near
		{12, 4, cart}, // below it, where nothing else is near
		{3, 4, openFile(file("b.md"))},
		{3, 5, openFile(file("b.md"))},
		{3, 6, Action{}}, {39, 3, Action{}},
	} {
		got := Action{}
		if a := f.At(c.x, c.y); a != nil {
			got = a.Do
		}
		if got != c.want {
			t.Errorf("a tap at %d, %d does %+v, want %+v:\n%s", c.x, c.y, got, c.want, f)
		}
	}
	// A name on two rows is one name on both.
	n := 0
	for _, a := range f.Taps {
		if a.Do == long {
			n++
		}
	}
	narrow := Draw(View{Doc: &d}, 24, 40)
	m := 0
	for _, a := range narrow.Taps {
		if a.Do == long {
			m++
		}
	}
	if n != 1 || m != 2 {
		t.Errorf("the long name can be tapped in %d and %d places, want 1 and 2:\n%s", n, m, narrow)
	}
}

func TestNamesInWhatASessionSaid(t *testing.T) {
	t.Parallel()
	s := works
	s.Last = "I changed src/search.ts."
	f := Draw(View{Picture: picture(s), Session: "b"}, 50, 40)
	if got := does1(t, f, "src/search.ts"); got != openFile(file("src/search.ts")) {
		t.Errorf("a tap on the name does %+v:\n%s", got, f)
	}
}

func TestHomeListsWhatWasOpenedEarlier(t *testing.T) {
	t.Parallel()
	v := View{Picture: picture(works), Earlier: []Earlier{{Page: 7, Title: "cart.ts"}, {Page: 3, Title: "shelf/"}}}
	f := Draw(v, 50, 40)
	has(t, f, " MORE ", "│ cart.ts  opened earlier ", "│ shelf/  opened earlier ")
	if got := content(f)[2].Do; got != (Action{Kind: OpenEarlier, Page: 7}) || content(f)[0].Do.Kind != Quit {
		t.Errorf("got %+v", content(f))
	}
}

func TestItSaysThatItIsLooking(t *testing.T) {
	t.Parallel()
	f := Draw(View{Picture: picture(works), Note: "a note", Looking: true}, 50, 40)
	has(t, f, "looking…")
	if strings.Contains(f.String(), "a note") {
		t.Error("two notes at once")
	}
}

func TestADocumentNeverBreaks(t *testing.T) {
	t.Parallel()
	d := says("日本🙂e\u0301 long.name.ts", strings.Repeat("長い", 80), "", strings.Repeat("a/b.c ", 50))
	for i := range d.Text {
		d.Text[i].Indent = i * 9
	}
	d.Text = append(d.Text, core.Paragraph{Cut: true, Spans: d.Text[3].Spans})
	d.Mark = 2
	list := core.Document{Items: []core.Item{{Title: strings.Repeat("長い", 80), Open: file("a")}, {Title: "b", Sub: "c"}}}
	for w := range 121 {
		for h := range 50 {
			for _, d := range []*core.Document{&d, &list} {
				f := Draw(View{Doc: d, Scroll: h, Failed: strings.Repeat("no", h)}, w, h)
				for y, r := range f.Rows {
					n := 0
					for _, c := range r {
						n += Width(c.Text)
					}
					if n != w {
						t.Fatalf("at %d×%d row %d is %d wide", w, h, y, n)
					}
				}
			}
		}
	}
}

func TestActionsCanBeCompared(t *testing.T) {
	t.Parallel()
	if !reflect.TypeFor[Tap]().Comparable() {
		t.Error("a tap cannot be compared")
	}
}

// In a pane of a few rows the head has one row for the title and one for what is below it. A longer one says that it goes
// on.
func TestALowPaneShowsThatATitleGoesOn(t *testing.T) {
	t.Parallel()
	v := onTask(web, web.Tasks[2])
	v.Doc.Sub = "WEB-12 · In Progress · high · a project with quite a long name"
	rows := strings.Split(Draw(v, 46, 12).String(), "\n")
	for i, begins := range []string{" Keep the basket when somebody signs in", " WEB-12 · In Progress · high"} {
		if l := strings.TrimRight(rows[i], " "); !strings.HasPrefix(l, begins) || !strings.HasSuffix(l, "…") {
			t.Errorf("row %d is %q", i+1, l)
		}
	}
	if l := strings.TrimRight(strings.Split(Draw(v, 66, 12).String(), "\n")[0], " "); l != " "+web.Tasks[2].Title {
		t.Errorf("it has room, and is %q", l)
	}
}
