---
id: LENS-16
title: Send only if nothing changed
status: To Do
assignee: []
created_date: '2026-12-23T17:04:46Z'
labels: []
milestone: m-0
dependencies:
  - LENS-8
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
ordinal: 14000
workflow_history:
  - at: '2026-12-23T17:04:48Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
One Rex script checks and sends, because the gap is then about 0.3 ms instead of 33. The stand-in cannot run the script, so the same tests run against the real Rex too. FR-032, FR-034.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestInvariant1: nothing is typed when the record or the marked lines differ, or the lines are missing, cut off or there twice
- [ ] #2 A change outside the marked lines does not stop it
- [ ] #3 The input is typed exactly once and never appears in the list of running programs
- [ ] #4 The same tests pass on the stand-in and, in a scratch pane without an agent, on the real Rex
- [ ] #5 With LENS_DRY every check runs, and the file gets what would have been typed
<!-- AC:END -->
