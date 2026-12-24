---
id: LENS-43
title: Start a scrolled page with something whole, and let the bar of checks move
status: Done
assignee: []
created_date: '2026-12-24T20:49:20Z'
updated_date: '2026-12-24T20:49:29Z'
field_updated_at:
  status: '2026-12-24T20:49:29.663Z'
  content: '2026-12-24T20:49:29.663Z'
labels: []
dependencies: []
ordinal: 39000
workflow_history:
  - at: '2026-12-24T20:49:22Z'
    status: To Do
  - at: '2026-12-24T20:49:29Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A cut card left empty rows at the top of a scrolled page. The maintainer asked for the moving bar on 2026-12-24.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 No page begins with an empty row once it is scrolled
- [x] #2 Paging up and down passes nothing over
- [x] #3 The colours of the bar travel with those of the name, and stand still with motion off
- [x] #4 A bar with nothing full shows that something runs
<!-- AC:END -->
