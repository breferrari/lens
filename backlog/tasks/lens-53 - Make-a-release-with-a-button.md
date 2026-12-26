---
id: LENS-53
title: Make a release with a button
status: To verify
assignee:
  - '@breferrari'
created_date: '2026-12-25T08:57:58Z'
updated_date: '2026-12-26T22:47:55Z'
field_updated_at:
  status: '2026-12-26T22:47:55.392Z'
  assignee: '2026-12-25T08:58:15.672Z'
  content: '2026-12-26T03:14:25.008Z'
labels: []
dependencies: []
references:
  - docs/releasing.md
ordinal: 47000
workflow_history:
  - at: '2026-12-25T08:58:00Z'
    status: To Do
  - at: '2026-12-25T08:58:15Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T09:35:07Z'
    checked: {ac: [1, 2, 3, 6]}
  - at: '2026-12-26T03:14:25Z'
    checked: {ac: [7]}
  - at: '2026-12-26T22:47:55Z'
    from: In Progress
    status: To verify
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A release is a tag that the maintainer types by hand. A button on GitHub does the same and works out the next version itself. No key leaves GitHub, and no new secret is needed: write access to the repository becomes enough to release, which the maintainer agreed to.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Bump and release can be started from the Actions tab with a choice of patch, minor or major
- [x] #2 It works out the next version from the newest release tag. Without one it is v0.1.0
- [x] #3 It runs only from main and one at a time, and builds for both kinds of Mac before it makes the tag
- [ ] #4 A rehearsal says the version and builds, and leaves no tag and no release
- [ ] #5 One command of the maintainer changes the setting on GitHub, and a release tag still cannot be moved or deleted
- [x] #6 A tag made by hand still releases, and docs/releasing.md has both ways and says who can release
- [x] #7 The first release was made with the button
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Criterion 7: release v0.1.0 of 2026-12-25 was made by the release workflow, started with the button.
<!-- SECTION:NOTES:END -->
