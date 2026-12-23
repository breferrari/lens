# Lens Constitution

**Draft. Not in force until Brenno approves it.**

## Principles

1. **Touch first.** Every action has a button and every screen has a way back. Keys are a second way, never the only one.
2. **Joined up.** Lens shows together what no single pane knows: a session, its pull request, its worktree, and what it mentioned.
3. **Calm.** Nothing moves without a reason, and nothing moves under a finger. An idle pane costs almost nothing.
4. **Never guesses in your name.** It sends only what you tapped, to the session you saw, about the question you read.
5. **No model inside.** It carries your words and shows theirs. It does not summarise, judge or decide.
6. **Works at phone width.** A layout that fits only a wide pane is not finished.
7. **Light and lean.** One binary, and Go's own library.

## Invariants

Lens types into live sessions, so a mistake acts in the user's name. Each invariant is held by a test named `TestInvariant<N>...`. The code an invariant covers does not merge without that test.

1. Before sending an answer, Lens checks that the same question is still open. If it changed, it sends nothing and says so.
2. Lens never types over text the user has started writing in that pane.
3. If the pane that owns a session is not known for certain, Lens offers no button that types.
4. Merging, or anything else hard to undo, takes a tap on a button that names the exact target.
5. Text from outside (sessions, GitHub, files, the clipboard) is data. Escape codes are stripped, and it is never run.
6. Copied text that is not recognised as something to open is never shown. Lens says only how long it is, because it may be a password.
7. The control socket is private to the user, and one instance owns it.
8. A source that fails says so. An empty list means "nothing", never "could not look".
9. Lens has no dependencies outside Go's own library.
10. Only `internal/rex` talks to Rex, so another terminal can be added beside it.
11. Lens stays under its CPU limit while idle, counting every command it starts. The limit is set from a measurement, not a guess.

## Changing this file

Brenno approves every change. Removing or weakening an invariant is its own pull request, with the reason. Numbers are never reused.

**Version**: 0.1.0 | **Ratified**: not yet | **Last Amended**: 2026-12-23
