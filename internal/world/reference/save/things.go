package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"path/filepath"

	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/world/reference"
)

// The things to look at. All of them are invented.

func shelf(_ context.Context, s *stage) error {
	for name, text := range reference.Shelf() {
		if err := s.put("shelf/"+name, text); err != nil {
			return err
		}
	}
	return nil
}

// Every picture has a size of its own, so that a saved screen says which one it shows. None is larger than 480
// pixels, or the prototype would make it smaller.
var pictures = []struct {
	name   string
	w, h   int
	colour color.RGBA
}{
	{"01 Morning", 320, 200, color.RGBA{250, 179, 135, 255}}, {"02 Noon", 300, 200, color.RGBA{249, 226, 175, 255}},
	{"03 Evening", 200, 300, color.RGBA{203, 166, 247, 255}}, {"04 Night", 240, 240, color.RGBA{30, 30, 80, 255}},
	{"05 Sea", 400, 150, color.RGBA{116, 199, 236, 255}}, {"06 Forest", 310, 210, color.RGBA{166, 227, 161, 255}},
	{"07 Desert", 330, 220, color.RGBA{230, 200, 140, 255}}, {"08 Snow", 340, 230, color.RGBA{240, 240, 250, 255}},
	{"09 Rain", 350, 240, color.RGBA{100, 110, 130, 255}},
}

func album(_ context.Context, s *stage) error {
	for _, p := range pictures {
		m := image.NewRGBA(image.Rect(0, 0, p.w, p.h))
		for y := range p.h {
			for x := range p.w {
				m.SetRGBA(x, y, p.colour)
			}
		}
		var b bytes.Buffer
		if err := png.Encode(&b, m); err != nil {
			return err
		}
		if err := s.put("pictures/"+p.name+".png", b.String()); err != nil {
			return err
		}
	}
	s.ready = append(s.ready, "9 pictures")
	return nil
}

// issues adds what the stand-in for gh does not have: number 39, an issue in every project.
func issues(_ context.Context, s *stage) error {
	const answer = `{"number":39,"title":"The cart is empty after signing in","state":"OPEN","url":"https://github.com/acme/REPO/issues/39",` +
		`"body":"I put three things in the cart. Then I signed in, and the cart was empty.\n\n1. Add something\n2. Sign in\n3. Look at the cart","labels":[{"name":"bug"},{"name":"cart"}],` +
		`"author":{"login":"grace"},"comments":[{"author":{"login":"ada"},"createdAt":"2025-12-30T09:00:00Z","body":"I can see it too. It happens only with a guest cart."}]}`
	return s.instead("gh", `if [ "$1 $2 $3" = "issue view 39" ]; then
	repo=$(basename "$PWD")
	while [ $# -gt 0 ]; do [ "$1" = -R ] && repo=${2#*/}; shift; done
	sed "s/REPO/$repo/" <<'JSON'
`+answer+`
JSON
	exit
fi
exec "$real" "$@"`)
}

// copied makes the stand-in for Rex report that a text was copied in another pane.
func copied(_ context.Context, s *stage) error {
	event := `{"payload":{"event":{"type":"block_event","payload":{"name":"selection_copied","payload":{"text":"nothing Lens knows"},"block_id":"` + s.Block("storefront") + `"}}}}`
	return s.instead(rextest.Name, `[ "$1" = events ] && echo '`+event+"'\n"+`exec "$real" "$@"`)
}

// notes adds two notes, and a search that finds both.
func notes(_ context.Context, s *stage) error {
	for _, name := range []string{"Carts expire after thirty days", "Guest carts"} {
		if err := s.put("notes/"+name+".md", "# "+name+"\n"); err != nil {
			return err
		}
	}
	s.env = append(s.env, "LENS_NOTES="+filepath.Join(s.Home, "notes"), "LENS_QMD_INDEX=invented")
	return s.instead("qmd", `cat <<'JSON'
[{"title":"Carts expire after thirty days","snippet":"@@ -1,3 @@\nA cart that nobody opens is removed after thirty days."},{"title":"Guest carts","snippet":"A guest cart lives in the browser until somebody signs in."}]
JSON`)
}
