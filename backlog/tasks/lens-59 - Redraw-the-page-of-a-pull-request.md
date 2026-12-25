---
id: LENS-59
title: Redraw the page of a pull request
status: Done
assignee: []
created_date: '2026-12-25T14:27:32Z'
updated_date: '2026-12-25T14:50:34Z'
field_updated_at:
  content: '2026-12-25T14:50:33.425Z'
  status: '2026-12-25T14:50:34.524Z'
labels: []
dependencies: []
ordinal: 54000
workflow_history:
  - at: '2026-12-25T14:27:34Z'
    status: In Progress
  - at: '2026-12-25T14:39:52Z'
    checked: {ac: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11]}
  - at: '2026-12-25T14:50:34Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The page of a pull request is plain text with three buttons. The maintainer decided how it looks instead. Two rules hold for each inner page: what can be tapped is a card or a button of full height, and nothing is offered twice. A tile leads to another place, a file opens its changes, a button does something to this pull request.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The head is the card that the pull request has on Home: sign, coloured edge, title, state, and a second line with repository, number, author, age and branch. It says behind main if it is, and nothing about it otherwise
- [x] #2 Its session and its task are tiles that lead there, each only if there is one. The tile of the session goes to its pane, and there is no other button for that
- [x] #3 The description stands on the left, and what is listed under Checked has green ticks
- [x] #4 The checks stand there once: the bar, how many, how long, then their names with the slowest first, and one that failed before all others. A failing one says only its name
- [x] #5 The files stand there once: the lines added and taken away, a card for each file, and a last card for all changes together. With many files there are six and a card for the rest. A tap on a file shows its changes
- [x] #6 The buttons stay at the bottom while the page scrolls: three beside each other in a wide pane, one in a row on the phone
- [x] #7 At most one button is green, and it follows the state: Merge if it is ready and its session is at rest, Ask it to fix this if a check fails, What's left? if it is ready but its session works, none in any other state
- [x] #8 Ask it to fix this sends the words: The checks of #N fail. Find out why, fix it and push. Do not merge. It takes two taps, and the words are shown before the second one
- [x] #9 Open on GitHub opens it in the browser of the computer that Lens runs on, and Lens says so with the address
- [x] #10 While the checks run, Merge is grey with the reason. The same while its session works, and then a yellow line in the head says that it may push again
- [x] #11 A pull request with conflicts, one that is behind, blocked or a draft has the same head, no green button, What's left? and Open on GitHub. One that is merged or closed has only Open on GitHub
<!-- AC:END -->
