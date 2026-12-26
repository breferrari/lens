---
id: LENS-54
title: Make the card of a pull request easier to read
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-25T08:58:02Z'
updated_date: '2026-12-26T22:11:24Z'
field_updated_at:
  status: '2026-12-26T22:11:24.574Z'
  assignee: '2026-12-25T09:35:10.971Z'
  content: '2026-12-26T22:11:24.574Z'
labels: []
dependencies: []
ordinal: 48000
workflow_history:
  - at: '2026-12-25T08:58:04Z'
    status: To Do
  - at: '2026-12-25T09:35:10Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 3, 4, 5, 6]}
  - at: '2026-12-26T22:11:24Z'
    from: In Progress
    status: Done
    checked: {ac: [7]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The loudest text on every card is the part that repeats, and what tells the cards apart, the title and the project, is the dimmest. The maintainer chose the new layout from mocks. It changes the look of prototype/look for this card only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The title is bright and at the top, and wraps to a second line before anything of it is cut
- [x] #2 Below it are the project and the number on the left, and a short state on the right: 1 failing, ready, 3 running, draft
- [x] #3 The last row says what is known: the name of a failing check, how many checks are done and for how long, or that all passed. Nothing is guessed, and no card has an empty row
- [x] #4 The left edge has the colour of the state: red failing, green ready, teal running, grey draft. Yellow is only for what waits on you
- [x] #5 What fails comes first, then what is ready, then what runs, then drafts
- [x] #6 Every card has open, and a tap anywhere on it still opens it
- [x] #7 The maintainer looked at it on the phone at 46 columns
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-26, the maintainer on the tasks that needed a try on the phone: "i have tried them all in my phone and they work".
<!-- SECTION:NOTES:END -->
