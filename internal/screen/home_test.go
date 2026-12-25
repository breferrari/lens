package screen

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

var now = time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)

func picture(s ...core.Session) core.Picture {
	p := core.Picture{Now: now}
	p.Sessions.Set(s, nil, now)
	return p
}

var (
	asks    = core.Session{ID: "a", Name: "shop", State: core.Asking, Want: "has a question", Last: "Working on it.", Since: now.Add(-2 * time.Minute)}
	works   = core.Session{ID: "b", Name: "docs", State: core.Working, Last: "Half the time.", Since: now.Add(-64 * time.Minute)}
	rests   = core.Session{ID: "c", Name: "site", State: core.AtRest, Last: "Done.", Since: now}
	unknown = core.Session{ID: "d", Name: "odd", Since: now.Add(-50 * time.Hour)}
)

// content is what can be tapped above the bar.
func content(f *Frame) (out []Tap) {
	for _, a := range f.Taps {
		if !a.Bar {
			out = append(out, a)
		}
	}
	return out
}

func has(t *testing.T, f *Frame, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(f.String(), w) {
			t.Errorf("%q is not on the screen:\n%s", w, f)
		}
	}
}

func TestHome(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{50, 40}, {104, 44}} {
		f := Draw(View{Picture: picture(asks, works, rests, unknown)}, size[0], size[1])
		has(t, f, map[int]string{50: "LENS  ● 1  ◐ 1 ", 104: "● 1 waiting on you  shop 2 min"}[size[0]], "● shop  has a question · waits 2 min", "Working on it.", "answer ›",
			"◐ docs  working", "last prompt 1 h", "○ site  finished just now", "○ odd  not known")
		text := f.String()
		if strings.Index(text, "shop") > strings.Index(text, "docs") {
			t.Errorf("who waits is not first:\n%s", text)
		}
		if len(content(f)) != 5 || content(f)[0].Do.Kind != Quit || f.Taps[1].Do != (Action{Kind: OpenSession, Session: "a"}) {
			t.Errorf("got taps %+v", f.Taps)
		}
		for _, a := range f.Taps {
			if a.X < 0 || a.Y < 0 || a.X+a.W > f.W || a.Y+a.H > f.H {
				t.Errorf("the tap area %+v is outside the screen", a)
			}
		}
	}
}

// The time of a working session is that of its last prompt, and says so. Without last words there is no
// empty row.
func TestTheCardOfASessionThatWorks(t *testing.T) {
	t.Parallel()
	x := works
	x.Since, x.Last = now.Add(-47*time.Minute), ""
	for _, name := range []string{"docs", "lesson", "a-long-name-of-a-session-that-needs-two-rows"} {
		x.Name = name
		for w := 44; w <= 110; w++ {
			f := Draw(View{Picture: picture(x)}, w, 40)
			has(t, f, "last prompt 47 min ago")
			if card := content(f)[1]; card.H > 5 {
				t.Fatalf("%d columns: the card has %d rows:\n%s", w, card.H, f)
			}
			if strings.Contains(strings.Split(f.String(), "SESSIONS")[1], "…") {
				t.Fatalf("%d columns: something is cut:\n%s", w, f)
			}
		}
	}
	x.Last = "```\n---\n**Half** the time."
	has(t, Draw(View{Picture: picture(x)}, 46, 40), "┃   Half the time.")
}

func TestHomeSaysWhyNothingCanBeAnswered(t *testing.T) {
	t.Parallel()
	s := asks
	s.NoTyping = "cannot tell which question is open"
	has(t, Draw(View{Picture: picture(s)}, 50, 40), "No answers: cannot tell which question is", "waits 2 min")
}

// Invariant 8: a source that failed is never shown as an empty list.
func TestInvariant8HomeNamesWhatFailed(t *testing.T) {
	t.Parallel()
	has(t, Draw(View{Picture: picture()}, 50, 40), "nothing waiting", "✓ Nothing.")

	var never core.Picture
	never.Sessions.Set(nil, errors.New("no such folder"), now)
	later := picture(works)
	later.Sessions.Set(nil, errors.New("no such folder"), now.Add(time.Minute))
	silent := picture(works)
	silent.Panes = errors.New("no server")
	for name, c := range map[string]struct {
		p    core.Picture
		want []string
	}{
		"never read":       {never, []string{"could not look yet", "Could not read the sessions: no such folder"}},
		"no longer read":   {later, []string{"Could not read the sessions since 10:00", "docs"}},
		"terminal is gone": {silent, []string{"The terminal did not answer: no server", "docs"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := Draw(View{Picture: c.p}, 60, 40)
			has(t, f, c.want...)
			if name != "terminal is gone" && strings.Contains(f.String(), "✓ Nothing") {
				t.Errorf("it says that nothing waits:\n%s", f)
			}
		})
	}
}

func TestHomeNeverBreaks(t *testing.T) {
	t.Parallel()
	odd := asks
	odd.Name, odd.Last = "日本🙂e\u0301\x1b[2J", strings.Repeat("長い", 80)
	for w := range 121 {
		for h := range 50 {
			f := Draw(View{Picture: picture(odd, asks, works)}, w, h)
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

func TestClip(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		in   string
		w    int
		want string
	}{{"abc", 3, "abc"}, {"abcd", 3, "ab…"}, {"日本語", 5, "日本…"}, {"日本語", 4, "日…"}, {"a\nb", 5, "a b"}, {"abc", 1, "…"}, {"abc", 0, ""}, {"", 0, ""}, {"e\u0301e", 1, "…"}} {
		if got := clip(c.in, c.w); got != c.want {
			t.Errorf("clip(%q, %d) = %q, want %q", c.in, c.w, got, c.want)
		}
	}
}
