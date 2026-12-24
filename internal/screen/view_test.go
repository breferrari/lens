package screen

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

func TestBar(t *testing.T) {
	t.Parallel()
	can := core.Abilities{core.Zoom: "", core.Follow: ""}
	for _, size := range [][2]int{{50, 40}, {69, 20}, {70, 40}, {104, 44}, {104, 16}} {
		f := Draw(View{Picture: picture(asks, works), Can: can, Session: "b", Back: true, Next: true, Note: "a note"}, size[0], size[1])
		has(t, f, "Back", "Next", "Home", "Full", "Follow", "a note", "1")
		var got []ActionKind
		for _, a := range f.Taps {
			if !a.Bar {
				continue
			}
			got = append(got, a.Do.Kind)
			if a.W < 6 || a.Y+a.H != f.H || a.X+a.W > f.W-1 {
				t.Errorf("at %v the button %+v is too small or outside", size, a)
			}
		}
		// Nothing to scroll, so Up and Down are off.
		if want := []ActionKind{GoBack, GoNext, GoHome, FillWindow, ToggleFollow}; !reflect.DeepEqual(got, want) {
			t.Errorf("at %v got the buttons %v, want %v", size, got, want)
		}
	}

	// On Home there is nowhere to go back to, and what the terminal cannot do is off but says why when tapped.
	f := Draw(View{Picture: picture(works), Can: core.Abilities{}}, 50, 40)
	for _, a := range f.Taps {
		if k := a.Do.Kind; a.Bar && k != FillWindow && k != ToggleFollow {
			t.Errorf("%q can be tapped", k)
		}
	}
	x := f.Taps[len(f.Taps)-1]
	if c := f.Rows[x.Y+2][x.X+1]; c.Text != "F" || c.FG != offFG {
		t.Errorf("Follow looks as if it worked: %+v", c)
	}
}

// In a narrow pane the icon and the name of each button are exactly in its middle, and nothing moves when somebody begins to wait.
func TestNamesAreInTheMiddle(t *testing.T) {
	t.Parallel()
	can := core.Abilities{core.Zoom: "", core.Follow: ""}
	for w := 20; w < 70; w++ {
		var before []Tap
		for _, waiting := range []int{0, 1, 9, 10, 99} {
			l := []core.Session{works}
			for i := range waiting {
				s := asks
				s.ID = fmt.Sprint("w", i)
				l = append(l, s)
			}
			for _, chosen := range []string{"", "2"} {
				v := View{Picture: picture(l...), Can: can, Session: "b", Back: true, Next: true}
				if chosen != "" {
					v.Session, v.Chosen = "w0", chosen
				}
				if waiting == 0 && chosen != "" {
					continue
				}
				f := Draw(v, w, 40)
				var bar []Tap
				for _, b := range f.Taps {
					if !b.Bar || b.Y < 36 { // the button that sends is not in the bar
						continue
					}
					bar = append(bar, Tap{X: b.X, W: b.W})
					row := func(y int) (text string) {
						for _, c := range f.Rows[y][b.X : b.X+b.W] {
							text += c.Text
						}
						return text
					}
					above := row(b.Y + 1)
					if badge := map[int]string{1: "1", 9: "9", 10: "9+", 99: "9+"}[waiting]; b.Do.Kind == GoHome && waiting > 0 {
						if !strings.HasSuffix(strings.TrimRight(above, " "), badge) {
							t.Errorf("at %d columns with %d waiting: %q does not say so", w, waiting, above)
						}
						above = strings.Replace(above, badge, strings.Repeat(" ", len(badge)), 1)
					}
					for _, text := range []string{above, row(b.Y + 2)} {
						left, right := len(text)-len(strings.TrimLeft(text, " ")), len(text)-len(strings.TrimRight(text, " "))
						if left != right && (b.W%2 == 0 || left != right-1) || strings.TrimSpace(text) == "" {
							t.Errorf("at %d columns with %d waiting: %q is not in the middle", w, waiting, text)
						}
					}
				}
				if chosen != "" {
					continue
				}
				if before != nil && !reflect.DeepEqual(before, bar) {
					t.Errorf("at %d columns with %d waiting the buttons moved: %v, before %v", w, waiting, bar, before)
				}
				before = bar
			}
		}
	}
}

func TestSessionPage(t *testing.T) {
	t.Parallel()
	long := works
	long.Last = strings.Repeat("one two three four five six seven\n", 60) + "the end"
	v := View{Picture: picture(long), Session: "b", Back: true}
	f := Draw(v, 50, 40)
	has(t, f, "docs", "working", "one two three")
	if f.Up || !f.Down || f.Page < 10 {
		t.Errorf("up %v, down %v, page %d", f.Up, f.Down, f.Page)
	}
	v.Scroll = 1000
	f = Draw(v, 50, 40)
	has(t, f, "the end")
	if !f.Up || f.Down || f.Scroll >= 61 {
		t.Errorf("up %v, down %v, scroll %d", f.Up, f.Down, f.Scroll)
	}

	quiet := asks
	quiet.Last, quiet.NoTyping = "", "cannot tell which question is open"
	has(t, Draw(View{Picture: picture(quiet), Session: "a"}, 50, 40), "has a question", "It has not said anything yet.", "No answers: cannot tell which question is open")
	has(t, Draw(View{Picture: picture(), Session: "a"}, 50, 40), "This session has ended")
}

// All of Home scrolls, with its header, and nothing reaches into the bar.
func TestHomeScrolls(t *testing.T) {
	t.Parallel()
	v := View{Picture: picture(asks, works, rests, unknown)}
	seen := map[ActionKind]bool{}
	for v.Scroll = range 60 {
		f := Draw(v, 50, 20)
		for _, a := range content(f) {
			seen[a.Do.Kind] = true
			if a.Y < 0 || a.Y+a.H > f.H-5 {
				t.Fatalf("at %d the tile %+v is over the edge", v.Scroll, a)
			}
		}
	}
	if !seen[Quit] || !seen[OpenSession] {
		t.Errorf("scrolling reached only %v", seen)
	}
}

func TestWrap(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		in   string
		w    int
		want []string
	}{
		{"one two three", 7, []string{"one two", "three"}},
		{"one two", 3, []string{"one", "two"}},
		{"abcdefgh", 3, []string{"abc", "def", "gh"}},
		{"a\n\nb", 9, []string{"a", "", "b"}},
		{"日本語", 5, []string{"日本", "語"}},
		{"  in", 9, []string{"  in"}},
		{"", 9, []string{""}},
		{"a", 0, nil},
	} {
		if got := wrap(c.in, c.w); !reflect.DeepEqual(got, c.want) {
			t.Errorf("wrap(%q, %d) = %q, want %q", c.in, c.w, got, c.want)
		}
	}
	for w := 1; w < 30; w++ {
		for _, l := range wrap("Ünïcode 日本語 and averyveryverylongword  end", w) {
			if Width(l) > max(w, 2) {
				t.Errorf("at %d a line is %d wide: %q", w, Width(l), l)
			}
		}
	}
}
