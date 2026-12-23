package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"

	"github.com/breferrari/lens/internal/rex/rextest"
)

// The things to look at. All of them are invented.

func shelf(_ context.Context, s *stage) error {
	for name, text := range map[string]string{
		"Plan for the cart.md": planText, "cart.ts": codeText, "data.bin": "a\x00b", "large.txt": strings.Repeat("0123456789\n", 210_000),
		"Links.md":      "# Links\n\nSee ~/shelf/cart.ts:30 for the code.\n\nAlso #39 is about this.\n\nAnd [[how long carts are kept]] says why.\n",
		"addresses.txt": "", "checkout.ts": "", "delivery.ts": "", "orders.sql": "", "prices.json": "", "search.ts": "", "tests/cart.test.ts": "", "words.txt": "",
	} {
		if err := s.put("shelf/"+name, text); err != nil {
			return err
		}
	}
	return nil
}

const planText = `---
status: draft
---
# Plan for the cart

A guest cart is **merged** into the account's cart when somebody signs in. The newer quantity wins, see #42 and [[how long carts are kept]].

## Steps

- Read both carts with ` + "`readCart`" + `, which never fails for an empty one
- Merge them, item by item
  - The same item in both carts is counted once, and this line is long enough to be wrapped
- Save the result

1. First for shop-api
2. Then for storefront

> A cart belongs to a person, not to a browser.

` + "```" + `ts
const cart = merge(guest, account)
save(cart)
` + "```" + `

## What can go wrong

Two tabs may sign in at once. The second one finds the cart merged already, and **keeps it exactly as it is, because merging twice** would count everything double.

## Later

- Tell the person what was merged
- Remove guest carts after thirty days
- Count how often two carts meet
- Show the older quantity beside the newer one
- Keep a note of the merge for the support team

## Not planned

Sharing a cart between two accounts.
`

var codeText = func() string {
	var b strings.Builder
	b.WriteString("import { save } from './store'\n\n// A cart holds items by their number.\nexport type Item = { id: number; count: number; name: string }\n\n")
	for _, n := range []string{"add", "remove", "replace", "merge", "count"} {
		fmt.Fprintf(&b, "/** %s an item, and save the cart. */\nexport async function %s(cart: Map<number, Item>, item: Item) {\n  const old = cart.get(item.id)\n  if (old && old.count > 99) throw new Error(`too many of ${item.name}`)\n  cart.set(item.id, { ...item, count: (old?.count ?? 0) + 1 })\n  return await save(cart)\n}\n\n", n, n)
	}
	b.WriteString("export const empty = () => new Map<number, Item>()\n")
	return b.String()
}()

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
