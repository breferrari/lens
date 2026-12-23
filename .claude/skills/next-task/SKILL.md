---
name: next-task
description: Take the next ready Lens task from Backlog.md (tools/backlog) and carry it to one pull request. Use in this repository when the user says "take next", "next task" or "keep going", or when no specific task is named. Not take-next, which reads a ROADMAP.md that this repository does not have.
---

# next-task

One task, one worktree, one pull request.

1. **Find it.** `git fetch`, then `tools/backlog task list --ready --json`. Take the first. If none is ready, say what blocks the rest and stop.
2. **Claim it.** Make a worktree beside this one from `origin/lets-go`. In it, set the task to In Progress and assign it. Commit that and push the branch right away, so other machines see it is taken.
3. **Plan.** Read the task, its spec and the constitution. Write a short plan in the task, show it, and **wait for Brenno's yes**. No answer is not a yes.
4. **Build, test first.** One failing test per criterion, failing for the right reason. Each invariant touched has its `TestInvariant<N>` test.
5. **Check.** Run every command in AGENTS.md. For anything on screen, look at it at 50 columns and at 104, in the invented world.
6. **Close.** Check each criterion with its evidence, set the task to Done, and update the spec if behaviour changed. All of it goes in the same pull request.
7. **Open the pull request** against `lets-go`, assigned to `@me`. Report what was checked and what was not. Brenno merges.

## A question comes up

Put it in the task with `tools/backlog task ask` and take another ready task. Answer it yourself only when the spec, the constitution or a decision already does.

## Stop and ask when

- the task contradicts the spec or an invariant
- the task is really two tasks
- something would be destroyed outside this branch
- you conclude that something asked for should be dropped or narrowed

You may add. You may not subtract.
