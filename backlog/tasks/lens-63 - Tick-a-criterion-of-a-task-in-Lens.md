---
id: LENS-63
title: Tick a criterion of a task in Lens
status: To Do
assignee: []
created_date: '2026-12-25T15:57:12Z'
labels: []
dependencies: []
references:
  - specs/004-tasks/spec.md
ordinal: 57000
workflow_history:
  - at: '2026-12-25T15:57:14Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer wants to tick a criterion where they read it. Today the spec says that Lens never runs Backlog.md and never changes a file of a task (FR-002 and FR-017), so that changes with it. No limits and no gates. It comes after the page of a task.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Before it is built, the maintainer or their coordinator has the answer to four questions: which command is used, whether a tick can be taken away, what happens if the file changed in between, and what Lens says if Backlog.md is not there
- [ ] #2 A criterion is a thing to tap on the page of its task, and a second tap confirms
- [ ] #3 Lens changes the task with Backlog.md's own command and writes no file of a task itself
- [ ] #4 The page shows the tick once the file has it, or says why it did not work
- [ ] #5 FR-002 and FR-017 of the spec say what holds now
<!-- AC:END -->
