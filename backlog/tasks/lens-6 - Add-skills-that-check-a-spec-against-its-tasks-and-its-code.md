---
id: LENS-6
title: Add skills that check a spec against its tasks and its code
status: To Do
assignee: []
created_date: '2026-12-23T15:57:41Z'
labels: []
dependencies:
  - LENS-4
type: task
ordinal: 6000
workflow_history:
  - at: '2026-12-23T15:57:43Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Backlog.md versions of Spec Kit's analyze and converge, which were left out because they need tasks.md. Neither is useful before the first spec exists. Write both short, in the style of split-plan and next-task, under new names so that a Spec Kit update cannot overwrite them.

check-spec runs after split-plan, before the first task is taken. It compares the spec, the plan, the constitution and the feature's tasks, which it finds through their --ref to the spec.

find-gaps runs when a feature's tasks are all done. It compares the code with the spec, the plan and the constitution, because a task can be marked done while part of the spec was never built.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 check-spec finds requirements with no task, tasks with no requirement, contradictions, vague wording, and work that touches an invariant without naming it. It reports only and changes nothing
- [ ] #2 find-gaps lists what is missing, partial or contradictory, with the file or test as evidence. After the maintainer's yes it creates the missing tasks with criteria and a --ref, and never a second copy. It never edits the spec, the plan, the code or existing tasks. With nothing missing it says so and creates nothing
- [ ] #3 Each one was tried on a small made-up feature: it finds a planted gap, and reports nothing on a clean one
- [ ] #4 Both are in How work moves in AGENTS.md, and the Spec Kit decision names them as the replacements
<!-- AC:END -->
