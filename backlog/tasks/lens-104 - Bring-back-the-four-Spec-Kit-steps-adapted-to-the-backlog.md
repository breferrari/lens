---
id: LENS-104
title: Bring back the four Spec Kit steps, adapted to the backlog
status: In Progress
assignee: []
created_date: '2026-12-27T11:31:36Z'
updated_date: '2026-12-27T11:33:50Z'
field_updated_at:
  status: '2026-12-27T11:33:50.167Z'
labels: []
dependencies: []
ordinal: 94000
workflow_history:
  - at: '2026-12-27T11:31:38Z'
    status: To Do
  - at: '2026-12-27T11:33:50Z'
    from: To Do
    status: In Progress
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The Spec Kit skills for tasks, implement, analyze and converge were removed, and split-plan, check-spec and find-gaps stand in their place at a tenth of the length. The maintainer had asked for them to be adapted to the backlog, not dropped. What the stock ones did and the short ones do not: tasks derived from stories by priority, the contracts and the data model, in phases, with what can run in parallel; the checklist gate and the check of the setup before building; the passes for duplication, underspecification and severity in the analysis; the verdict unrequested and the severity when code is compared with the spec. The four steps come back with all they do, changed only where they read or write tasks, so that tasks live in backlog/ through tools/backlog. next-task stays: Spec Kit has no step that takes one task to one pull request. AGENTS.md changes only on the word of the maintainer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The Spec Kit skills for tasks, implement, analyze and converge are back with all the stock ones do
- [ ] #2 They differ from the stock ones only where they read or write tasks: those are in backlog/, through tools/backlog, and no tasks.md is written
- [ ] #3 What split-plan, check-spec and find-gaps say that the stock ones lack is in the adapted ones
- [ ] #4 The pull request lists each rule of both sides and where it ends up, and none is lost
- [ ] #5 next-task stays and fits the adapted steps
- [ ] #6 How work moves in AGENTS.md names the Spec Kit commands again, on the word of the maintainer
<!-- AC:END -->
