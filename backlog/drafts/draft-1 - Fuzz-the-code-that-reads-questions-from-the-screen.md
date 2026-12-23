---
id: DRAFT-1
title: Fuzz the code that reads questions from the screen
status: Draft
assignee: []
created_date: '2026-12-23T16:13:50Z'
labels: []
dependencies: []
priority: high
type: task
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
<!-- AC:END -->
