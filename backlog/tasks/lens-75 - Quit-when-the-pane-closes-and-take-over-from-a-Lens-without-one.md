---
id: LENS-75
title: Quit when the pane closes and take over from a Lens without one
status: Done
assignee: []
created_date: '2026-12-25T22:58:18Z'
updated_date: '2026-12-25T23:43:50Z'
field_updated_at:
  status: '2026-12-25T23:24:32.061Z'
  content: '2026-12-25T23:43:50.821Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 69000
workflow_history:
  - at: '2026-12-25T22:58:20Z'
    status: To Do
  - at: '2026-12-25T23:24:32Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer closed the pane of a Lens from outside. Its process stayed, with nothing to draw on, and every later start refused because 'a Lens pane is already running', with no Lens to be seen. Why it stayed is not known yet and is to be found out first. The spec changes in two places, 'Lens is started twice' and the row about 'lens' in the commands: a Lens without a pane is not already running.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 It is known why the process stayed after its pane was closed, and a test shows it
- [x] #2 Lens ends cleanly, as on quit, when its terminal goes away: on a hangup, or when its input or output is closed
- [x] #3 A new start takes over from a Lens that has no pane any more, without asking
- [x] #4 How Lens tells that does not depend on one terminal only
- [x] #5 A Lens that is alive in a pane is left alone. The second start says where that one is, and offers to go there where the terminal can do that
- [x] #6 The spec and the page about using Lens say so
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Why it stayed: when a person closes a pane, Rex takes it out of every window but holds it for about a minute so that the close can be undone. The program keeps its terminal and gets no hangup. Lens already ended on a hangup and on closed input (TestThePaneIsUsableAgain). Now a second start asks the running one. That one ends only if it knew its pane, two lists of the terminal a second apart lack it, and the terminal itself says that the pane is gone: TestInvariant7OnlyALensWhosePaneIsGoneEnds, TestInvariant7ALensWithoutAPaneMakesRoom, TestASecondStart. It uses only what every terminal offers: its list of panes and reading one.
<!-- SECTION:FINAL_SUMMARY:END -->
