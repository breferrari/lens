# Data model

All of it lives in `core`, in memory. Names here are the ones in the code.

| Type | Holds | Rules |
|---|---|---|
| `Source[T]` | the last value, when it came, and the error of the last try | "Late" and "failed" come from these. A value that never came is not an empty one |
| `Session` | id, name, folder, process, state, last message, since when, pane, and whether Lens may type there, with the reason if not | The pane is empty unless it is certain |
| `State` | asking, working, at rest, unknown | Decides what is shown. It is never enough for typing |
| `Seen` | one look at a pane: the record before, the screen with its cursor, the record after | Usable only if the record that counts is the same both times |
| `Record` | state, kind, message, process, id | The id changes each time something is asked. **A pane can have several.** Each subagent and each command in the background has one of its own, with a name; the session's own has none. Exactly one that asks counts, whatever is beside it. If none asks, the session's own counts, and there must be exactly one. While a part of it still works, the session does too |
| `Part` | the lines of a `Seen` that must not change before sending, with their colours | Whole, and there only once |
| `Outcome` | what became of what was typed: unclear, sent, changed, failed | Only "changed" and "failed" mean that nothing was typed |
| `Prompt` | the `Seen` it came from, its `Part`, the request, answers, the rows that only lead to the pane, or the reason it cannot be answered | Has answers or a reason, never both |
| `Answer` | what it says, the key, whether it is lasting, and the whole rule | Lasting without a rule: not offered |
| `Box` | the message box of a session that asks nothing, and its `Part`: empty, a draft, or cannot tell | Only "empty" types |
| `Message` | a name for its button, the exact words, and what cannot be undone by them | Shown before the confirming tap |
| `Pane` | id, folder, processes, records, what a program inside is told that it is called, and the terminal's session and window it is in | |
| `Text` | the end of what a pane holds, or why it could not be read | |
| `Repo` | a repository that somebody works in: its folder, its name, the folders of its sessions and panes, its `Pull`s, its `Tree`s and how those stand, the pull requests that are not open any more, and its `Number`s | One that a pane only names has just a name and `Number`s |
| `Pull` | number, title, state in words, order, branch | |
| `Number` | what GitHub says about an issue or a pull request that a pane names: title, and open, closed or merged | Or that there is none. Not answered is no `Number` |
| `Tree` | a worktree: branch, folder, number of changes and the files that have them, whether the folder is missing, or why it could not be read | |
| `Standing` | how a worktree stands: when it was touched, lines, commits not pushed, how far it is behind, the files that keep it from merging or that others changed too, and the pull request that it is left over from | A number that nobody knows is 0, and then it is not shown. Only what was fetched is known |
| `Past` | a pull request that is merged or closed: number, branch, last commit | |
| `Mention` | what another pane names: its words, its `Ref`, the pane, and since when Lens sees it there. `Named` adds what else is known: the session, the pull request, its `Number`, or the worktrees in which the file is changed | |
| `Request` | what a command wants: to show, to ask or to reload, and the pane it came from | Names no session: Lens finds that itself |
| `Ref` | the kind of thing, its name, a line, and where to look first | Can be compared. A page passes on where to look to what it names of its own kind. A kind that nothing opens yet leads nowhere, and keeps a tap from opening its neighbour |
| `Document` | title, where it is, and lines with their looks, a list of `Ref`s, a picture, or a gallery: a list whose entries have pictures | No codes and no widths. Its text is clean before it gets here |
| `Image` | a picture as a PNG, and its size in pixels | Never changed. An entry of a gallery without one says why |
| `Event` | what happened, and for a text the pane, its session and a `Copied` | |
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

Two sources can speak: the agent's own session file, and the terminal's record. **What is shown and what may be typed are decided apart.**

| The record | Shown | Typing |
|---|---|---|
| agrees with the session file | that state | allowed, if every other rule holds |
| disagrees | the record's state | off, until they agree |
| missing, though this terminal has `Status` | the session file's state | off |
| the terminal has no `Status` | the session file's state | off, and Lens says that this terminal cannot tell which question is open |

- A record counts only if its process is the session's. Of several, the one that asks counts, as above. Without one that asks, the session's own counts. Two that ask, or two of its own: the state is not known.
- **A session that works** takes only what the user wrote themselves. The other messages wait until it is at rest.
- **Waiting,** as Home shows it: asking, or at rest with a last message that ends in a question.
- So a waiting session is at the top of Home on every terminal, also where Lens cannot answer it.
