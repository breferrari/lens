---
id: LENS-89
title: Draw what fits of a card at the end of Home
status: Done
assignee: []
created_date: '2026-12-26T17:53:10Z'
updated_date: '2026-12-26T17:59:50Z'
field_updated_at:
  status: '2026-12-26T17:59:50.511Z'
  content: '2026-12-26T17:59:50.511Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/plan.md
ordinal: 79000
workflow_history:
  - at: '2026-12-26T17:53:14Z'
    status: To Do
  - at: '2026-12-26T17:53:22Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-26T17:59:50Z'
    from: In Progress
    status: Done
    checked: {ac: [5]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On a phone, the top of Home had an empty band of about five rows above the sign for more: the next card did not fit whole, and Lens drew nothing of it. The maintainer decided on 2026-12-26 that there is no empty band: a card that does not fit whole is drawn from its top as far as it fits, in whole rows, open at the bottom, and the sign for more stays where it is. This reverses the rule that a card is whole or not there, which came from a card cut with no sign that more follows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 On Home, a board and the page of a pull request, a page that goes on is drawn to its last row; only the row between two things and a heading alone may be empty
- [x] #2 A tap on what is drawn of a cut card does what the whole card does, and nothing takes a tap below the page
- [x] #3 A page down begins with the cut card, whole, and passes nothing over
- [x] #4 The answers of a question are still whole or not there
- [x] #5 What a tap sends or does at once stays whole or not there: an answer, and a button below a text. It must be readable whole before it is tapped
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Criterion 5 is open: the list of files, the pictures and the buttons below a text are drawn by other code, which fits whole entries, and they leave the same band. A cut picture and a cut button need their own answer to what a tap does.

Ruled on 2026-12-26: the answers of a question and a button that does something are not cut, because what sends words or acts must be readable whole; that is not the band the maintainer named. The list of files and the pictures have tasks of their own.
<!-- SECTION:NOTES:END -->
