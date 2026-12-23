---
id: LENS-10
title: Check that Lens leaves no goroutine behind
status: To Do
assignee: []
created_date: '2026-12-23T16:13:51Z'
updated_date: '2026-12-23T17:22:28Z'
field_updated_at:
  content: '2026-12-23T17:22:28.768Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Waiting for: the event loop, the first code that runs all day. Go 1.27 can report goroutines that can never end (the goroutineleak profile in runtime/pprof).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A test runs the loop, opens and closes every kind of screen there is, stops it, and fails if a goroutine is left. A new kind of screen that is not in the test makes it fail
- [ ] #2 The test was seen to fail with a leak planted on purpose
<!-- AC:END -->
