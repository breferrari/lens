# Lens

A touch-first terminal pane for Rex. It shows what your coding agents need from you, and types your answer into the right pane. Principles and invariants: [`.specify/memory/constitution.md`](.specify/memory/constitution.md).

## Where things are

| | |
|---|---|
| `prototype/` | The first version, in Node. The reference for how Lens looks. Where its behaviour breaks the constitution, the constitution wins. Fix it only if asked |
| `main.go`, `internal/` | The Go version, which replaces it |
| `specs/NNN-name/` | What a feature does (`spec.md`) and how it is built (`plan.md`) |
| `backlog/` | Tasks, their order, state and questions, and decisions |

The rebuild lives on the `lets-go` branch. Pull requests target `lets-go`, not `main`. `main` keeps the prototype until the Go version replaces it.

## Every fact has one home

Tasks live only in `backlog/`: no `tasks.md`, no roadmap file, no task status in the README. A change in behaviour edits the spec of that feature in the same pull request. GitHub issues are for reports from outside; each becomes a task that links back.

## How work moves

1. **Shape:** `/speckit-specify`, `/speckit-clarify`, `/speckit-plan`. Brenno approves the spec, then the plan. Stop after the plan.
2. **Split:** `/split-plan` turns the plan into tasks.
3. **Build:** `/next-task` takes one task to a pull request.
4. **Merge:** Brenno merges. Never merge without his yes for that pull request.

A small fix skips step 1. Scope and releases are Brenno's: offer ideas, don't schedule them.

## Commands

```sh
go test ./...                          # tests
go vet ./... && gofmt -l .             # both must print nothing
go build -o lens .                     # build
go run ./internal/world/invent prototype/lens   # run a command in the invented world
node .claude/scripts/guard.test.mjs    # the publishing guard
tools/backlog task list --ready --plain      # what can be taken now
```

Use `tools/backlog` to change tasks, not an editor. It runs a pinned Backlog.md through `npx`. Spec Kit needs no install either: its skills and scripts are in the repository. `tools/backlog instructions` explains it.

## Rules

- **Test first.** Watch it fail for the right reason before writing the code.
- **Never answer or merge in a live session to test.** Use the invented world: made-up projects, sessions, Rex and `gh` that behave like the real ones and touch nothing real. `internal/world` builds it. Its question screens are placeholders, so no test of reading a question may rest on them.
- **To learn how the real Claude Code behaves, use a throwaway session**, with Brenno's yes, because it uses his quota. Start it in an empty folder outside any repository, in its own Rex session, and ask it only for harmless commands. Send keys only to a pane you created, and close only what you started. Check a capture for account names, paths and other private text before it becomes test data.
- **This repository is public.** No local paths, no private project names, no real screenshots. Pictures come from the invented world. Say why the design is what it is, not why the project is worth building.
- No AI attribution and no agent session links, anywhere. `.claude/scripts/guard.mjs` checks commits, pushes and GitHub posts. Private words go in `.private-words`, which git ignores; one list in any worktree serves them all. If the guard says it could not check something, check it yourself before going on.
- CI runs on macOS only. Support for other systems is not decided.
- Titles are imperative: "Add", "Fix". Assign pull requests to `@me`.
