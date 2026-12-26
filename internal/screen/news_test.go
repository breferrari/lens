package screen

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

var brings = []core.News{
	{Version: "v0.2.0", Headline: "Made up for a test", Notes: []core.Note{
		{Kind: "new", Text: "A first thing that is new and so long that it needs two rows."},
		{Kind: "fixed", You: true, Text: "Set the made-up thing again."},
		{Kind: "also", Text: "A kind that nobody knows."},
		{Kind: "better", Text: "A thing that is better."},
		{Kind: "fixed", Text: "A thing that is fixed."},
		{Kind: "new", Text: "A second thing that is new."},
	}},
	{Version: "v0.1.5", Notes: []core.Note{{Kind: "fixed", Text: "An older thing that is fixed."}}},
}

// told is a Home with a newer release that says what it brings.
func told(headline string) View { return could(Updating{Headline: headline}) }

func choosing() View {
	v := could(Updating{Headline: "Made up for a test", Chosen: "v0.2.0"})
	v.News, v.Back = &News{Version: "v0.2.0", This: "v0.1.0", Install: true, Releases: brings}, true
	return v
}

func came(c Came) View {
	v := View{Picture: picture(asks, works)}
	v.Came = &c
	return v
}

func TestTheTileHasTheHeadline(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 47, 50, 110, 137, 288} {
		f := Draw(told("Made up for a test"), w, 60)
		if got := readable(f); !strings.Contains(got, "▲ Lens v0.2.0 is out · Made up for a test") || !strings.Contains(got, "update ›") {
			t.Errorf("%d columns:\n%s", w, f)
		}
		if head := rowsOf(f, 3); strings.Contains(head, "Made up") {
			t.Errorf("%d columns: the header has it too:\n%s", w, head)
		}
		has(t, Draw(told("Made up for a test"), w, 17), "▲ Lens v0.2.0 is out · Made up")
		if got, want := Draw(told(""), w, 60).String(), Draw(could(Updating{}), w, 60).String(); got != want || strings.Contains(got, "out ·") {
			t.Errorf("%d columns: without a headline it is\n%s", w, got)
		}
	}
	// A long one is cut, and never moves the rest far down.
	f := Draw(told(strings.Repeat("long ", 200)), 46, 60)
	if n := strings.Count(f.String(), "long"); n == 0 || n > 16 || !strings.Contains(f.String(), "…") {
		t.Errorf("it is there %d times:\n%s", n, f)
	}
}

// The whole page, however long the pane is: by release, then what the user has to do, then by kind.
func TestThePageHasTheNotesAboveInstall(t *testing.T) {
	t.Parallel()
	want := []string{
		"Install Lens v0.2.0?", "It replaces this one (v0.1.0), and Lens starts again in this pane. The old one is kept beside it.",
		"v0.2.0", "Made up for a test",
		"YOU HAVE TO DO SOMETHING", "● Set the made-up thing again.",
		"NEW", "· A first thing that is new and so long that it needs two rows.", "· A second thing that is new.",
		"BETTER", "· A thing that is better.", "FIXED", "· A thing that is fixed.", "ALSO", "· A kind that nobody knows.",
		"v0.1.5", "FIXED", "· An older thing that is fixed.",
		"Install v0.2.0",
	}
	for _, w := range []int{46, 50, 110, 288} {
		f := Draw(choosing(), w, 70)
		text := readable(f)
		for _, x := range want {
			_, after, there := strings.Cut(text, x)
			if !there {
				t.Fatalf("%d columns: %q is missing or not in its place:\n%s", w, x, f)
			}
			text = after
		}
		if f.Down || strings.Contains(f.String(), "SESSIONS") {
			t.Errorf("%d columns: there is more than the page:\n%s", w, f)
		}
	}
}

// Install is there whole at every size and at every place of the page, and it is the only thing to tap above the bar.
func TestInstallIsInReachWithoutScrolling(t *testing.T) {
	t.Parallel()
	install := Action{Kind: InstallUpdate, Version: "v0.2.0"}
	for _, w := range []int{20, 30, 46, 50, 110} {
		for _, h := range []int{6, 10, 17, 18, 24, 29, 30, 40} {
			p := pages{choosing(), w, h, map[int]*Frame{}}
			seen := ""
			for n, f := range p.all {
				seen += strings.Join(strings.Fields(f.String()), " ")
				i := slices.IndexFunc(f.Taps, func(a Tap) bool { return a.Do == install })
				if i < 0 || !strings.Contains(f.String(), "Install v0.2.0") {
					t.Fatalf("%d by %d, scrolled by %d: Install is not there\n%s", w, h, n, f)
				}
				if a := f.Taps[i]; a.Y < 0 || a.Y+a.H > f.floor()+1 || a.W < w-2 {
					t.Errorf("%d by %d: the button is at %+v", w, h, a)
				}
				if len(content(f)) > 0 || len(updates(f)) != 1 {
					t.Errorf("%d by %d: something else can be tapped: %+v", w, h, f.Taps)
				}
			}
			for _, x := range []string{"older thing", "nobody knows"} {
				if w >= 46 && !strings.Contains(seen, x) {
					t.Errorf("%d by %d: %q cannot be reached", w, h, x)
				}
			}
		}
	}
}

func TestAPageOfNewsKeepsTheBar(t *testing.T) {
	t.Parallel()
	for _, h := range []int{17, 40} {
		f := Draw(choosing(), 50, h)
		for _, k := range []ActionKind{GoBack, GoHome} {
			if !slices.ContainsFunc(f.Taps, func(a Tap) bool { return a.Bar && a.Do.Kind == k }) {
				t.Errorf("%d rows: %q cannot be tapped:\n%s", h, k, f)
			}
		}
	}
}

// After an update the same page has nothing to install.
func TestThePageAfterAnUpdate(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 110} {
		v := View{Picture: picture(asks, works), Back: true, News: &News{Version: "v0.2.0", This: "v0.1.0", Releases: brings}}
		f := Draw(v, w, 70)
		text := readable(f)
		for _, x := range []string{"✓ Updated to v0.2.0", "It was v0.1.0 before.", "Set the made-up thing again.", "An older thing that is fixed."} {
			if !strings.Contains(text, x) {
				t.Errorf("%d columns: %q is missing:\n%s", w, x, f)
			}
		}
		if strings.Contains(text, "Install") || len(updates(f)) > 0 {
			t.Errorf("%d columns: it installs something:\n%s", w, f)
		}
	}
}

func TestHomeSaysThatLensWasUpdated(t *testing.T) {
	t.Parallel()
	read, hide := Action{Kind: ReadNews, Version: "v0.2.0"}, Action{Kind: HideNews, Version: "v0.2.0"}
	for _, w := range []int{20, 26, 32, 40, 46, 50, 110, 288} {
		for _, h := range []int{17, 60} {
			f := Draw(came(Came{Version: "v0.2.0", Headline: "Made up for a test", News: true}), w, h)
			if w >= 46 {
				if got := readable(f); !strings.Contains(got, "✓ Updated to v0.2.0") || !strings.Contains(got, "Made up f") || h == 60 && !strings.Contains(got, "Made up for a test") {
					t.Errorf("%d by %d:\n%s", w, h, f)
				}
			}
			for _, do := range []Action{read, hide} {
				i := slices.IndexFunc(f.Taps, func(a Tap) bool { return a.Do == do })
				if h < 18 && w < 40 && do == hide {
					continue // one button has the row
				}
				if i < 0 {
					t.Fatalf("%d by %d: %q cannot be tapped:\n%s", w, h, do.Kind, f)
				}
				if a := f.Taps[i]; f.At(a.X+a.W-1, a.Y).Do != do && do == hide || f.At(a.X, a.Y).Do != do || a.W < 5 {
					t.Errorf("%d by %d: %q is not where it is drawn", w, h, do.Kind)
				}
			}
			text := f.String()
			if h == 60 && (strings.Index(text, "● shop") > strings.Index(text, "UPDATE") || strings.Index(text, "UPDATE") > strings.Index(text, "SESSIONS")) {
				t.Errorf("%d columns: it is not where the tile was:\n%s", w, f)
			}

			// Nothing is known but the version: that is said, and it can still go away.
			f = Draw(came(Came{Version: "v0.2.0"}), w, h)
			if taps := updates(f); len(taps) != 1 || taps[0].Do != hide {
				t.Errorf("%d by %d: the taps are %+v:\n%s", w, h, taps, f)
			}
			if strings.Contains(f.String(), "·  ") || strings.Contains(f.String(), "read ›") {
				t.Errorf("%d by %d: it promises notes:\n%s", w, h, f)
			}
		}
	}
	// One line in a wide pane.
	has(t, Draw(came(Came{Version: "v0.2.0", Headline: "Made up for a test", News: true}), 110, 60), "✓ Updated to v0.2.0 · Made up for a test")
}

func TestTheTextOfNotesActsOnNothing(t *testing.T) {
	t.Parallel()
	const bad = "a\x1b[2J\x1b]52;c;aGk=\x07b\u009b1m\u202ec\u2066d\u200fe\x00\r\x08\nf"
	page := choosing()
	page.News = &News{Version: "v0.2.0", This: bad, Install: true, Releases: []core.News{{Version: bad, Headline: bad, Notes: []core.Note{{Kind: bad, You: true, Text: bad}, {Kind: bad, Text: bad}}}}}
	for name, v := range map[string]View{"the page": page, "the tile": told(bad), "after it": came(Came{Version: "v0.2.0", Headline: bad, News: true})} {
		for _, size := range [][2]int{{20, 6}, {46, 17}, {50, 40}, {104, 44}} {
			f := Draw(v, size[0], size[1])
			for _, row := range f.Rows {
				for _, c := range row {
					if c.Text != core.Readable(c.Text) || strings.Contains(c.Text, "\n") {
						t.Fatalf("%s at %v: a cell holds %q", name, size, c.Text)
					}
				}
			}
			if size[1] == 40 {
				has(t, f, "ab")
			}
		}
	}
}

func manyNews() View {
	v := choosing()
	v.News.Releases = nil
	for i := range 6 {
		n := core.News{Version: fmt.Sprintf("v0.%d.0", 9-i), Headline: "Made up for a test"}
		for k := range 8 {
			n.Notes = append(n.Notes, core.Note{Kind: []string{"new", "better", "fixed"}[k%3], You: k == 7, Text: strings.Repeat("some words ", 1+(i+k)%7)})
		}
		v.News.Releases = append(v.News.Releases, n)
	}
	return v
}
