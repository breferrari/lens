# Research: a dialog with several questions

What is known is in [the question report](../../docs/reading-a-question.md#several-questions-in-one-dialog). This page says what has to be captured before the plan can be built, and what depends on it.

## How to make the captures

This uses the maintainer's quota, so it needs their yes first. It takes three throwaway sessions and about eight prompts, with the smallest model.

**The setup,** as for the captures before: an empty folder outside any repository, a Rex session of its own, `claude --safe-mode`. Keys go only to the pane that was created for this. At the end only that session is closed.

**For each capture save one look of Lens** (`internal/rex/look.lua`), which has everything together:

- the lines as text, and as the terminal gave them, with their colours
- the cursor
- all records of the pane, before and after
- the state in the session file

Write down which key was pressed just before, how long after it the look was, and the exact bytes of the key. The `←` and `→` are sent as `ESC [ D` and `ESC [ C`. If those do nothing, try `ESC O D` and `ESC O C`.

After each key, look at 0.1, 0.3, 1 and 2 seconds, and keep the looks that differ.

### Session 1: 100 columns, 45 rows

Prompt A:

> Use AskUserQuestion once with three questions, each single-select. First: "Which page should be ready first?" header "Pages", options "Search", "Cart", "Checkout", each with a short description. Second: "Which colour?" header "Colour", options "Blue", "Green", each with a short description. Third: "What should the shop be called?" header "Name", options "Garden", "Little shop", each with a short description. After I answer reply with only OK.

| Step | Do | It answers |
|---|---|---|
| A1 | Nothing. The dialog has just opened. Save also the last lines of the session's own log | Colours of the titles and descriptions. Whether the log has all questions already; look again after 10 seconds |
| A2 | `→` | How the second question looks as the open one, while the first has no answer |
| A3 | `←` | Whether the first page is the same as in A1, line for line |
| A4 | `2` | **Whether a digit chooses at once, and whether the dialog moves on by itself.** If only the cursor moved: Enter, and look again |
| A5 | `←` | How a chosen answer looks |
| A6 | `1` | Whether the answer changes, and where the dialog goes |
| A7 | On the second question: `1`, and Enter if it was needed before | The same for a middle question |
| A8 | On the third: `3`, the row for own words | Whether the digit only moves the cursor there. The names of the keys then |
| A9 | Type `7 roses`, do not press Enter | How the row looks. Then `←` and `→`: do they move inside the text or leave the question, and is the text still there? |
| A10 | Enter | **The last page, with all answered.** Its text, rows, keys and cursor |
| A11 | `←`, then `→` | Own words when one comes back. The last page again, the same as in A10? |
| A12 | What the last page says that submits | What the screen, the records and the log say afterwards |

### Session 1, the same prompt twice more

| Step | Do | It answers |
|---|---|---|
| B1 | Prompt A again. Compare `updated_at` with that of the first time | Whether the same dialog asked again has another identity |
| B2 | `→` three times | The last page with nothing answered |
| B3 | `←` three times, answer only the first, go to the last page | The last page with some answered. Does it warn? Do not submit |
| B4 | The other row of the last page, if it has one, such as "Cancel" | What it does |
| B5 | If the dialog is still open: Escape | The end without answers |
| B6 | Prompt A again. Answer all. On the last page press only the digit of the row that submits | Whether the digit alone submits |

### Session 2: 100 columns, 45 rows, several answers

Prompt C is that of `multi`:

> Use AskUserQuestion once with two questions. First, multiSelect true: "Which pages should be ready first?" header "Pages", options "Search", "Cart", "Checkout" with short descriptions. Second, single-select: "Which colour?" header "Colour", options "Blue", "Green". After I answer reply with only OK.

| Step | Do | It answers |
|---|---|---|
| C1 | `2` | Whether a digit ticks, whether the cursor goes along, and whether the page stays |
| C2 | `3`, then `2` again | Whether two ticks can be there, and whether the same digit takes one away |
| C3 | `2`, then `4`, the row for own words | What happens in it. Type `roses`, then Enter |
| C4 | ↓ until the cursor is on `Next`, then Enter | What `Next` does |
| C5 | Answer the second question | How the last page lists several answers together with own words |
| C6 | Submit | As A12 |

### Session 3: 46 columns, 45 rows

Prompt D has four questions with titles of 12 letters:

> Use AskUserQuestion once with four questions, each single-select with two options and descriptions of about 15 words. Headers: "First pages.", "Main colour.", "Name of shop", "Opening day.". The first two questions have the same text: "Which one do you prefer?", with the same options "One" and "Two". Third: "What should the shop be called?", options "Garden", "Little shop". Fourth: "When does it open?", options "Monday", "Friday". After I answer reply with only OK.

| Step | Do | It answers |
|---|---|---|
| D1 | Nothing | The titles in a narrow pane: cut, broken into rows, or only some of them |
| D2 | `→` to each of the others | Which is open when two have the same text. Whether the shown titles move |
| D3 | Answer all | The last page at 46 columns |
| D4 | Make the pane 14 rows high, look, make it 45 again, look | What a page that does not fit says is hidden |
| D5 | Submit | As A12 |

The captures become test data only after a check for names, paths and other private text.

## What depends on what

| If it turns out that | Then |
|---|---|
| the colours of the titles show the open question (A1 to A3, D2) | the plan holds |
| they do not | only the first question is ever certain. Lens then goes on refusing the dialog, or the log of the session has to name the questions. That is a new decision |
| a digit chooses and moves on (A4) | one key for each answer, as for a single question |
| a digit chooses and stays | the same key. The user goes on with the button to the next question |
| a digit only moves the cursor | the digit, a look that the cursor is there, then Enter: the way own words are sent today |
| the log has all questions at once (A1) | it can prove questions 2 to 4, as the record proves the first. Then their labels are known too |
| titles do not fit into one row at 46 columns (D1) | the reader needs that form, or the phone gets nothing from this feature |
| the last page lists the answers (A10) | Lens compares them with what was chosen |
| it does not | Lens shows what it sent itself, and says for which questions it does not know the answer |

## Two ways to answer

**Chosen: in step with the dialog.** Each confirmed tap is one step in the dialog, and Lens shows the page that is open there.

- What is typed is always about what is on the screen of that session right now, and what the user has just read.
- The half-finished state is in the dialog and nowhere else. Lens can restart, and the user can go on in the pane, or from the pane to the phone.
- Nothing reaches the agent before the submit, so a wrong step can be put right.

**Not chosen: collect all answers in Lens, then type them all after one confirm.** It takes fewer taps, and going back would type nothing. But Lens can see only the open page, so it would need another source for the others, and that is not proven (A1). It would also type a row of keys about pages that the user never saw on that screen, and stop somewhere in the middle when one does not fit. If A1 shows that the log has everything, this can be looked at again.
