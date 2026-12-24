package main

import (
	"context"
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

func album(_ context.Context, s *stage) error {
	for name, png := range reference.Album() {
		if err := s.put("pictures/"+name, png); err != nil {
			return err
		}
	}
	s.ready = append(s.ready, "9 pictures")
	return nil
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
