---
id: LENS-57
title: Show more on the card of a project's tasks
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-25T13:21:10Z'
updated_date: '2026-12-27T14:45:15Z'
field_updated_at:
  status: '2026-12-25T13:53:38.962Z'
  content: '2026-12-27T14:45:15.162Z'
labels: []
milestone: 004-backlog-view
dependencies: []
references:
  - specs/004-backlog-view/spec.md
ordinal: 52000
workflow_history:
  - at: '2026-12-25T13:21:12Z'
    status: In Progress
  - at: '2026-12-25T13:26:19Z'
    checked: {ac: [1, 2, 3, 4, 5, 6, 7, 8]}
  - at: '2026-12-25T13:53:38Z'
    from: In Progress
    status: Done
    checked: {ac: [9]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The card of a project on Home says how many tasks there are and names those in progress. The maintainer wants to see at a glance what is worked on, how far it is, what comes next and what waits on them. The card adds information and removes none. What Lens cannot know is left out, never guessed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The name of the project, the button to its board and the space between the tasks stay as they are
- [x] #2 The counts are one bar in three parts, with the words beside it
- [x] #3 A task that a session works on comes first, with the sign of a working session in bold
- [x] #4 Chips name its session and its pull request, that one with the sign of its state
- [x] #5 Each task has a bar with one piece for each criterion beside the words, and it stands still. When all are met the gaps close, it is green and the words say all 7 checked
- [x] #6 Below that stands the first criterion that is not met, after the word next
- [x] #7 A task with a mark for it is yellow and says waits on you, and no other task does. It is written down how a task carries that mark
- [x] #8 After the tasks in progress come the first ones to do, then what was done today
- [x] #9 The maintainer looked at pictures of it at 46, 137 and 288 columns before the pull request
<!-- AC:END -->
