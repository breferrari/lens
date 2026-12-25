package screen

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func updated(u core.Update, err error) View {
	v := View{Picture: picture(asks, works)}
	v.Picture.Update.Set(u, nil, now.Add(-time.Hour))
	if err != nil {
		v.Picture.Update.Set(core.Update{}, err, now)
	}
	return v
}

var isOut = core.Update{Version: "v0.2.0", This: "v0.1.0"}

func TestHomeShowsANewerRelease(t *testing.T) {
	t.Parallel()
	for _, u := range []core.Update{isOut, {Version: "v0.2.0", This: "built from the source"}} {
		for _, w := range []int{46, 47, 137, 288} {
			f := Draw(updated(u, nil), w, 60)
			has(t, f, "─", "UPDATE", "▲ Lens v0.2.0 is out", "this one: "+u.This)
			text := f.String()
			if wait, tile, rest := strings.Index(text, "● shop"), strings.Index(text, "UPDATE"), strings.Index(text, "SESSIONS"); wait > tile || tile > rest {
				t.Errorf("%d columns: it is not below what waits and above the rest:\n%s", w, text)
			}
			if !slices.Equal(content(f)[1:], content(Draw(updated(u, nil), w, 60))[1:]) || len(content(f)) != 3 {
				t.Errorf("%d columns: something else than the button to quit and the two sessions can be tapped: %+v", w, content(f))
			}
			if head := rowsOf(f, 3); w >= 60 && !strings.Contains(head, "▲ update v0.2.0  sessions read 10:00") {
				t.Errorf("%d columns: the header does not say it:\n%s", w, head)
			}
		}
	}
	has(t, Draw(updated(isOut, nil), 46, 17), "▲ Lens v0.2.0 is out")
}

// The header has room for the update before it has any for when the sessions were read, and both give way to the counts.
func TestTheUpdateGivesWayInTheHeader(t *testing.T) {
	t.Parallel()
	v := busy()
	v.Picture.Update.Set(isOut, nil, now)
	for w := noChip; w <= 160; w++ {
		head := rowsOf(Draw(v, w, 60), 3)
		if strings.Contains(head, "update") && !strings.Contains(head, "▲ update v0.2.0") || strings.Contains(head, "sessions read") && !strings.Contains(head, "update") {
			t.Errorf("%d columns:\n%s", w, head)
		}
		without := rowsOf(Draw(busy(), w, 60), 3)
		if quiet := "○ 1 finished"; w >= 60 && strings.Contains(without, quiet) != strings.Contains(head, quiet) {
			t.Errorf("%d columns: a count is gone:\n%s", w, head)
		}
	}
}

func TestWithoutANewerReleaseThereIsNothing(t *testing.T) {
	t.Parallel()
	for _, h := range []int{17, 60} {
		for _, w := range []int{46, 47, 137, 288} {
			never := Draw(View{Picture: picture(asks, works)}, w, h).String()
			if got := Draw(updated(core.Update{}, nil), w, h).String(); got != never || strings.Contains(strings.ToLower(got), "update") {
				t.Errorf("%d columns:\n%s", w, got)
			}
		}
	}
}

// Invariant 8: it says that it could not look, and never that this Lens is the newest.
func TestInvariant8HomeSaysThatItCouldNotLookForARelease(t *testing.T) {
	t.Parallel()
	failed := errors.New("GitHub did not answer")
	for _, h := range []int{17, 60} {
		for _, w := range []int{46, 47, 137, 288} {
			v := View{Picture: picture(asks, works)}
			v.Picture.Update.Set(core.Update{}, failed, now)
			f := Draw(v, w, h)
			has(t, f, "Releases not read: GitHub did not", "shop", "docs")
			if strings.Contains(f.String(), "is out") || strings.Contains(f.String(), "newest") {
				t.Errorf("%d columns: it claims something:\n%s", w, f)
			}
			// What was known before is still true.
			has(t, Draw(updated(isOut, failed), w, h), "Releases not read since 09:00:", "Lens v0.2.0 is out")
		}
	}
}

func TestTheNameOfAReleaseIsSafeToDraw(t *testing.T) {
	t.Parallel()
	f := Draw(updated(core.Update{Version: "v1\x1b[2J\n" + strings.Repeat("9", 300), This: "v0.1.0"}, nil), 46, 60)
	if text := f.String(); strings.Contains(text, "\x1b") {
		t.Errorf("a code is on the screen: %q", text)
	}
}

// could is a Home with a newer release that Lens can install.
func could(u Updating) View {
	v := updated(isOut, nil)
	u.Can = true
	v.Update = u
	return v
}

// readable is all words of a frame in one line, without the edges of the cards.
func readable(f *Frame) string {
	return strings.Join(strings.Fields(strings.NewReplacer("│", " ", "┃", " ").Replace(f.String())), " ")
}

// updates are the taps that are about the update.
func updates(f *Frame) (out []Tap) {
	for _, a := range f.Taps {
		if a.Do.Version != "" {
			out = append(out, a)
		}
	}
	return out
}

// In every state the tile says what is going on, and all of it can be read. Its only button is what comes next.
func TestTheTileSaysHowFarTheUpdateIs(t *testing.T) {
	t.Parallel()
	const back = "v0.2.0 is installed, but it cannot start: made up. This is still the old one. To go back, run: mv /opt/bin/lens.old /opt/bin/lens"
	choose, install := Action{Kind: ChooseUpdate, Version: "v0.2.0"}, Action{Kind: InstallUpdate, Version: "v0.2.0"}
	for name, c := range map[string]struct {
		is   Updating
		do   Action
		want []string
		not  string
	}{
		"out":     {Updating{}, choose, []string{"Lens v0.2.0 is out", "update ›"}, "Install"},
		"chosen":  {Updating{Chosen: "v0.2.0"}, install, []string{"Install v0.2.0", "It replaces this one (v0.1.0), and Lens starts again in this pane."}, "update ›"},
		"another": {Updating{Chosen: "v0.1.5"}, choose, []string{"Lens v0.2.0 is out", "update ›"}, "Install"},
		"doing":   {Updating{Doing: "downloading and checking v0.2.0…"}, choose, []string{"downloading and checking v0.2.0…"}, "update ›"},
		"failed":  {Updating{Why: back}, choose, []string{"Lens v0.2.0 is out", back, "update ›"}, "Install"},
	} {
		for _, w := range []int{46, 47, 137, 288} {
			for _, h := range []int{17, 60} {
				f := Draw(could(c.is), w, h)
				got := readable(f)
				for _, x := range c.want {
					if h < 18 && x == "update ›" { // the whole row is the button there
						continue
					}
					if !strings.Contains(got, x) {
						t.Errorf("%s, %d by %d: %q is missing:\n%s", name, w, h, x, f)
					}
				}
				if strings.Contains(got, c.not) {
					t.Errorf("%s, %d by %d: %q is there:\n%s", name, w, h, c.not, f)
				}
				if taps := updates(f); len(taps) != 1 || taps[0].Do != c.do {
					t.Errorf("%s, %d by %d: the taps are %+v", name, w, h, taps)
				}
			}
		}
	}
}

// A release that was taken back is the very one to go back from.
func TestHowToGoBackOutlivesTheRelease(t *testing.T) {
	t.Parallel()
	for _, h := range []int{17, 60} {
		v := could(Updating{Why: "To go back, run: mv a b"})
		v.Picture.Update.Set(core.Update{}, nil, now)
		if f := Draw(v, 46, h); !strings.Contains(readable(f), "To go back, run: mv a b") || strings.Contains(f.String(), "is out") || len(updates(f)) > 0 {
			t.Errorf("%d rows:\n%s", h, f)
		}
	}
}

// Between the two taps the button stays under the finger.
func TestTheTileStaysWhereItIsWhenItIsChosen(t *testing.T) {
	t.Parallel()
	for _, h := range []int{17, 60} {
		for _, w := range []int{46, 47, 137, 288} {
			a, b := updates(Draw(could(Updating{}), w, h)), updates(Draw(could(Updating{Chosen: "v0.2.0"}), w, h))
			if len(a) != 1 || len(b) != 1 || a[0].X != b[0].X || a[0].Y != b[0].Y || a[0].W != b[0].W || b[0].H < a[0].H {
				t.Errorf("%d by %d: from %+v to %+v", w, h, a, b)
			}
		}
	}
}

// That Lens is busy has its own sign, and it turns.
func TestTheUpdateHasTheSignForWhatLensDoes(t *testing.T) {
	t.Parallel()
	v := could(Updating{Doing: "downloading and checking v0.2.0…"})
	v.Moves = true
	for _, h := range []int{17, 60} {
		seen := map[string]bool{}
		for v.Beat = range Beats {
			for _, d := range dots {
				if strings.Contains(Draw(v, 46, h).String(), d+" downloading and checking v0.2.0…") {
					seen[d] = true
				}
			}
		}
		if len(seen) != len(dots) {
			t.Errorf("%d rows: it shows %d of the signs", h, len(seen))
		}
	}
}
