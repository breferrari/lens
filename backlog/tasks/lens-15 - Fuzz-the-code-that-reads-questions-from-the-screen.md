---
id: LENS-15
title: Fuzz the code that reads questions from the screen
status: To Do
assignee: []
created_date: '2026-12-23T16:13:50Z'
updated_date: '2026-12-23T17:22:33Z'
field_updated_at:
  content: '2026-12-23T17:22:33.376Z'
labels: []
milestone: m-0
dependencies:
  - LENS-14
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
workflow_history:
  - at: '2026-12-23T17:04:45Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Waiting for: the Go code that reads a pane (invariants 1, 2 and 5). A wrong read could answer the wrong question, and odd screens are easy to miss by hand. Take it together with that code, not after it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A fuzz test feeds it any bytes: it never crashes, never hangs, and lets no escape code through
- [ ] #2 The captured real screens are its starting cases
- [ ] #3 Inputs that once broke it are kept in testdata and run with the normal tests
- [ ] #4 It covers invariants 1, 2 and 5: no odd screen leads to an offer that the rules forbid, or to an empty message box where there is a draft
<!-- AC:END -->
