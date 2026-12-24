# Go in Lens

Start from [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments). `tools/check` enforces formatting, `go vet`, `staticcheck`, `errcheck` and current idioms, so this page holds only what a tool cannot check, and what is particular to Lens.

## Shape

- A package is named after what it provides. No `util`, `common` or `helpers`.
- Everything lives under `internal/` until something outside needs it. Export only what another package uses.
- Return concrete types. Define an interface where it is used, and only when there are two implementations or a test needs one.
- No package state that changes while Lens runs. Pass what a function needs.
- Reach for the standard library first, and for the screens for Bubble Tea, Lip Gloss and Bubbles: use their pieces instead of writing our own. Any other module breaks invariant 9.

## Errors

- Handle an error or return it, never both. Add what was being done: `fmt.Errorf("read session %s: %w", name, err)`. The original error goes last.
- Tell errors apart with `errors.Is` and `errors.AsType`, never by their text.
- Dropping an error is a decision. Write `_ =` and say why it is safe.
- A source that failed must reach the screen as failed (invariant 8), so an empty result never stands in for an error.
- No `panic` for something that can happen in use.

## Goroutines and commands

- Whoever starts a goroutine knows how it ends, and waits for it.
- Every command Lens runs takes a `context.Context` with a time limit. A stuck `gh` must not stick Lens.
- One goroutine owns the screen and the state it draws. Others send to it.
- Pass arguments as a list, never through a shell. Text from outside is data (invariant 5).

## Tests

- Table tests when the cases differ only in data. A failure says what it got and what it wanted.
- Use `t.TempDir`, `t.Cleanup` and `t.Parallel`. Never sleep to wait for something: use `testing/synctest` or a signal.
- No test touches the network, the real home folder, or a real session. Use `internal/world`.

## Comments

Say why, not what. Exported names have a comment that starts with the name.
