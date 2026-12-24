package app_test

import (
	"path/filepath"
	"testing"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

// Home as one screen, with all its parts. Left out are the bar, which has Next, and what a permission asks for on its
// tile. The plan says why both are different. One page down it is compared in pieces, because "Quit Lens" at its end
// lets it scroll further than the prototype.
func TestAllOfHomeLooksLikeThePrototype(t *testing.T) {
	t.Parallel()
	wd, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(wd.Close)
	p := invented(t, wd, filepath.Join(wd.Bin, "gh"))
	docs := filepath.Join(wd.Home, "dev/docs-site")
	p.Mentions.Set([]core.Mention{
		{Text: "#42", Ref: core.Ref{Kind: core.RefIssue, Name: "#42", In: docs}},
		{Text: "src/search.ts", Ref: core.Ref{Kind: core.RefFile, Name: filepath.Join(docs, "src/search.ts")}},
	}, nil, world.Now)
	asks := map[int]reference.Area{50: {Row: 5, Col: 1, Rows: 1, Cols: 50}, 104: {Row: 8, Col: 1, Rows: 1, Cols: 52}}
	for _, l := range reference.Screens {
		if l.Name != "home" && l.Name != "home-low" {
			continue
		}
		for _, w := range reference.Widths {
			area := asks[w]
			if l.Name == "home-low" && w == 104 {
				area.Row = 5 // without the large name
			}
			v := screen.View{Picture: p, Can: able{}.Abilities(), Home: wd.Home, Follow: true}
			check(t, l.Name, screen.Draw(v, w, l.Rows(w)), area)
		}
	}
}
