---
id: LENS-11
title: Set the idle CPU limit
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:33Z'
updated_date: '2026-12-23T22:05:35Z'
field_updated_at:
  status: '2026-12-23T18:05:00.738Z'
  assignee: '2026-12-23T17:52:15.371Z'
  content: '2026-12-23T22:05:35.432Z'
labels: []
milestone: m-0
dependencies:
  - LENS-9
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 10000
workflow_history:
  - at: '2026-12-23T17:04:35Z'
    status: To Do
  - at: '2026-12-23T17:52:15Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T18:05:00Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2]}
  - at: '2026-12-23T22:04:47Z'
    checked: {ac: [1]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A limit for the CPU that Lens uses while idle, as invariant 11 asked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Lens does not read a conversation again that did not change
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Keep what a conversation said until its file changes.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed. The limit is not done, on purpose: the maintainer wants no limits or budgets of this kind. What stays is the part that makes Lens better: looking at a long conversation took 1.5 ms every 2 seconds, and takes 0.06 ms now.
<!-- SECTION:NOTES:END -->
