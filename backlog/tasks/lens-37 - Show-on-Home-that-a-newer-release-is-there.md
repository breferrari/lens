---
id: LENS-37
title: Show on Home that a newer release is there
status: Done
assignee: []
created_date: '2026-12-24T15:31:52Z'
updated_date: '2026-12-25T23:37:23Z'
field_updated_at:
  content: '2026-12-25T23:37:23.515Z'
  status: '2026-12-25T23:37:23.515Z'
labels: []
dependencies:
  - LENS-36
  - LENS-65
references:
  - specs/001-first-version/spec.md
priority: medium
type: task
ordinal: 35000
workflow_history:
  - at: '2026-12-24T15:31:54Z'
    status: To Do
  - at: '2026-12-25T23:37:23Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A tile that says so, and nothing more. It does not download anything by itself. The programs that Lens may run are in the plan: gh can read the releases.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Home shows a tile with the new version when there is one, and nothing otherwise
- [x] #2 If it cannot be checked, Lens works as before and does not claim to be the newest
- [x] #3 A Lens built from the source is not told to update to an older one
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Lens asks GitHub for its newest release when it starts and then every hour, while Home is open. A newer one has a tile below what waits, and a place in the header of a wide pane. A look that failed is said with its reason. A build from the source hears only of a release with a higher version and a later commit. The tile cannot be tapped before LENS-38.
<!-- SECTION:FINAL_SUMMARY:END -->
