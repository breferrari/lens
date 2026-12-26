# Lens

A touch-first terminal pane for Rex. It shows what your coding agents need from you, and types your answer into the right pane. Principles and invariants: [`.specify/memory/constitution.md`](.specify/memory/constitution.md).

## Where things are

| | |
|---|---|
| `prototype/` | The first version, in Node. The reference for how Lens looks. Where its behaviour breaks the constitution, the constitution wins. Fix it only if asked |
| `main.go`, `internal/` | Lens, in Go |
| `specs/NNN-name/` | What a feature does (`spec.md`) and how it is built (`plan.md`) |
| `backlog/` | Tasks, their order, state and questions, and decisions |

Pull requests target `main`.

## Who decides

- **The maintainer** is [@breferrari](https://github.com/breferrari). They decide scope, releases and the constitution, approve specs and plans, and merge. Offer ideas, don't schedule them.
- **You** are whoever is contributing, or the agent working for them. An agent asks the person it works for before it starts a task, spends their quota, or publishes in their name. Only the maintainer's own yes counts as the maintainer's.

## Every fact has one home

Tasks live only in `backlog/`: no `tasks.md`, no roadmap file, no task status in the README. A change in behaviour edits the spec of that feature in the same pull request. GitHub issues are for reports from outside; each becomes a task that links back.

**No work without a task.** What somebody asks for becomes a task in `backlog/` before it is started, with acceptance criteria, and nobody has to ask for the task. It is In Progress while it is worked on, and Done when it is merged. The one exception is a small fix of a bug that was just reported: its pull request is the record. The board is where people see what is going on, so work without a task cannot be seen.

## How work moves

1. **Shape:** `/speckit-specify`, `/speckit-clarify`, `/speckit-plan`. The maintainer approves the spec, then the plan. Stop after the plan.
2. **Split:** `/split-plan` turns the plan into tasks. Then `/check-spec` reports what does not fit, before the first one is taken.
3. **Build:** `/next-task` takes one task to a pull request.
4. **Merge:** the maintainer merges. An agent never merges without their yes for that pull request.
5. **Clean up:** once it is merged, `tools/clean-up` removes the task's worktree and local branch. `--dry-run` only shows. What it leaves for you to decide, never force.
6. **Look back:** when a feature's tasks are all done, `/find-gaps` compares the code with the spec. What is missing becomes new tasks after the maintainer's yes.

A small fix skips step 1. For anything larger, open an issue before you build it.

**Without write access,** work from a fork. Open a draft pull request when you take a task, so others see it is taken.

## Commands

```sh
tools/check                            # everything CI checks: format, linters, tests, build, guard
go test ./internal/world -run Name     # one test
go run ./internal/world/invent prototype/lens   # run a command in the invented world
go run ./internal/world/reference/save -check   # does the prototype still draw its saved screens? without -check, save them again
tools/test-rex                         # after a change to a .lua file: test it on the real Rex
tools/backlog task list --ready --plain      # what can be taken now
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
