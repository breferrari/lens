# Implementation Plan: Answer a dialog with several questions

**Branch**: `shape-several-questions` | **Date**: 2026-12-24 | **Spec**: [spec.md](./spec.md)

**Status**: Approved, built. The captures came after the approval, and this plan is corrected with them. What the dialog does is in [the question report](../../docs/reading-a-question.md#several-questions-in-one-dialog), and only there.

## Summary

**Lens stays in step with the dialog.** It shows the page that is open there, and each confirmed tap is one key, or one short row of keys, in it. All state is in the dialog. The safety comes from what is there already: one script compares the record and the whole prompt on screen, with its colours, and types in the same moment. New is that Lens knows which question is open, that it can press `←` and `→`, and that it looks more often while such a dialog is on its page.

No module is added.

## How Lens recognises the questions

`internal/claude` reads a page into its titles, marks, question, answers and keys.

| What | Known by |
|---|---|
| It is such a dialog | The first line begins with `Ask` and two spaces and ends with `Submit`, and two to four titles are between them. The last line is one of those that the captures have, wide or narrow |
| How many, and their titles | The line of titles |
| Which have an answer | `✔` behind the title. Any other mark refuses the dialog |
| Which is open | The colours of its title: exactly one title is bold and inverse, and nothing else in those lines is inverse. **For the first question the record has to say the same.** If the two do not agree, the dialog is refused |
| Its answers | Numbered from 1, exactly one cursor, the row for own words last, as for a single question |
| Label and description | For the first by the record. For the others by their colours: a description is faint |
| The last page | Its place in the titles, and exactly its rows, `Submit answers` and `Cancel` |

The record cannot prove the text of questions 2 to 4. They are treated like the content of a file in a permission prompt: record, screen, record again. Because a page that is being drawn could mix two questions, Lens looks a second time and takes the page only if both looks are the same.

## What changes in the parts

| Part | Change |
|---|---|
| `core` | `Prompt` gets `Steps` (title, answered), `At`, `Many`, `Moves` (an arrow turns the page), and for the last page `Review`, the answers it lists. `Prompt.Page()` is the record's id with the place, and is what a tap carries. Today a tap carries the id alone, **and that is the same for all questions of a dialog**, so a tap for the first could choose in the second. `Prompt.Same` compares the steps too. `Input` gets `Press`: nothing, left or right |
| `claude` | The reader above. `Prompt` gives a page of a dialog in place of the refusal |
| `rex` | `SendIf` types `Press` as `ESC [ D` or `ESC [ C`. It is a closed list, so a text still cannot have a control code. The script itself compares as before |
| `app` | What follows a key, below. Looking again every 2 seconds while such a page is open |
| `screen` | The row of steps, the buttons to the neighbours, and the last step |
| `world` | A dialog that behaves like the captures: it turns, marks, takes own words, submits and declines |

**Why Lens has to look more often:** when somebody turns the page in the pane, neither the record nor the session file changes. Today Lens would see it after up to 20 seconds, or when a key is refused. The look costs one command every 2 seconds, only while that page is open.

## What the page shows

Drawn at 46 and 95 columns. From the top:

1. **The steps:** `✓ Pages  ● Colour  ○ Name  ○ Submit`. Green has an answer, cyan is open. It takes a second row if it needs one. It is no button: a title is too small for a finger.
2. **The question** and a card for each answer, as today. An answer that was given before has "your answer" in its card, and one of several has "ticked".
3. **`‹ Pages`, `Name ›` and "Go to pane"** in one row, or in two if the names need it. They lead to the neighbours only, so one tap is one key. They have the names of the questions, because the bar has "Back" and "Next" already, which mean pages of Lens.
4. **The button that confirms:** "Choose it", "Open Pages again", "Open Name", "Open the last step", "Tick Search and Cart".

**A new page begins at its top,** also if it was turned in the pane. Otherwise somebody who had scrolled down to an answer could answer the next question without having seen it.

The last step has each question with its answer below it, the card "Submit answers", which are the words of the dialog, and the button "Submit 3 answers". In a pane too low for all of it the card stands below the last answer and scrolls with the text, so it cannot be tapped before the answers were there. `Cancel` is not offered, because it declines everything. Below 18 rows the bar has the button, as today. Where the name is too long for it, it says "Do it" with the whole name above.

## Which key, and what is checked before it

Each row is one confirm. "The page" is every line from the line above the titles to the last line, with colours and cursor. "The record" is its id, and that nothing else asks.

| Confirmed | Checked in the script | Key | Then Lens waits until |
|---|---|---|---|
| An answer, one of several to pick from | the record, the page | its digit, which also goes on | the title of that question has its mark and the next page is open, or the answer has its mark |
| A neighbour | the record, the page | `←` or `→` | the neighbour is open and all marks are as before |
| Own words | the record, the page | the digit of the row | the cursor is in the empty row |
| | the record, the page with that cursor | the words | exactly the words are in the row |
| | the record, the page with the words | Enter | the title has its mark |
| Several answers | the record, the page | the digit of the first change | only that tick, the mark of the title and the cursor differ |
| | the record, the page as it is now | the digit of the next change, and so on | the same |
| Submit | the record, the last page. In `core` before it: every step has an answer | `1` | the record is gone, or is another one |

Waiting is at most 2 seconds, in looks of 0.2. The way for own words is the one that exists.

## The gap before the key

All pages of a dialog have one record, so only the screen shows that a page was turned. For a page the script therefore reads the screen once more, as the last thing before each key: before an answer, a tick, left, right, own words, their Enter, and the submit. If anything differs from its read before, also the cursor or a line outside the dialog, it types nothing. Between that read and the key there is nothing, as between the record and the key of a single question. For single questions and messages the record stays last, because the same text can be asked twice.

**What is left:** a key can still land wrongly if the page is turned within one call of Rex, about 0.3 ms, as for a single question. On the last page a wrong `1` submits, and that cannot be taken back. A new dialog that looks the same down to the cursor would have to come between the read of the record and the key, and a program needs longer than these two calls to end one dialog and draw the next.

`TestRaceInTheStandIn` changes the question about every 80 ms, at random moments, while Lens looks and types. Two runs of a minute for each case, on 2026-12-25:

| What changes | Sent | On the wrong question | Refused |
|---|---|---|---|
| A new question, with a record of its own | 2542 | 13 (0.5 %) | 311 |
| Another page of one dialog | 5260 | 32 (0.6 %) | 666 |
| Another page, before there was the last read | 5406 | 133 (2.5 %) | 543 |

The first two differ by less than chance can explain. These are no real error rates: nobody turns pages that fast, and a call of the stand-in takes longer than one of Rex. On the real Rex, `TestRace` with `-pages` measures it.

**What the last read costs:** one call. If the text with its scrollback is longer than 64 KB, Rex gives it in pieces, and it is two: the second one gets the same end that was read before. The gap is then two calls long. Rex also writes out the whole scrollback once more, which took 2 ms with 1,000 lines and 37 with 100,000.

## What Lens says afterwards

What a look said counts only until the next one. If that fails or cannot be read, Lens is not sure any more. A page that a step has led to is taken only after two looks that are the same.

| What it sees | What it says and does |
|---|---|
| The mark is there | Shows the page that is open now, with nothing marked. A tap in the next 350 ms does nothing |
| The page is as before | "it did not take the answer". No second key |
| Another question is open, and the one before has no mark | "the page was turned: that question has no answer yet" |
| The dialog is not the one it was | "another question of it is open now, nothing was sent", if only the page is another |
| The question had an answer already, and another one was chosen | It cannot see the difference from the mark. It counts as taken if the dialog went on to the next page. The last step shows what counts |
| The script says "changed" | "that question has changed, nothing was sent". The choice is dropped, and the page is read again |
| The script cannot say whether the key arrived | "not sure whether it arrived, look in its pane" |
| After submit the record is gone | "submitted", and back to Home |
| Another record asks | "submitted, and it has another question open now", if the screen says that this dialog was answered. Otherwise "not sure" |
| After submit the dialog is still open | "it was not submitted", and the last step as it is |
| The screen says "Declined to answer" | "it was closed without answers" |

Lens remembers, until the record changes, which answer it typed for which place. Of several answers it remembers what was ticked when its own last key had arrived, and nothing if the last tick was taken away. It uses that for one thing only: on the last step it says "not from here" or "you chose Green here" where the dialog shows something else. It never makes a mark or an answer appear.

## Constitution Check

| Rule | How the plan meets it |
|---|---|
| Touch first | Every step has a button, also going back |
| Never guesses | The last step is read from the dialog, not from what Lens believes |
| Phone width | Drawn at 46 columns. The titles of the dialog can be read there, also in two rows |
| 1 same question | The id is the same for all questions of a dialog, so the place counts too, and the script compares the line of titles with its colours. Two questions with the same words are two |
| 2 drafts | Own words that somebody began to type refuse the question |
| 3 certain pane | As today |
| 4 hard to undo | The last button says "Submit 3 answers" and the page says which session gets them |
| 5 outside text | `Press` is a closed list, so no text becomes a key. Titles are cleaned like everything else |
| 8 failed sources | "Cannot tell" is its own result after every key |
| 12, 13 | As today. Going to another question types a key, so it takes two taps as well |

## The log

The words are in [the log's contract](../002-log/contracts/line.md#a-dialog-with-several-questions), with what they prove.

## Tests

Test first, and against the captures:

- Every capture gives what its entry in `index.json` says. Damaged ones are refused: a title gone, two open titles, none, another mark, a page mixed from two.
- `TestInvariant1`: the page is turned between look and tap, tap and confirm, and look and key; two questions with the same words; the same dialog asked twice. Nothing is typed.
- `TestInvariant13`: no key before a confirm, for an answer, a move and the submit.
- `TestInvariant12`: a second tap at the same place right after the page turned does nothing.
- A key that does nothing, one that comes late, and a script that cannot say: Lens never types twice and never says "submitted".
- Several answers: the page changes after the first key, and the second is not typed.
- `Press` in the tests that every terminal has to pass, and on the real Rex.
- The dialog of the invented world draws the same pages as the captures after the same keys.
- The pages at 46, 50, 66, 95 and 104 columns, with four titles of 12 letters.
- The invented world from the first tap to the submit, with going back.

Then 30 fresh dialogs of the real program, after the maintainer's yes, as for single questions.

## Order of work

1. The captures, with the maintainer's yes. The question report and this plan are corrected with what they show.
2. The reader, and the place in `Prompt` and in each tap.
3. `Press`, for every terminal.
4. The pages, one answer for each question, going to a neighbour, the last step and submit, own words, and several answers, with their lines in the log.
5. The fresh dialogs, after the maintainer's yes.
