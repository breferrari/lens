---
id: LENS-90
title: Draw what fits of an entry at the end of a list of files
status: Done
assignee: []
created_date: '2026-12-26T17:59:51Z'
updated_date: '2026-12-26T19:30:25Z'
field_updated_at:
  status: '2026-12-26T19:30:25.913Z'
  content: '2026-12-26T19:30:25.913Z'
labels: []
dependencies:
  - LENS-89
ordinal: 80000
workflow_history:
  - at: '2026-12-26T17:59:56Z'
    status: To Do
  - at: '2026-12-26T19:30:25Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The page that lists files or what was found draws whole entries in one card, and leaves an empty band above the sign for more when the next entry does not fit, as Home did before LENS-89. The same answer as there: the next entry is drawn as far as it fits, in whole rows, the card open at the bottom, and a tap on what is drawn opens it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A list that goes on is drawn to its last row
- [x] #2 A tap on what is drawn of a cut entry opens it, and nothing takes a tap below the page
- [x] #3 A page down begins with the cut entry, whole
<!-- AC:END -->
