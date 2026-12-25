---
id: LENS-61
title: Redraw the page of a session
status: Done
assignee: []
created_date: '2026-12-25T15:07:57Z'
updated_date: '2026-12-25T17:20:04Z'
field_updated_at:
  status: '2026-12-25T17:20:04.808Z'
  content: '2026-12-25T17:20:04.808Z'
labels: []
dependencies: []
ordinal: 56000
workflow_history:
  - at: '2026-12-25T15:07:59Z'
    status: To Do
  - at: '2026-12-25T15:08:04Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T17:20:04Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6, 7, 8, 9]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The page of a session is plain text with a row of small buttons. The maintainer decided how it looks instead. As on the page of a pull request, what can be tapped is a card or a button of full height, and nothing is offered twice. What Lens does with answers, the field and the two taps stays.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The head is the card that the session has on Home: sign, name, state, how long, folder, branch, model, and a bar for its context that is yellow from 75 and red from 90 percent
- [x] #2 Under it stands what the user asked last and when. If no typed prompt is found, that is left out
- [x] #3 Its pull request, its task and its worktree with the number of files not committed are tiles that lead there, each only if there is one
- [x] #4 A question has a card for each answer, two beside each other in a wide pane, with the chosen one marked, and a card for the user's own words. A question of several says which one it is
- [x] #5 A permission has what it wants to run in a box with a yellow edge and the answers as full buttons, with yes in green
- [x] #6 One that works says what it does now, with the letters that change, and then what it last said. One that has finished has all that it last said
- [x] #7 The buttons stay at the bottom while the text scrolls. Their words are never cut: they take another row instead
- [x] #8 One that Lens cannot type into, or that has ended, says why and offers only what works
- [x] #9 Status? reaches a session that works, because it is a question that changes nothing
<!-- AC:END -->
