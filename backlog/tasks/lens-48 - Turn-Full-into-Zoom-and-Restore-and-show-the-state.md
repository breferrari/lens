---
id: LENS-48
title: Turn Full into Zoom and Restore, and show the state
status: Done
assignee: []
created_date: '2026-12-24T22:03:52Z'
updated_date: '2026-12-26T22:11:23Z'
field_updated_at:
  content: '2026-12-26T22:11:23.206Z'
  status: '2026-12-26T22:11:23.206Z'
labels: []
dependencies: []
type: enhancement
ordinal: 44000
workflow_history:
  - at: '2026-12-24T22:03:54Z'
    status: In Progress
  - at: '2026-12-24T22:03:55Z'
    checked: {ac: [1, 2, 3]}
  - at: '2026-12-26T14:50:28Z'
    checked: {ac: [4]}
  - at: '2026-12-26T22:11:23Z'
    from: In Progress
    status: Done
    checked: {ac: [5]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer decided it on 2026-12-24: the button that fills the window with Lens shows whether it does, in Rex's own words. It has to be right after a zoom from Rex itself or from another device too, so the state comes from Rex.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The button reads Zoom and is not lit, or reads Restore with arrows pointing inward and is lit as Follow is, with five buttons in one row at 40, 46 and 95 columns
- [x] #2 A zoom or a restore from elsewhere is shown when Rex tells it, in the invented world and in the tests of the loop
- [x] #3 A tap does what the button says, also when the state changed just before
- [x] #4 tools/test-rex passes on the real Rex, with a zoom from another program
- [x] #5 Tried in the Rex app on the computer and on the phone: a zoom by its own control changes the button on both
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
tools/test-rex passed on the real Rex on 2026-12-26, with the zoom from another program, after the maintainer's yes.

2026-12-26, the maintainer on the tasks that needed a try on the phone: "i have tried them all in my phone and they work".
<!-- SECTION:NOTES:END -->
