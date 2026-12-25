---
id: LENS-37
title: Show on Home that a newer release is there
status: To Do
assignee: []
created_date: '2026-12-24T15:31:52Z'
updated_date: '2026-12-25T15:57:55Z'
field_updated_at:
  content: '2026-12-25T15:57:55.160Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A tile that says so, and nothing more. It does not download anything by itself. The programs that Lens may run are in the plan: gh can read the releases.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Home shows a tile with the new version when there is one, and nothing otherwise
- [ ] #2 If it cannot be checked, Lens works as before and does not claim to be the newest
- [ ] #3 A Lens built from the source is not told to update to an older one
<!-- AC:END -->
