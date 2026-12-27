# Feature Specification: The tasks of a project

**Feature Branch**: `shape-backlog-view`

**Created**: 2026-12-24

**Status**: Approved by the maintainer on 2026-12-24

**Input**: "Show the boards of Backlog.md in Lens: a tile for each project with its counts and what is in progress, a board for a narrow pane, a page for each task, and one list of everything in progress in all projects."

## What is decided here, and why

What was tried for each of these is in [research.md](./research.md).

| Question | Answer | Why |
|---|---|---|
| Does Lens read the files or ask the `backlog` command? | It reads the files, and never runs the command | The command is not on every machine. It leaves out a file that it cannot read without a word, and its list has no description. It may also change files when it meets a project of an older version, and Lens only reads |
| Tasks on other branches | The files of every worktree of the project count, also what is not committed there. A branch without a worktree is not read, and the board says where it looked | An agent works in a worktree, so what is in progress now is there |
| Milestones | A task names its milestone. There is no page for them | The view answers "what is being done". A milestone answers "how far are we" |
| Decisions and documents | Not in the first cut | They are Markdown files, and Lens already opens those |
| A workspace of Backlog.md | Used to find boards, not to group them | Only the workspace knows its projects. A project does not know that it is in one |
| Where the list over all projects is | On Home, in one section with the tiles | It is seen without a tap, and nothing is there twice |
| The pinned version of Backlog.md | Stays 2.0.6 | It is the newest one, and Lens does not run it |

## User Scenarios & Testing

### User Story 1 - See what is being done everywhere (Priority: P1)

Agents work in several projects. On Home I see every task that is in progress, project by project, with how far it is and which session is there. I tap one to read it.

**Why this priority**: No pane and no board of one project shows this.

**Independent Test**: In an invented world with two projects that have tasks and one that has none, Home shows the two, with the right counts and every task in progress.

**Acceptance Scenarios**:

1. **Given** two projects with tasks, **When** I open Home, **Then** each has a card with its name, how many tasks are in each stage, and every task in progress. The heading says how many are in progress in all.
2. **Given** a project without Backlog.md, **When** I open Home, **Then** nothing is said about its tasks.
3. **Given** a session in the worktree of a task waits for me, **When** I look at the task on Home, **Then** its mark says so.
4. **Given** no project has Backlog.md, **When** I open Home, **Then** there is no section for tasks.
5. **Given** an agent asked a question on a task, **When** I open Home, **Then** the task says that it waits on me and shows the question, until somebody answers it.

### User Story 2 - Read a board on a phone (Priority: P1)

I tap a project and see one column of its board. A tap on another status shows that column.

**Why this priority**: A board with columns beside each other cannot be read at phone width.

**Independent Test**: At 46 columns, open the board and tap each status. Each task is there once, with its whole title.

**Acceptance Scenarios**:

1. **Given** a project with something in progress, **When** I open its board, **Then** the first column that is in progress and has a task is open. Without one it is the first column.
2. **Given** a project with statuses of its own, **When** I open its board, **Then** they are the columns, by their names and in their order.
3. **Given** a task that waits for another one that is not done, **When** I see it on the board, **Then** it names that one.
4. **Given** I open a task and go back, **Then** I am in the same column at the same place.

### User Story 3 - Read a task (Priority: P1)

I tap a task and read why it exists, which criteria are met, its plan and its notes.

**Why this priority**: Without this the board only has names.

**Independent Test**: Open a task that has every part. All of it is there, in the order of FR-012.

**Acceptance Scenarios**:

1. **Given** a task with three criteria of which two are met, **When** I open it, **Then** two have a checkmark and one does not, the one that is next says so, and the heading says "2 of 3 checked".
2. **Given** a task to verify, **When** I open it, **Then** it says that it waits for my try and what to try, and I can answer "It works" or "It does not".
3. **Given** a text names a file, an issue or a commit, **When** I tap the name, **Then** it opens, as everywhere in Lens.
4. **Given** a task waits for another one, **When** I tap that one, **Then** it opens.
5. **Given** a task has a question without an answer, **When** I open it, **Then** the question stands in a box with a yellow edge, with when it was asked, and with who asked if the file says it.

### User Story 4 - Go between a session and its task (Priority: P2)

I read what a session says and want to know what it should do. A tap opens its task. From the task a tap leads to the session.

**Why this priority**: It joins the two things that I would otherwise look for in two places.

**Independent Test**: In the invented world, one session is in the worktree of one task, one is in a folder with three tasks in progress, and one is in a project without tasks. The first has a button to its task, the second one to the board, and the third none.

**Acceptance Scenarios**:

1. **Given** a session in the worktree of a task, **When** I open the session, **Then** there is a button with the id of the task.
2. **Given** I opened that task, **Then** there is a tile with the name of the session, which leads to its pane, or to its page where the terminal cannot show that.
3. **Given** a folder with several tasks in progress, **When** I open a session there, **Then** the button says how many there are and opens the board. Lens does not choose one.

### User Story 5 - Watch it move (Priority: P2)

A board is open while an agent works. When it meets a criterion or finishes the task, I see that without touching anything.

**Independent Test**: Change a file of a task while its board or its page is open. The change is there within a few seconds, and the page stays where it was.

**Acceptance Scenarios**:

1. **Given** the page of a task is open, **When** a criterion is met, **Then** its checkmark appears and the page does not scroll.
2. **Given** a board is open, **When** a task goes to another status, **Then** it leaves this column, and the numbers change.
3. **Given** the list has just moved, **When** my tap lands on what was there before, **Then** nothing happens except a line that says so.

### Edge Cases

- **A file of a task cannot be read**, for example because of a merge conflict: the board and Home name it and say why. The other tasks are there. If another worktree has a copy that can be read, the task is shown from that one.
- **The settings of a project cannot be read:** the card says so, in place of counts.
- **A task has a status that the settings do not name:** the board has one more column at its end, called "Other". It is in no count of a stage.
- **More statuses than fit in one row:** the row of buttons becomes two or more. None is cut.
- **Two different tasks have the same id**, in one folder or in two worktrees: both are shown, each with what its own file says. They are different if both say when they were created and the times differ.
- **The folder of a worktree cannot be read:** the board and Home say so, and show what the others have.
- **The folder of a worktree is gone,** but git still lists it: nothing is said here, because no task is missing. The list of worktrees says it.
- **The project is not in git:** its folder is read alone.
- **An open task is archived or its file is removed:** the page keeps what it showed and says that it is not on the board any more. If its file cannot be read, it says that, with the reason. If a second task gets the same id, the page stays with its own file.
- **A task waits for one that was not found:** it says "waits for A-2 (not read)". Only a task that is done or was moved off the board is no reason to wait.
- **A link leads out of the project:** it is followed, like every other link.
- **The project is not in git, but a repository inside it is:** a session there belongs to the project, and its branch can name a task.
- **A pane of a few rows:** Home has one row for each project. If it has tasks to verify and no room for all counts, those done are left out, and then those to do. There is one more row after the waiting sessions if something of it was not read. That one opens the board, which has the names and reasons. And the board has the columns as one row of names.
- **A card is taller than what is left of the page:** it is cut between two tasks, never inside one. If two cards stand beside each other, both end at the same row, and a task that would be cut there comes with the next rows.
- **A session is in the folder of a workspace:** the boards of its projects are on Home too.

## Requirements

### Functional Requirements

**Finding and reading**

- **FR-001**: Lens MUST find projects from the folders of the sessions and panes that it knows, looking upwards from each one. A folder counts only if the settings of Backlog.md are there. A folder that is just called `backlog` does not.
- **FR-002**: Everything but a change MUST work without the `backlog` command. Lens MUST NOT write a file of a task. Only for a change that the user confirmed it runs an installed `backlog`, and only these commands:
  - `backlog task edit ID --check-ac N`, and `--uncheck-ac`, `--check-dod` or `--uncheck-dod` in its place (FR-020)
  - `backlog task answer -- ID N "TEXT"` (FR-021)
  - `backlog task edit ID --check-ac N "--status=NAME"`, the same without `--check-ac N`, and `backlog task edit ID "--append-notes=TEXT" "--status=NAME"` (FR-022)
- **FR-003**: It MUST read the files in every worktree of a project. If a task is in several, the status that changed last counts, the people that it was given to last, and the text that changed last. A tie goes to the main folder. A task that is completed or archived in the main folder is not on the board.
- **FR-004**: The board MUST say in how many worktrees Lens looked. It MUST NOT look like it knows about branches without one.
- **FR-005**: If a project is a workspace, the projects that it names MUST have cards of their own, as if a session was there. A named folder outside the workspace is left out, and Lens says so.
- **FR-006**: A file or folder that could not be read MUST be named with the reason, on the board and on Home. In a pane of a few rows, Home says how many there are. A link to nothing, and a folder that the settings name and that is not there, count as not read. An empty column MUST only appear when everything was read.
- **FR-007**: Text from the files MUST be cleaned like all text from outside.

**Home**

- **FR-008**: Home MUST have one section, "Tasks", between the sessions and the worktrees. It has a card for each project: its name, how many tasks are to do, in progress, to verify if there are any, and done, and every task in progress with its id, its title, how many criteria are met, and the sessions in its worktree.
  - The numbers are one bar with a part for each, with the words beside it, or below it where there is no room.
  - The tasks stand in groups by whose move it is: waits on you, to verify, in progress, to do, done today. Each group says how many it has, and one with nothing in it is not there. The heading of the section says how many wait on the user, how many are to verify and how many are in progress, and leaves out the last ones where a row has no room for all. The projects with a task that waits on the user come first.
  - A task that waits on the user is only in that group, whether it is in progress, to verify or to do. It has its question, and "answer" where it is opened. It has a line under "Waiting on you" at the top of Home too ([FR-002](../001-first-version/spec.md)).
  - A task to verify (FR-009) has one row: its id, its title, and the first criterion that is not met, which says what to try. Both texts are cut where there is no room, and each has at least half of the room if it needs that. All of these tasks are there. They have no line under "Waiting on you" and are not in its number, unless they have a question. The answers to a try (FR-022) are not here but on the page of the task, which a tap on the row opens: a row is one line high with another task right below it, so two buttons in it could not be hit with a thumb, and it may cut the words of what is to be tried.
  - In progress, those that a session works on come first, then those whose session waits on the user, then the rest. The open pull request of a task stands at the end of its title as a sign and a number, and the sessions in its worktree beside its criteria, each with its sign.
  - The criteria of a task are a bar with one piece for each, beside a sign that fills and the words. The bar stands still until a criterion is met. Then that piece fills, and when all are met the bar ends as FR-056 of the first version says: the gaps close, it turns green, and the words say so. Below it stands the first criterion that is not met, after "next:", on two rows at most.
  - The first three tasks to do and the last three that were done today, by the clock of the user, have one row each, with how many criteria are met or when it was done. If there are more, the group says so: "3 of 84". Their titles are cut where there is no room. Those of the tasks in progress and of those that wait on the user never are.
- **FR-018**: A task with a question that has no answer MUST say "waits on you", or stand under it, with a yellow sign and the question. That is the question of Backlog.md, from `backlog task ask` until `backlog task answer`. Nothing else makes a task say it: Lens does not guess from the words of a title or a criterion.
- **FR-009**: The first status of a project means "to do", the last one "done", and every other one "in progress". One status between the first and the last can mean more: if its name is "to verify", in capitals or not, its tasks are built and wait only for somebody's own try. Lens goes by that name alone, because Backlog.md has no other sign for it. A project without such a status, or without a task in it, looks as if there was no such thing. What was moved off the board is not counted.
- **FR-010**: A tap on a task MUST open it, and a tap on the head of a card its board. The sign of a task is the same on Home, on its board and on its page: yellow if the task has a question, teal if it is in progress, a blue circle if it is to verify, and a green tick if it is done. It turns while a session works on the task, and breathes if the task has a question ([FR-054](../001-first-version/spec.md)). A session that waits on the user does not change it: the session has a sign of its own.

**Board and task**

- **FR-011**: The board MUST show one column at a time, at every width, with a button for each status that has its name and its count. The buttons stay in place while the column scrolls. The order is that of Backlog.md, but in the last column what was done last comes first.
- **FR-012**: The page of a task MUST show its title, id, status, priority, project, milestone, the people it is given to, and the tasks it waits for. Then come the description, the criteria, the definition of done, the plan, the notes, the summary, and any other part under its own heading. A part that is empty is left out, and nothing that somebody wrote is: not a second part with the same heading, and not a line without a box among the criteria.
  - A pane of a few rows has it as one text in that order. FR-019 says how it looks in all others.
- **FR-013**: The page of a task MUST have a way to its board, and every page a way back.
- **FR-019**: From 18 rows on, the page of a task MUST be made of cards and buttons. What can be tapped is a whole card with "›" or a button of full height, and nothing is offered twice: a card leads elsewhere, and a button does something. Names in a text can be tapped as everywhere.
  - Its head is its line on Home: sign, id, whole title, and "waits on you", "waits for your try", its status or "done", with the time since then. Where it waits on the user or for their try, its status and that time stand among the facts. Below stand only the facts that the task has. The head leads to the board.
  - A question without an answer stands in a box with a yellow edge. The box does nothing. The button that answers it is below the page (FR-021).
  - What a task to verify waits for stands in a box with a blue edge, below that of a question (FR-022).
  - Each session in its worktree, its open pull request, and each task that it needs first is a tile. A task that it needs says whether it still holds this one. One that is off the board or was not read leads nowhere and says so.
  - The criteria stand beside the text from 110 columns on, and before it in a narrower pane: a bar as on Home, how many are met, and each one. Those that are met are ticked and quiet, the first other one is bold and says "next", or "try this" if the task is to verify, and the rest is dim. The definition of done is below them. Each one that can be ticked is a card (FR-020).
  - After the text it says when the task was made, when it moved and when its text changed, as far as the file says it.
  - The buttons at the bottom answer its question, if it has one, say what came of a try, if it is to verify, and open the file with the text that is shown.
  - Why the page is old stays in sight while the rest scrolls.
- **FR-014**: While a board or a task is open, a change MUST be there within a few seconds without moving the page. On Home it may take up to about ten seconds.

**Session and task**

- **FR-015**: A task belongs to a worktree if the name of its branch holds the id of the task. It also does if the task is in progress and only the files of this worktree have its newest status. Nothing else counts: Lens does not guess from what a session says.
- **FR-016**: A session in that worktree MUST have a tile that leads to the task, and the task one to each such session. If several tasks in progress belong to the worktree and its branch names none, the button leads to the board.
- **FR-017**: Nothing in this feature types into a session. It changes a task only with the commands that FR-002 names.

**Changing a task**

- **FR-020**: On its page, a criterion of a task and a line of its definition of done MUST be ticked with two taps, and unticked the same way. The first tap marks the card, and its lower edge says what a second one does. Nothing moves between them.
  - Just before, Lens MUST read the file again and compare the words at that place, because Backlog.md is only told a place in the list. If they differ it runs nothing and says "this task changed, look again". Afterwards it reads the file once more. Only what is in the file is shown as done.
  - It counts the places as Backlog.md does. A line that Backlog.md does not count is no card.
  - It runs in the folder that has the text which is shown. If Backlog.md refuses, its own words stand above the bar, cleaned like all text from outside.
  - While Backlog.md works, the card says so, and no card and no button of that kind takes a tap.
  - Lens MUST NOT download Backlog.md. Without an installed one the lines are no cards, and the page says "Backlog.md is not installed, so Lens cannot tick this". It also says why if two tasks have the same id.
  - A pane of a few rows has the lists as text and changes nothing.
- **FR-021**: The question of a task that waits on the user MUST have a green button that opens the field for own words, with all its rules: every key belongs to it, and the words are kept until the file has them. The button that sends names the task, and all words are on the screen before it can be tapped. With several questions, each has its number and a button of its own, and only the first is green.
  - FR-020 holds here too: the question is compared just before, by its number and its words. The words of the user MUST go to Backlog.md as one argument that cannot be an option, and never through a shell.
  - The log MUST NOT hold a word of a task or of an answer.
- **FR-022**: The page of a task to verify (FR-009) MUST say that it waits for the user's try, and take what came of it.
  - The box "YOUR TRY" has the first criterion that is not met, which is what to try, or says that all are met or that the task has none. Below that it says what each of the two answers will do, with the id of the task and the names of the statuses. It does nothing itself. A pane of a few rows says "waits for your try" with that criterion, and changes nothing.
  - The buttons "It works" and "It does not" stand beside each other below the page, where a thumb reaches them, and stay in place. Where the pane has no room for both names they stand below each other. "It works" is green unless the task has a question.
  - "It works" takes two taps, as FR-020 says, and nothing moves between them. It ticks that criterion. If it was the last one, the task gets the last status of the project in the same run, so it is never one without the other. If none is left to tick, it only gets that status. The card of the criterion does the same as the button. A line of the definition of done is left as it is.
  - "It does not" opens the field for own words, with the rules of FR-021. The button that sends names the task and the status that it goes back to: In Progress, or the one before "to verify" if the project has none with that name. The words go to the notes of the task as they are, in the same run as the status. The criterion stays open.
  - Just before, FR-020 holds for the criterion. Where the status is to change, the task must still have the one that the user read. If the file with the text has an older status than another worktree, that counts as the same.
  - It is not offered where Lens cannot change a task. The box says why.

### Key Entities

- **Board**: the tasks of one project, from all its worktrees, with its statuses in order and what could not be read.
- **Task**: id, title, status, criteria, parts of text, and the tasks it waits for.
- **Column**: one status, and whether it means to do, in progress, to verify or done.

## Success Criteria

- **SC-001**: From Home, one tap leads to any task in progress in any known project.
- **SC-002**: For this repository, the board of Lens has the same tasks, titles, statuses and criteria as Backlog.md at the pinned version, but for branches without a worktree. A test compares them for a small project whose list from Backlog.md is saved.
- **SC-003**: Every file that Backlog.md leaves out silently is named by Lens.
- **SC-004**: Every page and button can be used at 46 and at 95 columns, and nothing is cut.
- **SC-005**: With each source made to fail in turn, Lens says which one failed.

## Assumptions

- Projects are of Backlog.md 2. The files of version 1 are nearly the same and are read as far as they go.
- A tick, an answer and what came of a try go through the command, because that keeps the files right. Everything else about a task is changed elsewhere.
- Between the last look at the file and the write of Backlog.md is a moment in which somebody else can move a line. Backlog.md has no option that would close it. Lens looks again after that, and shows what is there.
- The id of a task in the text of a session is not a button in the first cut. Names like "UTF-8" look the same.
- The number of done tasks can fall when somebody moves them off the board. That is how Backlog.md counts too.

## Decided by the maintainer on 2026-12-24

1. **Home has one section, "TASKS",** with a card for each project (FR-008). A card has the counts, a button to the board, and the tasks in progress. A list of tasks and a second section with the boards would make Home longer and name each project twice.
2. **Worktrees only.** A branch without one is not read, and the board says where it looked (FR-003, FR-004). It can be added later without changing a screen.
3. **A workspace only finds projects** (FR-005). It does not group them, because that would be one more level on a phone.

## Decided on 2026-12-25

4. **Lens ticks and answers through an installed Backlog.md** (FR-002, FR-020, FR-021), with two taps and one more look at the file before. It writes no file itself and downloads nothing.
