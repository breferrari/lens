# Contract: a terminal

What `core` asks of a terminal. Rex is the first.

| Call | Gives | Ability |
|---|---|---|
| `Panes` | every pane with its id, folder, processes and records, the terminal's session (with its name) and window it is in, and what a program inside is told that it is called. With `Zoom`, also whether it fills its window, and whether it is certainly the only pane there, counting those that are not in the list. Without the name inside, `lens ask` cannot be answered | required |
| `Look(pane)` | a `Seen`: record, screen with colours and cursor, record | required. The records are empty without `Status` |
| `Read(panes)` | the last 120 lines of each pane, with what has scrolled out of sight, as plain text; or for one pane why not | required |
| `SendIf(pane, seen, part, input)` | sent; changed: nothing was typed; failed: nothing was typed, with the reason; or unclear: it is not known whether it arrived, with the reason. `part` is the lines that must be the same | `Send` |
| `Focus(from, to)` | nothing, or why the pane `to` is not seen where `from` is, which is Lens | `Focus` |
| `Zoom(pane, on)` | nothing, or why not. `on` fills the window with the pane, and otherwise its layout is restored. If it is so already, nothing changes | `Zoom` |
| `Events` | status changed; layout changed, with the session; text copied, text selected or link clicked, with the pane, its session and the text | `Status` for the first, `Zoom` for the second, `Follow` for the others |

- **`Status`** is the ability to say which question is open and when it changed. Answering a prompt needs `Status` and `Send`. So does a message to a session, in this version.
- An ability that is missing carries a short reason for the user.

## What every terminal must do

The tests in `internal/terminaltest` check this for each one:

1. `SendIf` types nothing when the id of the record that counts differs from `seen` (the [data model](../data-model.md) says which one counts), when a second record asks, or when `part` is not on screen exactly once, whole and with the same colours. A change outside `part` does not stop it. A copy in the scrollback does not count.
2. `SendIf` types nothing when `seen` holds two different records.
3. `SendIf` types exactly the input, once, and presses Enter only when asked. A text with a line end or a control code in it is refused. If something else is asked between the text and Enter, Enter is not pressed and the result is unclear.
4. Input never appears in the machine's list of running programs.
5. A pane that is gone is an error, not an empty screen.
6. A call that hangs ends at its time limit with an error. For `SendIf` the result is then unclear, never "nothing was typed".
7. A missing ability is stated, and calling it is an error that does nothing. Without `Status`, `SendIf` never types.
8. The text of a line comes back without any control code. The line as the terminal gave it, with its colours, is beside it: only for comparing and for reading the colours.
9. `Events` ends when its context ends, and leaves no process behind. If it cannot go on, it ends with an error, and Lens starts it again later.
10. `Events` tells of a change in any session, and never because Lens looked.
11. For a message box, `SendIf` also types nothing when the cursor is not where it was in `seen`. Before Enter, exactly the text must stand in the box, leaving out white space. Otherwise Enter is not pressed and the result is unclear.
12. `Read` gives the panes in the order they were asked for. One that is gone or cannot be read takes nothing from the others, and it changes nothing in any of them.
13. With `Follow`, `Events` gives a copied text as it was, with the pane it came from, as `Panes` names it. The text is in no error.
14. For a message to a session that works, the id of its record may differ from `seen`. Instead `SendIf` types nothing if any record in the pane asks, or if the session's own record is missing, there twice, of another process, or in a state that Lens does not know. It checks this again before Enter. Rule 11 holds too.
15. With `Zoom`, `Panes` says whether a pane is zoomed, whoever did it. If the terminal has events, `Events` tells it when a pane is zoomed or restored, also by an app or another program.
16. `SendIf` can press left or right in place of a text, once and under the same checks. There are no other keys, and none goes together with a text or Enter, so nothing from outside can become a key.
17. For a page of a dialog with several questions, which has the place of its question in `Input`, the screen is read once more after the record, right before each key. If anything in the pane is not as it was in the read before, also outside `part` or only the cursor, nothing more is typed.

## The invented second terminal

It has no `Status`, no `Focus` and no `Follow`. On it, these tests must pass:

- a session that asks is at the top of Home, with what is on its screen, no answers, and the reason
- a session at rest is shown as at rest, and offers no message, with the reason
- there is no "Go to pane" button

## Adding one

One package that implements this, its line in `main.go`, and a test that runs `terminaltest` on it. If anything else has to change, the border is wrong, and that is the thing to fix.
