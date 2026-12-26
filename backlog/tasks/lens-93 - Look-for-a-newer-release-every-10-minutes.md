---
id: LENS-93
title: Look for a newer release every 10 minutes
status: Done
assignee: []
created_date: '2026-12-26T22:06:39Z'
updated_date: '2026-12-26T22:06:53Z'
field_updated_at:
  status: '2026-12-26T22:06:53.529Z'
  content: '2026-12-26T22:06:53.529Z'
labels: []
dependencies: []
ordinal: 83000
workflow_history:
  - at: '2026-12-26T22:06:44Z'
    status: To Do
  - at: '2026-12-26T22:06:53Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lens is made to be kept open. With a look every hour, a Lens that was open saw a new release up to an hour late: at the first real update it had looked 32 minutes before the release was published, and showed the tile only after a restart. The maintainer decided on every 10 minutes. Nothing else changes: it looks at the start and while Home can be seen, there is no button to look now, and the wait after a look that failed stays 10 minutes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A Lens that stays open on Home shows a release within about 10 minutes of it being published
- [x] #2 It still looks only while Home can be seen
- [x] #3 The guide and the plan name the 10 minutes
<!-- AC:END -->
