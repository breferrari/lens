---
id: LENS-104
title: Bring back the four Spec Kit steps, adapted to the backlog
status: Done
assignee: []
created_date: '2026-12-27T11:31:36Z'
updated_date: '2026-12-27T19:09:27Z'
field_updated_at:
  status: '2026-12-27T19:09:27.046Z'
  content: '2026-12-27T19:09:27.046Z'
labels: []
dependencies: []
ordinal: 94000
workflow_history:
  - at: '2026-12-27T11:31:38Z'
    status: To Do
  - at: '2026-12-27T11:33:50Z'
    from: To Do
    status: In Progress
  - at: '2026-12-27T11:43:48Z'
    checked: {ac: [1, 2, 3, 5]}
  - at: '2026-12-27T11:49:07Z'
    checked: {ac: [7, 8, 9, 10, 11]}
  - at: '2026-12-27T11:54:02Z'
    checked: {ac: [11]}
  - at: '2026-12-27T11:58:47Z'
    checked: {ac: [11]}
  - at: '2026-12-27T12:49:10Z'
    checked: {ac: [11]}
  - at: '2026-12-27T14:45:21Z'
    checked: {ac: [11]}
  - at: '2026-12-27T19:08:54Z'
    checked: {ac: [6]}
  - at: '2026-12-27T19:09:27Z'
    from: In Progress
    status: Done
    checked: {ac: [4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The Spec Kit skills for tasks, implement, analyze and converge were removed, and split-plan, check-spec and find-gaps stand in their place at a tenth of the length. The maintainer had asked for them to be adapted to the backlog, not dropped. What the stock ones did and the short ones do not: tasks derived from stories by priority, the contracts and the data model, in phases, with what can run in parallel; the checklist gate and the check of the setup before building; the passes for duplication, underspecification and severity in the analysis; the verdict unrequested and the severity when code is compared with the spec. The four steps come back with all they do, changed only where they read or write tasks, so that tasks live in backlog/ through tools/backlog. next-task stays: Spec Kit has no step that takes one task to one pull request. AGENTS.md changes only on the word of the maintainer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The Spec Kit skills for tasks, implement, analyze and converge are back with all the stock ones do
- [x] #2 They differ from the stock ones only where they read or write tasks: those are in backlog/, through tools/backlog, and no tasks.md is written
- [x] #3 What split-plan, check-spec and find-gaps say that the stock ones lack is in the adapted ones
- [x] #4 The pull request lists each rule of both sides and where it ends up, and none is lost
- [x] #5 next-task stays and fits the adapted steps
- [x] #6 How work moves in AGENTS.md names the Spec Kit commands again, on the word of the maintainer
- [x] #7 A question that holds up work is on the task it blocks, and its answer is on the task and in the spec
- [x] #8 A finding that the maintainer accepts becomes a task with its id, evidence and severity, and one that nobody accepted creates nothing
- [x] #9 A decision made while shaping or building is recorded in backlog/decisions/ and names the spec or task it came from
- [x] #10 A new decision replaces the one that said to use Spec Kit only up to the plan, and the old one is kept and marked as replaced
- [x] #11 A feature is a milestone, named like its directory in specs/. It is only the name its tasks carry, so that two branches cannot give two features the same one. Its tasks are in it, also those for gaps that converge finds after it was completed. New work that only refers to the spec of a completed feature stays out
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Spec Kit 1.5.1. The four skills that were brought back, and speckit-specify, speckit-clarify, speckit-plan and speckit-checklist, were compared with the stock files by diff: every heading is kept, except that "Checklist Format" is now "Backlog Format". No step writes a tasks.md. The commit that removes split-plan, check-spec and find-gaps lists each of their rules and where it is now. Decision 5 says what is in use now and replaces decision 2. The features 002 to 004 have a milestone, as 001 had, and their seven tasks are in it. 21 later tasks that refer to the spec of 001 are in none, as before. Every backlog command the skills name was run on a copy. Open: the list in the pull request (#4), and AGENTS.md (#6), which still names the three removed skills.

Several agents at once: milestones 1 to 3 have no file any more, their seven tasks carry the name. Milestone 0 keeps its file. A branch named after the task is the claim, and the second push is refused. The state on main decides what can be taken. The build document is written once. Labels: waits, shared-pr, finding. tools/clean-up no longer stops at the file .specify/feature.json.

The rules now match those of the reference after its audits. The seven tasks of 002 to 004 carry the name of the directory as their milestone. What can be taken is read from main in one call. A task goes on by its id, a try is recorded on the task, and a task in To verify is held by nobody. The document of a feature is called Plan of tasks. tools/clean-up removes a branch that is only behind its merged pull request, and takes what another run removed as done.
<!-- SECTION:NOTES:END -->
