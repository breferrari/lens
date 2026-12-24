---
id: LENS-13
title: Try the reading rules on sessions with the user's own setup
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:38Z'
updated_date: '2026-12-24T00:14:43Z'
field_updated_at:
  status: '2026-12-24T00:14:43.303Z'
  assignee: '2026-12-23T18:01:24.660Z'
  content: '2026-12-24T00:14:43.303Z'
labels: []
milestone: m-0
dependencies:
  - LENS-8
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: spike
ordinal: 12000
workflow_history:
  - at: '2026-12-23T17:04:40Z'
    status: To Do
  - at: '2026-12-23T18:01:24Z'
    from: To Do
    status: In Progress
    checked: {ac: [1]}
  - at: '2026-12-24T00:14:43Z'
    from: In Progress
    status: Done
    checked: {ac: [2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
All captures come from safe mode, without a status line, hooks or plugins. This finds out what those change before the reader is built on it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The maintainer said yes before their real sessions are read
- [x] #2 Nothing is sent, and only counts and reasons are kept, never a capture
- [x] #3 The report says how often the rules refuse and why, and whether lines outside the prompt change by themselves
- [x] #4 If the rules have to change, the report and the plan say how
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. A watcher that gets only the two calls that read, and keeps counts and reasons.
2. Watch the real sessions for some hours.
3. Report what the rules refuse and why, and change them where they are wrong.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The report is in docs/reading-a-question.md, under "Real sessions". Five prompts in some hours: four were offered, one was refused every time, and nothing inside a prompt changed by itself. Too few for a rate: that is LENS-31.
<!-- SECTION:NOTES:END -->
