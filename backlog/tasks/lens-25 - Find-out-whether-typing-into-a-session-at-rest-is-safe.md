---
id: LENS-25
title: Find out whether typing into a session at rest is safe
status: To Do
assignee: []
created_date: '2026-12-23T17:05:11Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A session can wake by itself, and "Merge #42" contains digits. The accepted risk covers prompts only. FR-015.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The maintainer said yes to the quota before a throwaway session starts
- [ ] #2 The message box is captured empty, with a suggestion, with a draft of one and of several lines, with a pasted placeholder, scrolled and hidden
- [ ] #3 The report says how often a box changes by itself, how long the gap is, including the wait before Enter, and what happens when a prompt opens in it
- [ ] #4 The maintainer has decided whether the risk is acceptable
<!-- AC:END -->
