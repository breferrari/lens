---
id: LENS-8
title: Show running sessions on Home, through every part
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:24Z'
updated_date: '2026-12-23T17:40:19Z'
field_updated_at:
  status: '2026-12-23T17:40:19.664Z'
  assignee: '2026-12-23T17:07:05.958Z'
  content: '2026-12-23T17:40:19.664Z'
labels: []
milestone: m-0
dependencies:
  - LENS-5
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
ordinal: 8000
workflow_history:
  - at: '2026-12-23T17:04:26Z'
    status: To Do
  - at: '2026-12-23T17:07:05Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T17:40:18Z'
    checked: {ac: [1, 2, 3, 4, 5, 6]}
  - at: '2026-12-23T17:40:19Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A thin slice through every part of the plan, so the borders are tested before there is much code behind them. FR-031, FR-033 to FR-035, story 9.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Home lists the three sessions of the invented world with name, state and last message. The parts of Home that exist match the saved screens, and the plan lists each difference with its reason
- [x] #2 A test fails when a part imports something the plan does not allow
- [x] #3 Rex and the invented second terminal pass the same tests in internal/terminaltest, as far as this task needs them
- [x] #4 A session that asks shows as waiting on the terminal without Status, with the reason why it cannot be answered there
- [x] #5 TestInvariant3, 8, 9 and 10 pass: a pane only when certain, a failed source is not an empty list, no modules, only internal/rex talks to Rex
- [x] #6 TestInvariant5: names and messages are shown without control codes, and the output drops any that are left, for every screen
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. The core: placing sessions, abilities, sources that fail.
2. Rex through one script, Claude Code through its files, the contract tests and the invented second terminal.
3. Home for sessions, the output, and main.
4. The test for who may import whom.
5. Compare with the saved screens of LENS-5.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Every rex command that attaches to a session also causes client events in it. The loop (LENS-9) has to ignore them.
The tests against the real Rex run by hand: go test -tags realrex ./internal/rex

Home is compared piece by piece, because pull requests and the other parts are not there yet and would push the rest down. What a waiting session asks comes with LENS-12, and how many pull requests are ready with LENS-23. LENS-31 compares Home as a whole.
<!-- SECTION:NOTES:END -->
