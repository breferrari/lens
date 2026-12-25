---
id: LENS-55
title: Show more on the card of a session
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-25T12:18:17Z'
updated_date: '2026-12-25T13:04:13Z'
field_updated_at:
  status: '2026-12-25T13:04:13.028Z'
  assignee: '2026-12-25T12:20:04.026Z'
  content: '2026-12-25T13:04:13.028Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 50000
workflow_history:
  - at: '2026-12-25T12:18:19Z'
    status: To Do
  - at: '2026-12-25T12:20:04Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T13:04:13Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The card of a session on Home says little: a name, a state and one line. The maintainer wants to see at a glance what each session needs, does and has left, without opening it. The card adds information and removes none. What Lens cannot know is left out, never guessed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The sign of the state comes first, then the name in bold, and the left edge has the colour of the state
- [x] #2 The state has its time: working 12 min, waits 2 min, finished 14 min ago. The time of one that works is how long it works, not when it was last prompted
- [x] #3 How full the context is stands there as a percentage, yellow from 75 and red from 90, and nothing stands there when Lens does not know it
- [x] #4 One that asks shows its question and how many answers there are, and one that wants permission shows what it wants to run
- [x] #5 One that works shows what it does right now, and how many agents it runs, if any
- [x] #6 Chips name its task and its pull request, that one with the sign of its state. On a phone they have a row of their own
- [x] #7 One that finished says what it left uncommitted, if anything
- [x] #8 Every card has a button: answer where it waits, open otherwise. Those that ask come first, then those that work, then those that finished
- [x] #9 The sign of one that works breathes slowly, that of one that waits stronger and faster, and both are still where the terminal has few colours
- [x] #10 The maintainer looked at pictures of it at 46, 137 and 288 columns before the pull request
<!-- AC:END -->
