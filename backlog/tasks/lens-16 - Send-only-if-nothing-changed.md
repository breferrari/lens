---
id: LENS-16
title: Send only if nothing changed
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:46Z'
updated_date: '2026-12-23T17:41:24Z'
field_updated_at:
  status: '2026-12-23T17:41:24.187Z'
  assignee: '2026-12-23T17:25:15.027Z'
  content: '2026-12-23T17:41:24.187Z'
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
  - at: '2026-12-23T17:25:15Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T17:41:24Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
One Rex script checks and sends, because the gap is then about 0.3 ms instead of 33. The stand-in cannot run the script, so the same tests run against the real Rex too. FR-032, FR-034.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestInvariant1: nothing is typed when the record or the marked lines differ, or the lines are missing, cut off or there twice
- [x] #2 A change outside the marked lines does not stop it
- [x] #3 The input is typed exactly once and never appears in the list of running programs
- [x] #4 The same tests pass on the stand-in and, in a scratch pane without an agent, on the real Rex
- [x] #5 With LENS_DRY every check runs, and the file gets what would have been typed
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. The contract tests first: a program that a test can steer, and cases for rules 1 to 8 that concern this task. They run on the stand-in, the invented terminal and the real Rex.
2. Look and SendIf on core.Terminal. The outcomes are sent, changed, failed (nothing was typed, with the reason) and unclear (not known whether it arrived). Unclear is the zero value.
3. Two scripts in internal/rex that share one piece: finding the visible rows. Screen first, then the record, then the key.
4. A text with control codes in it is refused, because a line end would press Enter. Between a text and Enter the script waits 300 ms and reads the record again.
5. LENS_DRY becomes a field of rex.Terminal: the same script with the write left out, then the file.
6. The race of the research again, with and without comparing the lines.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestInvariant1RexSendsOnlyIfNothingChanged and TestInvariant1RealRexSendsOnlyIfNothingChanged hold criteria 1 and 2, TestRexPassesTheContract and TestRealRexPassesTheContract criteria 3 and 4, TestDry and TestRealRexDry criterion 5.
Taking one check at a time out of the scripts made the real Rex tests fail each time.
The race of the research again: 5 of 1069 answers on the wrong question with the finished code, 4 of 532 without comparing the lines.
A pane can have two records while a subagent asks (found in LENS-14). The one that asks counts.
<!-- SECTION:NOTES:END -->
