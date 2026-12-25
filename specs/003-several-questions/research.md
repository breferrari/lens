# Research: a dialog with several questions

What the dialog looks like and what each key does is in [the question report](../../docs/reading-a-question.md#several-questions-in-one-dialog). This page says how it was found out, and what was decided from it.

## How the captures were made

With the maintainer's yes, on 2026-12-24, with Claude Code 2.1.358 in throwaway sessions: an empty folder outside any repository, a Rex session of its own, and keys only to the pane that was created for this. Each capture is one look of Lens (`internal/rex/look.lua`): the lines with their colours, the cursor, and the records before and after.

| Session | Size | Dialog |
|---|---|---|
| A, B | 100×45 | Three questions with one answer each: answered, changed, in own words, left open, declined, submitted |
| C | 100×45 | Two questions, the first with several answers |
| D | 46×45, then 46×14 | Four questions with titles of 12 letters |
| E, on 2026-12-25 | 46×45 | Two questions, the first with several answers, and one such question alone |

Those that a test needs are in `internal/world/testdata`, in `several-questions`, checked for names, paths and other private text. `index.json` says for each what Lens has to read.

## What came out, and what follows

| Question | What the captures show | So |
|---|---|---|
| Do the colours show which question is open? | Yes, also in two rows of titles | The plan holds |
| Does a digit choose at once? | Yes, and it goes on to the next page | One key for each answer |
| What do the arrows need to be? | `ESC [ D` and `ESC [ C` | `Press` types these |
| Does the last page list the answers? | Yes, and "Not answered" | Lens compares them with what was chosen |
| Does it submit with a question open? | **Yes** | Lens refuses it before it types |
| Do the titles fit at 46 columns? | They take two rows | The reader joins them |
| Has the session's own log all questions? | Yes | Not needed. It would be a second source that does not say which one is open |

What no capture shows is refused, or looked at after the key. The question report lists it.

## Two ways to answer

**Chosen: in step with the dialog.** Each confirmed tap is one step in the dialog, and Lens shows the page that is open there.

- What is typed is always about what is on the screen of that session right now, and what the user has just read.
- The half-finished state is in the dialog and nowhere else. Lens can restart, and the user can go on in the pane, or from the pane to the phone.
- Nothing reaches the agent before the submit, so a wrong step can be put right.

**Not chosen: collect all answers in Lens, then type them all after one confirm.** It takes fewer taps, and going back would type nothing. The session's own log has all questions, so Lens could show them. But it would type a row of keys about pages that the user never saw on that screen, and stop somewhere in the middle when one does not fit.
