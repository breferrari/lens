# Research

Measured on 2026-12-23 with Rex 1.0.1 and Go 1.27.5 on macOS, in scratch panes without an agent.

## Sending only if nothing changed

**Decision**: one script run with `rex do` reads the record and the screen, compares them with what the user saw, and types. Only the prompt or the message box is compared, because a status line may change by itself. The test below compared the record twice and read the screen in between. Comparing the lines as well was not timed.

**Rationale**: a call inside a script takes about 0.3 ms, against about 30 ms for a new `rex` command. A test program asked a new question every 80 ms on average, and noted which question each key landed on:

| Way | Sent | On the wrong question | Whole answer takes |
|---|---|---|---|
| Check, then `rex send` | 150 | 40 | 62 ms |
| One script | 746 | 2 | 29 ms |

Real questions change far less often, so these are not real error rates. They compare the two ways.

**Alternatives**: Rex has no conditional send of its own. Talking to its socket directly would be as fast, but the protocol is not documented.

**Note**: `rex.block(...)` from the documentation fails in 1.0.1. `rex.call("block.method", ...)` works.

## Learning that a session waits

**Decision**: listen to `rex events`, which reports `program_status_changed` with the record. Every 2 seconds, look at the session files as a second way.

**Rationale**: it is immediate, and costs one quiet process. Go's library cannot watch a folder, but reading a few small files starts nothing.

**Note**: every `rex` command also makes two events of its own. They must be ignored, or Lens would wake itself.

## Which pane a session is in

**Decision**: ask each pane for its process, and match the session's process number. Exactly one match, or none.

**Rationale**: the prototype read the environment of the process, which is copied to everything started from it and says nothing about where it runs now. The pane's own answer is current. One script asks all panes at once.

**Attaching to every session is harmless.** The script has to attach to a session to look into it. On a scratch session, five looks caused the same events as five `rex capture` commands: one client that connects and one that leaves, each time. The view of the session was the same before and after, its focus included, and its program saw one size all along.

## Raw mode, size and restarting without a module

**Decision**: `syscall` from Go's library, for the terminal settings, the size, and replacing the program.

**Rationale**: tried in a small program. Raw mode, restoring it and the size work, and the replaced program keeps its process number, so the pane stays. `staticcheck` accepts it.

**Alternatives**: `golang.org/x/term` is a module, which invariant 9 forbids. A shell script around Lens, as in the prototype, would be a second file to install.

## Widths of characters

**Decision**: keep the prototype's rules in one small table, checked against the saved screens.

**Rationale**: Go's library has no table for wide characters. What matters is agreeing with Rex.

## Colours and pictures

**Decision**: keep `bat`, `magick` and `rsvg-convert`, all optional. Their output is read into cells and styles, never passed through.

**Rationale**: Go's library reads PNG, JPEG and GIF but not SVG, WebP or HEIC, and cannot scale well. A second way for some formats would be more code for the same result.

## Where the control socket lives

**Decision**: a folder that only the user can open, inside their cache folder. A lock is held while Lens runs. `LENS_SOCK` changes the place.

**Rationale**: the prototype keeps it beside the program, which fails for an installed one. The lock closes the moment where two could start together, and a socket left by a crash is replaced safely. The prototype and the Go version can run side by side during the three days of use.
