package reference

import (
	_ "embed"
	"fmt"
	"strings"
)

// Shelf is the folder of invented files in the saved screens: what is in each, by its name.
func Shelf() map[string]string {
	return map[string]string{
		"Plan for the cart.md": planText, "cart.ts": codeText, "data.bin": "a\x00b", "large.txt": strings.Repeat("0123456789\n", 210_000),
		"Links.md":      "# Links\n\nSee ~/shelf/cart.ts:30 for the code.\n\nAlso #39 is about this.\n\nAnd [[how long carts are kept]] says why.\n",
		"addresses.txt": "", "checkout.ts": "", "delivery.ts": "", "orders.sql": "", "prices.json": "", "search.ts": "", "tests/cart.test.ts": "", "words.txt": "",
	}
}

// Colours is what bat 0.26 makes of cart.ts, so that no test needs bat. To make it again, give cart.ts to
//
//	env -u COLORTERM BAT_CONFIG_PATH=/dev/null bat --color=always --style=numbers --wrap=never --paging=never --file-name=cart.ts -
//
//go:embed shelf/cart.ts.ansi
var Colours string

// CommitColours is the same for the commit of the saved screens, as Lens gives it to bat. The name was commit.diff.
//
//go:embed shelf/commit.diff.ansi
var CommitColours string

// ChangesColours is the same for the changed file of the saved screens. The name was changes.diff.
//
//go:embed shelf/changes.diff.ansi
var ChangesColours string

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
