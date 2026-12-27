# Feature Specification: The first version

**Feature Branch**: `spec-001-first-version`

**Created**: 2026-12-23

**Status**: Approved by the maintainer on 2026-12-23, with nothing left out

**Input**: "The first version of Lens in Go: what the prototype does today, rebuilt so that other terminals can be added beside Rex. Answering stays inside what docs/reading-a-question.md showed is safe."

## What the prototype does, and what happens to it

**Nothing the prototype does is left out.** Something changes only where the constitution or [the question report](../../docs/reading-a-question.md) requires it, and the row says why. A change found later follows the same rule, and the maintainer decides it.

**Screens**

| The prototype | In this version |
|---|---|
| Home: who is waiting, pull requests, sessions, mentioned, worktrees, pictures, opened earlier | Kept, with the worktrees above what was mentioned. Brought in line with Home as it is on 2026-12-26 |
| A summary at the top of Home, and the number waiting on the Home button of every other screen | Kept |
| Question and permission prompt, with its answers | **Changed:** answers only when Rex and the screen agree. Otherwise it shows the prompt, says why, and has a button to its pane. This includes plans, where the prototype offers answers although it cannot be sure. Several questions in one dialog are [a feature of their own](../003-several-questions/spec.md) |
| "Type something" and "Chat about this" lead to the pane | "Type something" opens a field in Lens for the user's own words. "Chat about this" still leads to the pane, and where a question has that row, "Type something" leads there too, because that shape was not tried. Brought in line with Lens as it is on 2026-12-26 |
| A session that is not asking: its last message, and Yes, No or Status? | **Changed:** the words are shown before the confirming tap, and Yes and No go only to a session at rest. Status? and what you write yourself also go to one that works |
| A session outside this terminal: its last message, without buttons | Kept |
| Pull request: facts, checks, text and comments, "Merge it" and "What's left?" | **Changed:** the button says "Merge #42" and goes only to a session at rest. "What's left?" also goes to one that works. With two sessions in the repository you choose; the prototype picked one. Brought in line with FR-013 on 2026-12-26 |
| Worktrees of a project, "Browse the files", and the changes in each | Kept |
| Reader: notes and text, code with colours and line numbers, a file at a given line, pictures, folders, commits, issues with their comments | Kept |
| A folder of pictures as a gallery | Kept |
| The folder of pictures on Home | Kept |
| A choice when a number exists in several repositories | Kept |

**Buttons and touch**

| The prototype | In this version |
|---|---|
| Back, Home, Follow, Go to pane | Kept |
| Full: fills the window with Lens, and puts it back | **Changed:** called Zoom, and Restore while Lens is zoomed, as in Rex. The maintainer decided it on 2026-12-24 |
| Up, Down | Dropped: a finger, the wheel and the keys scroll, so the buttons only took room. The maintainer decided it on 2026-12-24. The page says itself when there is more |
| "Choose it" and "Send it" as the second tap | Kept |
| "Type it": types an answer to `lens ask` without sending it | Kept, with the same checks as sending. It is called "Put in box", because "Type it" sounds like a field for your own words |
| Scroll with a finger or the wheel | Kept |
| Tap a reference inside a text, or just beside it | Kept |
| A tap just after the list moved does nothing | Kept |

**Following and searching**

| The prototype | In this version |
|---|---|
| What the other panes mention: issues, files, commits, notes | Kept |
| Follow: opens what you copy, select or click in another pane | **Changed:** never replaces a question you are answering |
| Says only what kind of thing was copied and how long it is | Kept |
| Opens a note by its name | Kept |
| Full text search in the notes, for a name you tap or text you copy | Kept |

**Commands**

| The prototype | In this version |
|---|---|
| `lens` starts the pane, and says so if one is already running in a pane | Kept. It also says where, and offers to go there |
| `lens show FILE`, also for a folder, with `--title` | Kept |
| `lens ask "Question" OPTION OPTION...`, with text or pictures | **Changed:** answers only into a pane with a known session at rest. It can no longer type into a plain shell, where a draft cannot be seen |
| `lens reload` starts the new version in the same pane | Kept |

**Keys**

| The prototype | In this version |
|---|---|
| `h` home, `p` Follow, ← or Backspace back, → forward | Kept |
| ↑ ↓ `k` `j` scroll, Page Up, Page Down and Space for a page | Kept |
| `1` to `9` choose, Enter confirms | Kept |
| `q` or Ctrl-C quits | **Changed:** `q` asks first, and `q` or Enter then quits. Ctrl-C quits at once. **Added:** a Quit button, because every action needs one. It asks too |

**Settings**

| The prototype | In this version |
|---|---|
| `LENS_CODE`: where your repositories are | Kept |
| `LENS_NOTES`: a folder of notes | Kept |
| `LENS_QMD_INDEX`: the index for full text search | Kept |
| `LENS_PICTURES`: the folder of pictures, with a `pictures` folder beside Lens as the default | Kept |
| `LENS_SOCK`: another place for the control socket | Kept |
| `LENS_WATCH`: watch another Rex session than its own | Kept |
| `LENS_DRY`: write what would be typed to a file instead of typing it | Kept |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See who needs me (Priority: P1)

Several agents are working. I look at one pane and know at once whether any of them is waiting for me, what each one wants, and what the others are doing.

**Why this priority**: Everything else starts here. On its own it already saves looking through every pane.

**Independent Test**: In the invented world, put sessions in every state and check that Home shows each one in the right place, at 50 and at 104 columns.

**Acceptance Scenarios**:

1. **Given** one session with a question, one wanting permission and one working, **When** I open Lens, **Then** the first two are at the top with what they ask, and the third is listed as working with the last thing it said.
2. **Given** nobody is waiting, **When** I open Lens, **Then** it says that nothing is waiting.
3. **Given** the sessions cannot be read, **When** I open Lens, **Then** it says so, and does not say that nothing is waiting.
4. **Given** Home is open, **When** a session starts to wait, **Then** it moves to the top without me doing anything, and the rest of the screen does not blink.
5. **Given** the list has just moved, **When** my tap lands on what was there before, **Then** nothing happens except a line that says so.

---

### User Story 2 - Answer with two taps (Priority: P1)

I tap the session that waits, read the whole question, tap an answer, and confirm it. The agent goes on, and I never left the pane or used a keyboard.

**Why this priority**: This is what Lens is for. It also acts in my name, so it has to be right or not happen.

**Independent Test**: Run every capture in the question report through it: it offers and refuses exactly what the report says, and what is typed is what was chosen.

**Acceptance Scenarios**:

1. **Given** a question with three answers, **When** I tap the second and confirm, **Then** the second answer reaches that session, once, and Lens says what was chosen.
2. **Given** I am reading a question, **When** it changes before I confirm, **Then** nothing is sent, and Lens says so and shows the new one.
3. **Given** the same command is asked twice in a row, **When** I confirm the first after the second has opened, **Then** nothing is sent.
4. **Given** a permission prompt, **When** I look at an answer that grants more than this one request, **Then** its button shows the whole permission, with the name of the tool, folder or site.
5. **Given** a prompt that Lens cannot read safely, **When** I open it, **Then** I see what is on screen, why I cannot answer here, and a button to its pane.
6. **Given** an answer was sent, **When** the question is still open afterwards, or a different one was answered, **Then** Lens says so and does not send again.

---

### User Story 3 - Tell a session something (Priority: P2)

A session has finished, or ended its message with a question. I tap Yes, No or Status?, see the words that will be sent, and confirm.

**Why this priority**: Agents often ask in plain text, without a prompt. Without this, those still need the keyboard.

**Independent Test**: In the invented world, tap Yes for a session at rest, one with a draft, one that works and one that asks. Only the first receives anything. Then write to the same four: the first and the one that works receive it.

**Acceptance Scenarios**:

1. **Given** a session at rest whose last message ends in a question, **When** I open it, **Then** it is listed as waiting and offers Yes and No.
2. **Given** I tapped Status?, **When** I have not confirmed yet, **Then** I can read exactly what will be sent.
3. **Given** the message box has an unsent draft, **When** I confirm, **Then** nothing is typed, and Lens says there is a draft.
4. **Given** the session is working, **When** I open it, **Then** Yes and No are not there, and I can tap Status? or write to it. What I send is typed into its message box and sent, and the session reads it when it can. If it asks something at that moment, nothing is typed, Lens says so, and I see the question.
5. **Given** a session in a pane here that asks nothing, **When** I tap "Write to it", **Then** a field opens in Lens. I write my own words there and send them with Enter or the button, and I stay in Lens.
6. **Given** I am writing, **When** the session asks something, **Then** no key that I press answers it. My words stay in the field, and Lens says why they cannot be sent now.
7. **Given** I go back, or the words could not be sent, **When** I tap "Write to it" again, **Then** they are still there.
8. **Given** a question with a row for my own words, **When** I tap that row, **Then** the same field opens below the question, and what I send is the answer, also if it begins with a digit.
9. **Given** a session at rest whose last words end in a question, **When** I open it, **Then** its buttons stand straight under what it said, before the cards of its work, and the one that opens the field says "Answer it" and is the filled one. On a page without the room for all of it they are at its end, in sight. A session that asks nothing keeps its buttons at the end of the page, with "Write to it".

---

### User Story 4 - Follow my pull requests (Priority: P2)

I see which pull requests can be merged, which are failing and which are still running. I open one, read it, and tell the session that owns it to merge it.

**Why this priority**: After questions, this is the most common thing agents wait for. It joins what GitHub knows with who can act on it.

**Independent Test**: With the invented GitHub, check the order and the words for each state, and that "Merge #42" reaches the session of that repository and no other.

**Acceptance Scenarios**:

1. **Given** pull requests in every state, **When** I open Home, **Then** the failing ones come first, then those that can be merged, and each says its state in words.
2. **Given** one that can be merged and its session at rest, **When** I tap "Merge #42" and confirm, **Then** that session is asked to merge number 42. Lens merges nothing itself.
3. **Given** no session is open for that repository, **When** I open the pull request, **Then** I can read it, and there is no button that sends.
4. **Given** two sessions are open for that repository, **When** I tap "Merge #42", **Then** I choose which session to ask, and see its name and the words before I confirm.
5. **Given** GitHub does not answer, **When** I look at Home, **Then** I see the last known list, how old it is, and that GitHub did not answer.

---

### User Story 5 - Read what they are talking about (Priority: P2)

An agent mentions an issue, a file or a commit. I tap it and read it in Lens, in a layout that fits, and go back.

**Why this priority**: Answering well needs context, and on a phone, switching panes to find it is the slow part.

**Independent Test**: Open one of each kind from the invented world at both widths, scroll, tap a link inside it, and come back to where I was.

**Acceptance Scenarios**:

1. **Given** another pane shows an issue number, a file, a commit or the name of a note, **When** I look at Home, **Then** it is there as a button.
2. **Given** I opened a document, **When** I tap a reference inside it, **Then** that opens, and Back returns to the same place in the first.
3. **Given** a number exists in several repositories, **When** I tap it, **Then** I choose which one.
4. **Given** a file is a picture, code, text, too large or binary, **When** I open it, **Then** I see it, or one line that says why not.
5. **Given** a text contains control codes, **When** it is shown, **Then** they do nothing.
6. **Given** I have a folder of pictures, **When** I open Home, **Then** there is a button with how many there are, and it opens them as a gallery.
7. **Given** a text names a note that does not exist, **When** I tap the name, **Then** the notes that contain it are listed.

---

### User Story 6 - See the work in each worktree (Priority: P3)

I see on Home whose move each worktree of a project is: mine, that of a session, or nobody's any more. I can read the changes in each.

**Why this priority**: It answers "what did they leave behind", which is useful but rarely urgent.

**Independent Test**: In the invented world, check the rows, their order and the changes of each worktree.

**Acceptance Scenarios**:

1. **Given** a project with four worktrees, one of them changed, **When** I open it, **Then** the changed one is first, with its number of changed files and its pull request.
2. **Given** a worktree's folder is gone, **When** I open the project, **Then** Lens says the folder is missing.
3. **Given** a worktree with changes and no session, **When** I open Home, **Then** its row has a yellow sign, how much is changed, when it was last touched, and "no session".
4. **Given** a branch with a commit that does not merge into the main branch, **When** I open Home, **Then** its row comes right after the main checkout, is red and names the file.
5. **Given** a worktree whose pull request was merged and that has no work of its own, **When** I open Home, **Then** it is called left over, with the number of the pull request and about how much room it takes.
6. **Given** a new branch with the name of an old one that was merged, **When** I open Home, **Then** its worktree is not called left over.

---

### User Story 7 - Follow what I copy (Priority: P3)

With Follow on, I copy or click something in another pane, and Lens opens what it refers to.

**Why this priority**: It is quick when both panes are in view, but everything it opens can also be reached by tapping.

**Independent Test**: Send copies and clicks from the invented terminal: known things open, words in the notes list those notes, and anything else shows only its length.

**Acceptance Scenarios**:

1. **Given** Follow is on, **When** I copy an issue number in another pane, **Then** it opens.
2. **Given** I copy something that leads to nothing, **When** it arrives, **Then** Lens says how long it was and nothing more.
3. **Given** I have a question open, **When** I copy something, **Then** the question stays, and a line says that something can be opened.
4. **Given** my notes can be searched, **When** I copy words Lens does not recognise, **Then** the notes that contain them are listed.

---

### User Story 8 - Let an agent show or ask me something (Priority: P3)

An agent shows me a file or picture in Lens, or asks me to choose between options, which can be pictures. My choice goes back to it.

**Why this priority**: Choosing between pictures is something a terminal prompt cannot do. Only agents that know the command use it.

**Independent Test**: Run both commands in the invented world and check what is shown, and that the answer reaches the session that asked.

**Acceptance Scenarios**:

1. **Given** Lens is running, **When** an agent runs `lens show FILE`, **Then** the file opens in Lens.
2. **Given** an agent asked with three pictures, **When** I choose one and confirm, **Then** its name is sent to the session that asked. Until that session is at rest, confirming is off.
3. **Given** Lens is not running, **When** either command is used, **Then** it fails and says so.
4. **Given** I am answering a question, **When** an agent shows something, **Then** my question stays, and what was shown waits on Home.

---

### User Story 9 - Add another terminal (Priority: P2)

Someone who uses another terminal adds it to Lens. They describe what it can do and connect it, and touch no screen, no safety rule and no agent. What their terminal cannot do is missing from Lens, with the reason.

**Why this priority**: Nothing of it is visible in this version, but it decides the shape of everything else, and is much harder to add afterwards.

**Independent Test**: A second, invented terminal with fewer abilities runs the same tests as Rex. Lens works on it and refuses to answer there.

**Acceptance Scenarios**:

1. **Given** a terminal that cannot say which question is open, **When** a session waits, **Then** Lens shows it and what is on its screen, offers no answer, and says that this terminal cannot tell it which question is open.
2. **Given** a terminal that cannot focus a pane, **When** I open a session, **Then** there is no "Go to pane" button that would do nothing.
3. **Given** a new terminal, **When** it is added, **Then** no file of the screens, the safety rules or the agents changes.
4. **Given** a new kind of agent, **When** it is added, **Then** no file of a terminal changes.

---

### User Story 10 - Start the new version in place (Priority: P3)

I have updated Lens. I run `lens reload` in any pane, and the new version starts where the old one was.

**Why this priority**: The pane keeps its place and size, which matters most on a phone. It is needed only after an update.

**Independent Test**: Replace the program with a newer one and with a broken one, and reload each time.

**Acceptance Scenarios**:

1. **Given** a newer version is installed, **When** I run `lens reload`, **Then** it starts in the same pane, with the same settings.
2. **Given** the new version cannot start, **When** I run `lens reload`, **Then** the pane says why, and does not close or keep trying.
3. **Given** I am confirming an answer, **When** a reload arrives, **Then** the answer is sent once or not at all, and never again after the restart.

### Edge Cases

- The pane is narrower than 50 columns or very short: Lens still shows who is waiting and a way back. Where the question does not fit, it scrolls, and the answers stay reachable.
- A session's program was killed while it was asking: it is no longer listed as waiting.
- Two sessions in one repository: Lens does not guess which one to ask about a pull request. I choose. A session whose pane is not known for certain cannot be chosen.
- A session is not in a pane of this terminal: it is shown, without buttons that type.
- The terminal, GitHub or git is slow or hangs: Lens keeps working and says which source is late.
- An optional helper is missing: only what needs it is missing, and Lens says so when it is tapped.
- A name in a text leads out of the project: it opens, and the page shows its whole path.
- A number is looked for in several repositories and one does not answer: what the others have opens, and Lens says which one was left out.
- A text says in which repository a number is, and it is not there: Lens says that nothing was found, and does not open the same number of another one.
- A page was opened before and can no longer be read: it keeps what it showed, and says so.
- A named pipe or a device is tapped: it is named and not read.
- Claude Code changes how it draws prompts: Lens offers no answers and says that it cannot read this version.
- Lens is started twice: the second one says that one is already running, and where if that is known, and leaves the first alone. It offers to go there if the terminal can and the second one is in a pane itself. A Lens whose pane was closed does not count as running: it ends, after a change to a task that is being made, and the new one takes its place without asking. It ends only if it was in a pane before, two lists of the panes do not have that any more, and the terminal says that it is gone. In every other case it stays. If the first one does not answer, the second one says that one is already running.
- The pane of Lens is closed: Lens ends as on quit once its terminal goes away. A terminal can hold a closed pane for a while, so that closing it can be undone (Rex: about a minute). Lens runs on that long, unless another one is started. If the closing is undone, it goes on in its pane.
- Lens ends or crashes: the terminal is usable again, without leftover colours or mouse codes.
- Wide characters, emoji, accents and right-to-left marks in outside text do not break the layout.

## Requirements *(mandatory)*

### Functional Requirements

**Seeing**

- **FR-001**: Home MUST list, in this order: who is waiting, pull requests, other sessions, the tasks of each project ([their spec](../004-backlog-view/spec.md)), worktrees, what the other panes mention, the folder of pictures, and what was opened earlier. Brought in line on 2026-12-26 with Home as the maintainer used and reworked it: before, what was mentioned stood above the worktrees.
- **FR-002**: A waiting session MUST show its name, what it wants, and since when.
  - Below the cards of the sessions, a task with a question MUST have one line without a box: its number, its question and "answer". It is a line because such a question can stay open for days, and the task has its whole entry under Tasks. A tap anywhere on it opens the page of the task. Where one row has no room for the question the line has two, and only what does not fit in those is cut. Of several questions it has the first.
  - The number in the heading counts sessions and tasks. "Nothing" stands there only when neither waits. The number on the Home button counts sessions only.
  - Below 18 rows each session and each task that waits has one row.
- **FR-046**: The card of a session on Home MUST show, in this order: a sign for its state and its name; the state in words with its time; on the second row how full its context is, and then its last prompt if that has no room above; what it asks, wants to run or does right now, with the number of its agents, and what it said last; its task and its pull request with the sign of how that one stands; how many answers there are, or what a finished one left uncommitted; and a button, which answers where it waits and opens otherwise. The colour of its left edge says its state. Those that ask come first, then those that work, then those that finished.
  - The time of one that works is how long it works. When its last prompt was at another time, the card says that too.
  - How full the context is counts against the size at which the agent makes it smaller by itself, as the agent's own display does. It is yellow from 75 percent and red from 90.
  - What Lens cannot know is left out, not guessed. Nothing is cut in the middle: what does not fit goes to the next row. Only what a session said last, or asks at length, ends after some rows, and its own screen has the rest.
  - The rows of what it said last begin with its first line and go on with the lines that follow, each on a row of its own and as it reads, with the number or dash of a list. Empty lines are left out, so no row of a card is empty while text follows.
- **FR-060**: Every section of Home MUST have its cards in one order, by whose move it is: first what is the user's move, then what moves now, then what is quiet. Among those that are alike the order is the name and then the folder, never what moved last, so a card changes its place only when its state changes. Nothing moves under a finger.
  - Sessions: those that wait, those that work, those at rest, and among those at rest the one that finished last first.
  - Pull requests: failing, with conflicts, ready to merge, with checks running, and the rest.
  - Projects with tasks: one with a task that waits on the user, one with a task that a session works on now, and the rest.
  - Projects with worktrees: one with a worktree that has changes and no session, that does not merge or cannot be read, or in which a session waits; one in which a session works; and the quiet ones.
  - A pane of a few rows, with one row for each, has the same order.
  - The button stands beside the last line. It has a row of its own when that line is too long, or when a card beside this one is taller.
  - What its sign does follows FR-054.
- **FR-054**: A sign for how something stands MUST say by its motion what is true, wherever it is drawn. Turning says that something runs. Breathing, which is getting darker and brighter again, says look here.
  - It stands still if nothing runs and nothing is asked: a session that finished (○), a pull request that is ready (✓) or fails (✗), a task in progress that no session works on (◐), and a task to verify (○, in blue).
  - It turns if something runs: a session that works, a task that a session works on (both ◐), and checks that run. All of them are the same half-circle, ◐ ◓ ◑ ◒.
  - It breathes if the user is asked: a question, a permission, or a task with a question (●).
  - It turns and breathes, more slowly than a question does, if something runs and is worth a look: a session with 90 percent of its context or more, and one that waits on something slow.
  - A pull request of which a check has failed leads with ✗, also while others still run. It breathes then and does not turn.
  - A session waits on something slow while a command of it runs for a minute or more, while an agent that it waits for runs, or when it has said its last word and a command still runs in the background. If its conversation does not say that clearly, Lens does not either.
  - Another sign fills, ○ ◔ ◑ ◕, where no bar says it: on the small button of a task or a pull request on the card of something else, for how many criteria are met or how many checks are done. It is never the first sign of a card, never yellow, and not beside a bar. It breathes while a session works on the task or checks still run. When all checks have passed it is a green ✓. When all criteria are met it is full, ●, in the colour of the others, and ✓ only once the task is done. A session has none, because nobody knows how far it is.
  - The circles say how things of the user stand. That Lens itself is busy has a sign of its own, ⠋ ⠙ ⠹: small, quiet, before words, and never the first sign of a card, a button for something else or a count. It turns while Lens sends an answer or a message, changes a task, opens a page, looks at worktrees for the first time, asks GitHub again, or reads the sessions again. Beside words that stand there in any case it comes only when that takes longer than a quarter of a second. It is not made longer to be seen.
  - With few colours the signs still turn, and one that breathes stands in full colour.
- **FR-055**: The header of Home MUST say how every section stands. Each count wears the sign and the colour of its section, and one that is zero is not there.
  - *First row:* ● how much waits on the user, sessions and tasks with a question together, and beside it who waits and for how long, as many as there is room for. A task has its number there. The heading of the section "Waiting on you" has the same number (FR-002). If nothing waits it says "nothing waiting", and before the first look "could not look yet".
  - *Second row:* pull requests that fail (✗), that are ready to merge (✓) and whose checks run (◐), and sessions that work (◐).
  - *Third row:* what is quiet: sessions that finished, tasks to verify, tasks in progress and worktrees left over. At its right stand a newer release (FR-057) and when the sessions were read last, if there is room. The pull requests say their own time in their heading.
  - What its signs do follows FR-054. One sign stands for several things, so it does what the one among them does that is worth a look, or else one that runs. ✗ always stands still here, so that it is not taken for checks that run.
  - With less room the counts have fewer words, then only their numbers. No number is ever cut, and the button that quits stays in its place.
  - On a phone the header is one row: each count is its sign and its number. "Nothing waiting" gives way there if there is no room for it, because the line below says it too. Below 18 rows the header says only who waits.
- **FR-057**: Home MUST show a tile with the version of a newer release of Lens when there is one, below what waits on the user, and nothing when there is none. It also says what this Lens is. In a wide pane the header says it too, at the right of its third row, without a headline. No program is downloaded before the user taps.
  - Beside the version the tile has the headline of the release, if Lens could read its notes (FR-059). It takes up to two rows and is cut after that.
  - A Lens that was built from the source is older only if the release has a higher version and its commit is later. One that does not know its version asks nobody.
  - If the release could not be looked for, Home says so with the reason, and never that this Lens is the newest. Everything else works as before, and a newer release that was seen earlier stays.
- **FR-058**: Lens MUST install that release with two taps on its tile, and never without them. The first tap says which version replaces which, and that Lens starts again in the same pane. It opens a page with what is new (FR-059), or says that on the tile itself if Lens has no notes. The second one is on a button that names the version. Back takes the first tap away, and so does going to another page. If another release comes in between, or that one is taken back, nothing is installed and Lens says so.
  - Lens installs only a file whose checksum is in the list of the release, and only if that list is signed for exactly this version with a key that is built into Lens. A version that is not newer than the Lens that runs is refused, also with a right signature. So is one that is not newer than the Lens on disk, if its version can be read. An unverified file is never run.
  - If anything is wrong, or the download breaks, nothing has changed, and the tile says why until the next try. On another page it also stands above the bar.
  - The old program is kept beside the new one, with `.old` after its name. The restart is that of FR-040. If the new version cannot start or take over, the old one goes on, and the tile says so and gives the command to go back.
  - While Lens downloads, checks and tries it, the tile says so. One update runs at a time: another tap, or a `lens reload`, does nothing then, and Lens says so.
- **FR-059**: Lens MUST show what a release brings, before it is installed and once after that.
  - *Before:* the page after the first tap has the notes of every release between the Lens that runs and the newest one, the newest first. Each has its version, its headline and its notes by kind: New, Better, Fixed, and Also for any other kind. What the user has to do themselves comes first and is marked. A Lens that was built from the source knows no release of its own, so it shows only the newest one. The page scrolls, and the button that installs stays below it, whole.
  - *After:* Home says once which version it was updated to, with the headline, where the tile was. A tap opens the same notes, and a button puts the line away. It is gone after either, and at the next start in any case. The Lens before it says in the restart that an update started the new one, and which version was there before. Lens never works that out by itself: without that it says nothing.
  - Lens shows only notes whose checksum is in the list of the release, and only if that list is signed as in FR-058. If the file is not there, cannot be read or is another one, the tile and the update work as they do without notes, and Lens says nothing of it.
  - The texts are shown as text, without control characters. The log has only versions and how many notes there are.
- **FR-003**: A session counts as waiting when it has a prompt open, or when it is at rest and its last message ends in a question.
- **FR-051**: What the other panes mention MUST have one line for each thing that Lens knows more about than its name, and two on a phone: a sign, the name, what it is, how it stands, the session that named it, and how long ago Lens first saw it there. What Lens does not know is left out.
  - Each thing is there once. One commit is one mention, at whatever length its id was written, and the newest naming gives the session and the time.
  - A commit of a pull request, which is its head, one of its commits or the commit that merged it, counts as a mention of that pull request and has no line of its own. GitHub says which one that is.
  - A thing is called by its name, never by a whole local path. A file has its place in its repository, also one that was deleted, and is one mention in whatever worktree it was named. Two files never have the same name: each has the name of its project in front then, such as `shop src/main.go`, or as many folders as it takes.
  - A pull request that has a card on Home is a small button with its sign, under "has a card", and so is a worktree that has its rows under "Worktrees". Below 18 rows Home only counts the worktrees, so there it is said like the others. If GitHub names an open pull request that Lens does not have in its list yet, Lens asks for the list again at once. What Lens knows only by its name is one under "earlier".
  - A number alone means the repository of the pane that names it.
  - An issue or a pull request without a card has its title and "open", "closed" or "merged", as GitHub says. Lens asks by itself, only while Home is open, only about numbers and commits that a pane names, and sends only the repository, the numbers and the ids of the commits. One that GitHub says does not exist is not shown. One that it did not answer for is a small button under "earlier", and a failure is said.
  - A deleted file has a line that opens the changes of its worktree.
  - A socket, a path in a temporary folder, and a path that begins with `../` and leads to nothing are not shown. What does not fit is counted, and one tap shows all of it.
- **FR-052**: What was opened earlier MUST have one line for each page, and two on a phone: a sign, the name, what it is, how it stands now, and when the user opened it last. A tap on the line opens it again. How it stands is left out where Lens does not know it any more.
  - An unanswered question of an agent has the sign of what waits, and "answer" at the end of its line.
  - Two pages with the same title are two things. Two files with one name have as many of their folders in the name as it takes to tell them apart.
- **FR-004**: Each source MUST be shown as one of: up to date, late with its age, or failed. An empty list MUST only appear when the source answered.
- **FR-005**: Lens MUST update by itself, redraw only what changed, and not move what is under a finger that is down.

**Answering a prompt**

- **FR-006**: Lens MUST offer answers only when all rules in the question report hold, and MUST check them again immediately before sending.
- **FR-007**: When it offers no answer, Lens MUST show what is on screen, the reason in plain words, and a way to that pane.
- **FR-008**: These prompts are answerable: one question with one answer, and permission for a shell command, a file, a page, a read outside the project, a web search and an MCP tool. The user's own words in the "Type something" row of such a question are an answer too. A dialog with two to four questions is answerable too, as [its own spec](../003-several-questions/spec.md) says. So is a single question that takes several answers. Plans, and prompts that do not fit the pane, are not, in this version.
- **FR-009**: The request MUST be readable in full before it can be answered, including the parts that only the screen shows.
- **FR-010**: Every answer to a permission prompt other than yes and no counts as a lasting permission. Its button MUST show the whole rule and name what "this tool" means.
- **FR-011**: After sending, Lens MUST check what happened and say it: answered, still open, or changed in between. It MUST NOT send again by itself.

**Typing into a session at rest**

- **FR-012**: Lens MUST type a message only into a session that asks nothing, with an empty message box, in a pane that is known for certain. It checks all three at the moment of typing, and again before Enter that nothing is asked and that the box holds only the message. If it cannot tell any of these, it types nothing and says which.
- **FR-013**: While a session works, Lens MUST type only what the user wrote themselves, and "What's left?" and "Status?", questions that change nothing. Yes, No, "Merge #42", "Ask it to fix this" and an answer to `lens ask` wait until it is at rest, because each is about what the session said or did last, or changes something. Changed by the maintainer on 2026-12-24, after using it: before, nothing went to a session that works. "What's left?" and "Status?" were added on 2026-12-25. Claude Code takes a message at any time and reads it when it can.
- **FR-014**: The exact words MUST be on screen before the confirming tap.
- **FR-043**: The user MUST be able to write their own words to a session, or as the answer to its question, without leaving Lens. FR-012 to FR-014 hold for them too. While the field is open, every key belongs to it, and nothing else may take its place.
- **FR-015**: This MUST be shown safe against captures of the real program before it ships, as the question report did for prompts. That covers a draft of several lines, pasted text shown as a placeholder, and a message box that is scrolled or hidden. It MUST also measure the time between the last check and the message arriving, and what happens when a session wakes by itself and opens a prompt in that time, with digits in the message.

**Taps**

- **FR-016**: Everything that types MUST take two taps: one to choose, one to confirm.
- **FR-017**: A tap that lands within 350 ms after the screen moved MUST do nothing, and Lens MUST say so.
- **FR-018**: Every action MUST have a button where the pane is wide enough, and every screen a way back. A key MAY do the same, and confirming by key MUST need the same two steps.

**Reading**

- **FR-019**: Lens MUST open issues, pull requests, files, folders, pictures, commits, and notes by name, from a button and from a reference inside a text. The command line MUST open files, folders and pictures.
- **FR-020**: Back MUST return to the previous screen at the same place.
- **FR-021**: Text from outside MUST be shown without its control codes, and never run.
- **FR-061**: A table in a text that is drawn from markdown MUST be drawn as a table: its columns in line, an edge between them, its head in bold above a rule, and no head if nothing stands in it. A cell that is too long for the pane is broken inside its column, and rules then keep the rows apart. What is no table by GitHub's rule stays as it was written. If a pane has no room for two letters in each column, each row is a line of text.
- **FR-022**: Files over 2 MB and binary files MUST be named and not drawn. Pictures have a limit of their own: 100 MB.
- **FR-039**: Home MUST have a button for the folder of pictures when it holds any. A folder that is mostly pictures MUST open as a gallery.

**Pull requests and worktrees**

- **FR-023**: Pull requests MUST be ordered by what they need: failing, conflicts, can be merged, checks running, waiting for GitHub or its base, blocked, draft.
- **FR-045**: The card of a pull request on Home MUST show a sign for how it stands and its title first, on up to two lines, then its project, its number and how it stands in words, in line with the title. If one failed or was cancelled, a line names it. Its checks have a row of their own: a bar (FR-056), and how many are done and for how long, or that all passed. The button that opens it stands alone on the last row. In a card that is as high as a taller one beside it, the empty rows are above that button. What GitHub does not say is left out, not guessed. The colour of its left edge says how it stands. Yellow is not among these colours: it is for what waits on the user. What its signs do follows FR-054.
- **FR-047**: The page of a pull request MUST show each thing once: its card from Home with the author, the age, the branches and "behind" if it is; a tile for each of its sessions and for its task, which leads there; what it says, with ticks for what is listed under "Checked"; its checks with their bar (FR-056) and by name, what failed first and then the slowest; and its files with the lines added and taken away, each opening its changes. What can be tapped there is a card or a button of full height, and says where it leads. What GitHub does not say is left out.
- **FR-048**: The buttons of that page MUST act on this pull request, and stay in place while the page scrolls. At most one is green: Merge if it can be merged, "Ask it to fix this" if a check fails, "What's left?" if it can be merged but its session still works, and none in any other state. One that has to wait is off and says why. While checks run, Merge is there, off, with the reason. "Open on GitHub" opens the browser of the computer that Lens runs on, and Lens says so with the address.
- **FR-049**: The page of a session MUST show each thing once: its card from Home, with a bar for its context that is yellow from 75 and red from 90 percent; what the user asked last and when; and a tile for its pull request, its task and its worktree, which leads there. In the middle stands what matters in its state: its question with a card for each answer and one for the user's own words, the permission with what it wants to run, what it does now and what it last said, or all that it last said. What Lens cannot know is left out.
  - What it last said is at most 94 columns wide, because a text is read from its first line to its last. On a page of 136 columns or more the tiles stand in a column at the right of what the user said and what it said, from the same row on, and the buttons of a session that waits stand under the text, as wide as it. A narrower page has one column: the text, and the tiles below it. The card from Home has the whole width. A session that asks with a dialog has one column.
- **FR-050**: What can be tapped on that page MUST be a card or a button of full height, and nothing is offered twice. The buttons stay in place while the page scrolls, and their words are never cut: they take another row instead. A session that Lens cannot type into, or that has ended, says why and offers only what works.
- **FR-024**: Merging MUST be asked of a session open for that repository, by number. With more than one, the user chooses which, and the confirming button names the session and the pull request. Lens MUST NOT merge.
- **FR-025**: The page of a project MUST show for each worktree its branch, how many files changed, its pull request, and whether the folder is missing.
- **FR-056**: A bar for something with parts MUST have a piece for each part, and all bars MUST end in the same way. This holds for the checks of a pull request, on Home and on its page, and for the criteria of a task.
  - *The pieces* of the checks are in GitHub's order. One that passed has the moving colours, and one that failed is red and stays red. One that waits is dark. One that was skipped or cancelled is still darker. All of them have the same shape. One that runs has a small light in it and never fills by itself, because nobody knows how far it is.
  - All pieces of a bar are equally long, and so are all gaps. What is left over stays empty at the end. On Home the bars of all pull requests have the same place, also where nothing can be counted, so what stands beside them begins at one place. The same holds for the criteria of all tasks there.
  - The last words say how the checks ended. One that was skipped is named as skipped, because "8 of 9 passed" would sound as if one had failed.
  - *Little room:* the gaps become half a column. More parts than columns are one smooth bar, with what failed in red at its left.
  - *While checks are open,* a soft light passes over the pieces that are done in about 4 seconds, and then rests.
  - *A piece that ends* fills from the left and lights up once.
  - *When all have passed,* or all criteria are met, the gaps close, one light crosses, and the bar turns green with its last words.
  - *If nothing can be counted,* because GitHub is still checking the pull request, a light with a tail goes to and fro.
  - Only a change that Lens saw while the bar was on the screen plays. What ended before that, or on another page, is only there.
  - Everything eases in and out. With few colours, or without motion, the bars stand still.
- **FR-053**: The card of a project's worktrees on Home MUST say whose move each one is.
  - *Order:* the main checkout, called "where you work", with its changed files and how far it is behind origin and since when that is known. Then each worktree that has changes or commits not pushed, or does not merge: first what does not merge, then what shares a file, then what no session has, and then by when it was last touched. What cannot be read comes after these. Then those that are left over, and at the end how many others there are.
  - *A row* has the name of the folder, and the branch if that says something else; when it was last touched; how many files and lines are changed, new files too; the commits that are not pushed, and how far it is behind the main branch; the files in the way; and its sessions, its tasks and its pull request. It opens its changes.
  - *The sign* is red if it does not merge cleanly into the main branch or cannot be read, that of its session if that works or waits, yellow if no session has it, and else grey. A session has a worktree as long as it is open there. Commits that are not pushed are yellow only if no session has it.
  - *Files:* what does not merge, and what another worktree changed too, is named, each file in rows of its own and never cut. Of several, two are named and the rest counted. A file that two branches have with the same content is not changed twice.
  - *Left over* is only a worktree without changes whose last commit is in a merged or closed pull request of its branch. The head counts them, with about how much room they take. Lens deletes none.
  - *What Lens does not know is left out:* whether changes that are not committed would merge, what origin has since the last fetch, the lines of a file without lines, and, without a server or a known main branch, what depends on those.

**From other panes and from agents**

- **FR-026**: Follow MUST be a button that shows whether it is on. It starts on.
- **FR-044**: The button that zooms Lens MUST show whether Lens is zoomed: it reads Zoom, or Restore and is lit. That comes from the terminal, so it is right after a zoom from anywhere else too. A tap does what the button says. While the pane of Lens is the only one of its tab, the button MUST NOT be there, because it could change nothing, and the others spread over the bar. It comes and goes with the other panes, without a restart. If Lens cannot tell whether its pane is alone, the button stays.
- **FR-027**: Copied text that leads to nothing MUST NOT be shown or logged. Lens says only what kind it was and how long it is. Text that is not something to open MUST NOT leave this machine.
- **FR-028**: Neither Follow nor an agent's `show` or `ask` may replace a question I am answering.
- **FR-036**: Text that is not something to open, copied or tapped, MUST be searched for in the user's notes when an index is set.
- **FR-029**: `lens show` and `lens ask` MUST reach only the Lens of the same user, and fail when none is running.
- **FR-030**: An answer to `lens ask` MUST follow FR-012. While the session is still working, confirming is off, and Lens says why. Nothing is sent later by itself.

**Commands, keys and settings**

- **FR-040**: `lens reload` MUST start the installed version in the same pane with the same settings. If that fails, the pane MUST say why and stay open.
- **FR-041**: Every command, key and setting in the tables above MUST work as it does in the prototype, except where its row says otherwise.
- **FR-042**: Quitting MUST have a button as well as a key.

**Terminals and agents**

- **FR-031**: Each terminal MUST state what it can do. A missing ability removes the button that needs it or turns it off, and Lens says why where that matters.
- **FR-032**: Answering a prompt MUST need a terminal that can say which question is open and when it changed. The screen alone is never enough.
- **FR-033**: The parts for terminals, for agents, and for git and GitHub MUST be separate, so that adding one changes no other. A test holds this.
- **FR-034**: Every terminal MUST pass the same set of tests.
- **FR-035**: Rex and Claude Code are the only ones in this version. There is no plugin system and no setting to choose.

### Key Entities

- **Session**: one running agent. It has a name, a project, a state (asking, working, at rest), the last thing it said, and at most one pane that is known for certain.
- **Prompt**: what a session asks. It has an identity that changes each time something is asked, the request, its answers, and either "can be answered here" or the reason why not.
- **Answer**: one choice, with the words that are shown and what is sent. It says whether it grants something lasting.
- **Pull request**: number, title, state in words, repository, and the sessions open for that repository.
- **Worktree**: branch, folder, its changes, how it stands to the main branch and to origin, and its pull request, open or not.
- **Reference**: something named in a text that can be opened: an issue, file, commit or note, and where it was seen.
- **Source**: where facts come from, when it last answered, and whether it failed.
- **Terminal**: where panes live, and what it can do.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: No wrong answer is sent: 0 in every capture of the report, and 0 in at least 100 fresh prompts of the real program.
- **SC-002**: From Home, a waiting question is answered in three taps: open, choose, confirm.
- **SC-003**: A session that starts to wait is at the top of Home within 2 seconds.
- **SC-004**: Every screen can be used at 50 columns and at 104, with nothing cut off that a button needs.
- **SC-005**: Where nothing was changed on purpose, each screen is the same as the prototype's saved screen, cell for cell. Each difference is listed with its reason.
- **SC-007**: With each source made to fail in turn, Lens says which one failed, and never shows an empty list for it.
- **SC-008**: The second, invented terminal is added without changing a file of the screens, the safety rules or the agents.
- **SC-009**: The maintainer uses it in place of the prototype for three working days, on the computer and the phone, without going back. Then it is ready to replace the prototype on `main`. The maintainer decided on 2026-12-24 to switch before the three days were over.
- **SC-010**: It is measured how often Lens refuses a prompt in the maintainer's real layouts: on the computer, and on the phone folded and unfolded. The maintainer sees the number, with the reasons for refusing, and decides whether it is good enough.

## Assumptions

- One user, on their own machine, running macOS. Other systems are not decided.
- One Lens per Rex session. Agents run in Rex panes, as Claude Code sessions.
- Git is required. GitHub needs `gh`, signed in. Pictures and coloured code need their helpers, and Lens works without them.
- The look stays the prototype's. LENS-5 saves it before the first screen is built.
- A key can still arrive just after the question changed, as the question report explains. The maintainer accepted this for prompts only, when the gap was about 33 ms. [One Rex script](./research.md) makes it about 0.3 ms. Typing into a session at rest has the same kind of gap, because a session can wake by itself. [It was measured](../../docs/typing-at-rest.md), and the maintainer accepted it, with one more look at the message box just before Enter. A session that works can open a question at any moment, so there the gap of about 0.3 ms is hit more easily. The maintainer accepted it for the user's own words on 2026-12-24.
- The real width of the folded phone has not been measured. 50 columns is used until it is.
- The 100 fresh prompts of SC-001 and the captures of FR-015 use the maintainer's quota, so each needs their yes first.
- SC-001 and SC-010 do not hold up the first release. They are measured on the released build. The maintainer decided this on 2026-12-24.
- A file or a change that is longer than its pane is read with the lines of the scrollback, because the maintainer asked for it after SC-010 was measured. A command so long that the terminal does not name it, and a question longer than its pane, are answered in their own pane.
- People will install Lens as a finished program from a GitHub release, and update it with a tap. The maintainer decided this on 2026-12-24. The first ones are for the Mac. It comes after the move to `main`, and until then Lens is built from the source.
- Ideas beyond the prototype, such as answering multi-select, are not in this version.
