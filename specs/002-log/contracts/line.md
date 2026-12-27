# What a line looks like

One line for each thing that happened. First the time, to the millisecond, then the word for what happened, then facts as `name=value`. An empty value, or one with a space, a quote, `=`, a backslash or a sign that cannot be printed, is in quotes, as Go writes them. The same facts always come in the same order. One that has nothing to say is left out where the table has it in brackets.

These lines are from a run in the invented world, made by `go test -run TestTheLogSaysWhatHappened -v .`, which does a little more by now. The program of that test is built without a version, so `lens` and `commit` say little here. Somebody opens a session that asks something, taps "Go to pane", which the app refuses, goes back, and chooses the second answer. The sign of its text is the same in both taps and in `typed`, so what was tapped is what was sent.

```text
22:08:16.702 start date=2026-12-24 lens=(devel) commit=unknown terminal=Rex terminal-version=unknown goes-on=no cols=50 rows=40 colours="16 million" pictures=no app="not known" app-version=unknown
22:08:16.703 opened page=home about=none
22:08:16.703 said what="debug: Lens writes down what it does in" rest=29:2cf0557b
22:08:16.722 pane cols=50 rows=40 colours="16 million" pictures=yes app="not known" app-version=unknown
22:08:16.731 rex script=look ms=15 result=ok
22:08:16.747 rex script=look ms=16 result=ok
22:08:16.747 saw session=54e8ae9f pane=yes records=1 each="at rest no kind without id" counts=first state="at rest"
22:08:16.747 saw session=89e31bd9 pane=yes records=1 each="asks permission without id" counts=first state=asks
22:08:16.747 prompt session=89e31bd9 prompt=c3ac07d8 answers=0 rows=40 above=0 no-answers="Lens does not know this kind of question"
22:08:16.747 saw session=876b4f01 pane=yes records=1 each="asks question without id" counts=first state=asks
22:08:16.747 prompt session=876b4f01 prompt=05451f5d answers=3 rows=40 above=0
22:08:16.761 rex script=text ms=13 result=ok
22:08:17.158 tap what=nothing page=home why="the page moved just then" x=4 y=14
22:08:17.158 said what="the list moved just then, tap again"
22:08:18.560 tap what="open session" page=home session=876b4f01 x=4 y=14
22:08:18.586 opened page=session about=876b4f01
22:08:18.714 pane cols=50 rows=40 colours="16 million" pictures=yes app="Rex for macOS" app-version=1.0.2
22:08:18.719 rex script=look ms=16 result=ok
22:08:19.118 tap what="go to its pane" page=session session=876b4f01 x=4 y=25
22:08:19.141 rex script=focus ms=23 result="not shown" why="client.perform: declined (status=403 code=refused)"
22:08:19.142 said what="not shown, the Rex app on this device did not let Lens change the tab. Turn on Remote Control in its settings, under General, then tap again"
22:08:19.172 key what=home page=session
22:08:19.189 opened page=home about=none
22:08:19.594 tap what="open session" page=home session=876b4f01 x=4 y=14
22:08:19.617 opened page=session about=876b4f01
22:08:20.181 tap what=choose page=session session=876b4f01 prompt=05451f5d text=1:c52d2a86 x=4 y=12
22:08:20.592 tap what=confirm page=session session=876b4f01 prompt=05451f5d text=1:c52d2a86 x=4 y=29
22:08:20.592 said what=sending…
22:08:20.608 rex script=send ms=15 result=ok
22:08:20.608 typed text=1:c52d2a86 enter=no working=no dry=no outcome=sent stopped-by=nothing
22:08:20.648 rex script=look ms=14 result=ok
22:08:20.649 saw session=876b4f01 pane=yes records=1 each="works no kind without id" counts=first state=works
22:08:20.721 rex script=look ms=16 result=ok
22:08:20.825 rex script=look ms=15 result=ok
22:08:20.830 copied how=copy length=15
22:08:20.830 opened page=home about=none
22:08:20.830 said what="nothing found for that" rest=20:394d832d
22:08:20.846 key what=quit page=home
22:08:20.846 opened page=quit? about=none
22:08:20.848 key what=quit page=quit?
22:08:20.853 stop by="the end of Lens"
```

The date is only in `start`. A file can hold several recordings, one after the other, and each begins with its own `start`.

## The words

| Word | When | Facts, in this order |
|---|---|---|
| `start` | a recording begins, or goes on in a new file | `date`, `lens`, `commit`, `terminal`, `terminal-version`, `goes-on`, then all of `pane` |
| `pane` | one of these changed, such as when the user goes from the phone to the computer | `cols`, `rows`, `colours`, `pictures`, `app`, `app-version` |
| `tap` | a finger was lifted | `what`, `page`, [`session`], [`kind`, `ref`], [`prompt`, [`at`]], [`version`], [`edit`, `ref`, `line`, [`clear`]], [`text`, `keys` or `press`], [`why`], `x`, `y` |
| `key` | a key was pressed, or a text was pasted | `what`, `page`, then the same in brackets as for a button of `tap` |
| `opened` | another page is open, or the question before quitting | `page`, `about` |
| `said` | Lens says something else above the bar, also why it refused | `what`, [`rest`] |
| `copied` | a text was copied in a pane that Lens listens to | `how`, `length` |
| `saw` | what is known of a session changed | `session`, `pane`, `records`, `each`, `counts`, `state`, [`no-typing`, [`rest`]] |
| `prompt` | what Lens made of a prompt changed | `session`, `prompt`, `answers`, `rows`, `above`, [`no-answers`, [`rest`]] |
| `rex` | a script or command of the terminal ended | `script` or `command`, `ms`, `result`, [`why`] |
| `typed` | an attempt to type ended | `text`, `enter`, `working`, `dry`, `outcome`, `stopped-by` |
| `edited` | a change of a task ended | `edit`, `ref`, `line`, [`clear`], [`text`], `outcome` |
| `news` | Lens looked for what a release says is new | `version`, `outcome`: `read` or `not read`, [`releases`, `notes`]: how many |
| `updated` | the installation of a release ended | `version`, `outcome`: `installed` or `not installed`, [`why`, [`rest`]] |
| `crash` | a fault ends Lens. The line with `stop` still comes after it | `what`, `at` |
| `stop` | the recording ends | `by`: `the end of Lens` or `lens reload` |

**`start` and `pane`.** What Lens learns only after its start, such as the app and sometimes the colours, is `not known`, `unknown` or `no` in `start`. The `pane` line after it has it.

**`tap` and `key`.** `what` is what the button is for, in the words of Lens, such as `choose`, `confirm` or `go to its pane`. It does not say that it worked: that is in the lines after it. `nothing` is beside every button, or a key that does nothing. `why` is there only if a tap came just after the page moved. A finger that drags the page gives `what=scroll`, without a place. Turning a wheel writes no line. While the user writes, every key gives only `what=writing`, and a pasted text gives `what=paste`. No line says which key it was.

**`page`** is `home`, `session`, `document`, `pull request`, `board`, `task`, `question of an agent`, `what is new` or `quit?`. `about` is a sign for the session or for the title of the document, and `none` if there is neither.

**`said`** has every sentence that Lens puts above the bar for something that happened. `what` is made of the fixed sentences of Lens. If it goes on with something else, such as a name, that is `rest`, as length and sign. A sentence that the log does not know is `something else`. What Lens shows there about a state, such as why the button for sending is off, is not a line.

**`saw`.** `pane` says whether the pane of the session is certain. `records` is how many the terminal has for its program. `each` has the state, the kind and `with id` or `without id` of every one, and `counts` says which one Lens goes by: `first`, `second` and so on, or `none` if it is not certain. `no-typing` is why nothing can be typed there.

**`edited`.** `edit` is `criterion`, `definition of done` or `answer`, `ref` a sign for the task, and `line` the place in the list or the number of the question. `clear` says whether a tick is taken away, and `text` stands for an answer. `outcome` is `done`, `not tried` (the task had changed, or there is no Backlog.md), `refused` or `not certain`. A tap that chooses or confirms such a change has the same facts.

**`crash`.** `what` is the fault in the words of Go, such as `index out of range [46] with length 46`. A fault with words of its own is `something else`, because they may be from outside. `at` is the place in the code of Lens, such as `internal/screen/look.go:183`.

**`prompt`.** `answers` is how many answers Lens offers, `rows` how many rows it read, and `above` how many of them were above what the pane shows. `no-answers` is why it offers none.

**`rex`.** The scripts are `panes`, `look`, `text`, `send`, `focus` and `device`, and the commands are `zoom` and `events`, which listens for as long as Lens runs and has a line only when it breaks off. `ms` is how long it took. `result` is one of these:

| `result` | What it means |
|---|---|
| `ok` | It ran to its end. For `send` that is not yet that something was typed: `typed` says so |
| `failed` | Rex gave an error, or did not answer in time |
| `not shown` | Only `focus`: the app does not show the pane. `why` has the words of the app, or a word of the script: `nobody` (no app shows Lens), `front` (it was in front already) or `behind` (it did not come to the front) |
| `not all` | Only `text`: some panes could not be read. `why` has the first reason |
| `stopped` | Only `send`: an error or a check ended it. `why` says which |

`panes` and `device` run all the time, so they are written only if they failed or took a second or longer. What they found is in `saw` and `pane`.

**`typed`.** `enter` says whether Enter belongs to it, `working` whether it may go to a session that works, and `dry` whether typing is off. `outcome` is `sent`, `nothing typed` or `not certain`. `stopped-by` is one of these:

| `stopped-by` | What it means |
|---|---|
| `nothing` | No check stopped it |
| `Lens, before it asked the terminal` | Something that Lens needs for the check was missing |
| `the screen changed` | The pane does not show the same lines any more, or the cursor is in another place |
| `the question changed` | Another record counts now |
| `the box has more in it` | The text is in the box, but not alone, so Enter was not pressed |
| `the terminal` | Rex gave an error |

## Texts

A text from outside, or from the user, is never a value. It becomes `length:sign`, such as `text=3:5d02c1aa`. The sign is the first eight characters of an HMAC-SHA-256 of the text. Its key is random, made when a recording begins, and never written. So the same text has the same sign in one recording, and nobody can try out short answers like "yes" on the file.

What has a name or an id, such as a session, a prompt, a page or a file, gets only the sign, without the length.

A copied text never gets a sign, because it may lead to nothing. `copied` says how it was copied (`copy`, `selection` or `link`) and how many characters it had. In the `said` after it, `rest` stands for the words of Lens about these two, not for the text.

The words of the terminal in `why` are the one exception. They come from the error that Rex gives, without control codes, in one line, and are cut at 300 characters.

## A dialog with several questions

`prompt` has a line for each page, as for every question. These say more, and each step has all of its lines.

| Word | When | Facts, in this order |
|---|---|---|
| `dialog` | such a dialog was read, or its titles changed | `session`, `id`, `questions`, `titles` (a sign for each) |
| `question` | another page is open, or its answers or marks changed | `id`, `at`, `sign`, `answers`, `picked`, `marked`, `by` |
| `review` | the last page came, for each question | `id`, `at`, `text`, `same` |
| `note` | the same, for each note below an answer | `id`, `at`, `text`, `same` |
| `chose` | just before each key that a confirmed step needs | `id`, `at`, `sign`, then `answer`, `key`, `text`, or only `press`. Own words need two: `answer=own` with the `key` of their row, then `answer=own` with their `text` |
| `typed` | as above | `at`, `sign`, then `key`, `press` or `text`, then the rest as above |
| `shows` | Lens looked at what became of an answer | `id`, `after`, [`at`, `marked`, `picked`, `screen`], `outcome` |
| `moved` | going to another question ended | `id`, `from`, `to`, `outcome` |
| `submitted` | submitting ended | `id`, `questions`, `outcome` |

- **`id`** is the sign of the record, so it is the same for all pages of one dialog and for no other. `prompt=` has the same sign in `prompt`, `tap` and `key`, and in those two `at` follows it.
- **`keys`** in `tap` and `key` is which answers are marked, in the order in which they are typed, and `press` the way to another question, or `enter` to submit a question that is alone. Only own words are a `text` there.
- **`at`** is the place of the question, from 1. The last page has the place after the last question.
- **`sign`** stands for the text of the question, and is `none` on the last page.
- **`picked`** is the answers that the question has, `marked` the questions that have one.
- **`by`** says how Lens knows which one is open: `record and titles` for the first, `titles` for the others. If it does not know, there is no such line, and `no-answers` in `prompt` says why.
- **`same`** compares what the last page lists with what was chosen in Lens: `yes`, `no`, `not from here`, or `no answer`. For a `note` it is `yes` or `not from here`: whether these words were written in Lens for that question.
- **If nothing was typed**, `typed` says why, and there is no `shows`.
- **`after`** is the question that the key was for, and `screen` a sign for everything that the dialog shows now.

| `outcome` of | Values |
|---|---|
| `shows` | `taken`, `not taken`, `turned` (somebody turned the page), `gone`, `unclear` |
| `moved` | `moved`, `not moved`, `turned`, `gone`, `unclear`, `not typed` |
| `submitted` | `submitted`, `still open`, `declined`, `unclear`, `not typed` |

**What was tapped is what was sent** if this is true for each question of one `id`:

1. Before each `chose` is a `tap what=confirm` with the same `id` and `at`. Its `keys` are those of the `chose` lines that follow, in that order. For another question both have the same `press`, and for own words the same `text`.
2. After each `chose` is one `typed` with the same `at`, `sign`, and `key`, `press` or `text`.
3. The `review` of the question has `same=yes`, and the `text` of its last `chose`. If it takes several answers, all of them are in one text there. Then the last `shows` that stayed on its page has in `picked` what its `chose` lines have ticked and unticked.
4. One `chose` and one `typed` with the place of the last page follow, and then one `submitted` with that `id`.

Two tests go through a whole dialog and check exactly this from the lines alone. These are from `TestTicksAndOwnWordsFromTheFirstTapToTheSubmit`, without the lines between them. Two answers are ticked with one confirm, and the second question gets own words:

```text
23:11:21.181 dialog session=96dc243d id=2daf952d questions=2 titles=ebebd3cf,7e0a6c6a
23:11:21.181 question id=2daf952d at=1 sign=0e30241d answers=3 picked=none marked=none by="record and titles"
23:11:22.112 tap what=choose page=session session=96dc243d prompt=2daf952d at=1 keys=3 x=4 y=16
23:11:22.533 tap what=choose page=session session=96dc243d prompt=2daf952d at=1 keys=1 x=4 y=8
23:11:22.942 tap what=confirm page=session session=96dc243d prompt=2daf952d at=1 keys=3,1 x=4 y=29
23:11:22.942 chose id=2daf952d at=1 sign=0e30241d answer=3 key=3 text=8:f468fe0e
23:11:22.954 typed at=1 sign=0e30241d key=3 enter=no working=no dry=no outcome=sent stopped-by=nothing
23:11:23.174 shows id=2daf952d after=1 at=1 marked=1 picked=3 screen=549532bb outcome=taken
23:11:23.174 chose id=2daf952d at=1 sign=0e30241d answer=1 key=1 text=6:a3608a31
23:11:23.183 typed at=1 sign=0e30241d key=1 enter=no working=no dry=no outcome=sent stopped-by=nothing
23:11:23.411 shows id=2daf952d after=1 at=1 marked=1 picked=1,3 screen=c810c7cb outcome=taken
23:11:23.411 question id=2daf952d at=1 sign=0e30241d answers=3 picked=1,3 marked=1 by="record and titles"
23:11:23.815 tap what=choose page=session session=96dc243d prompt=2daf952d at=1 press=right x=4 y=27
23:11:24.222 tap what=confirm page=session session=96dc243d prompt=2daf952d at=1 press=right x=4 y=31
23:11:24.222 chose id=2daf952d at=1 sign=0e30241d press=right
23:11:24.248 typed at=1 sign=0e30241d press=right enter=no working=no dry=no outcome=sent stopped-by=nothing
23:11:24.491 moved id=2daf952d from=1 to=2 outcome=moved
23:11:24.491 question id=2daf952d at=2 sign=3d48807b answers=2 picked=none marked=1 by=titles
23:11:24.898 tap what="write to it" page=session session=96dc243d prompt=2daf952d at=2 keys=3 x=4 y=16
23:11:25.321 tap what=confirm page=session session=96dc243d prompt=2daf952d at=2 text=10:032560de x=4 y=25
23:11:25.339 chose id=2daf952d at=2 sign=3d48807b answer=own key=3
23:11:25.353 typed at=2 sign=3d48807b key=3 enter=no working=no dry=no outcome=sent stopped-by=nothing
23:11:25.568 chose id=2daf952d at=2 sign=3d48807b answer=own text=10:032560de
23:11:25.885 typed at=2 sign=3d48807b text=10:032560de enter=yes working=no dry=no outcome=sent stopped-by=nothing
23:11:26.102 shows id=2daf952d after=2 at=3 marked=1,2 picked=none screen=e4a4bb5a outcome=taken
23:11:26.102 question id=2daf952d at=3 sign=none answers=1 picked=none marked=1,2 by=titles
23:11:26.102 review id=2daf952d at=1 text=16:a10dfedd same=yes
23:11:26.102 review id=2daf952d at=2 text=10:032560de same=yes
23:11:26.505 tap what=choose page=session session=96dc243d prompt=2daf952d at=3 keys=1 x=4 y=14
23:11:26.908 tap what=confirm page=session session=96dc243d prompt=2daf952d at=3 keys=1 x=4 y=22
23:11:26.909 chose id=2daf952d at=3 sign=none answer=1 key=1 text=14:5fc7de24
23:11:26.926 typed at=3 sign=none key=1 enter=no working=no dry=no outcome=sent stopped-by=nothing
23:11:27.135 submitted id=2daf952d questions=2 outcome=submitted
```
