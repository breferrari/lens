---
id: LENS-77
title: Draw Home with tasks in a pane of a few columns
status: Done
assignee: []
created_date: '2026-12-25T23:42:15Z'
updated_date: '2026-12-25T23:43:37Z'
field_updated_at:
  status: '2026-12-25T23:43:37.207Z'
  content: '2026-12-25T23:43:37.207Z'
labels: []
dependencies: []
ordinal: 70000
workflow_history:
  - at: '2026-12-25T23:42:17Z'
    status: In Progress
  - at: '2026-12-25T23:43:37Z'
    from: In Progress
    status: Done
    checked: {ac: [1]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With a project that has tasks, Home ended with a panic in a pane of 8 columns or fewer: the bar of the counts got less room than it has parts. Found while the line of a task that waits was built. A pane is that narrow only for a moment, while it is dragged, but Lens must not end there.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Home with tasks is drawn at every width from one column on, and a test shows it
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The bar of the counts has a cell for each of its parts at least, also where the pane has no room for that: TestHomeWithTasksIsDrawnInAPaneOfAFewColumns.
<!-- SECTION:FINAL_SUMMARY:END -->
