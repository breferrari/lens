# Using Lens

[The README](../README.md) says how to build and start it.

## Try it without typing

```sh
rex split --env LENS_DRY="$HOME/lens-dry.txt" -- "$PWD/lens"
```

It shows your real sessions, and you can tap everything. What it would type goes into `lens-dry.txt` instead of a session, and Lens says that typing is off. Press `q` twice to quit. Only one Lens runs at a time, so quit this one before you start it for real.

## Update it

Home says when a newer release of Lens is there, under **Update**, and in a few words what it is about. It looks when Lens starts and then every 10 minutes, while Home is open. If it could not look, it says why. A Lens that you built yourself hears only of a release that was made after its commit. One that does not know its version, as with `go run`, says nothing about releases.

Tap it, and Lens says what will happen and what is new since the version that you have. What you have to do yourself comes first, with a ●. A Lens that you built yourself shows only what the newest release brings. No program is downloaded before you tap **Install** with the version on it. Lens then downloads the release, checks its checksum and its signature, puts it in the place of the old one and starts again in the same pane. If something is wrong, nothing changes and the tile says why.

After the restart Home says once to which version Lens was updated. Tap the line to read what is new, or **dismiss** to put it away. The Lens that updates has to tell the new one, so the update from v0.2.0 says nothing afterwards; every later one does.

What is new comes from a file of the release, which Lens shows only if its checksum and signature are right. If it cannot read that file, you can update all the same, without the notes.

The old one stays beside the new one, as `lens.old`. If the new one cannot start, the old one goes on, and the tile has the command to go back. If the new one starts but does not work, go back yourself, in the folder of Lens:

```sh
mv lens.old lens
./lens reload    # or ./lens if it does not run any more
```

If you built Lens yourself, you can also build again and run `./lens reload`. The new version starts in the same pane with the same settings.

Only one Lens runs at a time. If you start a second one, it says where the first one is, if that is known. In a pane it also offers to go there: press Enter. If the pane of the first one was closed, the new one takes its place, which takes a second or two.

## Find out why something did not work

Start it with `lens --debug`. It then writes down what it decides, one line for each thing, in `~/Library/Logs/Lens/lens.log`, and a red dot at the top left shows that it does. Do what went wrong, note the time, and look it up in the file. `lens reload` keeps this on.

The file has what you tapped, what Lens made of it, what Rex answered and why Lens refused. It never has the text of a session, a question, an answer, a file or something you copied. A text is there only as its length and a sign, which is the same for the same text. Rex's own error messages are written as they are. Lens sends the file nowhere, only you can read it, and it stays below 10 MB with the older one, `lens.old.log`.

Apart from that file, and also without `--debug`: what Rex, git and the other programs answer, and what Lens gives Rex to type, passes through files in the folder for temporary files, so that nothing of it is lost when the computer is busy. That includes what a pane shows and what you type. Such a file is for you only and has no name any more before the first letter is written into it, so nobody can open it, and it is gone when the program has answered, however Lens ends. Lens keeps nothing of them.

The first line says which Lens and which terminal it was. A line `pane` often follows right after it: Rex says only then which app shows Lens. [Every kind of line](../specs/002-log/contracts/line.md) is explained in the specification.

## What each part does

- **The header.** How every section stands, each count with its sign: ● waits on you, sessions and tasks, with who and for how long, ✗ failing, ✓ ready to merge, ◐ checks running, ◐ working. Below that is what is quiet: finished sessions, tasks in progress and worktrees left over, and at the right a newer release of Lens and when Lens last read the sessions. In a narrow pane it is one row of signs with their numbers. What is zero is not there.
- **Waiting on you.** Every Claude Code session that has a question or a permission prompt open, with its answers as buttons. **Type something else** opens a field for your own answer. If it asks several questions at once, you answer them one after the other, can go back, and see all answers before you submit them. A new file or a change is shown whole, even if it is longer than its pane. Below the sessions, a task with an open question has one line with its number and its question. Tap it for the page of the task, where you answer. The number in the heading counts both.
- **Write to a session.** **Write to it** opens a field for a message, and **Status?** asks where it is. A session that works reads both when it can. One that ended with a question waits on you: its buttons stand straight under what it said, **Answer it** opens the field, and **Yes** and **No** are there too. All of them show what will be typed before you send it.
- **Pull requests.** The checks of each open one, with a piece for each: red failed, dark waits, the faintest was skipped or cancelled, and one with a small light runs. **Merge #42** does not merge anything itself: it asks the session working in that repository to do it. **What's left?** asks what is missing, also while the session works, and **Ask it to fix this** is there when a check fails. Tap a pull request for its page: its session and its task, what it says, its checks with the slowest first, and its files. A tap on a file shows what changed in it. **Open on GitHub** opens the browser of the computer that Lens runs on.
- **Sessions.** What each session said last. On its small buttons a circle fills with the criteria of its task that are met, and with the checks of its pull request that are done.
- **What the signs do.** One that turns says that something runs. One that breathes says look here. A small sign of dots before words, such as "⠹ sending…", says that Lens itself is busy.
- **Worktrees.** For each project whose move each worktree is. A yellow sign means that something is changed or not pushed and no session has it. Red means that it does not merge cleanly into the main branch, with the file, or that it could not be read. Another sign is that of its session. A file that two worktrees changed is named on both. **Left over** is a worktree whose pull request is merged or closed, with about how much room it takes. Lens deletes nothing: ask a session to. Lens never fetches, so "behind origin" says when that was last done. Whether something merges is only known of commits. Tap a worktree for its changes, or the name of the project for all of them and for **Browse the files**.
- **Tasks.** For each project with a [Backlog.md](https://github.com/MrLesk/Backlog.md) folder that a session or a pane is in: how much is to do, in progress and done, each task in progress with its next criterion, those to verify, the first ones to do, and what was done today. A task with an open question comes first, under "waits on you": `backlog task ask ID "..."` puts one on it, and `backlog task answer` takes it away. If your board has a status called "To verify" between the first and the last one, its tasks are counted apart from those in progress, and each has one line with what is left to try: its first criterion without a tick. Tap the project for its board, one status at a time, or a task for its page: its question, its session, its pull request, the tasks that it needs first, its criteria with the next one marked, and its text. **Open its file** shows the file as it is. Lens reads the files in every worktree, so what an agent just checked is there. It does not look at branches without a worktree, and it changes a task only when you tap twice. Tap a criterion and tap it again: it is ticked, or unticked if it was. **Answer the question** opens a field for your answer. Both go through an installed [Backlog.md](https://github.com/MrLesk/Backlog.md), and if there is none, Lens says so. Everything else needs only the files.
- **Mentioned in your other panes.** Issues, files, commits and notes named in the other panes. What Lens knows more about has a line: what it is, how it stands, which session named it, and how long ago Lens first saw it there. What has its place further up on Home, a pull request with a card or a worktree, is only a small button beside **has a card**, and what Lens knows only by name is one beside **earlier**. A number alone, such as `#42`, means the repository of the pane that names it. For an issue or a pull request the line has its title and whether it is open, closed or merged: Lens asks GitHub by itself while Home is open. A commit of a pull request counts as a mention of that pull request. If two files have one name, the name of the project stands before it. Sockets and temporary files are left out.
- **Opened earlier.** The last things you opened, with how each stands now and when you opened it. A tap opens it again. A question of an agent that you have not answered waits here too.
- **Follow.** While it is on, copying text in another pane opens what it refers to. It never replaces a question that you are answering.
- **Zoom.** Fills the window with Lens. The button then says **Restore** and is lit, also if you zoomed Lens with Rex itself. Going to another pane in the same window ends the zoom. While Lens is the only pane of its tab there is nothing to zoom, and the button is not there.
- **Go to its pane.** Shows the pane of a session. It can switch the tab in your Rex app only if that app allows it: turn on Remote Control in its settings, under General, on each device, also on a phone. If nothing changed on your screen, Lens says why above the bar.

## Use it from a script

```sh
lens show PATH --title "A title"
lens ask "Which one?" a.png b.png
```

`lens show` opens a file, a folder or a picture. `lens ask` asks a question with two or more answers, texts or pictures. The answer is typed into the session that asked, once that is at rest.

## Settings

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

## Keys

Every action has a button. These are quicker with a keyboard: `1` to `9` choose and Enter confirms, `w` writes, `h` goes Home, ← and → go back and forward, ↑ and ↓ or Space scroll, `p` turns Follow on and off, `q` asks whether to quit, and `q` or Enter then does. Ctrl-C quits at once.

## Programs it runs

| Program | What for |
|---|---|
| `rex` | to list the panes, read them, type into them and show one |
| `git` | to read worktrees, changes, commits and files, and to try whether a branch would merge. It changes nothing |
| `gh` | to read pull requests, also old ones, and issues. It changes nothing. While Home is open, it also asks GitHub about the numbers and the commits that your other panes name, and sends only the repository, the numbers and the ids of the commits. It asks for the newest release of Lens too, with only the name of its repository, reads what that says is new, and downloads it if you tap **Install** |
| `backlog` | to tick a criterion, answer the question of a task or say what came of your try, if it is installed and you confirm it |
| `bat` | colours in code, if it is installed |
| `magick`, `rsvg-convert` | pictures, if they are installed |
| `qmd` | full text search in your notes, if you set an index |

## How it works

1. **It looks.** Claude Code keeps a small status file for each session. Git knows the worktrees, Backlog.md keeps the tasks in files, `gh` knows the pull requests, and Rex can read the text in the other panes.
2. **It draws.** Cards, with what needs you first. What moves is drawn 30 times a second, and only what changed is sent to the terminal.
3. **It listens.** A tap or a click reaches it as a position on the screen, and it knows which button it drew there.
4. **It checks, then types.** Just before your answer goes into that session's pane, it looks again whether the same question is still open. If anything changed, it types nothing and says so.

There is no model in it, so it uses no tokens.
