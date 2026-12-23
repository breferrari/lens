---
id: LENS-14
title: Read a prompt from the record and the screen
status: To Do
assignee: []
created_date: '2026-12-23T17:04:40Z'
labels: []
milestone: m-0
dependencies:
  - LENS-13
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
ordinal: 13000
workflow_history:
  - at: '2026-12-23T17:04:42Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The rules in docs/reading-a-question.md. It never talks to a terminal. FR-006, FR-008, FR-009.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every capture in internal/world/testdata gives what index.json says
- [ ] #2 It marks the lines that must not change before sending, and none of the lines outside the prompt
- [ ] #3 Every answer to a permission prompt other than yes and no is marked as lasting, with its whole rule
- [ ] #4 TestInvariant5: no control code gets through
<!-- AC:END -->
