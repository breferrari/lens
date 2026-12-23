---
id: LENS-31
title: Test 100 fresh prompts and count how often Lens refuses
status: To Do
assignee: []
created_date: '2026-12-23T17:05:26Z'
updated_date: '2026-12-23T17:22:47Z'
field_updated_at:
  content: '2026-12-23T17:22:47.897Z'
labels: []
milestone: m-0
dependencies:
  - LENS-11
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SC-001, SC-007 and SC-010.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The maintainer said yes to the quota first
- [ ] #2 0 wrong answers in at least 100 fresh prompts of the real Claude Code
- [ ] #3 The maintainer has seen how often Lens refuses, and why, in their layouts on the computer and on the phone, folded and unfolded, and decided whether it is good enough
- [ ] #4 Each source was made to fail in turn, and Lens named it
- [ ] #5 The test against the real Rex passes, and idle CPU is still under the limit
- [ ] #6 Home as a whole matches the saved screens, and the plan lists each difference with its reason
<!-- AC:END -->
