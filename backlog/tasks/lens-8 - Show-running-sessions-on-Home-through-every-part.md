---
id: LENS-8
title: Show running sessions on Home, through every part
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:24Z'
updated_date: '2026-12-23T17:07:05Z'
field_updated_at:
  status: '2026-12-23T17:07:05.958Z'
  assignee: '2026-12-23T17:07:05.958Z'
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
