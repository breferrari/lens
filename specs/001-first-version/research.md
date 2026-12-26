# Research

Measured on 2026-12-23 with Rex 1.0.1 and Go 1.27.5 on macOS, in scratch panes without an agent.

## Sending only if nothing changed

**Decision**: one script run with `rex do` reads the record and the screen, compares them with what the user saw, and types. Only the prompt or the message box is compared, because a status line may change by itself. The test below compared the record twice and read the screen in between.

**Rationale**: a call inside a script takes about 0.3 ms, against about 30 ms for a new `rex` command. A test program asked a new question every 80 ms on average, and noted which question each key landed on:

| Way | Sent | On the wrong question | Whole answer takes |
|---|---|---|---|
| Check, then `rex send` | 150 | 40 | 62 ms |
| One script | 746 | 2 | 29 ms |

Real questions change far less often, so these are not real error rates. They compare the two ways.

**Measured again with the finished code,** which compares the lines too. The screen is read first and the record last, so nothing comes between the record and the key:

| Way | Sent | On the wrong question | Refused | Whole answer takes |
|---|---|---|---|---|
| The record and the lines, two runs | 1069 | 5 | 509 | 28 ms |
| The record only | 532 | 4 | 243 | 28 ms |

So comparing the lines does not make the gap longer, as far as these numbers can show.

**What is visible**: Rex 1.0.1 gives the scrollback and the visible rows as one text, one line for each row, empty rows too. The visible part is its last lines, as many as the pane is high. The option to ask for the visible part alone is documented, but this version ignores it. A text of more than a megabyte is refused as a whole, so the scripts read only its end.

**A long scrollback costs time**: Rex writes out all of it for each look. That took about 2 ms with 1,000 lines, 6 with 10,000 and 37 with 100,000. In that time the screen can change without being noticed, for example when the cursor moves. A new question is still noticed, because the record is read after it.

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

**Pictures without files**: the prototype has the helpers write temporary pictures and deletes them at the end, so a killed one leaves them. `magick` can read the open file as `/dev/fd/0` and write to one that Lens opened and that has no name any more. Then it needs no file of its own at all: with ImageMagick 7.1.2 every format still opened while the system refused it any write. A test holds this.

**What a terminal has to do**: Rex takes the pictures by the kitty protocol. Asked for one after the code that clears them, it answered that there is none, so they are really gone. It gives the size of a cell with the size of the pane, so no command is needed for that.

**A large picture takes a while to send**: 2.6 MB took Lens 1.3 seconds to hand over, and Rex 6 to work through, on a machine that was very busy then. The prototype sends the same amount. A gallery sends its pictures again when it scrolls.

## Where the control socket lives

**Decision**: a folder that only the user can open, inside their cache folder. A lock is held while Lens runs. `LENS_SOCK` changes the place.

**Rationale**: the prototype keeps it beside the program, which fails for an installed one. The lock closes the moment where two could start together, and a socket left by a crash is replaced safely. The prototype and the Go version can run side by side during the three days of use.
