---
id: LENS-25
title: Find out whether typing into a session at rest is safe
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:05:11Z'
updated_date: '2026-12-23T22:08:34Z'
field_updated_at:
  status: '2026-12-23T22:08:34.091Z'
  assignee: '2026-12-23T22:02:45.425Z'
  content: '2026-12-23T22:08:34.091Z'
labels: []
milestone: m-0
dependencies:
  - LENS-16
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: spike
ordinal: 23000
workflow_history:
  - at: '2026-12-23T17:05:13Z'
    status: To Do
  - at: '2026-12-23T22:02:45Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 3]}
  - at: '2026-12-23T22:08:34Z'
    from: In Progress
    status: Done
    checked: {ac: [4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A session can wake by itself, and "Merge #42" contains digits. The accepted risk covers prompts only. FR-015.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The maintainer said yes to the quota before a throwaway session starts
- [x] #2 The message box is captured empty, with a suggestion, with a draft of one and of several lines, with a pasted placeholder, scrolled and hidden
- [x] #3 The report says how often a box changes by itself, how long the gap is, including the wait before Enter, and what happens when a prompt opens in it
- [x] #4 The maintainer has decided whether the risk is acceptable
<!-- AC:END -->
