# Trying it

Everything here runs in the invented world, so nothing real is answered or merged.

```sh
tools/check                                   # every check
go build -o lens . && go run ./internal/world/invent ./lens   # Lens in the invented world
```

| Try | Expect | Story |
|---|---|---|
| Open it at 104 and at 50 columns | `storefront` and `shop-api` wait at the top, `docs-site` works | 1 |
| Tap `storefront`, tap an answer, confirm | It says what was chosen, and `storefront` leaves the top | 2 |
| `-storefront draft` before the program, then send it something | Nothing is typed, and Lens says there is a draft | 3 |
| Open a pull request that can be merged | The button names its number and the session | 4 |
| Tap a reference in a text, then Back, then Next | The same places as before | 5 |
| Open the worktrees of `storefront` | `empty-cart` is first, with 3 changes | 6 |
| `lens show README.md` from another pane | It opens in Lens | 8 |
| `go test ./internal/terminaltest` | The invented terminal passes, and Lens refuses to answer on it | 9 |
| Build again, then `lens reload` | The new version is in the same pane | 10 |

Against the real Rex, in a scratch pane without an agent, before a release:

```sh
go test -tags realrex ./internal/rex
```
