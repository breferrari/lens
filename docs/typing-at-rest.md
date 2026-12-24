# Can Lens type into a session at rest?

The result of LENS-25, measured on 2026-12-23 with Claude Code 2.1.357 and Rex 1.0.1, in throwaway sessions in safe mode, with one small model. LENS-26 added the cursor, from a fourth session. FR-015 asks for it.

LENS-41 lets the user's own words go to a session that works too, by the same rules for the box. There the record changes with each step, so Lens checks that nothing asks, not that the record is the same. In a session that worked, the box and the cursor looked the same in 60 looks over 28 seconds. Sending to one was tried only in the invented world and with a made-up program in the real Rex.

**Yes, if the message box is empty beyond doubt, and if Lens looks at it once more just before Enter.** Without the second, words that somebody types in the pane at that moment are sent along with Lens's own.

## When the box is empty

All of this must be true. Otherwise there is a draft, or Lens cannot tell, and it types nothing.

1. Rex's record and the session file both say that it is at rest.
2. The last two full lines on screen have exactly one row between them. If the session has a name, it stands in the upper line: `──── shop ─`.
3. That row begins with `❯`. Nothing follows it, or only faint text, which is a suggestion.
4. The cursor is in that row, in the third column: behind the sign and a space.

| What is there | How it looks |
|---|---|
| Nothing, before the first message | `❯` and a faint suggestion |
| Nothing, later | `❯` alone |
| A draft | `❯` and plain text. More lines make the box higher |
| **Only a space, or empty lines** | `❯` without any text, as if it were empty. But the cursor is further to the right |
| Pasted text | `❯ [Pasted text #1 +10 lines]` |
| A draft too long to show | Many rows, and the line above them says how much is hidden: `─── ↑ 1 more ───` |
| **Only a space, with the cursor moved back before it** | The one thing that cannot be told from an empty box. The message then has a space more at its end |
| **Shell mode** | `!` and the same faint suggestion as an empty box. A message there would run as a command |
| The help | An empty box with other lines below it. A text that comes now closes the help and stands in the box |
| A menu or the transcript | No box, or other lines below it. With a menu open, Rex still says "at rest", but the session file says "waiting" |
| A draft put away with ctrl+s | An empty box, and "draft stashed" above it. Typing there is fine |

The captures are in [`message-box`](../internal/world/testdata/claude-code-2.1.357/message-box), and `index.json` says what each one should lead to. A capture of the prompt history is left out, because it lists prompts from other projects.

**The box did not change by itself** in 25 seconds before the first message and 45 seconds after an answer, looked at about four times a second. The lines above and below it did. So only the box is compared, never what is around it.

## The gap

Lens looks, types its text, waits 0.3 seconds and presses Enter. A text and an Enter that come together are taken as a paste.

| In between | What happened |
|---|---|
| Somebody types | **Their words are sent with Lens's,** as one message. Tried once |
| A session wakes by itself, from a timer | Rex's record changed 1.1, 1.2 and 1.5 seconds before a question opened, because the model has to answer first. So the check just before Enter sees it |
| Something still runs in the background | The session is not "at rest": Rex says "working", and the session file says "shell" |

If a question opens all the same:

- **The text alone answers nothing.** Over a permission prompt, "Yes", "No", "Status?", "What's left?" and "Merge #42" were ignored, although one has digits. A text that came in the moment the prompt opened waited in the message box.
- **Enter is the danger.** Over an open permission prompt it means "1. Yes". When a text was waiting in the box, Enter put it in the queue, and the prompt stayed open.
- In a question with a free text row, the text lands there, and Enter sends it as the answer.

**What is left** is the time between the last check and Enter, about 0.3 ms inside one Rex script. In that time somebody would have to type, or a session would have to wake and open a question. That took a session more than a second.

## A mistake in the test

**A message is an instruction, whatever was meant by it.** The first test message ended with "Merge #42", and the small model asked to run the command that merges. The test script was meant to type digits into the message box and did not look first, so it typed them while that permission prompt was open.

Nothing was approved or run. The digits were ignored, the prompt was declined, and the folder was no repository. After that, `gh` and `git` were forbidden in the sessions, and the script typed only into a session at rest.

**Lens's own path would not have typed there:** `SendIf` compares the record and the box first. The record said that something was asked, and no box was on screen. Either one is enough to send nothing.

## What this asks of LENS-26

- Just before Enter, the box holds exactly Lens's own text, and the record is still the same. If not, Lens leaves the text there, presses nothing and says so.
- The four rules above, tested with the captures.
- The session file counts as well as the record.

## Not tried

- A session woken by another session, or by a message from a phone.
- Vim mode, other languages of Claude Code, and other versions.
- How often the gap is hit in a real session under stress. For prompts, the [stress test](../specs/001-first-version/research.md) used a made-up program.

**Not the hint below the box.** The first version of this report used `? for shortcuts`, which goes away as soon as anything is typed. But a status line or a mode such as auto mode takes its place, so in a session with its own setup it is mostly not there at all.

**Tried with the real program:** Lens's own parts typed "yes" without Enter, refused to type over that, sent one message, and answered one question. The question was asked in plan mode, where a line that names the file of the plan stands above it. Lens refused it at first, and knows that line now.

Used: 4 sessions, 12 messages, and 4 times that a session woke by a timer. While they are open, throwaway sessions show up in the maintainer's own Lens like any other, also as waiting for an answer.
