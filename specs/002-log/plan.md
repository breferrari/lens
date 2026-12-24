# Implementation Plan: A log of what Lens decides

**Branch**: `shape-the-log` | **Date**: 2026-12-24 | **Spec**: [spec.md](./spec.md)

**Status**: Draft

## Summary

One small part, `internal/record`, writes lines to a file. Go's own library does the work (`log/slog` with its text form), so no module is added. The parts that decide something tell it what they decided. It takes only the fixed words of Lens, numbers and signs: **a text from outside does not even compile as a value.**

## How a text is kept out

- `record.Word` is a type of its own. A constant in the code of Lens becomes one by itself, but a variable with a text in it does not. So `reason=` can only ever be a sentence that is written in the code.
- `record.Text(s)` is the only way to say something about a text. It keeps the length and the sign, and forgets the text.
- `record.Said(err)` takes the words of an error of Rex. Only `internal/rex` may call it, and the test that watches the imports watches this too.
- **A test uses everything** in the invented world, where every text from outside holds one odd word: sessions, prompts, answers, names, files, pull requests, notes, copies and the errors of every command. The test fails if the word is in the file, or if a kind of line in the contract never came. The second half shows that the test did not pass because nothing was written.

Some reasons of Lens hold an outside text today, such as "its pane could not be read: ...". There the log has the fixed part, and what the terminal said is in the line of that call.

## Where the lines come from

| Lines | Where |
|---|---|
| `rex` | `Terminal.run` in `internal/rex`, the one place that every command goes through |
| `typed` | the end of `SendIf`. The script gives back the check that stopped it; Lens does not guess it |
| `tap`, `key`, `page`, `mark` | the loop in `internal/app`, after it decided what the input becomes |
| `refused` | where the loop sets a note that refuses, with its fixed word |
| `saw`, `prompt` | after a look, when the result is not the same as before |
| `pane` | the loop, when the size or the app changes. Rex tells which app gives Lens its size |

The recorder is handed to the parts like the terminal is. Without one, its methods do nothing.

## The file

`~/Library/Logs/Lens/lens.log`, and `lens.old.log` for the one before. macOS keeps the logs of programs there, and Console opens them. The folder has the mode 0700 and the files 0600, also if they were there before with another one. A link in the place of the file is refused.

Lines are written at once, without a buffer, so the last one is there when something goes wrong. The loop waits for the disk, which takes a few microseconds a line.

`LENS_LOG=1` switches it on at the start. `lens reload` sets it for the next program, which gets a new key: signs of before and after cannot be compared, and `start` says so.

## On the screen

- **The switch is the last card of Home,** under "LOG". Off, it is one row with "Record". On, it shows since when, the whole path, "Stop" and "Copy path". It is not in the question before quitting: that one is about ending Lens, and a second meaning there invites a wrong tap.
- **"● mark" is at the top right of every page** while Lens records. It is the sign and the button in one, so it takes no row and the bar keeps its five. On Home, "quit" moves to the left of it, so that "mark" has the same place everywhere. A finger that wants "quit" by habit then only marks. The header of Home stays there while Lens records and does not scroll away. A title wraps before "mark".
- After a tap it says "marked" for a moment, in the way Lens says that something worked.

Pictures at 46 and 95 columns go to the maintainer before the rest is built.

"Copy path" uses the terminal's own way to copy (OSC 52), so it reaches the device in the user's hand. Follow leaves out what Lens copies itself.

## Constitution Check

| Rule | How the plan meets it |
|---|---|
| Touch first | The switch, the mark and the path have buttons |
| Calm | Nothing on the screen when it is off, but one row at the end of Home. The sign does not blink |
| 5, 6 outside and copied text | Never a value. For copied text that leads to nothing: its kind and length, without a sign, because invariant 6 allows no more |
| 8 failed sources | A line that cannot be written ends the recording, and Lens says why |
| 9 modules | None added |
| 10 only `internal/rex` talks to Rex | It names its scripts for the log itself |
| 12, 13 taps | "Mark" and the switch type nothing, so one tap is enough. A tap just after the page moved is refused, and the log has that |

## Tests

- Off: no file, and no line from any action.
- Each kind of line, from the invented world, with the names of the contract in their order.
- What the terminal refuses is in the log word for word. A call that hangs has its time and never `result=ok`.
- When a check stops the typing, `typed` names the check and `outcome` says that nothing was typed.
- The odd word is nowhere (see above).
- The mode of the folder and the files, also when they were open before. A full file becomes the older one, and both together stay below 10 MB.
- A folder that cannot be written ends the recording and says so.
- "Mark" can be tapped on every page at 40 to 104 columns, and covers nothing.

## Order of work

1. The screen, with pictures.
2. `internal/record`, and the lines of the loop and of Rex.
3. `saw`, `prompt` and `typed`, with the test of the odd word.
4. The documents: the setting, the file and what it never holds.
