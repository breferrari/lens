# Implementation Plan: The tasks of a project

**Branch**: `shape-backlog-view` | **Date**: 2026-12-24 | **Spec**: [spec.md](./spec.md)

**Status**: Approved by the maintainer on 2026-12-24

## Summary

One new part, `internal/backlog`, reads the files of one folder and knows nothing of the rest. The core joins the folders of a project into one board and says which task belongs to which worktree. The screens get one section on Home and two pages, made of the cards and buttons that are there already. No module is added. Reading runs no command. A tick or an answer runs Backlog.md.

## The parts

| Part | What it does |
|---|---|
| `internal/backlog` | Settings, tasks and what could not be read, from one folder. Its `Command` makes a change with an installed Backlog.md. Imports `core`, for cleaning text |
| `internal/core` | `Board` and `Task` as the screens need them, joining the copies of a task (FR-003), and which task belongs to a worktree (FR-015). Pure, so it is tested without files |
| `internal/app` | When to look, where the user is, and which column is open |
| `internal/screen` | The section on Home, the board, the page of a task, and one more tile on the page of a session |
| `main.go` | Connects the reader |

`core` imports nothing of Lens, so the types of the screens are there and `internal/backlog` fills them. Its own first types move there when it is connected.

## How it looks again

- The folders come from the worktrees that git already names for each repository. A folder that is in no repository is looked at alone.
- While a board or a task is open, its project is looked at every 2 seconds. On Home every project is, every 10 seconds. On other pages nothing is looked at.
- A look asks for the name, size and time of each file and reads those that changed. It runs beside the loop with a time limit, like every source, and keeps its last value when it fails.
- Each project is a source of its own, so one that hangs holds up nobody.

## Joining the copies

Files with one id are copies of one task, but not two in the same folder, and not two that were created at different times. The same file name counts first, because a file gets another name with its title.

For each task: the status comes from the copy where the status changed last, the people it is given to from the copy where those changed last, and everything else from the copy whose text changed last. A copy without a time for its people has that of its status. One without a time for its status has the time when it was created, if it has other times of that kind. Otherwise the time of the whole task counts. This is what Backlog.md was seen to do. The main folder wins a tie, and what it has archived is left out.

## Which task belongs to a worktree

1. The branch holds the id as a whole word, in any capitals: `web-12-keep-the-basket` and `web-12_basket` belong to WEB-12, but not to WEB-1.
2. Otherwise: the task is in progress, and this worktree alone has its newest status. After a merge every worktree has it, and then this rule says nothing.

A session is in a worktree by its folder, as for pull requests.

## On the screen

The maintainer chose these from pictures at 46 and 95 columns, made with the drawing code of Lens. Home has one section with a card for each project.

- **Home, "TASKS":** a card for each project. Its head is the name with "board ›" and the counts, and a tap there opens the board. Below it the tasks stand in groups by whose move it is, with an empty row before each group and between the tasks that have more than one row. Nothing in the card is a button of its own: all rows of a task open that task. In a wide pane there are two cards in a row, and the shorter one is filled up at its end. In two cards side by side a page can end inside one task and not the other, so paging begins again with what was cut.
- **The board:** a row of buttons like those below a session, three rows high, with the open one in cyan. Below are cards, two in a row from 90 columns on. A title is never cut there. What does not fit beside "open ›" has a row of its own.
- **A task:** cards and a button, as FR-019 says, made of the tiles and buttons of the pages of a session and a pull request. `core.Brief` has its text in the pieces of the page, so the lists can stand beside the rest. All criteria leave room for the word "next", and the page remembers how many rows stand above the text, so that a change does not move what the user reads. A pane of a few rows has one text, with "Board" and the sessions as buttons below it.
- **A session:** one more button after "Go to pane", with the id of the task. If the row is too narrow, the buttons go below each other, as they do today.

- **A change:** `core.Edit` has what the user read: the task, its file, the place and the words. The screen puts it into the two taps, the app keeps the marked one, and `backlog.Command` compares it with the file before and after. The lower edge of a card has room for what a second tap does, so nothing moves. What came of a try (FR-022) is such a change too. It has the status that the user read, since when, and the new one. Backlog.md makes both changes in one run.

New in `core.Ref` are a board and a task. Both name the project and the task, not a file, so a page stays the same when the file gets another name. A paragraph can name what it opens, for the tasks that a task waits for.

## Constitution Check

| Rule | How the plan meets it |
|---|---|
| Touch first | Every status, task, board and session is a button. Back and Home are there as always |
| Joined up | The task, its session and its worktree in one place |
| Calm | A mark turns only while a session works. A change does not scroll the page |
| Never guesses | Two rules for whose task it is, and none that reads what a session says |
| Phone width | One column at a time, at 46 columns |
| 5 outside text | Cleaned where it enters. The reader leaves out pipes and devices |
| 8 failed sources | Files, folders and settings that cannot be read are named with the reason |
| 9 modules | None. The reader has its own small part of YAML |
| 12 a tap after a move | The same rule as on every page |
| 13 what types | Nothing here does. A change of a task takes two taps as well |

## Tests

- **The reader** on files that Backlog.md wrote, and on every trap in [research.md](./research.md). A fuzz test, because the files come from outside.
- **Joining** as a table: each case of the research, a tie, an archived task, and a broken copy beside a good one.
- **Whose task it is** as a table, with ids that begin alike.
- **The invented world** gets two projects with tasks, one of them with two worktrees, and one project without. On these: each source that fails, a change while a page is open, a tap just after it, and the way from a session to its task and back.
- **A change** in the invented world, whose `backlog` behaves like the real one: ticked, unticked, answered, refused, not installed, changed in between, and one that hangs. No test touches the tasks of this repository.
- **Every page** at 40 to 104 columns and in a short pane: no button is cut or covered.
- **Home without Backlog.md** is the same as before, cell by cell.

## Order of work

Each step leaves Lens working.

1. The reader, connected to nothing.
2. The board in `core`, with joining and whose task it is.
3. The section on Home, with looking again and what failed.
4. The board and the page of a task.
5. The buttons between a session and its task.
6. Workspaces.
7. The documents: the README, `docs/using-lens.md`, the order of Home in the spec of the first version, and the table of parts in its plan.

## Risks

- **Backlog.md changes its files.** What Lens does not know is shown under its own heading, or named as not read. The test files come from the pinned version, so a new version means writing them again.
- **The clocks of two computers differ.** The status with the later time wins, also if it is not the later one. Backlog.md has the same limit.
