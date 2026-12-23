---
id: LENS-10
title: Check that Lens leaves no goroutine behind
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T16:13:51Z'
updated_date: '2026-12-23T17:42:32Z'
field_updated_at:
  status: '2026-12-23T17:42:32.293Z'
  assignee: '2026-12-23T17:42:16.674Z'
  content: '2026-12-23T17:42:32.293Z'
labels: []
milestone: m-0
dependencies:
  - LENS-9
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
workflow_history:
  - at: '2026-12-23T17:04:31Z'
    status: To Do
  - at: '2026-12-23T17:42:16Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T17:42:32Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Waiting for: the event loop, the first code that runs all day. Go 1.27 can report goroutines that can never end (the goroutineleak profile in runtime/pprof).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A test runs the loop, opens and closes every kind of screen there is, stops it, and fails if a goroutine is left. A new kind of screen that is not in the test makes it fail
- [x] #2 The test was seen to fail with a leak planted on purpose
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. A test runs the loop with the real parts in the invented world and does every action that internal/screen names, read from its source.
2. When Run has ended, no goroutine that Lens started may be left.
3. Plant a leak and a new action, and see both fail.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The list of actions is read from the source of internal/screen, so a new one fails until the test does it. The profile of Go for goroutines that can never end is not used: when Lens has ended, none of its goroutines may be left at all, which is stricter.
<!-- SECTION:NOTES:END -->
