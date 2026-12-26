---
id: LENS-96
title: Decide how wide the last text of a session is
status: To verify
assignee: []
created_date: '2026-12-26T22:11:55Z'
updated_date: '2026-12-26T23:32:57Z'
field_updated_at:
  content: '2026-12-26T23:32:57.496Z'
  status: '2026-12-26T23:32:57.496Z'
labels: []
dependencies: []
ordinal: 86000
workflow_history:
  - at: '2026-12-26T22:11:59Z'
    status: To Do
  - at: '2026-12-26T23:32:57Z'
    from: To Do
    status: To verify
    checked: {ac: [2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seen by the maintainer on v0.2.0: the text under IT LAST SAID ends at about two thirds of a wide page, while the cards above and below use the whole width. It is deliberate: a text that is read from its first line to its last is at most 94 columns wide, one number in the drawing of the session page, also used for the page of a task. The maintainer decides whether it stays.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The maintainer has decided whether the last text keeps its reading width or takes the whole page
- [x] #2 On a wide page the tiles stand beside the text, which keeps its measure; on a narrow one the page is one column as before
- [ ] #3 The maintainer has seen it at a wide and a narrow width
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-26, ruled by the coordinator on the maintainer's word to decide what is best, to be shown to them built: the measure of 94 columns stays. What looked odd was the empty third beside a narrow text under cards of the whole width. Where the page is wide enough for the text at its measure and a column of tiles, the tiles of the page (worktree, pull request, task) stand in a column to the right of what was said, from the same top row, and the buttons of a session that waits stand under the text. Narrower, one column as today. The header card keeps the whole width. Whether the same fits the page of a task is to be looked at, not built.

Built: from 136 columns on, which is the text at its measure with its margins and 40 columns for a tile. The page of a task was looked at and not changed: on a wide pane it already has its lists beside its text. Open for the maintainer: to see it at a wide and a narrow width.
<!-- SECTION:NOTES:END -->
