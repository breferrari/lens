---
id: LENS-60
title: Order the tasks on Home by whose move it is
status: Done
assignee: []
created_date: '2026-12-25T14:51:47Z'
updated_date: '2026-12-25T14:56:07Z'
field_updated_at:
  status: '2026-12-25T14:56:07.580Z'
  content: '2026-12-25T14:56:07.580Z'
labels: []
dependencies: []
ordinal: 55000
workflow_history:
  - at: '2026-12-25T14:51:49Z'
    status: To Do
  - at: '2026-12-25T14:51:53Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T14:56:07Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6, 7, 8]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A task that waits on the user stood fifth, under four that need nobody, and one in progress had the grey sign of one that is still to do. The maintainer looked at the card with real tasks and decided how it changes. Only a question on the task makes it wait, as before: Lens does not guess from the words of a criterion.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The card of a project has four small groups with their counts, in this order: waits on you, in progress, to do, done today. One with nothing in it is not there
- [x] #2 A task that waits on the user comes first, with the breathing yellow dot, its question and the word answer
- [x] #3 One in progress has the teal sign of a working session. Its title is bold, and what comes next is dim and takes two lines at most
- [x] #4 There are no pills. The pull request stands at the right end of the title as its sign and number, and the sessions of the task are still named
- [x] #5 A task to do and one that is done take one line each, with how far it is or when it was done at the right
- [x] #6 A tap on the head opens the board, and a tap on a task opens that task
- [x] #7 The heading of the section says first how many wait on the user
- [x] #8 Every task that was on the card before is still there
<!-- AC:END -->
