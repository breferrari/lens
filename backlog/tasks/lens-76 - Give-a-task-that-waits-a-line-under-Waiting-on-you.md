---
id: LENS-76
title: Give a task that waits a line under Waiting on you
status: In Progress
assignee: []
created_date: '2026-12-25T23:24:46Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 69000
workflow_history:
  - at: '2026-12-25T23:24:48Z'
    status: In Progress
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The header counts a task that waits, but the section 'Waiting on you' shows only sessions, and says 'Nothing.' while the header counts one. The maintainer decided: a session keeps its card, and a task that waits gets one line under the cards, without a box. A line and not a card, because the question of a task can stay open for days and the task has its whole entry under Tasks. The number on the Home button still counts sessions only, and the entry under 'waits on you' in Tasks stays as it is.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A task that waits has one line under the cards of the sessions, without a box: its number, its question on one line, and 'answer ›'
- [ ] #2 The whole line can be tapped and opens the page of the task
- [ ] #3 Where the pane is narrow the line may take two rows
- [ ] #4 The number in the heading of the section counts sessions and tasks, and is the number in the header
- [ ] #5 'Nothing. Questions and prompts show up here.' stands only when neither a session nor a task waits
- [ ] #6 The spec and the page about using Lens say so
<!-- AC:END -->
