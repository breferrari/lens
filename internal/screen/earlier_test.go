package screen

import (
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// opened is Home with something of every kind that can be opened again.
func opened() View {
	v := mixed()
	v.Picture.Mentions = core.Source[[]core.Mention]{At: now}
	b := board("web", "-", job("WEB-7", "In Progress", "Weigh a parcel", 0, 0))
	v.Picture = withBoards(v.Picture, b)
	at := func(m int) time.Time { return now.Add(-time.Duration(m) * time.Minute) }
	file := func(name string) core.Ref { return core.Ref{Kind: core.RefFile, Name: name} }
	number := func(name string) core.Ref { return core.Ref{Kind: core.RefIssue, Name: name, In: "acme/shop-api"} }
	v.Earlier = []Earlier{
		{Title: "Which sign should we use?", Asked: true, Waits: true, Who: "shop-api", New: true},
		{Title: "Open or closed?", Asked: true, Opened: at(3)},
		{Title: "storefront.button/", Ref: file("/storefront.button"), Kind: "folder", Sub: "~/dev/storefront.button", Opened: at(120)},
		{Title: "frame.rs", Ref: file("/api/decode/frame.rs"), Kind: "file", Sub: "~/dev/shop-api/decode/frame.rs", Opened: at(40)},
		{Title: "README", Ref: file("/api/README.md"), Kind: "file", Sub: "~/dev/shop-api/README.md", Opened: at(41)},
		{Title: "README", Ref: file("/front/README.md"), Kind: "file", Sub: "~/dev/storefront/README.md", Opened: at(42)},
		{Title: "#76 feat: test the decoders", Ref: number("acme/shop-api#76"), Kind: "pull request", Sub: "acme/shop-api pull request", Opened: at(50)},
		{Title: "#74 fix: deny unsafe code", Ref: number("acme/shop-api#74"), Kind: "pull request", Merged: true, Opened: at(60)},
		{Title: "#73 fix: count again", Ref: number("acme/shop-api#73"), Kind: "pull request", Opened: at(61)},
		{Title: "storefront", Session: "b", Opened: at(70)},
		{Title: "a session", Session: "gone", Opened: at(71)},
		{Title: "button", Ref: core.Ref{Kind: core.RefChanges, Name: "/storefront.button"}, Kind: "changes", Opened: at(80)},
		{Title: "storefront worktrees", Ref: core.Ref{Kind: core.RefTrees, Name: "/front/.git"}, Kind: "worktrees", Opened: at(81)},
		{Title: "1dc71e63", Ref: core.Ref{Kind: core.RefCommit, Name: "1dc71e63", In: "/front"}, Kind: "commit", Sub: "Cut a card of tasks", Opened: at(82)},
		{Title: "WEB-7 Weigh a parcel", Ref: b.TaskRef(b.Tasks[0]), Kind: "task", Opened: at(83)},
		{Title: "web board", Ref: b.Ref(), Kind: "board", Opened: at(84)},
	}
	for i := range v.Earlier {
		v.Earlier[i].Page = i + 1
	}
	return v
}

func TestWhatWasOpenedEarlierIsInLines(t *testing.T) {
	t.Parallel()
	wide := []string{
		"● shop-api asks question Which sign should we use? waits for you answer ›",
		"· an agent asked question Open or closed? answered 3 min ago ›",
		"± storefront.button/ folder a worktree, button 3 changed 2 h ago ›",
		"± frame.rs file changed in shop-api.cart changed 40 min ago ›",
		"· shop-api/README file", "· storefront/README file", // two with one name
		"✗ #76 pull request feat: test the decoders 1 failing 50 min ago ›",
		"✓ #74 pull request fix: deny unsafe code merged 1 h ago ›",
		"· #73 pull request fix: count again 1 h 1 min ago ›", // Lens does not know how it stands now
		"○ storefront session Done. finished 1 h 10 min ago ›",
		"· a session session has ended 1 h 11 min ago ›",
		"± button changes in storefront.button 3 changed 1 h 20 min ago ›",
		"± storefront worktrees worktrees 2 worktrees 2 with changes 1 h 21 min ago ›",
		"· 1dc71e63 commit Cut a card of tasks 1 h 22 min ago ›",
		"WEB-7 task Weigh a parcel In Progress 1 h 23 min ago ›",
		"· web board board 0 to do · 1 in progress · 0 done 1 h 24 min ago ›",
	}
	for w, want := range map[int][]string{
		46: {
			"● shop-api asks answer › Which sign should we use?", "± frame.rs 40 min ago › changed in shop-api.cart",
			"✓ #74 1 h ago › fix: deny unsafe code merged", "· a session 1 h 11 min ago › session has ended",
			"○ storefront 1 h 10 min ago › Done. finished",
		},
		137: wide, 288: wide,
	} {
		v := opened()
		v.Picture.Repos[0].Folders, v.Picture.Repos[1].Folders = []string{"/api"}, []string{"/front"}
		for i := range v.Earlier { // as in a world whose folders have the names of their projects
			v.Earlier[i].Ref.Name = strings.NewReplacer("/api/README", "/dev/shop-api/README", "/front/README", "/dev/storefront/README").Replace(v.Earlier[i].Ref.Name)
		}
		f := Draw(v, w, 120)
		said := strings.Join(strings.Fields(f.String()), " ")
		for _, l := range want {
			if !strings.Contains(said, l) {
				t.Errorf("%d columns: %q is not there:\n%s", w, l, f)
			}
		}
		pages, rows := 0, map[bool]int{true: 1, false: 2}[w >= wideRows]
		for _, b := range f.Taps {
			if b.Do.Kind == OpenEarlier {
				if pages++; b.H != rows || b.W < w-2 {
					t.Errorf("%d columns: page %d takes a tap on %d rows, %d wide", w, b.Do.Page, b.H, b.W)
				}
			}
		}
		if pages != len(v.Earlier) {
			t.Errorf("%d columns: %d lines for %d pages:\n%s", w, pages, len(v.Earlier), f)
		}
		for y, l := range strings.Split(f.String(), "\n") {
			if Width(l) > w-1 {
				t.Errorf("%d columns: row %d touches the edge: %q", w, y, l)
			}
		}
	}
	v := opened()
	v.Picture.Repos[0].Numbers.Set([]core.Number{{Number: 73, State: "closed"}, {Number: 74, State: "merged"}}, nil, now)
	if said := strings.Join(strings.Fields(Draw(v, 137, 120).String()), " "); !strings.Contains(said, "· #73 pull request fix: count again closed 1 h 1 min ago ›") || !strings.Contains(said, "✓ #74 pull request fix: deny unsafe code merged") {
		t.Errorf("GitHub was asked about them, and the lines do not say how they stand: %s", said)
	}
	v = opened()
	v.Picture.Sessions.Err = core.ErrGone
	if f := Draw(v, 137, 120); strings.Contains(f.String(), "has ended") {
		t.Errorf("a session that could not be read is said to have ended:\n%s", f)
	}
}
