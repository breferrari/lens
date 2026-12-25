---
id: LENS-58
title: Let a page come in at once when nothing moved before
status: Done
assignee: []
created_date: '2026-12-25T14:13:36Z'
updated_date: '2026-12-25T14:20:42Z'
field_updated_at:
  status: '2026-12-25T14:20:42.949Z'
  content: '2026-12-25T14:20:42.949Z'
labels: []
dependencies: []
ordinal: 53000
workflow_history:
  - at: '2026-12-25T14:13:38Z'
    status: To Do
  - at: '2026-12-25T14:20:03Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T14:20:42Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A page that opens comes in from the right. Lens decides whether something moves before the new page is drawn, and only the drawing starts the motion. So from a page at rest, such as a board where nobody works, to another page, the pane stays blank until something else happens: at worst the next look at the sessions, up to two seconds later. From Home it cannot be seen, because the name on Home always moves.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A page that opens from a page at rest begins to come in with the next step of the motion, and a test shows it
- [x] #2 A page at rest still costs nothing: the test that nothing moves on it still passes
<!-- AC:END -->
