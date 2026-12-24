# What a line looks like

One line for each thing that happened. First the time, to the millisecond, then the word for what happened, then facts as `name=value`. An empty value, or one with a space, a quote, `=`, a backslash or a sign that cannot be printed, is in quotes, as Go writes them. The same facts always come in the same order. One that has nothing to say is left out where the table has it in brackets.

```text
21:30:58.204 start date=2026-12-24 lens=v0.3.0 commit=1f24a9624900ac6877f694391d062420d355c0e8 terminal=Rex terminal-version=1.0.2 goes-on=no cols=46 rows=40 colours="16 million" pictures=no app="not known" app-version=unknown
21:30:58.911 pane cols=46 rows=40 colours="16 million" pictures=yes app="Rex for iOS" app-version=1.0.2
21:31:04.512 tap what="go to its pane" page=session session=3f9a1c20 x=12 y=30
21:31:04.871 rex script=focus ms=355 result="not shown" why="client.perform: declined (status=403 code=refused)"
21:31:04.872 said what="not shown, the Rex app on this device did not let Lens change the tab. Turn on Remote Control in its settings, under General, then tap again"
21:31:11.340 stop by="the end of Lens"
```

The date is only in `start`. A file can hold several recordings, one after the other, and each begins with its own `start`.

## The words

| Word | When | Facts, in this order |
|---|---|---|
| `start` | a recording begins, or goes on in a new file | `date`, `lens`, `commit`, `terminal`, `terminal-version`, `goes-on`, then all of `pane` |
| `pane` | one of these changed, such as when the user goes from the phone to the computer | `cols`, `rows`, `colours`, `pictures`, `app`, `app-version` |
| `tap` | a finger was lifted | `what`, `page`, [`session`], [`kind`, `ref`], [`prompt`], [`text`], [`why`], `x`, `y` |
| `key` | a key was pressed, or a text was pasted | `what`, `page`, then the same in brackets as for a button of `tap` |
| `opened` | another page is open, or the question before quitting | `page`, `about` |
| `said` | Lens says something else above the bar, also why it refused | `what`, [`rest`] |
| `copied` | a text was copied in a pane that Lens listens to | `how`, `length` |
| `saw` | what is known of a session changed | `session`, `pane`, `records`, `each`, `counts`, `state`, [`no-typing`, [`rest`]] |
| `prompt` | what Lens made of a prompt changed | `session`, `prompt`, `answers`, `rows`, `above`, [`no-answers`, [`rest`]] |
| `rex` | a script or command of the terminal ended | `script` or `command`, `ms`, `result`, [`why`] |
| `typed` | an attempt to type ended | `text`, `enter`, `working`, `dry`, `outcome`, `stopped-by` |
| `stop` | the recording ends | `by`: `the end of Lens` or `lens reload` |

**`start` and `pane`.** What Lens learns only after its start, such as the app and sometimes the colours, is `not known`, `unknown` or `no` in `start`. The `pane` line after it has it.

**`tap` and `key`.** `what` is what the button is for, in the words of Lens, such as `choose`, `confirm` or `go to its pane`. It does not say that it worked: that is in the lines after it. `nothing` is beside every button, or a key that does nothing. `why` is there only if a tap came just after the page moved. A finger that drags the page gives `what=scroll`, without a place. Turning a wheel writes no line. While the user writes, every key gives only `what=writing`, and a pasted text gives `what=paste`. No line says which key it was.

**`page`** is `home`, `session`, `document`, `pull request`, `question of an agent` or `quit?`. `about` is a sign for the session or for the title of the document, and `none` if there is neither.

**`said`** has every sentence that Lens puts above the bar for something that happened, if it is not the one that stands there already. `what` is made of the fixed sentences of Lens. If it goes on with something else, such as a name, that is `rest`, as length and sign. A sentence that the log does not know is `something else`. What Lens shows there about a state, such as why the button for sending is off, is not a line.

**`saw`.** `pane` says whether the pane of the session is certain. `records` is how many the terminal has for its program. `each` has the state, the kind and `with id` or `without id` of every one, and `counts` says which one Lens goes by: `first`, `second` and so on, or `none` if it is not certain. `no-typing` is why nothing can be typed there.

**`prompt`.** `answers` is how many answers Lens offers, `rows` how many rows it read, and `above` how many of them were above what the pane shows. `no-answers` is why it offers none.

**`rex`.** The scripts are `panes`, `look`, `text`, `send`, `focus` and `device`, and the only command is `zoom`. `ms` is how long it took. `result` is one of these:

| `result` | What it means |
|---|---|
| `ok` | It ran to its end. For `send` that is not yet that something was typed: `typed` says so |
| `failed` | Rex gave an error, or did not answer in time |
| `not shown` | Only `focus`: the app does not show the pane. `why` has the words of the app, or a word of the script: `nobody` (no app shows Lens), `front` (it was in front already) or `behind` (it did not come to the front) |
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
