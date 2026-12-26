---
id: LENS-9
title: Run as a pane with taps, keys and the bar
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:27Z'
updated_date: '2026-12-26T22:11:20Z'
field_updated_at:
  status: '2026-12-26T22:11:20.360Z'
  assignee: '2026-12-23T17:18:45.805Z'
  content: '2026-12-26T22:11:20.360Z'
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
  - at: '2026-12-23T17:37:44Z'
    checked: {ac: [1, 2, 3, 4, 5, 6]}
  - at: '2026-12-26T22:11:20Z'
    from: In Progress
    status: Done
    checked: {ac: [7]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
One goroutine owns the screen and the state. The bar gets a seventh button, Next, so it has to be tried on a phone before more is built on it. FR-005, FR-017, FR-018, FR-042.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every button and key works as far as what it does exists: Back, Next, Home, Up, Down and Full, with the keys for them, and scrolling with a finger, the wheel, the arrow keys, k and j. Follow is off and says why (LENS-28). Quit Lens is at the end of Home
- [x] #2 Only cells that changed are written, and nothing moves under a finger that is down
- [x] #3 TestInvariant12: a tap within 350 ms after a move does nothing, and Lens says so
- [x] #4 TestInvariant7: the socket is private, a second Lens says that one is running, and a socket left by a crash is replaced
- [x] #5 The terminal is usable again after quitting and after a crash
- [x] #6 LENS_SOCK names another place for the socket
- [x] #7 The maintainer has tapped the bar on the phone and accepted it, or Next has moved
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The seventh criterion waits for the maintainer: they try the bar on the phone. Work goes on with the bar as planned.
A tap within 350 ms after anything above the bar moved is refused, also when the user moved it. A button of the bar is refused only if it became another one, because the bar stays in its place.
A finger that is silent for 10 seconds counts as lifted. Otherwise a lift that nobody saw would stop the screen for good.
The terminal is asked only when a session file changed, or every 20 seconds. Events of Rex come with LENS-12.
Text that is pasted into the pane of Lens presses no buttons.

To judge on the phone: in a pane of less than 50 columns the bar has no Follow, Next, Full or Up.

2026-12-26, the maintainer on the tasks that needed a try on the phone: "i have tried them all in my phone and they work".
<!-- SECTION:NOTES:END -->
