<p align="center">
  <img src="docs/now.png" width="760" alt="The Lens home screen: two sessions waiting on you, three pull requests with their checks, one session working, and the worktrees of each project">
</p>

# Lens

**See what your coding agents need from you, and answer with a tap.**

Lens is a pane for [Rex](https://www.superlogical.com/rex), a terminal multiplexer. When several Claude Code sessions run at once, one of them is usually stopped, waiting for an answer in a pane you are not looking at. Lens watches all of them, puts whatever needs you at the top, and types your answer into the right pane.

Every action has a button, so it works from a phone in the Rex app as well as with a mouse.

> **This is young.** It has tests, but one person uses it, on one Mac and one phone. Expect it to change.

## Answering a question

<p align="center">
  <img src="docs/answer.gif" width="360" alt="Tapping a waiting question, picking an option, tapping Choose it, and seeing the session go back to work">
</p>

Tap the question, pick an option, tap **Choose it**. The session carries on, and the question leaves the list. With **Type something else** you write your own answer.

It works the same way for permission prompts, where you see the whole request first, and for pull requests:

<p align="center">
  <img src="docs/phone.png" width="860" alt="Three phone screens: a question with four options, a permission prompt for a tool, and a pull request ready to merge">
</p>

## What it does

- **Waiting on you.** Lists every Claude Code session that has a question or a permission prompt open, with its answers as buttons. A new file or a change is shown whole, even if it is longer than its pane.
- **Write to a session.** When a session is at rest, tap **Write**, type your message and send it, without leaving Lens. There are buttons for **Yes**, **No** and **Status?** too.
- **Pull requests.** Shows the checks for each open one. **Merge #42** does not merge anything itself: it asks the session working in that repository to do it.
- **Sessions and worktrees.** What each session said last, and what has changed in each worktree.
- **Mentioned in your other panes.** Issues, files and commits named in the other panes become buttons. Copying text in another pane opens what it refers to, while **Follow** is on.
- **Questions and pictures from a script.** `lens show PATH` opens a file, a folder or a picture. `lens ask "Which one?" a.png b.png` asks, and types the answer into the session that asked.

<p align="center">
  <img src="docs/worktrees.png" width="760" alt="The worktrees of one project, with the changed files and the pull request of each">
</p>

The projects in these pictures are invented.

## How it works

1. **It looks.** Claude Code keeps a small status file for each session. Git knows the worktrees, `gh` knows the pull requests, and Rex can read the text in the other panes.
2. **It draws.** Coloured blocks of text, with what needs you first. When something changes, only the rows that changed are redrawn.
3. **It listens.** A tap or a click reaches it as a position on the screen, and it knows which button it drew there.
4. **It checks, then types.** Just before your answer goes into that session's pane, it looks again whether the same question is still open. If anything changed, it types nothing and says so.

There is no model in it, so it uses no tokens.

## Run it

You need [Rex](https://www.superlogical.com/rex), [Go](https://go.dev/dl/) 1.27 or later, `git`, and `gh` signed in.

```sh
git clone https://github.com/breferrari/lens
cd lens
go build -o lens .
```

**To look around first,** start it with typing switched off. From a Rex pane, in that folder:

```sh
rex split --env LENS_DRY="$HOME/lens-dry.txt" -- "$PWD/lens"
```

It shows your real sessions, and you can tap everything. What it would type goes into `lens-dry.txt` instead. Press `q` to quit.

**To use it,** quit that one, because only one Lens runs at a time, and start it without the setting:

```sh
rex split -- "$PWD/lens"
```

After you build a newer version, `./lens reload` starts it in the same pane, with the same settings.

**Go to pane** can switch the tab in your Rex app only if that app allows it. Turn on Remote Control in its settings, under General, on each device.

### Settings

Give them to `rex split`, each with `--env`, for example `--env LENS_NOTES="$HOME/notes"`.

| Setting | What it is | Default |
|---|---|---|
| `LENS_CODE` | the folder your repositories live in | `~/dev` |
| `LENS_NOTES` | a folder of markdown notes to look names up in | off |
| `LENS_QMD_INDEX` | a [qmd](https://github.com/tobi/qmd) index of those notes, for full text search | off |
| `LENS_PICTURES` | a folder of pictures to keep on Home | `pictures/` beside the program |
| `LENS_WATCH` | the Rex session whose panes are read for what they mention | the one Lens is in |
| `LENS_DRY` | a file that gets what would be typed. Nothing is typed then | off |
| `LENS_SOCK` | another place for the control socket | chosen by Lens |

### Keys

Every action has a button. These are quicker with a keyboard: `1` to `9` choose and Enter confirms, `w` writes, `h` goes Home, ← and → go back and forward, ↑ and ↓ or Space scroll, `p` turns Follow on and off, `q` quits.

### Programs it runs

| Program | What for |
|---|---|
| `rex` | to list the panes, read them, type into them and show one |
| `git` | to read worktrees, changes, commits and files. It changes nothing |
| `gh` | to read pull requests and issues. It changes nothing |
| `bat` | colours in code, if it is installed |
| `magick`, `rsvg-convert` | pictures, if they are installed |
| `qmd` | full text search in your notes, if you set an index |

## What to know before using it

- **It types into live sessions.** Every answer takes two taps. It will not type over an unsent draft. A key can still arrive just after a question changed: the gap is about 0.3 ms, and [the report](docs/reading-a-question.md#the-gap) explains it.
- **It shows text from your other panes**, so mind who can see the screen.
- **It depends on Claude Code internals.** It reads the files in `~/.claude` and the way questions look on screen. Neither is a documented interface, so an update can break it. If Lens is not sure what a screen says, it offers no answers, says why, and has a button to the pane. Last checked with Claude Code 2.1.358 and Rex 1.0.1.
- **Some things are answered in their own pane:** plans, questions that take several answers, and very long commands.

## The prototype

The first version, one file for Node, is in [`prototype/`](prototype). The Go version is compared with its screens, so it stays. How to work on Lens is in [AGENTS.md](AGENTS.md).

## License

[MIT](LICENSE)
