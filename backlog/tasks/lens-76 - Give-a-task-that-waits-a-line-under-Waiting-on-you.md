---
id: LENS-76
title: Give a task that waits a line under Waiting on you
status: Done
assignee: []
created_date: '2026-12-25T23:24:46Z'
updated_date: '2026-12-25T23:31:48Z'
field_updated_at:
  status: '2026-12-25T23:31:48.835Z'
  content: '2026-12-25T23:31:48.835Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 69000
workflow_history:
  - at: '2026-12-25T23:24:48Z'
    status: In Progress
  - at: '2026-12-25T23:31:48Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The header counts a task that waits, but the section 'Waiting on you' shows only sessions, and says 'Nothing.' while the header counts one. The maintainer decided: a session keeps its card, and a task that waits gets one line under the cards, without a box. A line and not a card, because the question of a task can stay open for days and the task has its whole entry under Tasks. The number on the Home button still counts sessions only, and the entry under 'waits on you' in Tasks stays as it is.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A task that waits has one line under the cards of the sessions, without a box: its number, its question on one line, and 'answer ›'
- [x] #2 The whole line can be tapped and opens the page of the task
- [x] #3 Where the pane is narrow the line may take two rows
- [x] #4 The number in the heading of the section counts sessions and tasks, and is the number in the header
- [x] #5 'Nothing. Questions and prompts show up here.' stands only when neither a session nor a task waits
- [x] #6 The spec and the page about using Lens say so
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A task with a question has a line under the cards of the sessions in Waiting on you: its number, its question and answer. The whole line opens the page of the task. It takes a second row when one has no room, at any width. The heading counts sessions and tasks, and Nothing stands only when neither waits. In a pane below 18 rows the task has one row after the sessions. The saved screens of the prototype have no tasks and did not change.
<!-- SECTION:FINAL_SUMMARY:END -->
