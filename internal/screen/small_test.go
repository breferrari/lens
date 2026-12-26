package screen

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

func TestWhatATileSays(t *testing.T) {
	t.Parallel()
	asked := core.Session{ID: "q", Name: "cart", State: core.AtRest, Last: "The cart is done.\n\nShall I **merge**\n`#42`?", Since: now}
	long := core.Session{ID: "l", Name: "docs", State: core.AtRest, Last: "\n\n## It is **done**\n\nAll of `it`.", Since: now}
	new := core.Session{ID: "n", Name: "shop", State: core.Asking, Since: now} // the terminal said so before the agent wrote what it wants
	f := Draw(View{Picture: picture(asked, long, new)}, 50, 40)
	has(t, f, "LENS  ● 2 ", "● cart  asked you something", "Shall I   merge    #42 ?", "It is done", "All of it.", "● shop  waits for you")
	for _, no := range []string{"The cart is done", "##", "**", "`"} {
		if strings.Contains(f.String(), no) {
			t.Errorf("%q is on the screen:\n%s", no, f)
		}
	}
	f = Draw(View{Picture: picture(asked, long), Session: "l"}, 50, 40)
	has(t, f, "1", "Home")
	has(t, Draw(View{Picture: picture(asked), Session: "q"}, 50, 40), "asked you something")
}

// failing gives a picture whose sources do not answer.
func failing(p core.Picture) core.Picture {
	p.Sessions.Err, p.Panes = errors.New("no such folder"), errors.New("no server")
	return p
}

func upTo(from, to int) (out []int) {
	for i := from; i <= to; i++ {
		out = append(out, i)
	}
	return out
}

func TestWhoWaitsAndAWayBackAtEverySize(t *testing.T) {
	t.Parallel()
	odd, silent := asks, asks
	odd.ID, odd.Name = "o", "👩🏽\u200d💻 日本 a name that is far too long for a small pane"
	silent.ID, silent.NoTyping = "s", "its state is not known yet"
	for name, c := range map[string]struct {
		p       core.Picture
		first   string // the session that has to be there without scrolling
		visible []string
	}{
		"one":            {picture(asks), "a", []string{"● shop", "1 waiting"}},
		"several":        {picture(silent, asks, odd, works, rests), "s", []string{"● shop", "3 waiting"}},
		"an odd name":    {picture(odd, works), "o", []string{"● 👩🏽\u200d💻 日", "1 waiting"}},
		"nobody":         {picture(works, rests), "", []string{"✓ Nothing."}},
		"nothing at all": {picture(), "", []string{"nothing waiting", "✓ Nothing."}},
		"failing":        {failing(picture(silent, works)), "s", []string{"● shop", "Could not read", "The terminal"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for _, w := range slices.Concat(upTo(20, 52), []int{69, 70, 83, 84, 104}) {
				for _, h := range slices.Concat(upTo(6, 20), []int{29, 30, 39, 40, 44}) {
					v := View{Picture: c.p, Can: core.Abilities{core.Zoom: "", core.Follow: ""}, Earlier: []Earlier{{Title: "notes.md", Page: 7}}}
					f := Draw(v, w, h)
					for _, text := range c.visible {
						if n, _, counts := strings.Cut(text, " waiting"); counts && w < 60 && h >= 18 && n != "nothing" { // there it is a sign
							text = "● " + n
						}
						has(t, f, text)
					}
					if c.first != "" && !slices.ContainsFunc(content(f), func(a Tap) bool { return a.Do.Session == c.first }) {
						t.Errorf("%s cannot be opened", c.first)
					}
					if name == "several" && h < 18 {
						for _, id := range []string{"s", "a", "o"} {
							if !slices.ContainsFunc(content(f), func(a Tap) bool { return a.Do.Session == id }) {
								t.Errorf("%s waits, and is not there although the rest could be shorter", id)
							}
						}
					}

					// The rest can be reached by going down, and nothing is over an edge.
					left := map[Action]bool{{Kind: Quit}: true, {Kind: OpenEarlier, Page: 7}: true}
					for _, s := range c.p.Sessions.Value {
						left[Action{Kind: OpenSession, Session: s.ID}] = true
					}
					for {
						for _, a := range content(f) {
							delete(left, a.Do)
							if a.X < 0 || a.X+a.W > w || a.Y < 0 || a.Y < 1 && h < 18 && a.Do.Kind != Quit || a.Y+a.H > h-barHeight(h)-1 {
								t.Errorf("the tile %+v is over an edge", a)
							}
						}
						if !f.Down {
							break
						}
						v.Scroll = f.Scroll + 1
						f = Draw(v, w, h)
					}
					if len(left) > 0 {
						t.Errorf("%v cannot be reached", left)
					}

					v = View{Picture: c.p, Session: "b", Back: true}
					f = Draw(v, w, h)
					for _, k := range []ActionKind{GoBack, GoHome} {
						i := slices.IndexFunc(f.Taps, func(a Tap) bool { return a.Do.Kind == k })
						if i < 0 || f.Taps[i].W < 5 || f.Taps[i].X+f.Taps[i].W > w {
							t.Errorf("there is no way to go %s", k)
						}
					}
					if t.Failed() {
						t.Fatalf("at %d×%d:\n%s", w, h, f)
					}
				}
			}
		})
	}
}

func TestWhichButtonsGoFirst(t *testing.T) {
	t.Parallel()
	all := []string{"Back", "Home", "Zoom", "Next", "Follow"} // the last one goes first
	for _, h := range []int{16, 40} {
		before := 0
		for w := 20; w <= 110; w++ {
			f := Draw(View{Picture: picture(asks, works), Session: "b"}, w, h)
			bar := strings.Join(strings.Split(f.String(), "\n")[h-barHeight(h):], "\n")
			n := 0
			for n < len(all) && (strings.Contains(bar, all[n]) || all[n] == "Home" && strings.Contains(bar, "⌂ 1")) {
				n++
			}
			for _, late := range all[n:] {
				if strings.Contains(bar, late) {
					t.Errorf("at %d×%d %s is there and %s is not:\n%s", w, h, late, all[n], bar)
				}
			}
			if n < before || n < 3 || w >= 32 && n < len(all) || !strings.Contains(bar, "1") {
				t.Errorf("at %d×%d there are %d buttons, before %d:\n%s", w, h, n, before, bar)
			}
			before = n
		}
	}
}

func TestInvariant5TextFromOutsideActsOnNothing(t *testing.T) {
	t.Parallel()
	const bad = "a\x1b[2J\x1b]52;c;aGk=\x07b\u009b1m\u202ec\u2066d\u200fe\x00\r\x08"
	s := core.Session{ID: "a", Name: bad, Want: bad, Last: bad, NoTyping: bad, State: core.Asking, Since: now}
	r := s
	r.ID, r.State = "b", core.AtRest
	q := r
	q.ID, q.Last = "c", bad+"?"
	p := failing(picture(s, r, q))
	p.Sessions.Err, p.Panes = errors.New(bad), errors.New(bad)
	for _, v := range []View{{Picture: p, Note: bad}, {Picture: p, Session: "a", Note: bad}} {
		for _, size := range [][2]int{{20, 6}, {50, 40}, {104, 44}} {
			f := Draw(v, size[0], size[1])
			has(t, f, "ab")
			for _, row := range f.Rows {
				for _, c := range row {
					if c.Text != core.Readable(c.Text) || strings.Contains(c.Text, "\n") {
						t.Fatalf("at %v a cell holds %q", size, c.Text)
					}
				}
			}
		}
	}
}
