---
id: LENS-9
title: Run as a pane with taps, keys and the bar
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:27Z'
updated_date: '2026-12-23T17:18:45Z'
field_updated_at:
  status: '2026-12-23T17:18:45.805Z'
  assignee: '2026-12-23T17:18:45.805Z'
labels: []
milestone: m-0
dependencies:
  - LENS-8
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
ordinal: 9000
workflow_history:
  - at: '2026-12-23T17:04:29Z'
    status: To Do
  - at: '2026-12-23T17:18:45Z'
    from: To Do
    status: In Progress
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
One goroutine owns the screen and the state. The bar gets a seventh button, Next, so it has to be tried on a phone before more is built on it. FR-005, FR-017, FR-018, FR-042.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every button and key of the bar works, and Quit Lens is at the end of Home
- [ ] #2 Only cells that changed are written, and nothing moves under a finger that is down
- [ ] #3 TestInvariant12: a tap within 350 ms after a move does nothing, and Lens says so
- [ ] #4 TestInvariant7: the socket is private, a second Lens says that one is running, and a socket left by a crash is replaced
- [ ] #5 The terminal is usable again after quitting and after a crash
- [ ] #6 The maintainer has tapped the bar on the phone and accepted it, or Next has moved
<!-- AC:END -->
