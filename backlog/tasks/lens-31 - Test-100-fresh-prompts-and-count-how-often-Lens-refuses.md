---
id: LENS-31
title: Test 100 fresh prompts and count how often Lens refuses
status: In Progress
assignee: []
created_date: '2026-12-23T17:05:26Z'
updated_date: '2026-12-24T13:38:45Z'
field_updated_at:
  content: '2026-12-24T13:38:45.356Z'
  status: '2026-12-24T13:38:45.356Z'
labels: []
milestone: m-0
dependencies:
  - LENS-10
  - LENS-24
  - LENS-27
  - LENS-28
  - LENS-30
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
ordinal: 29000
workflow_history:
  - at: '2026-12-23T17:05:28Z'
    status: To Do
  - at: '2026-12-24T13:38:45Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 6]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SC-001, SC-007 and SC-010.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The maintainer said yes to the quota first
- [x] #2 0 wrong answers in at least 100 fresh prompts of the real Claude Code
- [ ] #3 The maintainer has seen how often Lens refuses, and why, in their layouts on the computer and on the phone, folded and unfolded, and decided whether it is good enough
- [ ] #4 Each source was made to fail in turn, and Lens named it
- [ ] #5 Home as a whole matches the saved screens, and the plan lists each difference with its reason
- [x] #6 The test against the real Rex passes
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
175 fresh prompts on 2026-12-24: 157 answers sent, 0 wrong, 1 of them without a record to compare with. 16 of 115 were refused, 14 of them by faults of the reader that are fixed now. The numbers are in docs/reading-a-question.md. Still open: the maintainer decides whether it is good enough, the real sizes of the phone, criteria 4 and 5.
<!-- SECTION:NOTES:END -->
