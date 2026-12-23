# Can Lens tell which question is open?

The result of LENS-4, measured on 2026-12-23 with Claude Code 2.1.357 and Rex 1.0.1, in throwaway sessions.

**Yes, for questions with one answer and for shell commands, if Lens answers only when Rex and the screen agree.** Everything else has to be answered in its own pane for now. One small risk cannot be removed: see [The gap](#the-gap).

## The rule

Neither source is enough alone:

- **Rex's `blocked` record** holds the question with its answers, or the command. But when one prompt holds several questions, it keeps naming the first. It says nothing about which answers are visible, or where the cursor is.
- **The screen** shows the prompt as it is now. But it still shows it after Claude Code was killed, and an ordinary numbered list can look like a prompt.

So Lens offers an answer only when all of this is true, and refuses otherwise:

1. The record says `blocked`, and its process is the one in the session file.
2. The prompt is whole: its top line and its last line are on screen, and no "more lines" mark is.
3. The question and answers, or the command, are the same in both, letter for letter apart from spaces.
4. The cursor is on an answer, not on the free text row, and nothing has been typed there.

**Which question it is** comes from the record's `updated_at`. It did not change when the cursor moved, the pane was resized or time passed. It did change when the same command was asked again, three times in a row.

A new Claude Code version that draws prompts differently breaks rule 2 or 3, so Lens stops offering answers. It should then say that it cannot read the prompt.

## What was tried

| Case | Result |
|---|---|
| Question with one answer | Works, also with long text, accents, quotes and numbers inside |
| Shell command to approve | Works, also from a subagent, in a resumed session, and with numbered lines in the command |
| The same command asked again | Told apart |
| Multi-select, or several questions in one | Refuses |
| Free text row | Refuses. A digit there is typed as text |
| Plan to approve | Refuses. The record says only "approve plan" |
| Pane too small to show it all | Refuses at 50×20, 40×12, 100×10 and 30×8. Works at 50×40 |
| Ordinary numbered list | Refuses: nothing is blocked |
| Unsent draft | Seen. It is plain text after `❯`, and Claude Code's own suggestion is faint |
| Claude Code ended or killed | Refuses. Rex drops the record at once, though the killed session's file still says "waiting" |

**Wrong answers sent: 0 of 40**, each compared with what Claude Code recorded: 20 questions and 20 commands, at 100 and 50 columns, with answers picked at random. **Refused: 1 of 41**, a long question the reader did not know yet. After that was fixed it refused none of the next 34. These panes were tall enough, so this is not how often it would refuse in daily use.

The prototype's reader offers an answer in ten of the captures where this one refuses, among them the free text row, the second of two questions and the plan.

## The gap

Lens checks, then sends, and Rex has no way to send only if nothing changed. The key arrives about 33 ms after the last check. **Claude Code accepts a key the moment a new prompt opens**, so if the question changes in that gap:

- another prompt opened: the key answers it. `1` usually means yes.
- no prompt opened: the digit lands in the message box, unsent, in front of whatever is typed next.

This needs someone to answer in the pane itself in the same 33 ms, or Claude Code to close the prompt by itself then. Lens can make it smaller, by talking to Rex without starting a command each time. It can also notice afterwards, because the record changes, and say so. It cannot take the key back.

## Not tried

- **Permission to edit a file, fetch a page or use an MCP tool.** The reader refuses them until each has been captured. They are common, so this decides how useful answering from Lens is.
- Records longer than Rex allows (2,048 bytes), other languages of Claude Code, and other versions.
- Linux, and any terminal other than Rex.

Also seen: "Yes, and switch to auto mode" grants more than one command, so it belongs with the lasting permissions of invariant 4.

The captures are in [`internal/world/testdata/claude-code-2.1.357`](../internal/world/testdata/claude-code-2.1.357), and `index.json` says what each should lead to. The reader used here was a throwaway and is not in the repository.
