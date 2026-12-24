# Implementation Plan: A log of what Lens decides

**Branch**: `shape-the-log` | **Date**: 2026-12-24 | **Spec**: [spec.md](./spec.md)

**Status**: Draft

## Summary

One small part, `internal/record`, writes lines to a file. The parts that decide something tell it what they decided. It takes the fixed words of Lens, numbers, signs and versions: **a variable with a text from outside does not compile as a word of the log.**

It writes the lines itself, with nothing but Go's own library. `log/slog` does not fit: its text form cannot leave out the names of the time and the message, which would stand in every line.

[contracts/line.md](./contracts/line.md) says what each line looks like.

## How a text is kept out

- `record.Word` is a type of its own. A constant in the code of Lens becomes one by itself, but a variable with a text in it does not. A conversion would get around that, so a test allows only three in all of Lens: the kind of a button, the kind of a thing that can be opened, and the kind of a copy. All are constants of Lens.
- `record.Text` and `record.ID` are the way to say something about a text. The first keeps its length and its sign, the second only its sign. The text itself is not written.
- `record.Version` is for the versions of Lens, the terminal and the app. What does not look like a version becomes `unknown`.
- `record.Said` takes the words of an error of Rex. Only `internal/rex` may call it, and the same test watches that.

**What Lens says above the bar** is made of its own sentences, but some go on with a text from outside, such as "could not open" with a name. `internal/app/log.go` has one list of these sentences. The log gets those that it finds at the beginning of what was said, and of the rest only length and sign. A sentence that is not in the list becomes `something else`, so a forgotten one costs a reason but gives nothing away.

## Where the lines come from

| Lines | Where |
|---|---|
| `start`, `stop` and `pane` | `internal/record`. The loop tells it the size, the colours and the app after every message, and it writes them if one is different |
| `tap`, `key` | the loop in `internal/app`. A tap is written before its button acts, a key after it |
| `opened`, `said` | the loop, after every message, if the page or the sentence above the bar is not the one written last |
| `copied` | where `internal/app` learns of a copy in another pane, whether Follow is on or off |
| `saw`, `prompt` | the loop, after a look at the panes, if the facts about that session are not those written last |
| `rex` | `Terminal.script` and `Terminal.Zoom` in `internal/rex`, when the call has ended |
| `typed` | the end of `SendIf`. `send.lua` gives back the name of the check that stopped it; Lens does not guess it |

Two scripts run all the time: `panes`, which looks at the panes, and `device`. They are written only if they failed or took a second or longer. What they found has lines of its own.

`device.lua` asks Rex which app gives the pane of Lens its size, and for the platform and version of that app. It runs only while Lens records: after a change of the size, and every time Lens looks again by itself.

The recorder is handed to the parts like the terminal is. Without one, or before it is started, it writes nothing.

## Start and end

`lens --debug` is the only way to switch it on. The recording begins when Lens knows the size of its pane, because the first line has it. It ends with Lens, and its last line is `stop by="the end of Lens"`.

`lens reload` starts the new version with the same arguments, so it goes on recording. The line before that is `stop by="lens reload"`. Then comes a new `start`, with a new key: signs from before and after cannot be compared.

## The file

`~/Library/Logs/Lens/lens.log`, and `lens.old.log` for the one before. macOS keeps the logs of programs there, and Console opens them. A new recording goes on at the end of the file that is there.

The folder has the mode 0700 and the file 0600, also if they were there before with another one. A link or anything else that is not a file, in the place of the file, is refused.

Before each line Lens looks whether the file has 5 MB (5 × 1024 × 1024 bytes). If so, it becomes the older one, and the new one begins with `start` and `goes-on=yes`, with the same key.

Lines are written at once, without a buffer, so the last one is there when something goes wrong. If one cannot be written, the recording ends there and Lens says "nothing is recorded any more", with the error. If it cannot even begin, it says "nothing is recorded".

## On the screen

- **A red dot** in the first column of the first row, drawn last on every page. No page uses that column, so the dot takes no row and moves nothing, and the header stays as it is. Only the question before quitting, in a narrow pane of five rows or fewer, needs it, and there the dot is left out.
- **One sentence at the start**, above the bar: "debug: Lens writes down what it does in ~/Library/Logs/Lens/lens.log". It goes with the next tap, like all that Lens says there. If Lens has something else to say at its start, that comes first, in the same place.

The dot is drawn only while the file is open, so it goes when a line cannot be written.

## Constitution Check

| Rule | How the plan meets it |
|---|---|
| Touch first | There is no action inside Lens, so no button is missing. The switch belongs to the start, like the settings |
| Calm | Without `--debug` nothing on the screen is different. The dot does not blink |
| 5 outside text | It is never written, only its length and sign. The errors of Rex are the exception, without control codes |
| 6 copied text | `copied` has its kind and length, and nothing else. A sign would be more than the invariant allows for a text that leads to nothing |
| 8 failed sources | A line that cannot be written ends the recording, and Lens says why |
| 9 modules | None added |
| 10 only `internal/rex` talks to Rex | It names its scripts for the log itself, and says which terminal it is |
| 12 taps after a move | Such a tap does nothing, and its line says why |

## Tests

| Test | What it checks |
|---|---|
| `TestTheLogSaysWhatHappened` | The whole of Lens in the invented world, with `--debug`: the sentence at the start, the dot, the mode of the file, and one line each of `start`, `pane`, `opened`, `saw`, `prompt`, `tap`, `rex`, `said`, `typed`, `key`, `copied` and `stop`, with their facts in order. The refusal to show a pane is there word for word. What was tapped has the same sign as what was typed. A dozen private words are nowhere: names of projects, a command, parts of prompts, numbers of pull requests, a copied text and folders |
| `TestWithoutDebugThereIsNoLog` | Without `--debug`: no folder and no dot |
| `TestTheLogGoesOnAfterAReload` | After `lens reload` there is a `stop` that says so, and a new `start` right after it |
| `TestNoTextFromOutsideReachesTheLog` | The source: no other conversion to `record.Word`, and `record.Said` only in `internal/rex` |
| `TestTheLogKnowsWhatLensSays` | The source: every sentence that is written out where `internal/app` sets what stands above the bar, and every reason for no answers in `internal/claude/prompt.go`, is in the list. It does not see one that comes in a variable, such as an error of another part |
| `TestTheLogSaysWhichLensThisIs` | The version and commit of the build are in the first line, or `unknown` |
| `TestAReasonLeavesOutWhatIsFromOutside` | A name after "could not open" is only a sign |
| `internal/record` | The form of a line, signs that are the same within a recording and different in the next, no file without a start, the modes of a folder and file that were open before, no writing through a link, a full file that becomes the older one, and an end that is told once when a line cannot be written |
| `TestInvariant1TheScriptsAreThoseThatPassed` | `send.lua` and `device.lua` are the ones that passed on the real Rex |

`TestTheLogSaysWhatHappened` goes over Home, a session, an answer, a message that a check stops, "Go to pane", a copy, a file and a pull request. It does not open a question of an agent. SC-002 asks for every kind of page and every action, so for that one only the type `Word` and the test of conversions stand.

## Order of work

1. `internal/record`, and the lines of the loop and of Rex.
2. `saw`, `prompt` and `typed`.
3. A question of an agent in the test for SC-002.

`docs/using-lens.md` says in the same pull request how to start it, where the file is and what it never holds.
