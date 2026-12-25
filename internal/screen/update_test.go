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
