---
id: LENS-80
title: Fix the tests that tap on Home too early or never
status: Done
assignee: []
created_date: '2026-12-26T15:21:10Z'
updated_date: '2026-12-26T15:21:15Z'
field_updated_at:
  status: '2026-12-26T15:21:15.823Z'
  content: '2026-12-26T15:21:15.823Z'
labels: []
dependencies: []
ordinal: 73000
workflow_history:
  - at: '2026-12-26T15:21:14Z'
    status: To Do
  - at: '2026-12-26T15:21:15Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tests of the whole of Lens failed on a busy machine, once on GitHub and several at once on the Mac, each after waiting 90 seconds for a page. Two causes. One: six tests tapped a card or the tile of a release by its row before the tasks and the pull requests were there, which move those rows, so the tap went to another card. Two: the helper that taps waited until Lens had written nothing more, and Home moves 30 times a second, so on a slow machine the tap was never sent. Neither is in Lens.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each of the six tests waits until Home has the pull requests and the tasks before its first tap
- [x] #2 The helper reads all that Lens wrote and then looks, and does not wait for Lens to be silent
- [x] #3 No wait is longer than before, and Lens itself is unchanged
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Shown with the root package under the race detector beside 60 programs that only use the processor: seven tests failed before the helper was changed, each without a tap sent and without a tap in the log of Lens, and none after. The first cause was seen in one run: the tile of the release stood at row 18 before the tasks were there, and at row 21 after.
<!-- SECTION:NOTES:END -->
