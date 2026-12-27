<p align="center">
  <img src="docs/logo.svg" width="320" alt="Lens">
</p>

# Lens

**See what your coding agents need from you, and answer with a tap.**

Lens is a pane for [Rex](https://www.superlogical.com/rex), a terminal multiplexer. When several Claude Code sessions run at once, one of them is usually waiting for an answer in a pane you are not looking at. Lens puts it at the top, and types your answer into the right pane. It works with a mouse, and from a phone in the Rex app.

<p align="center">
  <img src="docs/wide.png" width="860" alt="Lens in a pane beside the sessions. A question and a permission are answered with taps, the checks of a pull request pass and its page opens, then the board of a project and one of its tasks, and Home again with nothing waiting">
</p>

<p align="center">
  <img src="docs/answer.gif" width="360" alt="A light mark shows each tap: on a waiting question, on an answer, and on the button that chooses it. Then the session works again">
</p>

## Run it

You need a Mac with [Rex](https://www.superlogical.com/rex), `git`, and `gh` signed in. In a Rex pane:

```sh
curl -fLO "https://github.com/breferrari/lens/releases/latest/download/lens-darwin-$(uname -m)"
curl -fLO https://github.com/breferrari/lens/releases/latest/download/SHA256SUMS
shasum -a 256 -c --ignore-missing SHA256SUMS
```

The last line has to say `OK` for the file. Then make it a program, put it where you keep your own, and start it beside what you have open:

```sh
chmod +x "lens-darwin-$(uname -m)"
mkdir -p ~/.local/bin && mv "lens-darwin-$(uname -m)" ~/.local/bin/lens
rex split -- ~/.local/bin/lens
```

Any folder that you may write to will do: Lens [updates itself](docs/using-lens.md#update-it) in that place, and checks the signature of each release before it does.

To build it yourself you need [Go](https://go.dev/dl/) 1.27 or later:

```sh
git clone https://github.com/breferrari/lens && cd lens
go build -o lens .
rex split -- "$PWD/lens"
```

To look around first without typing into any session, start it with [typing switched off](docs/using-lens.md#try-it-without-typing).

## What it does

**Answers** questions and permission prompts of all your sessions, with a button for each answer or in your own words. If a dialog has several questions, you go through them one by one and see all your answers before you submit them. Pull requests show their checks, and Lens can ask the session to merge.

<p align="center">
  <img src="docs/several.gif" width="360" alt="A dialog with three questions: each is answered with two taps, and the last page lists the three answers before they are submitted">
</p>

<p align="center">
  <img src="docs/phone.png" width="860" alt="Three phone screens: a question with four options, a permission prompt for a tool, and a pull request ready to merge">
</p>

<table>
<tr>
<td width="50%">

**Shows** what each session said last, and what changed in each worktree.

**Follows** the tasks of each project that uses [Backlog.md](https://github.com/MrLesk/Backlog.md), from the board to the session that works on one.

**Writes** a message to a session, also while it works.

**Opens** the issues, files and commits that your other panes mention, or that you copy there.

**Asks for a script:** `lens ask "Which one?" a.png b.png` puts a question on Lens, and `lens show PATH` a file or a picture.

</td>
<td width="50%"><img src="docs/tasks.png" alt="The board of one project: two tasks in progress, one with the session that works on it and one that waits for the other"><br><img src="docs/worktrees.png" alt="The worktrees of one project, with the changed files and the pull request of each"></td>
</tr>
</table>

There is no model in it, so it uses no tokens. The projects in these pictures are invented.

[Using Lens](docs/using-lens.md) has the details:

- [What each part does](docs/using-lens.md#what-each-part-does), button by button.
- [Settings](docs/using-lens.md#settings), such as where your repositories, notes and pictures are.
- [Keys](docs/using-lens.md#keys), for when you have a keyboard.
- [Programs it runs](docs/using-lens.md#programs-it-runs), and what for.
- [How it works](docs/using-lens.md#how-it-works), in four steps.

## What to know before using it

- **It is young.** It has tests, but one person uses it, on one Mac and one phone. Expect it to change.
- **It types into live sessions.** Every answer takes two taps. It will not type over an unsent draft. A key can still arrive just after a question changed: the gap is about 0.3 ms, and [the report](docs/reading-a-question.md#the-gap) explains it.
- **It shows text from your other panes**, so mind who can see the screen.
- **It depends on Claude Code internals.** It reads the files in `~/.claude` and the way questions look on screen. Neither is a documented interface, so an update can break it. If Lens is not sure what a screen says, it offers no answers, says why, and has a button to the pane. Last checked with Claude Code 2.1.358 and Rex 1.0.1.
- **Some things are answered in their own pane:** plans and very long commands.

## The prototype

The first version, one file for Node, is in [`prototype/`](prototype). The Go version is compared with its screens, so it stays. How to work on Lens is in [AGENTS.md](AGENTS.md).

## License

[MIT](LICENSE)
