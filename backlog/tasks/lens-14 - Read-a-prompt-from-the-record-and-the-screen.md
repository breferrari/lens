---
id: LENS-14
title: Read a prompt from the record and the screen
status: To Do
assignee: []
created_date: '2026-12-23T17:04:40Z'
updated_date: '2026-12-23T17:16:43Z'
field_updated_at:
  content: '2026-12-23T17:16:43.801Z'
labels: []
milestone: m-0
dependencies:
  - LENS-8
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The rules are provisional until LENS-13 has tried them on the user's own setup. LENS-17, the first task that sends a prompt's answer, waits for LENS-13.
<!-- SECTION:NOTES:END -->
