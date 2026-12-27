---
id: LENS-62
title: Show the page of a task as cards and buttons
status: Done
assignee: []
created_date: '2026-12-25T15:57:09Z'
updated_date: '2026-12-27T14:45:15Z'
field_updated_at:
  status: '2026-12-25T17:52:55.355Z'
  content: '2026-12-27T14:45:15.975Z'
labels: []
milestone: 004-backlog-view
dependencies:
  - LENS-60
references:
  - specs/004-backlog-view/spec.md
ordinal: 56000
workflow_history:
  - at: '2026-12-25T15:57:11Z'
    status: To Do
  - at: '2026-12-25T16:28:43Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T16:44:39Z'
    checked: {ac: [1, 3, 4, 5]}
  - at: '2026-12-25T17:52:21Z'
    checked: {ac: [2, 6]}
  - at: '2026-12-25T17:52:55Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The page of a task is plain text. The maintainer chose how it looks instead, by the two rules of every inner page: what can be tapped is a card or a button of full height, and nothing is offered twice. It comes after the page of a session, whose tiles and buttons it uses.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The head is like its line on Home: sign, id, title, how it stands, and below it project, priority, milestone, labels and who has it. Only what the task has
- [x] #2 An open question stands in a box with a yellow edge, with when it was asked, and who asked only if Lens knows. One green button answers it. The box itself is not a second way
- [x] #3 Its session, its pull request and the tasks that it needs first are tiles that lead there, each only if there is one. The last one says whether one of them still holds it
- [x] #4 The criteria stand at the right in a wide pane and first on a phone: a bar, the count and each criterion. Those that are met are ticked and quiet, the next one is bold and says next, and later ones are dim. Below them is the definition of done
- [x] #5 Description, plan and notes are there as text, and a last line says when the task was made, moved and changed
- [x] #6 The buttons at the bottom are the answer, if there is a question, and the one that opens its file
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The button that answers a question came with LENS-63, because both need Backlog.md's own command.
<!-- SECTION:NOTES:END -->
