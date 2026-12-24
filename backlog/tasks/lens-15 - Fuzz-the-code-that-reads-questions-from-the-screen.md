---
id: LENS-15
title: Fuzz the code that reads questions from the screen
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T16:13:50Z'
updated_date: '2026-12-23T18:01:42Z'
field_updated_at:
  status: '2026-12-23T18:01:42.442Z'
  assignee: '2026-12-23T17:39:59.891Z'
  content: '2026-12-23T18:01:42.442Z'
labels: []
milestone: m-0
dependencies:
  - LENS-14
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
workflow_history:
  - at: '2026-12-23T17:04:45Z'
    status: To Do
  - at: '2026-12-23T17:39:59Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T18:01:42Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Waiting for: the Go code that reads a pane (invariants 1, 2 and 5). A wrong read could answer the wrong question, and odd screens are easy to miss by hand. Take it together with that code, not after it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A fuzz test feeds it any bytes: it never crashes, never hangs, and lets no escape code through
- [x] #2 The captured real screens are its starting cases
- [x] #3 Inputs that once broke it are kept in testdata and run with the normal tests
- [x] #4 It covers invariants 1, 2 and 5 for prompts: no odd screen leads to an offer that the rules forbid
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. FuzzAnyScreen: any screen, record and session, starting from the captures. A checker reads the screen by its own means, without the reader's helpers, and says what every offer must satisfy.
2. FuzzDamagedCapture: changes good captures as real life does (lines gone, twice, cut, overdrawn, scrolled, resized, a status line, an older prompt above). A key may never come to mean something else than on the undamaged screen.
3. A time limit per input, so that a slow or hanging input fails and is kept.
4. What breaks the reader is fixed in internal/claude/prompt.go, each with its input in testdata/fuzz first. When in doubt, refuse. What index.json offers stays offered.
5. Fuzz for about 10 minutes over both targets, with at most half the processors.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Evidence. 1: FuzzAnyScreen and FuzzDamagedCapture, each run for 3.5 minutes at the end with nothing found (6 million and 1.5 million inputs). An input over two seconds fails. 2: both start from the captures. 3: internal/claude/testdata/fuzz, and in plain words TestScreensThatOnceMisled and TestInvariant4DamagedFolderIsNotOffered. 4: the function wrong in fuzz_test.go checks every offer without the reader's helpers.

What was wrong and is fixed: a shell prompt with three rows was offered, so 3 could be "No" on screen and auto mode in truth; a damaged folder was offered as another folder; missing lines of a file, a missing request for a page, remains of another prompt and unseen characters went unnoticed.

Decided: the folder of a shell permission is offered only if it is the session's folder. A shell prompt with another number of rows than in the captures is refused. LENS-13 should count both.

Still unseen, because nothing on screen tells: a line gone from the arguments of a tool or from a description, the last lines of a file, a gap between removed and added lines, and an older prompt for the same tool while nothing of the new one is drawn.
<!-- SECTION:NOTES:END -->
