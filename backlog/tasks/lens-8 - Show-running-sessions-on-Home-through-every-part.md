---
id: LENS-8
title: Show running sessions on Home, through every part
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:24Z'
updated_date: '2026-12-23T17:14:17Z'
field_updated_at:
  status: '2026-12-23T17:07:05.958Z'
  assignee: '2026-12-23T17:07:05.958Z'
  content: '2026-12-23T17:14:17.763Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A thin slice through every part of the plan, so the borders are tested before there is much code behind them. FR-031, FR-033 to FR-035, story 9.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Home lists the three sessions of the invented world with name, state and last message, and matches the saved screens where the plan names no difference
- [ ] #2 A test fails when a part imports something the plan does not allow
- [ ] #3 Rex and the invented second terminal pass the same tests in internal/terminaltest, as far as this task needs them
- [ ] #4 A session that asks shows as waiting on the terminal without Status, with the reason why it cannot be answered there
- [ ] #5 TestInvariant3, 8, 9 and 10 pass: a pane only when certain, a failed source is not an empty list, no modules, only internal/rex talks to Rex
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
<!-- SECTION:NOTES:END -->
