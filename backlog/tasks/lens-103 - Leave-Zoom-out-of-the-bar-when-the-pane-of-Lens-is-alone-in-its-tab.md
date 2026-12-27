---
id: LENS-103
title: Leave Zoom out of the bar when the pane of Lens is alone in its tab
status: In Progress
assignee: []
created_date: '2026-12-27T11:26:17Z'
updated_date: '2026-12-27T11:37:30Z'
field_updated_at:
  status: '2026-12-27T11:37:30.002Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When the pane of Lens is the only pane of its tab, Zoom can change nothing: a tap answers that the pane is as large as before. The maintainer asked whether the button should be there at all in that case. It should not. If Lens cannot learn from the terminal whether its pane is alone, say so before building. Nothing else about Zoom or Restore changes. The maintainer sees it before it is final.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 When the pane of Lens is the only pane of its tab, the bar has no Zoom button, and the other buttons keep the bar and spread over it
- [ ] #2 When a second pane appears in the tab, the button comes back, without a restart
- [ ] #3 When Lens is alone again, the button goes again, without a restart
- [ ] #4 Where Lens cannot learn whether its pane is alone, the button stays
- [ ] #5 The maintainer has seen it
<!-- AC:END -->
