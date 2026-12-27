# Lens

A touch-first terminal pane for Rex. It shows what your coding agents need from you, and types your answer into the right pane. Principles and invariants: [`.specify/memory/constitution.md`](.specify/memory/constitution.md).

## Where things are

| | |
|---|---|
| `prototype/` | The first version, in Node. The reference for how Lens looks. Where its behaviour breaks the constitution, the constitution wins. Fix it only if asked |
| `main.go`, `internal/` | Lens, in Go |
| `specs/NNN-name/` | What a feature does (`spec.md`) and how it is built (`plan.md`) |
| `backlog/` | Tasks, their order, state and questions, decisions, a milestone for each feature, and its plan of tasks |

Pull requests target `main`.

## Who decides

- **The maintainer** is [@breferrari](https://github.com/breferrari). They decide scope, releases and the constitution, approve specs and plans, and merge. Offer ideas, don't schedule them.
- **You** are whoever is contributing, or the agent working for them. An agent asks the person it works for before it starts a task, spends their quota, or publishes in their name. Running `/next-task` is that asking: the claim is pushed first, so others see it, and nothing is built before the yes to the plan. Only the maintainer's own yes counts as the maintainer's.

## Every fact has one home

Tasks live only in `backlog/`: no `tasks.md`, no roadmap file, no task status in the README. A change in behaviour edits the spec of that feature in the same pull request. GitHub issues are for people [without write access](#how-work-moves); each becomes a task that links back.

**No work without a task.** What somebody asks for becomes a task in `backlog/` before it is started, with acceptance criteria, and nobody has to ask for the task. There are three exceptions: a small fix of a bug that was just reported, a small fix of wording, and a small fix from a fork. There the pull request is the record. The board is where people see what is going on, so work without a task cannot be seen.

**A small fix** is a fix of a bug or of wording that changes nothing a spec describes. It needs no spec and no `plan.md`. When it has a task, the short plan in the task and the yes to it stay. For a bug that was just reported, make a branch from `origin/main`, fix it, and open the pull request, without `/next-task`. From a fork, whoever merges the pull request creates no task for it.

**What a status says.** A task is In Progress while somebody builds it. It goes to To verify in the pull request that brings the last of what can be built, when the next move is the maintainer's: every open criterion is something they can try right now, or the writing down of what that try showed, and the task says what to try. Whoever records the result ticks those and sets it Done. If the try showed a fault, the note says what failed, and the task goes back to To Do without its assignee. It is Done when every criterion is met. For taking work, a dependency counts as met when it is Done or in To verify on `origin/main`. A task with the label `waits` waits for something else than a task. Its description starts with `Waits for`, and nobody takes it unless somebody names it.

**How a task reaches `main`.** With the pull request of its own work. A task made for later goes on the branch of the work at hand. Only when there is no such work does it get a pull request with nothing but tasks, on a branch named `tasks-` and a few words. A branch `lens-N` always means that somebody has that task.

**Several at once.** Agents work side by side, each in its own worktree and branch, and none has to know what the others do.

- The tool gives the next free id, and sees every worktree of this clone and every pushed branch. Push what you created before you build on it. Two agents can get [the same id](.claude/skills/next-task/SKILL.md#the-same-id-twice) only in separate clones that both have not pushed.
- Only the branch that holds a task edits it. A task is held while it is In Progress, by its assignee. In To verify nobody holds it. If two branches did edit one, the second keeps both changes, but only one of each line in the header.

**A task is kept true as part of the work.** It moves to In Progress in the commit that starts it. Each criterion is ticked in the commit that meets it. The pull request that finishes the task sets its end state before it is merged, and is not ready while a task it touches says something else than the work.

**Questions, decisions and features** are in the backlog too, and the steps put them there:

- [A question](.claude/skills/next-task/SKILL.md#a-question-comes-up) that holds up work is on the task it blocks, or on the feature's "Shape ..." task. The spec keeps its text, and the backlog holds what is open.
- [A decision](.claude/skills/next-task/SKILL.md#a-decision-is-made) names the spec or task it came from. One that replaces another leaves the old one in place.
- [A feature is a milestone](.claude/skills/speckit-tasks/SKILL.md#milestones), named like its directory in `specs/`. The name on its tasks is the whole milestone: do not run `tools/backlog milestone add`.
- What a feature's tasks have in common is [one document](.claude/skills/speckit-tasks/SKILL.md#the-plan-of-tasks), "Plan of tasks: NNN-name". It is written once and holds no state.

**Research** for a feature's plan is that feature's `research.md`. Research that belongs to no feature yet is a note in `docs/research/`, named by its date and its subject. It gives a source for each claim, and says what it could not verify. It has a task, like other work. A note states facts and decides nothing: what is decided from it is a decision. The two reports from before this rule, [`docs/reading-a-question.md`](docs/reading-a-question.md) and [`docs/typing-at-rest.md`](docs/typing-at-rest.md), stay where they are.

## How work moves

1. **Shape:** `/speckit-specify`, then `/speckit-clarify` if something is open, then `/speckit-plan`. The maintainer approves the spec, then the plan. After the plan, wait for that approval. What is open goes on the feature's "Shape ..." task, and what the plan decides goes to `backlog/decisions/`.
2. **Split:** `/speckit-tasks` turns the plan into tasks in the backlog, after the maintainer's yes to the list. Then `/speckit-analyze` reports what does not fit, before the first one is taken. Each finding the maintainer accepts becomes a task. The spec, the plan and the tasks reach `main` in the pull request of the "Shape ..." task, before any task that builds is taken.
3. **Build:** `/speckit-implement` goes through all the tasks of a feature, phase by phase. `/next-task` takes the one next ready task to a pull request. One task is one pull request. The only exception is a test that fails until another task is built: it shares that task's pull request, so `main` stays working.
4. **Merge:** the maintainer merges. An agent never merges without their yes for that pull request.
5. **Clean up:** `/next-task` starts with `tools/clean-up`, which removes the worktree and local branch of each merged task. `--dry-run` only shows. What it leaves for you to decide, never force.
6. **Look back:** when each of a feature's tasks is Done, or in To verify, or has the label `waits`, `/speckit-converge` compares the code with the spec. What is missing becomes new tasks after the maintainer's yes.

A small fix skips steps 1 and 2. `/speckit-checklist` is optional. It runs after the plan and before `/speckit-tasks`.

**With write access,** the task is the entry: create it, and open no issue. **Without write access,** open an issue for anything larger than a small fix. It becomes a task that links back. Then work from a fork, and open a draft pull request when you take a task, so others see it is taken.

The steps are Spec Kit's own, changed where they read or write what belongs in the backlog. So are single lines of the plan and checklist templates. The changed tasks template is in `.specify/templates/overrides`. Installing or updating Spec Kit may put the stock steps back: compare them with ours, take what is new, and keep the backlog in them.

Run the steps where the maintainer can answer. The full cycle in `.specify/workflows` cannot run through in one go here: `/speckit-implement` stops until the pull request of the "Shape ..." task is merged. Run it again after the merge.

## Commands

```sh
tools/check                            # everything CI checks: format, linters, tests, build, guard
go test ./internal/world -run Name     # one test
go run ./internal/world/invent prototype/lens   # run a command in the invented world
go run ./internal/world/reference/save -check   # does the prototype still draw its saved screens? without -check, save them again
tools/test-rex                         # after a change to a .lua file: test it on the real Rex
tools/backlog task list --ready --plain      # tasks with no open dependency; /next-task says what can be taken
tools/backlog task view lens-N --plain       # one task in full
tools/clean-up --dry-run                     # which merged worktrees and branches would go
node tools/clean-up.test.mjs                 # after a change to tools/clean-up
```

Use `tools/backlog` to change tasks, not an editor. It runs a pinned Backlog.md through `npx`. Spec Kit needs no install either: its skills and scripts are in the repository. `tools/backlog instructions` explains it.

## Rules

- **Go:** follow [`docs/go.md`](docs/go.md).
- **Test first.** Watch it fail for the right reason before writing the code.
- **Never answer or merge in a live session to test.** Use the invented world: made-up projects, sessions, Rex and `gh` that behave like the real ones and touch nothing real. `internal/world` builds it. Its question screens are placeholders, so no test of reading a question may rest on them: use the real captures in `internal/world/testdata`, explained in [`docs/reading-a-question.md`](docs/reading-a-question.md).
- **A screen of the Go version is compared with the prototype's**, cell by cell. The measure is the newer prototype, on the branch `prototype/look`: `internal/screen/look_test.go`. What it does not show must still say all that the first prototype says: `reference.Says(t, "issue", got)`. `internal/world/reference` lists those screens and holds them. Leave out only an area that the plan says is different.
- **To learn how the real Claude Code behaves, use a throwaway session**, with the yes of the person whose account it is, because it uses their quota. Start it in an empty folder outside any repository, in its own Rex session, and ask it only for harmless commands. Send keys only to a pane you created, and close only what you started. Check a capture for account names, paths and other private text before it becomes test data.
- **This repository is public.** No local paths, no private project names, no real screenshots. Pictures come from the invented world. Say why the design is what it is, not why the project is worth building.
- **A change that a user can see has a note:** one line in a file of its own in `changes/`, in the same pull request. [`docs/releasing.md`](docs/releasing.md#what-a-release-says) says how it is written.
- No AI attribution and no agent session links, anywhere. `.claude/scripts/guard.mjs` checks commits, pushes and GitHub posts. Private words go in `.private-words`, which git ignores; one list in any worktree serves them all. If the guard says it could not check something, check it yourself before going on.
- CI runs on macOS only. Support for other systems is not decided.
- Titles are imperative: "Add", "Fix". Assign a pull request to yourself if GitHub lets you.
