---
name: next-task
description: Take the next ready Lens task from Backlog.md (tools/backlog) and carry it to one pull request. Use in this repository when the user says "take next", "next task" or "keep going", or when no specific task is named. To build a whole feature phase by phase, use speckit-implement. Not take-next, which reads a ROADMAP.md that this repository does not have.
---

# next-task

One task, one worktree, one pull request.

**This or `/speckit-implement`?** Use this for the one next ready task, of any feature or of none, such as a fix or a "Shape ..." task. It plans the task and waits for a yes. Use `/speckit-implement` to go through all the tasks of one feature, phase by phase, with its checklist gate. Both keep the tasks true in the same way, so one can go on where the other stopped.

1. **Clean up** what an earlier session left: `tools/clean-up`. It removes the worktree and local branch of each merged pull request. Pass on every line that says `you decide`, and go on.
2. **Find it.** This lists what can be taken now. Take the first, and view only that one, with `tools/backlog task view lens-N --plain`. If nothing is listed, say what blocks the rest and stop.

   ```sh
   git fetch -q; tools/backlog task list --json | node -e '
   const on={};for(const l of require("child_process").execFileSync("git",["grep","-E","^(id|status): ","origin/main","--","backlog/tasks","backlog/completed"],{encoding:"utf8"}).split("\n")){const m=l.match(/^(.*\.md)"?:(id|status): (.*)$/);if(m)(on[m[1]]??={})[m[2]]??=m[3]}
   const at=Object.fromEntries(Object.values(on).map(t=>[t.id,t.status])),late=t=>!t.labels.some(l=>/^(finding|convergence)$/.test(l));
   JSON.parse(require("fs").readFileSync(0)).tasks.filter(t=>t.status==="To Do"&&at[t.id]==="To Do"&&!t.openQuestionCount&&!t.labels.includes("waits")&&t.dependencies.every(d=>/^(Done|To verify)$/.test(at[d]))).sort((a,b)=>late(a)-late(b)).forEach(t=>console.log(t.id,t.title,t.labels.join(",")))'
   ```

   - **What `origin/main` says counts,** for the task and for what it waits for. A task or a dependency that is finished only on another branch is not there yet. A dependency in To verify counts as met: its code is built, and only the maintainer's try is left. `--ready` does neither.
   - **Findings come first:** tasks with the label `finding` or `convergence`.
   - **Left out** are tasks that somebody has claimed, on any branch, those with an open question, and those with the label `waits`. That label is for a task that waits for something nobody has yet, such as a release of another tool; its description says what. When it is there, take the label off with `tools/backlog task edit lens-N --remove-label waits`. If the task you view turns out to wait for such a thing, give it the label with `--add-label waits`, in the pull request of the task you take instead.
   - **`shared-pr`** marks a test task and the task that makes it pass. Take both, in one worktree and one pull request, which has the name of the first. The view of the test task shows the other one under "Dependents".
3. **Claim it.** Make a worktree beside this one from `origin/main`, on a branch named `lens-N` and nothing more. In it, set the task to In Progress and assign it. Commit that and push the branch right away, so others see it is taken. If the branch exists already, the edit says that the task is assigned to somebody else, or the push is rejected, another agent was first: remove your worktree and branch, never force, and take the next one. From a fork, open a draft pull request too.
4. **Plan.** Read the task, its spec and the constitution. A "Shape ..." task ends in tasks, not in code: go through `/speckit-specify`, `/speckit-clarify`, `/speckit-plan` and `/speckit-tasks`, then to step 8. [The Shape task](#the-shape-task) says who closes it. For any other, write a short plan in the task, show it, and **wait for a yes from the person you work for**. No answer is not a yes. If the plan chooses between alternatives, the yes makes it a decision: see below.
5. **Build, test first.** One failing test per criterion, failing for the right reason. Each invariant touched has its `TestInvariant<N>` test.
6. **Check.** Run `tools/check`, and read the change against `docs/go.md`. For anything on screen, look at it at 50 columns and at 104, in the invented world.
7. **Close.** Check each criterion with its evidence, set the task to Done, or to To verify if every open criterion needs the maintainer, and update the spec if behaviour changed. All of it goes in the same pull request.
8. **Open the pull request** against `main`, assigned to `@me` if you have write access. Report what was checked and what was not. The maintainer merges.
9. **Clean up once it is merged.** From another worktree with the current `main`, run `tools/clean-up`. If it says `you decide`, ask the person you work for: never force it. GitHub deletes the remote branch. On a fork, delete your own.

## A task for later

A task you make for later, such as a finding or a part that turned out to be its own, travels with the work at hand: commit it in the pull request of the task you are building, or of the "Shape ..." task. Others can take it once that is merged. A pull request that holds only task files is the last resort, for when there is no such work. Never name its branch after a task, because `lens-N` means that somebody builds that task.

## The Shape task

A feature has one task called "Shape ...", from its spec until its tasks exist. `/speckit-specify` looks for it, and creates it if there is none, in the feature's [milestone](../speckit-tasks/SKILL.md#rules-of-this-repository), which is only the name given with `-m`:

```sh
tools/backlog task create "Shape ..." -s "In Progress" -d "Why the feature is wanted" \
  --ac "The maintainer approved the spec" --ac "The maintainer approved the plan" \
  --ac "The plan is split into tasks" --ref specs/NNN-name/spec.md -m "Name"
```

One that was made earlier may have other criteria. Add those of the three that it lacks, with `tools/backlog task edit lens-N --ac "..."`.

Its branch is named `lens-N` like that of any task. If the task was created in this worktree, rename the branch with `git branch -m lens-N`.

`/speckit-plan` ticks the first criterion, and `/speckit-tasks` the second, then the third when the tasks exist. `/speckit-tasks` then sets the task to Done, and nothing else does.

The spec, the plan, the decisions, the tasks and the build document reach `main` together, in the pull request of the Shape task. No task that builds is taken before that is merged.

## A question comes up

Put it in the task with `tools/backlog task ask lens-N "the question, with its options"` and take another ready task. When it is answered, record that with `tools/backlog task answer lens-N <number> "the answer"`, and update the spec if it says what the spec left open. Answer it yourself only when the spec, the constitution or a decision already does. A check that only the maintainer can do, such as a try on their phone or on real hardware, is a criterion and never a `task ask`. When it is all that is left, the task goes to To verify. `task ask` is for a question that holds up the work. `tools/backlog task list --needs-feedback --plain` shows what is open.

A question about a spec goes on the task that it blocks. If the feature has no other task yet, that is its "Shape ..." task.

## A decision is made

A ruling the maintainer gives in answer to a question, and a choice between alternatives that got a yes, are recorded in `backlog/decisions/`. Look first in `tools/backlog decision list --plain`, so that none is there twice. The title says what to do, as in "Sign releases on GitHub with one of two keys", and the context names the spec or task it came from:

```sh
tools/backlog decision create "Title" -s accepted \
  --context "What made it necessary. From LENS-N" --decision "What holds from now on" \
  --consequences "What follows, also what it costs" --alternatives "What else there was, and why not"
tools/backlog task edit lens-N --add-decision decision-N
```

Without the yes it is not accepted: leave out `-s accepted`, and it is proposed. `tools/backlog decision accept decision-N` or `tools/backlog decision reject decision-N` settles it later. A decision that replaces another is made with `tools/backlog decision supersede decision-N "Title"` and the same options, or with `--with decision-M` if the new one exists. The text of the old one stays. The status changes only through these commands, never by hand.

## Stop and ask when

- the task contradicts the spec or an invariant
- the task is really two tasks
- something would be destroyed outside this branch
- you conclude that something asked for should be dropped or narrowed

You may add. You may not subtract.
