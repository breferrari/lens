---
id: LENS-33
title: Fail when a Rex script changed without the tests on the real Rex
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:59:28Z'
updated_date: '2026-12-23T18:02:49Z'
field_updated_at:
  status: '2026-12-23T18:02:49.915Z'
  assignee: '2026-12-23T18:02:49.915Z'
  content: '2026-12-23T18:02:49.915Z'
labels: []
dependencies:
  - LENS-16
references:
  - specs/001-first-version/plan.md
priority: high
ordinal: 31000
workflow_history:
  - at: '2026-12-23T17:59:30Z'
    status: To Do
  - at: '2026-12-23T18:02:49Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The stand-in copies the scripts in Go and never runs them, so CI stays green when send.lua breaks. Ten faults planted in it all survived the normal tests, and nine were caught by the tests against the real Rex. It is the only code that types.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A normal test fails when any .lua file in internal/rex differs from the state for which the tests against the real Rex last passed
- [x] #2 One command runs those tests and records the new state, and it records nothing when they fail
- [x] #3 The failure says which command to run
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The record is a hash of each script, in internal/rex/testdata/scripts.sha256. Somebody can still write it by hand; this guards against forgetting, not against intent. A new version of Rex needs a run too, and nothing notices that by itself.
<!-- SECTION:NOTES:END -->
