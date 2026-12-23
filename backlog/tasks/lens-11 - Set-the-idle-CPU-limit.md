---
id: LENS-11
title: Set the idle CPU limit
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:33Z'
updated_date: '2026-12-23T18:16:31Z'
field_updated_at:
  status: '2026-12-23T18:05:00.738Z'
  assignee: '2026-12-23T17:52:15.371Z'
  content: '2026-12-23T18:16:31.584Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Invariant 11 is not met until the number and its test exist. SC-006.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Lens and the commands it starts are measured for ten idle minutes
- [ ] #2 TestInvariant11 holds what Lens itself was measured to do, with a small margin, and says how to measure it again
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. A command that runs both versions in the invented world, idle, and adds up the CPU of each with the commands it starts.
2. Ten minutes for both at the same time.
3. TestInvariant11 holds the number in a way that a busy machine does not break.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Measured on 2026-12-23, ten idle minutes, both at the same time in the invented world, each with the commands it started: Lens 0.57 s, the prototype 4.93 s. Lens did not have pull requests, worktrees and mentions yet, and the stand-in for rex costs less than the real one. LENS-31 measures again.
Real conversations are long and the invented ones are not. One look at a long one took 1.5 ms every 2 seconds, so Lens now keeps what a conversation said until its file changes: 0.06 ms.
<!-- SECTION:NOTES:END -->
