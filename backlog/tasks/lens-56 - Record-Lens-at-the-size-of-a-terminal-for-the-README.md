---
id: LENS-56
title: Record Lens at the size of a terminal for the README
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-25T12:38:26Z'
updated_date: '2026-12-25T13:20:08Z'
field_updated_at:
  status: '2026-12-25T13:17:40.605Z'
  assignee: '2026-12-25T13:17:40.605Z'
  content: '2026-12-25T13:20:08.311Z'
labels: []
dependencies:
  - LENS-55
references:
  - docs/pictures
ordinal: 51000
workflow_history:
  - at: '2026-12-25T12:38:28Z'
    status: To Do
  - at: '2026-12-25T13:17:40Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T13:20:08Z'
    checked: {ac: [1, 2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The README has one still of Home and two recordings, both as wide as a phone. So nobody sees Lens move where it is mostly used: as a pane beside the sessions. This adds one recording at that width, not a wide twin of each phone recording. It waits for the new card of a session, which it shows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One recording at about 137 columns shows Home with a pull request whose checks run and a session that asks, a tap on answer with the mark, the answer, and Home again once the session works
- [x] #2 tools/pictures makes it from a file of steps, like the others
- [ ] #3 Its size is near that of the two phone recordings, and the pull request says what it weighs
- [ ] #4 It stands in the README above or beside the still of Home, and the pull request says why there
- [ ] #5 The maintainer looked at it before the pull request
<!-- AC:END -->
