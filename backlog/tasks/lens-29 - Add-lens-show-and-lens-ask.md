---
id: LENS-29
title: Add lens show and lens ask
status: To Do
assignee: []
created_date: '2026-12-23T17:05:21Z'
labels: []
milestone: m-0
dependencies:
  - LENS-20
  - LENS-26
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 27000
workflow_history:
  - at: '2026-12-23T17:05:23Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-028 to FR-030, story 8, and the contract for commands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Both work as in the contract, with --title and with pictures as options, and fail when Lens is not running
- [ ] #2 An answer goes only to the asking session, at rest, after two taps, and Type it types without sending
- [ ] #3 TestInvariant7: only the same user can reach Lens
- [ ] #4 A question that is being answered is never replaced
<!-- AC:END -->
