# What a line looks like

One line for each thing that happened. First the time, then the word for what happened, then facts as `name=value`. A value with a space or a sign in it is in quotes. The same thing always has the same names in the same order.

```text
21:31:04.512 tap what="go to pane" page=session session=3f9a1c20 x=12 y=30
21:31:04.871 rex script=focus ms=355 result="not shown" why="client.perform: declined (status=403 code=refused)"
21:31:04.872 refused what="go to pane" reason="the app did not let Lens change the tab"
21:31:09.040 mark by=user page=session session=3f9a1c20
```

The first line of each file has the date, so the others need only the time. It also says what ran where: Lens with its version and commit, the terminal with its version, and the pane.

## The words

| Word | When | Facts |
|---|---|---|
| `start` | recording begins, or goes on in a new file | `date`, `lens`, `commit`, `terminal`, `terminal-version`, `goes-on`, then all of `pane` |
| `pane` | one of these changed, such as when the user goes from the phone to the computer | `cols`, `rows`, `colours`, `pictures`, `app`, `app-version`, `platform` |
| `tap` | a finger was lifted | `what`, `page`, then what it is about, `x`, `y`. `what=nothing` beside every button |
| `key` | a key did something | `what`, `page`. While the user writes, only `what=writing`, never which key |
| `page` | another page is open | `kind`, then what it is about |
| `rex` | a command or script of the terminal ended | `script` or `command`, `ms`, `result`, `why` |
| `typed` | a script that types ended | `text`, `enter`, `checks`, `stopped-by`, `outcome` |
| `saw` | the records of a session changed | `session`, `records`, `each`, `counts`, `state` |
| `prompt` | what Lens made of a prompt | `session`, `kind`, `answers`, `screen` |
| `refused` | Lens did not do something, or offers no answers | `what`, `reason` |
| `mark` | the user marked this moment | `by=user`, `page` |
| `stop` | recording ends | `by` |

`ms` is how long it took. Looking at the panes happens all the time, so `rex script=panes` is written only if it failed or took longer than a second. What it found is in `saw`.

## Texts

A text from outside, or from the user, is never a value. It becomes `length:sign`, such as `text=3:5d02c1aa`. The sign is the start of an HMAC-SHA-256 of the text. Its key is random, made when a recording begins, and never written. So the same text has the same sign in one recording, and nobody can try out short answers like "yes" on the file.

A session is named by the start of the sign of its id, not by its name.

The words of the terminal in `why` are the one exception. They come from the error that Rex gives, without control codes, and are cut at 300 characters.

## A dialog with several questions

These belong to the feature that answers such a dialog. They are here so that the log does not have to change for it.

| Word | Facts |
|---|---|
| `dialog` | `questions` (how many), and for each its `sign`, how many `answers`, and `by`: how it was recognised |
| `question` | `at` (which one is open, from 1), `sign`, `answers`, `picked` |
| `chose` | `at`, `sign`, `answer` (which one, from 1), `text` |
| `typed` | as above, with `at`, and `sign` of the question that was checked just before |
| `shows` | after each key: `at`, `picked`, and the sign of the whole screen |
| `submitted` | `questions`, `outcome` |

What was tapped is what was sent if, for each question, `chose` and `typed` have the same `at`, `sign` and `text`.
