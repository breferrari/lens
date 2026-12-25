---
id: LENS-75
title: Quit when the pane closes and take over from a Lens without one
status: To Do
assignee: []
created_date: '2026-12-25T22:58:18Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 69000
workflow_history:
  - at: '2026-12-25T22:58:20Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer closed the pane of a Lens from outside. Its process stayed, with nothing to draw on, and every later start refused because 'a Lens pane is already running', with no Lens to be seen. Why it stayed is not known yet and is to be found out first. The spec changes in two places, 'Lens is started twice' and the row about 'lens' in the commands: a Lens without a pane is not already running.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 It is known why the process stayed after its pane was closed, and a test shows it
- [ ] #2 Lens ends cleanly, as on quit, when its terminal goes away: on a hangup, or when its input or output is closed
- [ ] #3 A new start takes over from a Lens that has no pane any more, without asking
- [ ] #4 How Lens tells that does not depend on one terminal only
- [ ] #5 A Lens that is alive in a pane is left alone. The second start says where that one is, and offers to go there where the terminal can do that
- [ ] #6 The spec and the page about using Lens say so
<!-- AC:END -->
