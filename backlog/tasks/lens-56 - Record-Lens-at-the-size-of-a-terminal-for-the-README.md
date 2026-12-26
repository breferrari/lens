---
id: LENS-56
title: Record Lens at the size of a terminal for the README
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-25T12:38:26Z'
updated_date: '2026-12-26T14:50:39Z'
field_updated_at:
  status: '2026-12-26T14:50:39.414Z'
  assignee: '2026-12-25T13:17:40.605Z'
  content: '2026-12-26T14:50:28.891Z'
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
  - at: '2026-12-25T18:04:41Z'
    checked: {ac: [1, 2, 4, 5, 6]}
  - at: '2026-12-26T14:50:28Z'
    checked: {ac: [7]}
  - at: '2026-12-26T14:50:39Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The README has one still of Home and two recordings, both as wide as a phone. So nobody sees Lens move where it is mostly used: as a pane beside the sessions. This adds one recording at that width, not a wide twin of each phone recording. It waits for the new card of a session, which it shows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One recording at about 137 columns shows a longer flow: Home at rest, a question answered, a permission given, a pull request whose checks pass and its page without merging, the board of a project with one task, and Home again
- [x] #2 Every tap has the mark, and no page rests longer than its main line needs. It takes 20 to 25 seconds
- [x] #3 tools/pictures makes it from a file of steps, like the others
- [x] #4 Two sessions at work do not say the same
- [x] #5 The pull request says what it weighs. The two phone recordings stay as short as they are
- [x] #6 It stands in the README above or beside the still of Home, and the pull request says why there
- [x] #7 The maintainer looked at it before the pull request
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The maintainer looked at the recording on 2026-12-26 and said it looks good. On the page of the repository Safari had shown none of it, which LENS-79 fixes.
<!-- SECTION:NOTES:END -->
