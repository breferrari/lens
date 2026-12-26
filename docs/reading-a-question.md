# Can Lens tell which question is open?

The result of LENS-4 and LENS-7, measured on 2026-12-23 with Claude Code 2.1.357 and Rex 1.0.1, in throwaway sessions.

**Every session ran in safe mode:** without a status line, hooks, plugins or the user's own settings, and with one small model. Real sessions can draw more around a prompt, and a status line can change by itself. What that does is in [Real sessions](#real-sessions).

**Yes, for questions with one answer, for permission prompts and for [several questions in one dialog](#several-questions-in-one-dialog), if Lens answers only when Rex and the screen agree.** Everything else has to be answered in its own pane for now. One small risk cannot be removed: see [The gap](#the-gap).

## The rule

Neither source is enough alone:

- **Rex's `blocked` record** holds the question with its answers, or what the permission is for. But when one prompt holds several questions, it keeps naming the first. It says nothing about which answers are visible, or where the cursor is.
- **The screen** shows the prompt as it is now. But it still shows it after Claude Code was killed, and an ordinary numbered list can look like a prompt.

So Lens offers an answer only when all of this is true, and refuses otherwise:

1. The record says `blocked`, and its process is the one in the session file.
2. The prompt is whole: its top line and its last line are on screen, and no "more lines" mark is.
3. What the record names is the same on screen, letter for letter apart from spaces. See [Permission prompts](#permission-prompts) for what it names.
4. The cursor is on an answer, not on the free text row, and nothing has been typed there.

**Which question it is** comes from the record's `updated_at`. It did not change when the cursor moved, the pane was resized or time passed. It did change when the same command was asked again, three times in a row.

A new Claude Code version that draws prompts differently breaks rule 2 or 3, so Lens stops offering answers. It should then say that it cannot read the prompt.

## Permission prompts

| For | The record says | On screen only | Answers besides yes and no |
|---|---|---|---|
| A shell command | `approve Bash:` and the command | | Always allow the folder. Switch to auto mode |
| A new or replaced file | `approve Write:` and the path | The content | Accept all edits this session |
| A change to a file | `approve Update:` and the path | The change | Accept all edits this session |
| A page | `approve Fetch:` and the address | The prompt | Don't ask again for that site |
| A file outside the project | `approve Read:` and the path | | Allow reading that folder this session |
| A web search | `approve Web Search` | What is searched | Don't ask again for this tool |
| An MCP tool | `approve SERVER - TOOL (MCP)` | The arguments | Don't ask again for this tool |

**Every answer in the last column grants more than the one request, so all of them are lasting permissions under invariant 4.** Lens can show the answer's whole text. For a web search or an MCP tool it says "this tool", so the button has to add the tool's name.

**The folder of a shell permission stands only on the screen,** so a damaged one would name another folder. In every capture it is the folder the session works in. Lens offers that answer only then, and otherwise leaves it to the pane.

**When part of the request is on screen only,** Lens must know that the screen and the record belong together: it reads the record, then the screen, then the record again, and refuses if `updated_at` changed. In ten prompts that came one right after another, the screen matched the record from the first look, eight looks each.

Damage to what is on screen only cannot always be seen. Lens refuses if the line numbers of a file have a gap or a repeat. It cannot notice a line that is gone from a tool's arguments or a description, the last lines of a file, or a gap between removed and added lines.

## A prompt longer than the pane

Measured on 2026-12-24 and 25 with Claude Code 2.1.358, in throwaway sessions, mostly at 50×45. The captures are `long-file`, `long-change`, `long-command` and `long-file-resized`.

- **The hidden lines are in the scrollback, in order.** Below the answers Claude Code says how many there are: "↑ 87 more lines". Counted back from the first visible line, that is exactly the first line of the prompt. So Lens reads that many lines more, and offers answers only if the prompt begins right there.
- **After a change of the pane's size** while the prompt is open, the scrollback has lines of both sizes, and the count leads somewhere else. Lens then offers nothing and says why. Opening the pane in an app changes its size too.
- **Before the key is typed**, the hidden lines are compared as well.
- **The session's own log is no replacement:** it had a new file at once, but a change was not there after 6 seconds.
- **A long command is still refused.** The record then says only "permission prompt", and not which command it is.
- A question longer than its pane is refused too. None was captured.

## Own words as the answer

Measured on 2026-12-24 with Claude Code 2.1.358, in a throwaway session, at 100 and 50 columns. The captures are in `own-words`.

- **The digit of the row "Type something else" only moves the cursor there.** In the row every digit is text, also the first one. So Lens presses that digit, waits until it sees the cursor in the empty row, and only then types.
- **The row is empty** if its hint is faint and the cursor stands right behind the number. The same words typed by somebody are not faint.
- **The record stays the same** while the cursor moves and while text is typed.
- **Before Enter** the whole question must be on screen with exactly these words in the row. When a text is so long that the question scrolls, Lens does not press Enter and says so.
- `2`, `/help`, `see @empty`, a text over three lines and Chinese signs stayed as they were typed. The first three and two sentences that begin with a digit were sent, and arrived letter for letter.
- **A `\` at the end** makes Enter start a new line, here and in the message box. Lens does not send such a text.
- A text of 1000 letters stays as it is here. In the message box 700 letters did too, but 900 became "[Pasted text]".
- At 50 columns the last line breaks inside "esc to cancel".

**Not tried:** a question with "Chat about this" below that row. Lens leaves its own-words row to the pane.

## Several questions in one dialog

Claude Code can ask two to four questions in one dialog. Measured on 2026-12-24 with Claude Code 2.1.358, in throwaway sessions at 100 and 46 columns. The captures are in `several-questions`, and the older ones without colours are `multi`, `multi-tab2` and `multi-one-picked`.

```text
  Ask  Pages ✔   Colour   Name   Submit

  Which colour?
  ❯ 1. Blue
       A cool, calm blue theme.
```

**Which question is open:**

- **The title of the open one is bold and inverse**, with the space on both sides of it. That holds for "Submit" on the last page too, and where the titles take two rows. No other title is inverse.
- **The record names the first question all the time**, with the same `updated_at`. So it proves the first page only. Lens refuses the dialog if the record and the colours do not agree about that one. The same dialog asked again has another `updated_at`.
- **Two questions with the same text cannot be in one dialog:** Claude Code refuses them. Lens tells pages apart by their place all the same.
- **`✔` behind a title** means that the question has an answer. One that takes several has it from the first tick on, so it does not mean "finished".
- **The same page can come with other bytes** after it is drawn again. Lens compares what the bytes look like when it reads, and the bytes themselves just before a key. So a page that was drawn again can be refused once, and never the other way round.

**What a key does:**

| Key | On a question with one answer | On one with several answers | On the last page |
|---|---|---|---|
| A digit | Chooses, and goes on to the next question or the last page at once | Ticks or takes the tick away. The page stays | `1` submits, `2` declines everything |
| The digit of the row for own words | Moves the cursor there. Then a digit is text, and the arrows move inside the text | Ticks the row, and what is typed goes into it | |
| `←` `→` | The question beside it. Nothing is chosen | The question beside it. The ticks stay | `←` goes back |
| Enter | In the row for own words: takes the text and goes on | On `Next`: goes on | |

- **An answer that was given** has `✔` behind its label when its question is open again, and the cursor is on it. Own words stand in their row with the `✔`, and the cursor is on the first answer. Choosing again changes the answer and goes on.
- **The last page** has `Title:  answer` for each question, or `Not answered`, then `1. Submit answers` and `2. Cancel`. **`1` submits also while questions have no answer**, so Lens has to refuse that itself. Several answers are in the order in which they were ticked.
- **A ticked label with a comma or a quote mark in it stands in quote marks**, on the last page and in the record, and a quote mark inside it has a backslash before it: `"Notebooks [A5, dotted]", Tea`. Own words stand as they were typed.
- **An answer longer than its line goes on in the row below**, from the column where the answer began (`wrapped-last`). No title begins there: titles are bold and begin in the third column. [Which of them Lens reads](#a-long-answer-on-the-last-page) is below.
- **Own words that were replaced by a listed answer are still there**, in a row of their own below that answer: `Note: 3 "in May" (56)`. All five captures of such a change show it: `note-last`, `note-ticks-last`, `note-middle-last`, `note-50-last` and `note-sent-last`. The mark and the title are as for any answer. **The program sends both**, so Lens shows the note before the submit: see [A note below an answer](#a-note-below-an-answer).
- **Afterwards** the screen has "Answered Claude's questions:" with each question and its answer, or "Declined to answer". Older ones can still be on the screen, so Lens counts them before the key.
- **At 46 columns** the titles break between two titles, and the last line is only `enter to select · esc to cancel`, or `space to toggle · esc to cancel` if the question takes several answers. The arrows work there too.
- **In a low pane** the first row of the titles goes out of the pane, and `↑ 2 more lines` is above the last line. Lens refuses that.
- **The session's own log** has all questions while the dialog is open. Lens does not use it: the screen says which one is open, and that is what it needs.

**What Lens leaves to the pane, because no capture shows it:**

- own words in a question that takes several answers, or in a row that has text already
- an answer on the last page that is longer than its line in [a form that is not certain](#a-long-answer-on-the-last-page), or that has [a note that is not](#a-note-below-an-answer)
- "Chat about this", answers with a preview, and plan mode

**Two titles are read wrongly, and both are refused:** one with three spaces in it looks like two, and one that ends in `✔` looks answered.

**A listed answer in place of own words:** the old words stay as a note on the last page. Seen in the session of `note-sent-last`, but not captured: after going back they stand in their row with the `✔`, and choosing a listed answer does not remove them. A question with words in its row is answered in its pane, and the way to the others stays open.

**Not seen, and checked after the key instead:** whether the mark behind the title goes with the last tick. If the dialog does something else, Lens says so and types nothing more.

### A long answer on the last page

Captured on 2026-12-26 at 46 and 50 columns.

```text
  Peças:   "Vestidos \"festa\"", Bolsas de
           couro
  Preço:   10% de desconto
```

- **Two columns stay free at the right edge.** At 46 columns a row with 44 is there (`note-ticks-last`), and a word that would have ended in column 45 went to the next row (`note-middle-last`). `wrapped-last` and `note-50-last` fit that too.
- **A row ends between two words**, and the space there is not shown. Only a word that is longer than a whole row is cut, and then the row is full (`read-outside-50`). A hyphen is no place to break (`long-write-50`).

So Lens joins two rows with a space if the second begins right below the answer, looks the same, and its first word had no room in the first. How many spaces were there cannot be seen, so two would be read as one. It refuses:

| Form | Why |
|---|---|
| A first row that is full to the last column it may use | A long word may have been cut there, and then no space belongs between the rows |
| A second row whose first word had room above | It is something else, such as a note or a new line in own words |
| A second row that begins with `Note:` | It is no part of the answer, but [a note](#a-note-below-an-answer), or looks like one |
| Three rows or more | No capture shows an answer like that |
| Signs that may take two columns, such as Chinese ones or emoji | No capture shows where such a row ends |

One capture shows a long answer. That the width and the breaks are the same for all rows there rests on the four with a note at 46 and 50 columns.

### A note below an answer

```text
  Weekend:    Both
              Note: only in May
  Signature:  Peonies
```

**What is sent:** one such page was submitted on 2026-12-26 at 100 columns, with Claude Code 2.1.358. It is `note-sent-last`.

| Where | What |
|---|---|
| What the model was told | `"Which day do you want the shop to be open on weekends?"="Both" notes: only in May` |
| The answer in the record | `Both` |
| The annotation in the record | `{"notes": "only in May"}` for that question |
| On the screen afterwards | `→ Both · note: only in May` |

So Lens shows the note below its answer, as the program does, and lets the user submit. It says "not chosen here" below a note whose words were not written in Lens for that question.

**What Lens reads:** a row that begins with `Note:` in the column of the answer and looks like it, if the answer above had room for that word. Without room the answer itself may go on there. A note may go on in one more row, by the same rules as a long answer. Lens refuses the page otherwise:

| Form | Why |
|---|---|
| A first row of the note that is full to the last column it may use, as in `note-ticks-last` | A long word may have been cut there |
| Three rows or more, or an answer of two rows with a note | No capture shows it |
| Signs that may take two columns, in the note or in the answer above it | As for a long answer |

**What it rests on:** a note in one row on two captures, at 46 and 100 columns, and in two rows on two, at 46 and 50. What is sent rests on one page, with a note in one row. Two free columns and breaks between words fit every capture, so Lens takes them for every width. No capture shows a wrapped note in a pane wider than 50 columns, two notes on one page, or a note in a question that takes several answers. **Not captured, and not refused:** two notes on one page, which Lens reads each as the one below its own answer, and a note in a question that takes several answers. Lens leaves own words in such a question to the pane, so a note there was written in the pane, and Lens shows it with "not chosen here".

### One question that takes several answers

Captured on 2026-12-25 with Claude Code 2.1.358 at 46 columns. The first line is `Ask · Title`, and the last row is `Submit` where a dialog with several questions has `Next`. A digit ticks an answer, `→` puts the cursor on `Submit`, and Enter there submits at once, without a last page.

For Lens it is a dialog with one question, and the cursor on `Submit` is its last page. How to go back from there was not captured, so Lens has no button for that. The last line is `space to toggle · esc to cancel`, and `enter to confirm · esc to cancel` on `Submit`. How it looks in a wide pane was not captured: Lens takes a line that ends in the same words.

## What was tried

| Case | Result |
|---|---|
| Question with one answer | Works, also with long text, accents, quotes and numbers inside |
| Shell command to approve | Works, also from a subagent, in a resumed session, and with numbered lines in the command |
| Permission for a file, a page, a search or an MCP tool | Works |
| The same command asked again | Told apart |
| Several questions in one | Works in the invented world, against captures of each page. 30 fresh dialogs went through at 142, 104, 100, 50 and 46 columns, with 89 right answers of 89, each compared with what Claude Code recorded. 5 more were refused on the last page at 50 and 46 columns: one because an answer was longer than its line, which Lens reads now, and four because own words that were replaced stood there as a note, which it reads now in three of them. See [above](#several-questions-in-one-dialog) |
| One question that takes several answers | Works in the invented world, against captures of each step. See [below](#one-question-that-takes-several-answers) |
| Free text row | Offers no answers while the cursor is there, because a digit is typed as text. For own words see [below](#own-words-as-the-answer) |
| Plan to approve | Refuses. The record says only "approve plan" |
| Pane too small to show it all | Refused at 50×20, 40×12, 100×10 and 30×8, worked at 50×40. Files are now read [with the scrollback](#a-prompt-longer-than-the-pane) |
| Ordinary numbered list | Refuses: nothing is blocked |
| Unsent draft | Seen. It is plain text after `❯`, and Claude Code's own suggestion is faint |
| Claude Code ended or killed | Refuses. Rex drops the record at once, though the killed session's file still says "waiting" |

**Wrong answers sent: 0 of 73**, each compared with what Claude Code recorded. They were fresh prompts at 100 and 50 columns, and the answers were picked at random:

| Questions | Shell | Edit | Write | Fetch | Read | MCP tool | Search |
|---|---|---|---|---|---|---|---|
| 20 | 20 | 14 | 3 | 6 | 6 | 2 | 2 |

Only yes and no were sent to permission prompts, never a lasting permission. **Refused: 1 of 74**, a long question the reader did not know yet; after that was fixed it refused none. These panes were tall enough and the requests short, so this is not how often it would refuse in daily use.

The prototype's reader offers an answer in ten of LENS-4's captures where this one refuses, among them the free text row, the second of two questions and the plan.

## The gap

Lens checks, then sends, and Rex has no way to send only if nothing changed. The key arrives about 33 ms after the last check. **Claude Code accepts a key the moment a new prompt opens**, so if the question changes in that gap:

- another prompt opened: the key answers it. `1` usually means yes.
- no prompt opened: the digit lands in the message box, unsent, in front of whatever is typed next.

This needs someone to answer in the pane itself in the same 33 ms, or Claude Code to close the prompt by itself then. **Lens can make it about a hundred times smaller,** by checking and sending inside one Rex script. The key then follows the check after about 0.3 ms. The [research for the first version](../specs/001-first-version/research.md) compares both ways. Lens can also notice afterwards, because the record changes, and say so. It cannot take the key back. All pages of a dialog with several questions have one record, so for them the script reads the screen once more last: [the plan](../specs/003-several-questions/plan.md#the-gap-before-the-key) has the numbers.

## Real sessions

On 2026-12-23 and 24 a test looked at the maintainer's own sessions for some hours, with their setup. It could only read, and it kept counts and reasons, never a text. It ran an early version of the reader. It saw five prompts:

| Prompts | What the reader did |
|---|---|
| 3 permissions | Offered from the first look to the last |
| 1 permission | Refused at first, because it was not whole on the screen, and offered later |
| 1 question | Refused every time: drawn in a way that the reader did not know |

- **The setup did not disturb a prompt.** In three of the five, lines outside the prompt changed by themselves while it was open. The prompt itself never did. No full line stood below one, and never more than four lines.
- **Four offered a lasting answer,** with its whole rule. One had an answer that only its own pane can take.
- **Why the one question was refused is not known,** because no text was kept. The reader has since learned one more form, a question asked in plan mode. Whether it was that is a guess.
- **Missed by this look:** Lens could type into no session that has a name, because the name stands in the line above the message box. The throwaway sessions had none, and the look counted lines but never asked whether the box could be read. The maintainer found it on their first try. Fixed since.
- **A session at rest** has one or three lines below its message box. In 19 of 147 looks, something moved within two seconds.
- **"Its state is not known yet"** came up at more than 6,000 looks. A session with several agents has a record for each, and none of them asks. On Home it shows as working, and nothing can be typed into it then anyway.

**Five prompts are too few to say how often Lens refuses.** That takes the 100 prompts of LENS-31. No rule for reading a prompt had to change. One for the message box did: see [typing at rest](typing-at-rest.md).

To look again, after asking whoever uses the sessions: `go test -tags realsessions -run TestRealSessions -watch 1h -timeout 2h -v .`

## 175 fresh prompts

Measured on 2026-12-24 with Claude Code 2.1.358 for LENS-31. Lens itself ran, with taps and keys, beside throwaway sessions with one small model. The panes had 142×85, 104×50 and 50×45 characters. The first is what the maintainer uses on the computer. The other two are guesses for the phone, unfolded and folded, because nobody has measured those.

**Wrong answers sent: 0 of 157.** For 156, what Claude Code recorded is what was chosen. For one web search the session was closed before it recorded anything. The answers were picked at random, among them "No" and the user's own words, and never a lasting permission.

**Refused in the first round: 16 of 115.** Most of it was the fault of the reader:

| Prompt | Refused | Why |
|---|---|---|
| Question | 0 of 47 | |
| Shell command | 4 of 32 | A note such as "A variable in this command can't be checked before it runs" was not known. With it the answer for the folder can be missing |
| New file | 8 of 12 | An empty line in the file was taken for a missing one. At 50×45 two of the files are also too long |
| Change to a file, read, page | 0 of 19 | |
| Web search, MCP tool | 4 of 5 | At 142 columns the lasting answer names the tool and the folder, and the line "This tool" is not there |

**After the fix: 2 of 60,** both a new file that is too long for 50×45. This round had only questions and the kinds that were refused before.

- **Three times Lens said "that question has changed" and sent nothing,** although nobody had touched the prompt. Why is not known. It did not happen again in 36 more prompts, and in 642 looks at three open prompts nothing on them changed.
- **"Sent, but it has another question open now"** came up in about one of ten answers, when the next prompt opened at once. The answer was right each time.
- An answer such as "don't ask again for: python3 *" is not offered. It stays visible, as a rule that Lens does not know.
- These sessions ran without the user's own settings, hooks and plugins.

## Not tried

- Permission prompts for notebooks, skills and other tools. Lens refuses what it does not know.
- Records longer than Rex allows (2,048 bytes), other languages of Claude Code, and other versions.
- Linux, and any terminal other than Rex.

The captures are in [`internal/world/testdata/claude-code-2.1.357`](../internal/world/testdata/claude-code-2.1.357), and `index.json` says what each should lead to. The reader used here was a throwaway and is not in the repository.
