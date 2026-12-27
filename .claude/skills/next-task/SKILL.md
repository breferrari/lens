---
name: next-task
description: Take the next ready Lens task from Backlog.md (tools/backlog) and carry it to one pull request. Use in this repository when the user says "take next", "next task" or "keep going", or when no specific task is named. Also use it to go on with a task by its id, to record what a try of a task to verify showed, or to start work that has no task yet, with a title. To build a whole feature phase by phase, use speckit-implement. Not take-next, which reads a ROADMAP.md that this repository does not have.
argument-hint: "A task id, or a title for work that has no task yet. Empty takes the next one"
---

# next-task

One task, one worktree, one pull request. The only exception is a test that fails until another task is built: it shares that task's pull request, so `main` stays working. Both have the label `shared-pr`, and the other task depends on the test. Claim both together, on the branch of the test. The view of the test shows the other one under "Dependents".

**This or `/speckit-implement`?** Use this for the one next ready task, of any feature or of none, such as a fix or a "Shape ..." task. It plans the task and waits for a yes. Use `/speckit-implement` to go through all the tasks of one feature, phase by phase, with its checklist gate. Both keep the tasks true in the same way, so one can go on where the other stopped.

1. **Clean up** what is merged, once: `tools/clean-up`. It removes the worktree and local branch of each merged pull request. Pass on every line that says `you decide`, never force, and go on.
2. **Find it.** Start with `git fetch --prune`.
   - **With an id,** take that task, also when it has the label `waits`: whoever names it knows. One with `shared-pr` is taken with its pair.
     - It is in To verify on `origin/main`: it is not built again and not claimed. [Record the try](#the-result-of-a-try).
     - Its branch `lens-N` exists, here or on the remote: go on with it, and skip the claim. If the task is Done on `origin/main`, there is nothing to go on with: say so, and push nothing. Else work in its worktree, or make one with `git worktree add <folder> lens-N`. Bring the branch up to date with `git merge --ff-only origin/lens-N`, if it is on the remote. If that is refused, both sides have work: `git merge origin/lens-N`. The task says where it stopped. An open question or a missing approval comes first. No plan means step 4, an open criterion step 5, and with every criterion ticked it is step 6.
     - Else claim it in step 3.
   - **With a title,** look first whether there is a task for it: `tools/backlog search "<words>" --type task --plain`. If there is, go on as with its id. If that task is In Progress and not yours, it is somebody's work: say so and stop. If there is none, the work is new: step 3 says how to begin.
   - **With neither,** list what can be taken, first things first, and take the first:

     ```sh
     node -e '
     const run = c => require("child_process").execSync(c, { encoding: "utf8" })
     const tasks = JSON.parse(run("tools/backlog task list --json")).tasks
     const main = {}; let task = {}
     for (const line of run("git grep -hE \"^((id|status|updated_date|labels): |  - waits$)\" origin/main -- backlog").replace(/[\x27"]/g, "").split("\n")) {
       const [key, value] = line.split(": "); if (key === "id") task = main[value] = {}; else if (/\bwaits\b/.test(line)) task.waits = true; else task[key] ??= value
     }
     const phase = t => +(t.labels.find(l => /^phase-\d+$/.test(l)) ?? "phase-0").slice(6)
     const rank = t => phase(t) || (t.labels.includes("finding") ? -1 : 0)
     const found = tasks.filter(t => t.status === "To Do" && main[t.id] && main[t.id].updated_date == t.updatedAt && !t.needsFeedback && !t.labels.includes("waits") && !main[t.id].waits && t.dependencies.every(d => ["Done", "To verify"].includes(main[d]?.status)))
     const feature = t => t.milestone ?? t.id, order = [...new Set(found.map(feature))]
     found.sort((a, b) => order.indexOf(feature(a)) - order.indexOf(feature(b)) || rank(a) - rank(b))
     for (const t of found) console.log(t.id, t.title, t.labels.join(" "))'
     ```

     It has each To Do task on `origin/main` whose dependencies are all Done or in To verify there, without those that have an open question or the label `waits`. A task that another branch changed is left out until that branch is merged. A dependency that is finished only on another branch does not count, because your worktree does not have it yet. Within a feature, findings come first, then the phases. If nothing is listed, say what blocks the rest and stop.
3. **Claim it.** Make a worktree beside this one, on a branch named after the task and nothing more: `git worktree add -b lens-N <folder> origin/main`. In it, set the task to In Progress and assign it to your login: `tools/backlog task edit lens-N -s "In Progress" -a @<login>`. Write the login itself: `@me` is saved as it is, and tells others nothing. Commit that and push the branch right away. From a fork, open a draft pull request too.
   - **Somebody was first** if the branch exists, the tool says that the task is assigned, or the push is rejected. Remove what you made, never force, and take the next one from the list. If `tools/clean-up` named that branch with `you decide`, an old branch is the reason instead: pass that on to the person you work for.
   - **The edit is refused because another branch has different text:** wait until the branch that the tool names is merged. Then merge `origin/main` into yours.
   - **Work without a task:** `git worktree add --detach <folder> origin/main`, create the task there with its criteria, `git switch -c lens-N` with the id it got, and claim it. If the push is rejected, only the id was taken: remove what you made and go back to step 2, which searches first. If the work is still new, the tool gives it a free id.
4. **Plan.** Read the task, its spec and the constitution.
   - A "Shape ..." task ends in tasks, not in code: go through `/speckit-specify`, `/speckit-clarify` if something is open, and `/speckit-plan`. Wait for the maintainer's approval of the spec before the plan, and of the plan before `/speckit-tasks`. That step makes the tasks and sets the "Shape ..." task to Done, all in this one pull request. Go on with step 8. [The Shape task](#the-shape-task) says the rest.
   - For any other, write a short plan in the task, show it, and **wait for a yes from the person you work for**. No answer is not a yes. A small fix needs no spec and no plan.md, but this short plan and the yes stay.
5. **Build, test first.** One failing test per criterion, failing for the right reason. Each invariant touched has its `TestInvariant<N>` test. Tick each criterion in the commit that meets it. Every commit that changes code passes `tools/check`.
6. **Check.** Run `tools/check`, and read the change against `docs/go.md`. For anything on screen, look at it at 50 columns and at 104, in the invented world.
7. **Close.** Give each criterion its evidence, and set the task to its end state, as [What a status says](#what-a-status-says) has it. Update the spec if behaviour changed, and any document the change made stale. All of it goes in the same pull request.
8. **Open the pull request** against `main`, assigned to `@me` if you have write access. Report what was checked and what was not. The maintainer merges. GitHub deletes the remote branch at the merge, because the repository is set to, so delete none by hand. If it is still there after a merge, that setting is off: tell the maintainer, who decides about it. The next `tools/clean-up` removes the local branch with its worktree. On a fork, delete your own.

## What a status says

- **In Progress** while somebody builds it. The assignee holds the task, and only the branch that holds it edits it, answers to its questions included. A task that no branch holds is edited on the branch of the work at hand, or on a `tasks-` branch. `tools/backlog task view lens-N --plain` shows status and assignee: look before you edit a task you do not hold.
- **To verify** when the pull request brings the last of what can be built and the next move is the maintainer's. Every open criterion is then something they can try right now, or the writing down of what that try showed, and the task says what to try. Nobody holds it, whatever assignee the merged claim left.
- **Done** when every criterion is met. The pull request that finishes the task sets it, before the merge.

For taking work, a dependency counts as met when it is Done or in To verify on `origin/main`. `task list --ready` goes by Done alone, and by all branches, so it does not say what can be taken.

The label `waits` is for a task that waits for something else than a task, such as a release of another tool. Its description starts with `Waits for`. Nobody takes it while it has the label, unless somebody names it. Whoever brings what it waits for takes the label off, with `tools/backlog task edit lens-N --remove-label waits`.

**Two branches changed one task.** The tool refuses some of these edits, not all. Then git reports a conflict in the task's file, and the second branch keeps both changes, but only one of each line in the header: the tool does not find a task with a doubled one. Two new questions need two headings, so give the second the next number. Look at it with `tools/backlog task view` before you commit.

## The result of a try

Record it on the branch of the work at hand, or on a [`tasks-` branch](#a-task-for-later) of its own, and open the pull request.

- **It worked:** `tools/backlog task edit lens-N --append-notes "What was tried and seen" --check-ac <index> -s Done`, with one `--check-ac` for each open criterion that the try met.
- **It showed a fault:** `tools/backlog task edit lens-N --append-notes "What failed" -s "To Do"`, then `tools/backlog task edit lens-N --clear-assignees`. The tool refuses that once and prints a `--take-over`: repeat the command with it. Whoever takes the task next builds the fix.

The maintainer may have answered on the page of the task in Lens. **It works** ticks, and at the last criterion sets Done, which is the same result. **It does not** writes the note, but sets In Progress and leaves the assignee. Nobody builds it yet, so finish the record: set To Do and clear the assignee as above. Either way the change is only in the files of the checkout that Lens showed until somebody commits it.

## A task for later

A task you make for later, such as a request, an accepted finding or a part that turned out to be its own, travels with the work at hand: it goes on that branch and reaches `main` with its pull request. Only when there is no such work does it get a pull request of its own, with nothing but the tasks, from `origin/main`. That branch is named `tasks-` and a few words, with the feature's name where there is one, such as `tasks-002-log-gaps` or `tasks-narrow-bar`. A branch `lens-N` always means that somebody has that task.

The tool gives the next free id, and sees every worktree of this clone and every pushed branch. Push what you made before you build on it, with one push for all of it.

## The same id twice

Two agents can get the same id only in separate clones that have both not pushed. A doubled task shows when the push of a claim is rejected, or after a fetch, when `tools/backlog task list` says "Conflicting task IDs across branches". A doubled document or decision shows only in `tools/backlog doc list` and `tools/backlog decision list`.

An old local copy of a merged branch, or a reference to a branch that GitHub deleted, gives the same message. Run `git fetch --prune` and `tools/clean-up`, and go on only if the message is still there. Never give a task that is on `main` a new id, unless both sides are merged.

For one task that began with a title, start again, as step 3 says. For a feature that is shaped already, give its tasks new ids. If one side is merged, the other does it. If neither is, whoever notices does it, and pushes at once so that the other sees it. Do it before you bring `main` in. It touches no file of the other branch:

```sh
git fetch
tools/backlog config set checkActiveBranches false   # the tool now sees this checkout alone
tools/backlog task demote lens-N                     # each task you made; the answer names its draft
tools/backlog doc archive doc-N                      # a document you made, if its id is double
tools/backlog doc delete doc-N
tools/backlog decision archive decision-N            # and a decision
tools/backlog decision delete decision-N
tools/backlog config set checkActiveBranches true    # never leave it off, never commit it
tools/backlog draft promote draft-N                  # each of them, in the same order: it gets a free id
```

A task keeps its text and state, and the dependencies between your tasks follow. Create the document and the decision again with the new ids in their text, link them with `--add-doc` and `--add-decision`, and change the old ids in the files of the spec. If the branch has an old id in its name, rename it with `git branch -m`. Do not use `tools/backlog doctor --fix` for this: it goes by file name, and may renumber the task that is on `main`.

If both sides are merged, `task list` fails for everyone. On a branch from `main`, delete the backlog files of the side that keeps its ids, its "Shape ..." task included, do the same steps for the other side, bring the deleted files back with `git restore`, and open a pull request.

## The Shape task

A feature has one task called "Shape ...", from its spec until its tasks exist. Create it if there is none:

```sh
tools/backlog task create "Shape ..." -d "Why the feature is wanted" -m "NNN-name" \
  --ref specs/NNN-name/spec.md --ac "The maintainer approved the spec" \
  --ac "The maintainer approved the plan" --ac "The plan is split into tasks"
```

Before the feature has a directory, leave out `-m` and `--ref`: `/speckit-specify` adds both, and [Milestones](../speckit-tasks/SKILL.md#milestones) says what the name is. The task is claimed like any other. One that was made earlier may have other criteria. Add those of the three that it lacks, with `tools/backlog task edit lens-N --ac "..."`.

`/speckit-plan` ticks the first criterion. `/speckit-tasks` ticks the other two and sets the task to Done, and nothing else does. While it is open, the feature is not complete. It is not a task to build: leave it out when you build.

`/speckit-specify` always makes a new directory. A spec that the task refers to already is context to read, never the directory to write. The later steps [name the new directory](../speckit-tasks/SKILL.md#name-the-feature) on each call.

The spec, the plan, the decisions, the tasks and the plan of tasks reach `main` together, in the pull request of the Shape task. No task that builds is taken before that is merged.

## A question comes up

Put it on the task with `tools/backlog task ask lens-N "the question, with its options"`, commit and push that, and take another ready task. Say that the task goes on by its id, `/next-task lens-N`, once the question is answered. The answer is recorded with `tools/backlog task answer lens-N <number> "the answer"`, and in the spec if it says what the spec left open. Answer it yourself only when the spec, the constitution or a recorded decision already does. `tools/backlog task list --needs-feedback --plain` shows what is open.

`task ask` is for a question that holds up the work. A check that only the maintainer can do, such as a try on their phone or on real hardware, is a criterion and never a `task ask`. A fact that nobody can know before a try is not a question either: it stays in the spec's open questions, and becomes a criterion of a task to verify.

A question about a spec goes on the task that it blocks. If that task does not exist yet, it goes on the feature's "Shape ..." task.

## A decision is made

A choice of a plan, a ruling the maintainer gives in answer to a question, and a choice between alternatives that the spec, the plan and the recorded decisions do not settle, are recorded in `backlog/decisions/`. The last one needs the maintainer's yes: ask it on the task. An answer that only states a fact, such as a measurement, is not a decision. Look first in `tools/backlog decision list --plain`, so that none is there twice. The title says what to do, as in "Sign releases on GitHub with one of two keys", and the context names the spec or task it came from.

A ruling that answered a question on a task, which this also links to the task:

```sh
tools/backlog task promote-answer lens-N 1 --title "Title"
tools/backlog decision edit decision-N -s accepted \
  --context "What made it necessary. From LENS-N" --alternatives "What else there was, and why not"
```

Any other decision:

```sh
tools/backlog decision create "Title" -s proposed \
  --context "What made it necessary. From LENS-N" --decision "What holds from now on" \
  --consequences "What follows, also what it costs" --alternatives "What else there was, and why not"
tools/backlog task edit lens-N --add-decision decision-N
tools/backlog decision accept decision-N                        # after the maintainer's yes
tools/backlog decision reject decision-N                        # after their no: it stays, as rejected
tools/backlog decision supersede decision-M --with decision-N   # N replaces the earlier M, whose text stays
```

The status changes only through these commands, never by hand.

## Stop and ask when

- the task contradicts the spec or an invariant
- the task is really two tasks
- something would be destroyed outside this branch
- you conclude that something asked for should be dropped or narrowed

You may add. You may not subtract.
