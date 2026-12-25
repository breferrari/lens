---
id: LENS-54
title: Make the card of a pull request easier to read
status: To Do
assignee: []
created_date: '2026-12-25T08:58:02Z'
labels: []
dependencies: []
ordinal: 48000
workflow_history:
  - at: '2026-12-25T08:58:04Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The loudest text on every card is the part that repeats, and what tells the cards apart, the title and the project, is the dimmest. The maintainer chose the new layout from mocks. It changes the look of prototype/look for this card only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The title is bright and at the top, and wraps to a second line before anything of it is cut
- [ ] #2 Below it are the project and the number on the left, and a short state on the right: 1 failing, ready, 3 running, draft
- [ ] #3 The last row says what is known: the name of a failing check, how many checks are done and for how long, or that all passed. Nothing is guessed, and no card has an empty row
- [ ] #4 The left edge has the colour of the state: red failing, green ready, teal running, grey draft. Yellow is only for what waits on you
- [ ] #5 What fails comes first, then what is ready, then what runs, then drafts
- [ ] #6 Every card has open, and a tap anywhere on it still opens it
- [ ] #7 The maintainer looked at it on the phone at 46 columns
<!-- AC:END -->
