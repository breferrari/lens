---
id: LENS-103
title: Leave Zoom out of the bar when the pane of Lens is alone in its tab
status: To verify
assignee: []
created_date: '2026-12-27T11:26:17Z'
updated_date: '2026-12-27T12:28:49Z'
field_updated_at:
  status: '2026-12-27T11:40:58.550Z'
  content: '2026-12-27T12:28:49.625Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 93000
workflow_history:
  - at: '2026-12-27T11:26:19Z'
    status: To Do
  - at: '2026-12-27T11:37:30Z'
    from: To Do
    status: In Progress
  - at: '2026-12-27T11:40:58Z'
    from: In Progress
    status: To verify
    checked: {ac: [1, 2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When the pane of Lens is the only pane of its tab, Zoom can change nothing: a tap answers that the pane is as large as before. The maintainer asked whether the button should be there at all in that case. It should not. If Lens cannot learn from the terminal whether its pane is alone, say so before building. Nothing else about Zoom or Restore changes. The maintainer sees it before it is final.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When the pane of Lens is the only pane of its tab, the bar has no Zoom button, and the other buttons keep the bar and spread over it
- [x] #2 When a second pane appears in the tab, the button comes back, without a restart
- [x] #3 When Lens is alone again, the button goes again, without a restart
- [x] #4 Where Lens cannot learn whether its pane is alone, the button stays
- [ ] #5 The maintainer has seen it
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
To try: start Lens in a tab of its own and look at the bar: Back, Next, Home and Follow, and no Zoom. Split the tab and look again: Zoom is back. Close the other pane: it is gone again. The count of the panes is in panes.lua, which only the real Rex runs, and tools/test-rex passed on the real Rex on 2026-12-27, with the new test TestRealRexSaysWhichPaneIsAlone.
<!-- SECTION:NOTES:END -->
