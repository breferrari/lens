<p align="center">
  <img src="docs/now.png" width="760" alt="The Lens home screen: two sessions waiting on you, three pull requests with their checks, one session working, and the worktrees of each project">
</p>

# Lens

**See what your coding agents need from you, and answer with a tap.**

Lens is a pane for [Rex](https://www.superlogical.com/rex), a terminal multiplexer. When several Claude Code sessions run at once, one of them is usually stopped, waiting for an answer in a pane you are not looking at. Lens watches all of them, puts whatever needs you at the top, and types your answer into the right pane.

Every action has a button, so it works from a phone in the Rex app as well as with a mouse.

> **This is a prototype.** It is one file, it has no automated tests, and I use it on one Mac. Expect it to change or break.
>
> On this branch I am rebuilding it in Go. Until that is ready, everything below describes the prototype in `prototype/`.

## Answering a question

<p align="center">
  <img src="docs/answer.gif" width="360" alt="Tapping a waiting question, picking an option, tapping Choose it, and seeing the session go back to work">
</p>

Tap the question, pick an option, tap **Choose it**. The session carries on, and the question leaves the list.

It works the same way for permission prompts, where you see the command first, and for pull requests:

<p align="center">
  <img src="docs/phone.png" width="860" alt="Three phone screens: a question with four options, a permission prompt for a command, and a pull request ready to merge">
</p>

## What it does

- **Waiting on you.** Lists every Claude Code session that has a question or a permission prompt open. Tap it, pick an answer, tap **Choose it**.
- **Pull requests.** Shows the checks for each open one. **Merge it** does not merge anything itself: it asks the session working in that repository to do it.
- **Sessions and worktrees.** What each session said last, and what has changed in each worktree.
- **Mentioned in your other panes.** Issues, files and commits named in the other panes become buttons. Copying text in another pane opens what it refers to, while **Follow** is on.
- **Questions and pictures from a script.** `lens show FILE` draws a file or picture. `lens ask "Which one?" a.png b.png` asks, and types the answer into the pane that asked.

<p align="center">
  <img src="docs/worktrees.png" width="760" alt="The worktrees of one project, with the changed files and the pull request of each">
</p>

The projects in these pictures are invented.

## How it works

1. **It looks.** Claude Code keeps a small status file for each session. Git knows the worktrees, `gh` knows the pull requests, and Rex can read the text in the other panes.
2. **It draws.** Coloured blocks of text, with what needs you first. When something changes, only the rows that changed are redrawn.
3. **It listens.** A tap or a click reaches it as a position on the screen, and it knows which button it drew there.
4. **It types.** Your answer goes into that session's pane through Rex, as if you had typed it there.

There is no model in it, so it uses no tokens.

## Run it

You need [Rex](https://www.superlogical.com/rex), Node 22 or later, `git`, and `gh` signed in. `bat` adds colour to files, and `magick` and `rsvg-convert` draw pictures.

```sh
git clone https://github.com/breferrari/lens
rex split -- "$PWD/lens/prototype/lens"
```

| Setting | What it is | Default |
|---|---|---|
| `LENS_CODE` | the folder your repositories live in | `~/dev` |
| `LENS_NOTES` | a folder of markdown notes to look names up in | off |
| `LENS_QMD_INDEX` | a [qmd](https://github.com/tobi/qmd) index of those notes, for full text search | off |
| `LENS_PICTURES` | a folder of pictures to keep on Home | `prototype/pictures/` |

## What to know before using it

- **It types into live sessions.** It checks first that the same question is still open, and it will not type over an unsent draft. Every answer takes two taps.
- **It shows text from your other panes**, so mind who can see the screen.
- **It depends on Claude Code internals.** It reads the status files in `~/.claude/sessions` and the way questions look on screen. Neither is a documented interface, so an update can break it. Last checked with Claude Code 2.1.357 and Rex 1.0.1.
- Questions that take several answers have to be answered in their own pane.

## License

[MIT](LICENSE)
