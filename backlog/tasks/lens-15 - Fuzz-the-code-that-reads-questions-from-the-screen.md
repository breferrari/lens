---
id: LENS-15
title: Fuzz the code that reads questions from the screen
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-23T16:13:50Z'
updated_date: '2026-12-23T17:39:59Z'
field_updated_at:
  content: '2026-12-23T17:39:59.891Z'
  status: '2026-12-23T17:39:59.891Z'
  assignee: '2026-12-23T17:39:59.891Z'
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
  - at: '2026-12-23T17:39:59Z'
    from: To Do
    status: In Progress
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
- [ ] #4 It covers invariants 1, 2 and 5 for prompts: no odd screen leads to an offer that the rules forbid
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. FuzzAnyScreen: any screen, record and session, starting from the captures. A checker reads the screen by its own means, without the reader's helpers, and says what every offer must satisfy.
2. FuzzDamagedCapture: changes good captures as real life does (lines gone, twice, cut, overdrawn, scrolled, resized, a status line, an older prompt above). A key may never come to mean something else than on the undamaged screen.
3. A time limit per input, so that a slow or hanging input fails and is kept.
4. What breaks the reader is fixed in internal/claude/prompt.go, each with its input in testdata/fuzz first. When in doubt, refuse. What index.json offers stays offered.
5. Fuzz for about 10 minutes over both targets, with at most half the processors.
<!-- SECTION:PLAN:END -->
