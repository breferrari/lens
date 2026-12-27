# Implementation Plan: The first version

**Branch**: `plan-001-first-version` | **Date**: 2026-12-23 | **Spec**: [spec.md](./spec.md)

**Status**: Approved by the maintainer on 2026-12-23

## Summary

Lens becomes one Go program made of parts that meet only in the middle. A terminal part knows Rex, an agent part knows Claude Code, a work part knows git and GitHub. The core joins what they report into one picture and holds the safety rules, without naming any of them. Screens turn that picture into cells and tap areas, and do nothing else.

The most important finding of the research: **Lens can check and send inside one Rex script.** The key then follows the last check after about 0.3 ms instead of 33. In a stress test where the question changed every 80 ms, checking first and sending after hit the wrong question 40 times in 150, and one script did it 2 times in 746. See [research.md](./research.md).

## Technical Context

**Language/Version**: Go 1.27

**Primary Dependencies**: Bubble Tea, Lip Gloss, Bubbles and harmonica, for the screens (invariant 9, decision-3). The first version was built without them

**Storage**: none. Lens keeps its state in memory. A control socket lives in the user's cache folder. Pictures are never written to a file

**Testing**: `go test`, the invented world, the captures in `internal/world/testdata`, saved screens of the prototype, and `tools/check`

**Target Platform**: macOS, inside Rex 1.0.1 or later

**Project Type**: terminal program with a few commands

**Performance Goals**: a waiting session on Home within 2 seconds; a tap answered on the next frame

**Constraints**: works at 50 columns; no command without a time limit; one goroutine owns the screen

**Scale/Scope**: about 20 panes, 10 sessions and 10 repositories at once. Eight kinds of screen

**Commands it runs**: `rex`, `git`, `gh`; and, when present, `bat`, `magick`, `rsvg-convert`, `qmd`

## Constitution Check

Checked before the research and again after the design. No violation.

| Rule | How the plan meets it |
|---|---|
| 1 same question | `SendIf` sends only if the record and the prompt on screen are still what the user saw. The terminal does it in one script |
| 2 drafts | The agent part reads the message box. "Cannot tell" is a result of its own and never means "empty" |
| 3 certain pane | A session gets a pane only if exactly one pane runs its process |
| 4 exact target | The core builds the button text from the target. An answer whose rule is not known in full is not offered |
| 5 outside text | Stripped where it enters, and the output drops control characters again as the last step |
| 6 copied text | A type of its own that prints only its length. Searching the notes for it works as in the prototype |
| 7 control socket | A private folder, and a lock held while Lens runs |
| 8 failed sources | Every source is a value with an age and an error. A screen cannot draw the list without them |
| 9 allowed modules | A test compares `go.mod` and every import with a list |
| 10 only `internal/rex` talks to Rex | The test exists and grows into the import test below |
| 12 a tap after a move | The loop keeps the time of the last move and drops such taps |
| 13 two taps | Only the loop can confirm, and only what was chosen before |

## The parts

```text
main.go              reads the command line and connects the parts: the only place that names them all
internal/
├── core/            sessions, prompts, sources, abilities, and the safety rules. Imports no other part
├── rex/             the terminal: panes, text, status, SendIf, focus, zoom, events
│   ├── rextest/     the stand-in for the rex command (exists)
│   └── *.lua        short scripts: list the panes, look, read what they hold, and send if nothing changed
├── claude/          the agent: finds sessions, what they last said, reads a prompt and the message box
├── git/             worktrees, changes, commits
├── github/          pull requests, issues and the releases of Lens, through gh
├── backlog/         the tasks of a project: finds the files of Backlog.md and reads them
├── reader/          turns a reference into a document: files, folders, pictures, colours
├── notes/           notes by name, and full text search
├── screen/          a picture and a size in; cells, tap areas and images out
├── tty/             between Bubble Tea and Lens: frames, keys, taps and pictures
├── release/         which releases of Lens are real and which one is newer: versions, checksums, signatures, the public keys
├── update/          downloads a release, checks it and puts it in the place of Lens. Never runs it
├── control/         the socket behind show, ask and reload
├── app/             the loop: where the user is, what is chosen, when to look again
├── terminaltest/    the tests every terminal has to pass, and an invented terminal with fewer abilities
└── world/           the invented world (exists)
```

**Structure Decision**: small packages named after what they provide. The interfaces for a terminal, an agent and a source of work sit in `core`, where they are used. Contracts: [terminal](./contracts/terminal.md), [agent](./contracts/agent.md), [commands](./contracts/commands.md).

**Who may import whom.** A test reads the imports and fails on anything else:

| Part | May import |
|---|---|
| `core` | nothing of Lens |
| `rex`, `claude`, `git`, `github`, `backlog`, `reader`, `notes`, `screen` | `core` |
| `tty` | `screen`, for the cells it draws |
| `control` | `core` |
| `release` | `core` |
| `update` | `release` |
| `app` | `core`, `screen`, `tty`, `control` |
| `main` | every part of Lens, but none of the three below |
| `rextest` | nothing of Lens |
| `terminaltest` | `core` |
| `world` | `rextest` |

The last three are for tests and for `invent`. No part of Lens may import them, except in its own tests.

So a new terminal is one package and one line in `main.go`, and a new agent is the same.

## How it works

**The loop.** One goroutine owns all state. Everything else sends it messages: a tap, a key, a change in Rex, a finished command. It updates the state, asks `screen` for a frame, and hands that to `tty`, which writes only the cells that differ. Slow work runs beside it with a time limit and comes back as a message.

**A tap area holds what to do as data,** such as "choose answer 2 of prompt X", not as code. So a test can read what every button on a screen does, and a tap on an old frame can be refused.

**When it looks again:**

| What | When |
|---|---|
| Who is waiting | when Rex reports a change, at most twice a second; a look at the session files every 2 seconds, without starting a command |
| Text of the other panes | every 20 seconds, only while Home is open; at the next look when the user comes back to Home after 5 seconds or more |
| Worktrees | every 30 seconds, only on Home, their own screen, or that of a board or a task |
| How the worktrees stand | right after they were read, only on Home. What is known of a commit is not asked again |
| Pull requests that are not open any more | every 10 minutes, only on Home and only for branches of worktrees without changes; at once for a new one |
| The room of a left-over worktree | once, and then every hour, one at a time, only on Home |
| Tasks | every 10 seconds on Home, every 2 seconds for the project whose board or task is open. A file that did not change is not read again |
| Pull requests | every 60 seconds, the same |
| A newer release | when Lens starts, and then every 10 minutes, only on Home, also after a look that failed. Lens is kept open, so with an hour a release was seen late |
| What a release says is new | once for each version, only on Home; after a look that failed again after 10 minutes |

**Answering a prompt:**

1. *Look:* one script returns the record, the screen and the record again.
2. *Read:* the agent part turns that into a prompt, or a reason why not.
3. *Choose, then confirm:* the first tap marks the answer, the second sends it.
4. *Send if:* one script compares the record, and the prompt on screen, with what was read in step 1. It types only if both are the same.
5. *Look again,* and say what happened. Never send twice.

A message to a session at rest takes the same path, with the message box in place of the prompt. It is for what the session had said when the user chose it: if the session has said anything since, even the same words again, the choice is dropped and nothing is sent. A message about a pull request needs that to be as it was instead. The state must be "at rest" and the box empty. What the user wrote themselves also goes to a session that works. That one talks all the time, and its record changes with each step, so neither has to be as it was. Instead the script checks, before the text and before Enter, that nothing in the pane asks, and that the session's own record says that it works or rests. Just before Enter, the box must hold exactly the text that Lens typed, because somebody may have typed in the pane meanwhile. If not, Enter is not pressed, and Lens says so. [What was measured](../../docs/typing-at-rest.md) says how an empty box looks. It needs a terminal with `Status` too, in this version.

**What "the same" covers.** The agent part marks the lines that matter, and only those are compared, with their colours:

- *a prompt:* from its top line to its last line, so also the cursor, every answer and any "more lines" mark
- *the message box:* from the line above it to the line below it

Lines outside, such as a status line, may change. The marked lines must be there once and whole. If they are missing, cut off or there twice, nothing is sent.

**Opening something to read.** Three parts meet in one type, `core.Document`: a title, a line that says where it is, and then either lines with their looks or a list whose entries each name what they open. It holds no codes, no widths and no functions.

- *What to open* is a `core.Ref`: a kind, a name and perhaps a line. It is data that can be compared, so it can sit in a tap area.
- *Who opens it:* `main.go` gives the loop one `core.Opener` for each kind. It runs beside the loop with a time limit.
- *Who draws it:* `screen` breaks the lines for the width, and makes tap areas of the entries and of the names in the text.

A new kind of thing to read is a new kind of `Ref`, the place in `core.FindRefs` that recognises it, an opener, and one line in `main.go`. The loop and the screen stay as they are, unless it draws something new, such as a picture.

When the user goes anywhere else, what is being opened is given up. So a late result never pulls anyone away. A page keeps its place, shows at once when the user comes back, and is read again beside that. If this fails, it keeps what it had and says so in its second line. Pages far back drop their text and keep their place.

**The worktrees of a project.** Git names them and counts what changed in each. It is asked every 30 seconds, on Home and on the page of a project. That page is made again from what is known each time it is drawn, so it updates by itself. A repository without files of its own is no worktree. Looking runs no diff command, pager or file watcher that the settings of a repository name. A file named in the changes of a worktree is looked for there first, because every worktree has one by that name. A pull request belongs to a worktree if it is from the same branch, but not if it is from a fork whose branch is called like the one it goes into.

**How a worktree stands** is a source of its own, so that the changes are there when it fails. It says what was fetched, and never fetches.

- *Not pushed* is every commit that is on no branch of a server, so a branch needs to follow none.
- *The main branch* is the one that `origin/HEAD` names. If nothing names it, Lens does not guess.
- *Whether it merges* is tried with `git merge-tree`, on commits only. Git writes objects for that, so they go into a folder that is deleted afterwards. It would also run a merge program that the settings of the repository name, so it does not see the attributes. A file with such a program is left out, because only the program knows. A git that is too old for this says nothing.
- *What it found out about a commit* is kept as long as the commit, the main branch and the branches of the servers stay the same. So looking at a project where nothing happens costs a few short commands.
- *Left over* takes more than the name of a branch, because names are used again. The last commit of the worktree must be the one of the pull request, or come before it without being in the main branch. GitHub is asked for all branches in one question.
- *The room* is that of all files in the folder. A copy that macOS made without writing it again counts too, so deleting the folder can free less. That is why Lens says "about".

**The list of pull requests.** Git says which repository each folder of a session or a pane belongs to, and `gh` lists the open pull requests of each. Every repository is a source of its own, asked beside the others, so a slow one holds up nobody and a failed one keeps its last list. The age in the heading is that of the oldest answer. A repository without a remote on GitHub has none, and that is no failure. One that GitHub does not show to the signed-in user is.

**Pictures.** `magick` draws every format but SVG, and `rsvg-convert` draws SVG. A `core.Image` is the PNG that comes out, at most 1600 pixels wide and high, or 480 in a gallery.

- *No file is written.* The picture goes in and out through pipes, and `magick` may not write temporary files. So none is left, also when Lens is killed. See [research.md](./research.md).
- *The first bytes say what a file is,* not its name, and only the prototype's formats reach `magick`. It also reads formats that are small programs.
- *A name cannot become an option or a pattern:* `magick` gets the open file and never sees its name. `rsvg-convert` gets the whole path, which begins with a slash, because an SVG can show pictures that lie beside it.
- *A picture has limits of its own.* By FR-022, text may be 2 MB and a picture 100, because a photo is often larger. It may take 10 seconds and use 1 GB of memory. The other limits of a gallery are 40 pictures, and 10 seconds for all of them together. One that is late or broken says so in its place, and the others show.
- *`tty` alone writes the codes.* It gives each picture a number, removes what is not in the new frame before it writes anything else, and sends only what the terminal does not have. The icons of the bar stay with the terminal, so moving one costs no more than text. On a new size everything is removed and sent again, and when Lens ends or crashes everything is removed.
- *The button on Home* counts what is in the folder every 30 seconds, only while Home is open, and starts no command for it.

**Where a name in a text is looked for,** in this order: as a full path or from the home folder, in the folders of the other panes, in `LENS_NOTES` and `LENS_CODE`, and beside the file that names it. In what a session said, the folder of that session comes first. The rule about the file itself and the one about sessions are new; the rest is the prototype's. A name may lead out of the project. It opens, because only a tap opens it and it is only shown, and the second line has its whole path.

**Notes.** `[[a name]]` is the note with that name in `LENS_NOTES`, in capitals or not, and folders may stand before it. If several have the name, the one nearest to the top opens. The folder is read each time, so a new note is found.

**What is nothing to open is searched for in the notes,** as in the prototype: a name in brackets, a file, a number or a commit that is not there, and an address that is not on GitHub. `qmd search` looks for the words and uses no model. It gets letters, digits, dots and underscores only, so a text cannot become an option. It names a note by its first heading and by its path. Lens goes by the path: the prototype went by the heading, and lost every note where that is not the name of the file. When the notes cannot be read or searched, the line above the bar says so in place of "nothing found". An index that does not exist looks to Lens like one that has nothing, because `qmd` makes an empty one and answers "nothing". A page that is gone when the user comes back to it is not searched for.

**What the other panes mention.** One script reads the last 120 lines of each pane in the terminal's session that Lens is in, or in the one that `LENS_WATCH` names by its id or name. It only looks. The panes in the window of Lens come first, and in each pane the newest line. A file is looked for in the folder of its own pane first, a commit in the repositories of these panes, a note by its whole name. Git is asked once for each folder which commits it has, and then for their subjects and whether they are on the main branch, and only when there is a new hash. A number alone means the repository of the pane that names it. As in the prototype a number alone needs two digits, and a note without brackets a space and eight letters. If a pane cannot be read, what it named before stays, and a line says so. One that was closed names nothing.

**What GitHub is asked about their numbers.** The maintainer decided on 2026-12-25 that Lens may ask by itself (LENS-71). `gh api graphql` gets one question for each repository, with all its numbers in it: the title and the state of each. It has nothing else in it but the name of the repository, which `gh` puts in itself if somebody works there.

- *When:* only while Home is open. A new number is asked about after the look that found it, and the others each time after the pull requests of their repository, every 60 seconds. An open pull request is in that list already. What is merged is not asked about again, and what no pane names any more is forgotten, unless it is merged.
- *Which:* a repository that somebody works in, a project in `LENS_CODE`, and one that a pane names with its owner. If nobody knows the last one, its number stays a chip and that is no failure: it may only be two words with a stroke between them.
- *An answer with holes:* `gh` fails if one number is not there, but its output has the others, and says for each hole why. Only "not found" for the number itself means that it does not exist. For anything else what was known stays, and a line under the heading says that GitHub did not answer. If the pull requests failed for the same reason, that is said once, there.

**How they are sorted.** What Lens knows more about than the name has a line, what has a card on Home a chip under "has a card", and the rest a chip under "earlier".

- *A line:* a pull request whose card is behind "5 more pull requests", an issue or a pull request that GitHub said something about, a commit with its subject, a worktree, and a file that is not as it was committed in some worktree. `git status` names those files anyway when Lens counts them. If the file was changed only in another worktree, the line opens it there. A deleted file opens the changes of its worktree.
- *A chip under "earlier":* a file without changes, a note, a number that GitHub did not answer for, and a file that is not there if the pane's folder has the first folder of its path. Without that, every word with a dot in it would be one.
- *Not there at all:* a number that GitHub does not have, a socket, a pipe or a device, a path in a folder for temporary files unless somebody works in there, and a path that begins with `../` and leads to nothing.

How long ago something was named is since Lens first saw it in that pane. It is left out for what stood there at the first look, or when the pane was not read for more than 40 seconds, as while another page was open. What was named last is first.

**When a source fails, what it said before is used with care.** If the terminal does not answer, Lens looks for files, numbers and projects where the panes were before, but it types into none of them. If it knows of no other pane, it says that the terminal did not answer, and not "nothing found". What is late shows since when: for what other panes mention that is the last look in which all of them could be read. A reason that is too long for one row of Home takes two, except on a very small pane.

**When Lens cannot hear the terminal,** it tries again after 2 seconds, and then every 10. From the second failure on, the line above the bar says "Follow: not listening" and why, and Follow is not lit. That goes away with the next thing that Lens hears, or once it has listened for 12 seconds, because Rex gives up on a server after 10.

**What a copied text means.** Only a pane in the terminal's session of Lens counts, or in the one that `LENS_WATCH` names. The text is tried as in the prototype: an issue or pull request, a file, a commit, a note by its name, and at last a search in the notes. The folder of its pane comes first. Only an issue is asked for outside this machine, by its number and repository. In a longer text it has to stand alone, so that a piece of a password is not taken for one. Nothing of a text that led to nothing is on the screen, and if a look failed, Lens says who gave no answer and leaves the error out. While the user answers something, what was found waits on Home, as with `lens show`.

**What counts as being answered.** A prompt that is open in a session, a question from `lens ask` that has no answer yet, and anything where something is already chosen or on its way. Neither a copy nor an agent replaces these. The page of a session at rest that ends in a question, with Yes and No, may be replaced until one of them is tapped. The maintainer decided this, and it can change once it has been used.

**Which repository a number means.** A text can say it, as `acme/shop-api#42`, as a link, or with the name of a project in `LENS_CODE`. Then only that one is asked: the prototype went on to other repositories, and could open another `#42` than the one named. On the page of an issue or pull request, its own repository comes first. Otherwise every repository of the other panes is asked, once each, and if several have the number the user chooses. `gh` has no code for "not there", so Lens knows it by its words, and takes everything else for a failure. If only some of them fail, what the others have opens, with a line that says which one was left out.

**A commit in a text** is 7 to 40 digits and letters from a to f, with both among them, and not a part of a longer name. The prototype knew commits only on Home and in copied text, but the spec asks for them in texts too. Opening one runs no command from the settings of its repository, and asks no server for what is missing.

**Restart in place.** `lens reload` first starts the new program once with `lens version`. If that works, Lens restores the terminal and replaces itself, so the pane and its settings stay. If not, it says why and goes on. An answer on its way is finished first. The lock of the control socket passes from one to the other, so no other Lens can start in between. What was open is not kept, as in the prototype: Lens starts on Home, and a question from `lens ask` that has no answer yet is gone.

## Where it differs from the prototype's screens

**Releases** are built and signed by GitHub, from a tag on `main`. `internal/release` signs and checks them, and holds the public keys. A release also has notes about what changed, built from a small file for each change and covered by its signature. `internal/update` checks the signature and the checksum before it installs a build or reads the notes. [How to release](../../docs/releasing.md).

**Whether there is a newer one** (FR-057) is one question of `gh api graphql` to github.com: the tag of the newest release and the time of its commit. It names only the repository that Go wrote into the program. `internal/release` compares that with the version that Go wrote there too.

- *A release* is older if its number is lower.
- *A build from the source* has the number that would come after the last tag, and the time of its commit. A clone without tags has only the time, so its number says nothing. That is why the commit of the release has to be later too.
- *"go run"*, and a build without Git, have no version. Nothing is asked then, and Home says nothing.

**What is new** (FR-059) is in `notes.json`, which has the notes of all versions, so the one of the newest release is enough. Once that is known, `gh release download` brings it with the checksums and the signature into a temporary folder, which is removed at once. No build is among them. It is read once for each version, and if that failed, again after 10 minutes. The tile does not wait for it: the headline comes a moment later.

- `release.ReadNotes` checks the signature and the checksum and makes the texts safe. `release.Since` takes the versions between two. `main` hands them to the loop as `core.News`, so the screen knows nothing of files and keys.
- The page stands in the place of Home, as the first tap does without notes. So it is not among the pages that Back and Next go through or that were opened earlier, and leaving it takes the first tap away. If the notes come after the first tap, the tile stays as it is under the user's eyes.
- The restart hands the version that ran to the new Lens in `LENS_UPDATED_FROM`, beside the lock of the socket. The new one takes it out of its environment at once. So neither a `lens reload` nor a program that Lens starts gets it. The new Lens reads the notes itself, from the release that it is.
- A Lens from before this does not hand anything over, so the first update to one that can says nothing after the restart.

**Updating with a tap** (FR-058) has two taps like everything that is hard to undo, and then these steps:

1. `internal/update` compares the versions again, and `gh release download` brings the build for this computer, the checksums and the signature into a new folder beside the program. It asks the same repository on github.com.
2. It checks the signature and then the checksum. The program is written from the bytes that were checked, not copied from the file.
3. A link keeps the old program, a rename puts the new one in its place, and the old one becomes `lens.old`. So at every moment there is a whole Lens. If the last update did not start, the old one that still runs stays the one to go back to.
4. Lens restarts as after `lens reload`, which tries the new program first, and tells the new one which version it replaced. A `lens reload` that comes earlier is refused, because it could end the download.

`gh` does not say how far a download is, so there is no bar for it, only the sign that Lens is busy. The keys are a value that `main` passes on. The tests pass the key of an invented release there, and nothing outside the program can: no setting and no command has it. So a release that `invent -newer` offers is always refused, and the whole way is tested in `TestLensUpdatesItself`.

**Every page has the look of a newer prototype,** on the branch `prototype/look`, with its motion. It shows Home, the bar, a question, the dialog before quitting and the toast. `internal/screen/testdata/look` holds its frames at 50, 66 and 95 columns, and a test compares every cell. The pages that it does not show are drawn in the same language, and a test checks that they still say every word of the first prototype.

What Lens shows on Home and the newer prototype does not:

- **The sum in the header** has the sign and the colour of each section (FR-055), who waits, and a third row with what is quiet and when the sessions were read. The prototype says in words how many wait, are ready and work. So the comparison leaves out the header but the name and the button that quits. At 66 columns the button is left out too: the prototype has it one row higher there, for want of room, and now the words give way. A newer release stands at the right of the third row, before the time of the sessions.
- **States of a pull request:** `!` for one that is behind its base branch or blocked by a rule, and `○` for a draft. More than eight are behind a card, "5 more pull requests".
- **What Lens was updated to** is one line under UPDATE, with "dismiss" at its end. In a narrow pane the headline is below it. A pane of a few rows that is also narrow has room for one button only, and that one reads the notes.
- **What went wrong** is a red line below the heading it belongs to, and says since when. A session that cannot be answered says why on its card, and its button says "open".
- **MORE** has the pictures, and **OPENED EARLIER** below it, the last heading, what was opened earlier and what an agent sent while something was being answered.
- **Long texts:** a question or a title takes up to two rows in a narrow pane. A long name is cut before what is known about it.
- **Several sessions** stand two in a row from 90 columns on.
- **The end of the page** may be inside a card, on Home, on a board and on the page of a pull request. A card that does not fit whole is drawn from its top as far as it fits, in whole rows, and has no lower edge there, so it reads as going on; "more ↓" stands below it. A tap on what is drawn of it does what a tap on the whole card does, and nothing takes a tap where nothing is drawn. A page down begins with that card, whole. A heading with nothing below it is still left out. Until 2026-12-26 such a card was not shown at all, because the newer prototype cut one with no sign that more follows; on a phone that left an empty band of some rows above "more ↓", and the sign is there now. The answers of a question are not cut: one that is not there whole is not there at all, so that nobody chooses what cannot be read. A button below a text is whole or not there for the same reason. The list of files is cut like a card since LENS-90: its next entry is there as far as it fits, and the card around the list has no lower edge then. The page of pictures still keeps whole rows of pictures.
- **The start of a scrolled page** is something whole too, on every page: a card, a heading, a line. It has no empty row above it. The scroll itself still goes row by row under a finger, and the page moves on once half of a card has passed. A file keeps its empty lines.
- **The bar of a pull request's checks has a piece for each check** and moves (FR-056, LENS-70). The prototype has one still bar in the row of the button. The bar now has a row of its own and the button the last one, so the cards of pull requests on Home are left out of the comparison cell by cell. The other cards are compared as before.
  - `internal/screen/bar.go` draws every bar with pieces. The app compares each answer with the one before, and puts what changed and in which frame into the `View`. A change plays only if its bar was on the screen and the last look was no longer ago than usual: 90 seconds for GitHub, 30 for tasks. So nothing plays that ended before Lens looked.
  - A bar keeps its length while it ends. The room of its last words is kept free from the start, if the pieces do not need it.
  - Home already asked GitHub for each check, so the question is the same as before. Lens cannot know how far a check is, nor whether one from another service waits or runs: that one counts as running.
- **The bar has five buttons,** Back, Next, Home, Zoom and Follow. The newer prototype has Up and Down too. The maintainer scrolls by dragging, on the phone and on the computer, so they only took room, and the others are wider without them. Page Up, Page Down, the wheel and a finger work as before.
- **A session's card** says "last prompt 47 min ago" where "working · last prompt 47 min ago" has no room. The newer prototype leaves out "last prompt" there, and then the time looks like how long it works. A session that has said nothing yet has one row. One whose state is not known has no time.
- **Zoom and Restore are one button,** in Rex's own words. The prototype's is called Full and never shows its state. While Lens is zoomed it reads Restore, its arrows point inward, and it is lit as Follow is.
  - Rex keeps the zoom in the view of the session, one for all apps, so it does not matter which app shows Lens. `Panes` reads it there.
  - Rex tells `session_view_changed` when that view changes. Lens then looks at once, or half a second after its last look. If it cannot listen, it looks every 20 seconds, and after its own tap.
  - The event tells of every change of the layout or the focus in the session, so those cost a look too, at most two in a second.
  - Lens says `--on` or `--off`, because without them Rex switches to the other state, whatever the button said.
  - A pane that is alone in its tab has no such button, also if Rex still calls it zoomed (LENS-103). `panes.lua` counts the panes of the tab in the same view, of every kind, because the list of Lens leaves out those without a program. A pane that comes or goes changes the view too, so it is told in the same way. If Rex does not answer, the button is there.
  - Restore is longer than Zoom, so the other buttons are up to two columns narrower while Lens is zoomed.
- **Zoom and Restore** say "this pane is as large as before" if nothing changed a second after the tap: the pane just became the only one, or there is no window, as in the invented world.
- **That there is more** was only to be seen by a lit Down. Now "more ↓" stands at the right end of the free row above the bar, and "↑" at the right edge of the first row that scrolls. Beside a long note only the arrow is left. They are soft and have no fill, because they are no buttons. They are not on the rule of the bar, where the thick line of Follow would run through them.
- **Below 18 rows** there are no cards. Each session and pull request has one row, and the bar has one too.
- **Below 26 columns** the button that quits is at the end of Home, not beside the name.

What the other pages have and the newer prototype does not:

- **What a release brings** is a page with a card that says what is installed, the notes below it, and the button at the bottom, as on the page of a pull request. The notes have no card around them, so that each fits into two rows on a phone.
- **"Go to pane"** on a question is a small button apart from the answers, so that it does not look like one. The number beside Home stays there too.
- **The words of a message** are above the button that sends them, after "types:". The button of a merge names the number and the session.
- **An answer in the user's own words** is written in the card, as in the prototype. If the question, its cards and the words do not fit on the page together, the field is above the button. A tap on another answer puts the words away, and they stay for later.
- **A title** has its place beside it if both fit on one row. If not, both take the rows they need, up to a quarter of the page.
- **A list** is one card with a row for each entry. If what is said about an entry needs more room, it is below the name, whole.
- **In a gallery** the pictures get a row smaller if one more row of them fits then.
- **Below 18 rows** a page keeps the filled tiles and the bar of one row, because outlines would take the room of the answers.

For the other pages, LENS-5 saves the first prototype's screens. Every other difference is a mistake.

- **Next, a button in the bar,** beside Back. The prototype goes forward only by key.
- **The bar is one strip at every width,** under a rule that is thick over what is lit: Home, and Follow while it is on. Warm means that something waits. The icon over each name is a small picture, two or three columns wide, so that it stands exactly in the middle. A terminal that does not say how many pixels a cell has gets two characters instead. How many wait stands beside the icon of Home on the other pages, and is 9+ from ten on. The button that sends to a session is filled, and names the action and the session.
- **Why code has no colours,** in the line above the bar, when `bat` is missing or fails. The prototype says nothing, but the spec asks for the reason when a helper is missing.
- **The checks of a pull request:** "1 check running", where the prototype says "1 checks". A check that waits for somebody to act counts as failing, as in the prototype's own list of pull requests; its page said "checks green". The page counts what runs beside what fails, as the list does.
- **A cancelled check is not green.** It says "1 check cancelled" and stands with the failing ones, because it did not pass and somebody has to start it again. The prototype's page said "checks green", and its list "blocked by the repository rules". If GitHub says that it can be merged all the same, it says both.
- **The second line of a pull request** says where it stands, which sessions are open for it, and its repository, in that order. It takes a second row if it needs one. The prototype leaves out the repository if a session is open, and the state if none is.
- **Which repository GitHub did not answer for,** since when and why, in a row below the heading of the pull requests. The prototype says only that one did not. At 50 columns the heading then has no time, because the prototype's is cut in the middle.
- **Pull requests that never came** have a heading that says so, and the summary gives no number before the first answer, or when it is zero. The prototype shows nothing and says "0 ready to merge".
- **What git and GitHub could not say about a project.** Its tile and its page say what was not read, since when and why. If both did not answer, the page says that, and Home says why. On the page the prototype says "folder is missing" for every failure, and on Home it leaves a new project out.
- **The changes of a repository without a commit** are shown as well. The prototype says that there are none.
- **"Only the beginning"** in the second line of changes that are too long, as for a commit.
- **"3 more pull requests",** a button after the first eight. The prototype leaves the others out and does not say so.
- **"Only the beginning"** in the second line of a commit that is too long to draw whole. The prototype cuts it at the same place and does not say so.
- **Why a picture cannot be drawn,** in the place of the picture. The prototype leaves the place empty.
- **How many entries a gallery leaves out,** in its second line, when there are more than 40 pictures or other files beside them. The prototype says nothing.
- **"Follow: not listening, ...",** when copies cannot be heard. The prototype says nothing.
- **"Follow is off: what you copy opens nothing here":** the prototype's line does not fit at 50 columns.
- **"GitHub gave no answer: copy, 3 characters",** and the same for git, files and notes. The prototype says "nothing found". "That copy can be opened: it waits on Home" is new, because the prototype replaces what is open.
- **What other panes mention are lines without boxes, and chips below them,** not only chips (LENS-67). The maintainer decided on it on 2026-12-25: many of the chips nobody would tap. A line is one row, and two below 90 columns. More than six lines, or three rows of chips, are behind "5 more", which shows all of it. The prototype leaves out what does not fit, and everything after the 14th.
- **A table in a text is drawn as one** (FR-061). The prototype shows its source. The reader gives it as a table and the screen draws it, not with the table of Lip Gloss: that one cuts a long name in the head, counts columns in its own way and not in that of Rex, and gives a string, in which a name could not be tapped. It has no edge around it, because that is what a card looks like, and a phone needs the columns.
- **The pictures have a line of their own** under MORE, not a card.
- **Tasks to verify have a group of their own** in the card of a project (LENS-98). They are built and wait only for somebody's try, so "in progress" says the wrong thing. `Board.Phase` knows them by the name of their status, and only between the first and the last one. A row for each is enough: what matters is what to try. They stand above what is in progress, because the next move is with the user, but not under "Waiting on you", because nothing is held up. The heading leaves out its last count where it has no room, as the header does.
- **What was opened earlier has lines like those of the mentions,** not cards with only a name and a button (LENS-68). How something stands comes from what Lens looks at anyway: sessions, open pull requests, worktrees, tasks, and the numbers that other panes name. Of what it read when the page was open, it only repeats what cannot change: that a pull request was merged, and the subject of a commit. A closed one can be opened again, so that is left out unless GitHub was just asked about it. Pages are told apart by what they show, not by their title.
- **Why the other panes could not all be read,** below the heading of what they mention, and "Not looked yet." before the first time. The prototype says "Nothing recognisable" in each case.
- **More is recognised in the other panes:** a pull request or issue by its address on GitHub or as `acme/shop-api#42`, with its repository on the button, and a note in brackets.
- **Why the notes could not be searched,** in the line above the bar, for example because `qmd` is not installed. The prototype says "nothing found". The same line says how many of the notes that `qmd` found are not in the folder.
- **The name of the file on the entry of a note.** The prototype shows its first heading, and only the notes where both are the same. So the saved screen has no difference.
- **The button that quits is beside the name on Home,** not in the bar, and asks first, so nobody ends Lens by accident.
- "Merge #42" with the session's name, and the whole rule on a button that grants something lasting. A long rule makes the button taller.
- **Several sessions in the repository of a pull request:** after "Merge #42", "What's left?" or "Ask it to fix this" they are a list to choose from, and each has its own tile, which leads to its pane. The prototype picks one, by its name.
- **The page of a pull request** has its own look: the card from Home, tiles, checks with their times, a card for each file, and buttons that stay at the bottom. The prototype has a text with small buttons. Its saved screens of that page (`pull-request`, `-chosen`, `-blocked` and `-no-session`) are not compared. A pane below 18 rows keeps the text, because cards would take all of its room.
- **The page of a session** has its own look too: the card from Home, what was asked, tiles, a card for each answer, and buttons that stay at the bottom. The prototype has a text with small buttons, so its saved screens of that page are compared by their words, not cell by cell. A pane below 18 rows and a session that has ended keep the text.
- **The changes of a pull request** come from `gh pr diff` when a file is tapped, one request for each tap. All else on the page comes with the request that Lens makes for it anyway.
- **What is said about a pull request** is dim while its session has a question open, and while it works too, except "What's left?". If the pull request cannot be merged any more, a chosen "Merge #42" is taken back. The open page asks GitHub again every 60 seconds.
- **A question of an agent** says who asks. An option is there whole, where the prototype cuts it, and what will be typed stands above the bar. With many pictures the page scrolls, because less than eight rows show nothing.
- **What an agent sends while something is being answered** waits on Home, as "waits for you", and a line says so. The prototype opens it over the question. A question that has its answer cannot be answered again.
- **`lens show` of a file that is not there** fails for the agent. The prototype opens nothing and says nothing.
- The exact words before the confirming tap, and the choice between two sessions of one repository.
- The reasons for not answering, and "late" or "failed" for each source.
- **Below 32 columns the bar loses buttons,** in this order: Follow, Next. Back, Home, and Zoom or Restore are there down to 20 columns, or Back, Home and Next if Lens is alone in its tab. In a bar of one row, a button without room for both shows its name and not its sign, and Home shows its number. One without room for its name shows its sign: Restore does that at 32 and 33 columns.
- **When not all who wait fit into a short pane, or a tile does not fit at all,** Home has one row for each session. Headings, the last message, the time and the reason for not answering are left out first. All of them are one tap away. A source that failed keeps a row.
- **Answers in a short pane** stay below each other and scroll with the question. The prototype puts them side by side and cuts their names. If one is taller than the pane, there are none, with the reason.
- **An answer is never cut.** A long one takes more rows, and a lasting permission says all that it grants, with the name of the tool in place of "this tool".
- **What cannot be answered** shows the screen of its pane and the reason in one line, and starts at the end. The prototype shows its own reading of the question.
- **The tile of a permission on Home** begins with what is asked for, as the terminal's record says it.
- **The words of a message** stand above the bar once it is chosen, as "types: ...". The prototype sends "Where are we? Short answer." for "Status?" without showing it.
- **"Status?" goes to a session that works,** as in the prototype, because it is a question that changes nothing. "Yes" and "No" are there only for one at rest.
- **What is left out of a folder or of changes** is said before the path, not after it. A long path would hide it.
- **"Go to pane" also switches the tab in the app.** `rex focus`, which the prototype runs, only moves the focus on the server, and the app stays where it is. Lens asks the app that owns its own pane, because that one gives the pane its size, so it is the one in use. If it refuses, Lens says so and names the setting. Lens also says it when Rex reports success but nothing can have changed: the pane was in front already, or is not in front afterwards. In the same tab no app is asked, because the focus is enough, and it ends the zoom of Lens. Tried by the maintainer on Rex 1.0.4 for iOS, on 2026-12-24: with Remote Control off the app refuses another window, and with it on it goes there. The same window, Lens zoomed and another session are not tried there yet. If none owns it, Lens asks no other: that could change the screen of another device.
- **What Lens says above the bar is never cut.** It takes the rows it needs, and the page is shorter. The prototype keeps it to one row. A warning on a page has all its words too, except in a pane of a few rows or columns, where it would hide who waits.
- **"Write" opens a field for your own words.** The prototype has none, so they had to be typed in the pane of the session. "Put in box" is only for `lens ask` now, because it meant going to that pane too.
- **"Type it" is called "Put in box".** Afterwards Lens says "put in its box, not sent".
- **A session outside this terminal** says "not in a pane here". The prototype names Rex.
- **A question that opens just after an answer was sent** is named, but Lens does not claim that the answer was taken: the key may have reached the new one.
- **Wide characters** take the columns that Rex gives them. The prototype counts `✅` as one column and a joined emoji as several.

## Order of work

Each step leaves Lens working. `/speckit-tasks` cuts them into tasks (decision-5).

1. **The reference:** save the prototype's screens (LENS-5).
2. **A thin slice through every part:** one real session shown on Home, with the import test, the terminal tests and the invented second terminal. The borders are tested before there is much behind them.
3. **The loop:** taps, keys, the bar, redrawing, quitting, one Lens at a time. Brings DRAFT-2. **The maintainer tries the buttons of the bar on the phone before anything is built on them.** If they are too narrow, Next moves elsewhere.
4. **See who needs me:** all of Home for sessions, and every source with its age or failure.
5. **Answer a prompt:** the reader, with DRAFT-1, and `SendIf`. Then try the reading rules on sessions with the maintainer's own setup, before two taps can send anything.
6. **Read things:** documents, references, Back and Next, pictures, notes by name.
7. **Pull requests and worktrees.**
8. **Tell a session something:** first captures of the real message box (FR-015), then Yes, No, Status?, "Merge #42" and "What's left?".
9. **Follow with the search in the notes, `lens show`, `lens ask`, `lens reload`, `LENS_DRY`.**
10. **Before the release:** 100 fresh prompts, how often it refuses in real layouts, three days of use.

Steps 6 and 7 do not wait for step 5.

## Waiting for a decision

- **Looking at the maintainer's real sessions,** in step 5. It sends nothing, but it reads their screens. Only counts and reasons are kept, never a capture.
- **The maintainer's quota,** before the captures of step 8 and the prompts of step 10.

## Risks

- **Rex changes its scripts or its record.** The scripts are short and use documented calls. A test against the real Rex, in a scratch pane without an agent, runs before each release and after each update of Rex. CI has no Rex.
- **The stand-in for Rex cannot run Lua.** It copies what the scripts do. The same test runs against both, so a difference shows.
- **All captures come from sessions without the user's own setup.** In [a look at real sessions](../../docs/reading-a-question.md#real-sessions), what a setup draws changed only outside the prompt. There were only five prompts, so LENS-31 has to show how often Lens refuses.
- **The message box may change by itself,** for example its grey suggestion. `SendIf` then refuses although nothing is wrong. It did not happen in [the measurement](../../docs/typing-at-rest.md).
- **Claude Code changes its prompts.** Lens refuses and says so. New captures show what changed.

## Complexity Tracking

| More than the minimum | Why | Simpler way not taken |
|---|---|---|
| An interface for terminals with one real terminal | The spec asks for it (story 9), and the tests use a second one | Calling Rex directly: adding a terminal would then touch everything |
| Lua scripts | The gap before sending shrinks from about 33 ms to 0.3 | Separate `rex` commands: 40 wrong in 150 under stress |
