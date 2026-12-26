---
id: LENS-69
title: Let the header say how every section stands
status: Done
assignee: []
created_date: '2026-12-25T15:57:27Z'
updated_date: '2026-12-26T03:12:58Z'
field_updated_at:
  status: '2026-12-26T03:12:58.838Z'
  content: '2026-12-25T23:37:26.302Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 63000
workflow_history:
  - at: '2026-12-25T15:57:30Z'
    status: To Do
  - at: '2026-12-25T18:08:35Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 3, 5]}
  - at: '2026-12-25T23:37:26Z'
    checked: {ac: [4]}
  - at: '2026-12-26T03:12:58Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The header counts in plain text today. The maintainer decided that each count looks like the section it belongs to. Its signs follow what a sign does by its motion, once that is built.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every count has the sign and the colour of its section: waits on you, failing, ready, running and working
- [x] #2 Beside the first one stands who waits and for how long
- [x] #3 A third row beside the logo has what is quiet: finished sessions, tasks in progress and worktrees that are left over
- [x] #4 At the right stands an update that is ready, and when Lens looked last
- [x] #5 On a phone the counts are one short row of signs
<!-- AC:END -->
