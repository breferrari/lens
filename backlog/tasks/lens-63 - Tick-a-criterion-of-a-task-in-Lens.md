---
id: LENS-63
title: Tick a criterion of a task in Lens
status: Done
assignee: []
created_date: '2026-12-25T15:57:12Z'
updated_date: '2026-12-27T14:45:16Z'
field_updated_at:
  status: '2026-12-25T17:52:52.299Z'
  content: '2026-12-27T14:45:16.739Z'
labels: []
milestone: 004-backlog-view
dependencies: []
references:
  - specs/004-backlog-view/spec.md
ordinal: 57000
workflow_history:
  - at: '2026-12-25T15:57:14Z'
    status: To Do
  - at: '2026-12-25T17:11:32Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T17:52:20Z'
    checked: {ac: [1, 2, 3, 4, 5]}
  - at: '2026-12-25T17:52:52Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer wants to tick a criterion where they read it. Today the spec says that Lens never runs Backlog.md and never changes a file of a task (FR-002 and FR-017), so that changes with it. No limits and no gates. It comes after the page of a task.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Before it is built, the maintainer or their coordinator has the answer to four questions: which command is used, whether a tick can be taken away, what happens if the file changed in between, and what Lens says if Backlog.md is not there
- [x] #2 A criterion is a thing to tap on the page of its task, and a second tap confirms
- [x] #3 Lens changes the task with Backlog.md's own command and writes no file of a task itself
- [x] #4 The page shows the tick once the file has it, or says why it did not work
- [x] #5 FR-002 and FR-017 of the spec say what holds now
<!-- AC:END -->
