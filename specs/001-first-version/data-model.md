# Data model

All of it lives in `core`, in memory. Names here are the ones in the code.

| Type | Holds | Rules |
|---|---|---|
| `Source[T]` | the last value, when it came, and the error of the last try | "Late" and "failed" come from these. A value that never came is not an empty one |
| `Session` | id, name, folder, repository, state, last message, since when, pane | The pane is empty unless it is certain |
| `State` | asking, working, at rest, unknown | "Unknown" never types |
| `Seen` | one look at a pane: the record before, the screen, the record after | Usable only if both records are the same |
| `Record` | state, kind, message, process, id | The id changes each time something is asked |
| `Prompt` | the `Seen` it came from, the request, answers, or the reason it cannot be answered | Has answers or a reason, never both |
| `Answer` | what it says, the key, whether it is lasting, and the whole rule | Lasting without a rule: not offered |
| `Box` | the message box: empty, a draft, or cannot tell | Only "empty" types |
| `Message` | the exact words, the session, and what they are about | Shown before the confirming tap |
| `Pull` | number, title, state in words, order, branch, repository | |
| `Worktree` | branch, folder, changes, whether the folder is missing | |
| `Ref` | the text, its kind, and where it was seen | |
| `Copied` | text from another pane | Printing it in any form gives its length only |
| `Abilities` | what a terminal can do, each with the reason if not | See the terminal contract |

## From choosing to sending

```text
reading ──tap an answer──▶ chosen ──confirm──▶ sending ──▶ answered
   ▲                          │                   ├──────▶ still open
   └────── it changed ────────┴───────────────────┴──────▶ changed, nothing sent
```

- A changed prompt always goes back to reading, and what was chosen is forgotten.
- From "sending" there is no way back to "sending" without a new choice.
- A result that is not clear is shown as "not sure whether it arrived".

## A session's state

- **Asking:** the record says blocked, and its process is the session's.
- **Working:** the session file or the record says so. If they disagree, unknown.
- **At rest:** both say so.
- **Waiting,** as Home shows it: asking, or at rest with a last message that ends in a question.
