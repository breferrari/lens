---
id: LENS-97
title: 'Show what a release brings: on the tile, before Install and after the update'
status: Done
assignee: []
created_date: '2026-12-26T22:12:00Z'
updated_date: '2026-12-27T11:12:03Z'
field_updated_at:
  content: '2026-12-26T22:59:41.370Z'
  status: '2026-12-27T11:12:03.886Z'
labels: []
dependencies: []
ordinal: 87000
workflow_history:
  - at: '2026-12-26T22:12:05Z'
    status: To Do
  - at: '2026-12-26T22:59:41Z'
    checked: {ac: [1, 2, 3, 4, 5, 6, 7]}
  - at: '2026-12-27T11:12:03Z'
    from: To Do
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Decided by the maintainer after the first real update: the tile said only that a version is out, and after the restart nothing said what is new. The release has a signed file of notes that Lens never reads. Three places. On the tile on Home, the headline beside the version; the short word in the header stays. On the page before Install, the notes of every release between the one that runs and the newest, by release with its headline, then New, Better, Fixed, with those that need the user first and marked; a Lens built from the source shows the newest release only; the page scrolls and Install stays in reach. After the restart, one line on Home where the tile was, Updated to the version with its headline; a tap opens the same notes; it goes once opened or dismissed and does not come back at the next start. The new Lens is told in the restart that an update started it and from which version; it does not guess. This is criterion 8 of LENS-65 and more.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Lens shows notes only from a file of notes whose checksum is in a SHA256SUMS with a good signature
- [x] #2 If that file is missing, unreadable or does not match, the tile and Install work as before and Lens says nothing of notes
- [x] #3 The tile on Home has the headline beside the version
- [x] #4 The page before Install has the notes of every release between this one and the newest, and Install is in reach without scrolling to the end
- [x] #5 After an update Home says once to which version it was updated, a tap opens the notes, and it does not come back at the next start
- [x] #6 Looking for a release downloads no program
- [x] #7 Text from the file is shown as text only, without control characters, and the log has only counts and versions
<!-- AC:END -->
