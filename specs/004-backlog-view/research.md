# Research: The tasks of a project

Tried on 2026-12-24 with Backlog.md 2.0.6, the pinned version and the newest one, in invented projects and in this repository. The projects were thrown away afterwards.

## Files or command

| Tried | Seen |
|---|---|
| `task list --json` | Id, title, status, counts of criteria, and what a task waits for. No description, plan, notes or text of the criteria. These need one `task view ID --json` for each task |
| A title with `Broken: colon` in it, written by hand | The task is missing from the list. Nothing is said, and there is no error |
| A file in the middle of a merge conflict | The same: it is gone from the list, without a word |
| `backlog doctor` on the broken title | "No duplicate IDs ..." and nothing about the file |
| Its own instructions | On the first use of a project of version 1, it converts the files. With its default settings it also looks at branches of the remote |
| Time | The program itself answers in a few hundredths of a second. Speed is no reason against it |

**Decision: read the files.** A missing task must be said (invariant 8), and Lens must not change anything by looking. It also means no new command in the README, and no question about which version is installed.

**What it costs:** Lens has to read the header of the files itself, because a YAML module needs a decision (invariant 9). It reads the part of YAML that is written there. In a field that it uses, anything else is an error and never a guess.

**How well that works:** all 47 tasks of this repository were read with the same ids, titles, statuses and counts of criteria as Backlog.md gives, but for one. Backlog.md said that LENS-45 is in progress, because it is in another worktree. That is what the next part is about.

## What the files look like

- A long title is folded over several lines (`title: >-`). Quotes, colons and lists come in several forms.
- The parts of the text have marks around them (`<!-- SECTION:PLAN:BEGIN -->`), and criteria have `<!-- AC:BEGIN -->`. Between them a line may begin with `## ` and belongs to the text. A task written by hand has no marks, and there the headings count.
- Backlog.md compares statuses without regard to capitals.
- The settings are in `backlog.config.yml`, which can name any folder, in `backlog/config.yml` or in `.backlog/config.yml`. From a folder below, it looks upwards.
- A README beside the tasks is no task.
- `task archive` moves finished work to `completed/`, and other work to `archive/tasks/`.

## Branches and worktrees

| Tried | Seen |
|---|---|
| A new task in another worktree, not committed | It is on the board of the main folder |
| A status changed in another worktree | The board of the main folder has the new status |
| Then the description changed in the main folder | Both changes are shown. Each field has a time of its own (`field_updated_at`) |
| A status changed on a branch without a worktree, committed | It is on the board too |
| The times of the fields removed | The time of the whole task (`updated_date`) counts |
| A task archived in the main folder that another worktree still has | It is gone from the board of the main folder, but not from that of the worktree |

Lens already asks git for the worktrees of each project. So the first two cases cost only reading more files, and no command.

## Workspaces

`backlog workspace add ./api ./web` writes `projects: ["./api", "./web"]` into the settings of the outer project, and nothing into the inner ones. In an inner project, `workspace list` says "No projects configured". So Lens can go from a workspace to its projects, but not back without searching the folders above.

## Changing a task

Tried on 2026-12-25 with version 2.0.6, in projects made for it.

| Tried | Seen |
|---|---|
| `task edit ID --check-ac 2` | The second line is ticked, whatever number stands in its text, and all lines get new numbers. Ticking twice is no error |
| Lines moved in, with `*`, or with more than one space before the box | They are not counted. A second list under the same heading is |
| `--check-ac 9` of three | It refuses, with exit code 1. There is no option for the words that are expected |
| `task answer ID 1 "-x"` | It is taken for an option. After `--` it is a text, also with quotes and several lines |
| `task answer` with the number of a question | The number of its heading counts, not its place. If two have the same one, it does not find the task. An answered question is refused |
| Another worktree or branch has a newer text | It refuses and names the branch. In the worktree with that text it works |
| `BACKLOG_CWD` is set | It counts more than the folder, so Lens takes it out |
| `npx` with no network | It took 70 seconds. An installed one took 0.25 |

## Noticing a change

Go's library cannot tell when a file changes, and a module for that needs a decision. Lens looks at the names, sizes and times of the files again and reads only what is different, as it does for the files of sessions.
