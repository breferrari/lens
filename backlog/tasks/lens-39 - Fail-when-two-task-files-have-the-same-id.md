---
id: LENS-39
title: Fail when two task files have the same id
status: Done
assignee: []
created_date: '2026-12-24T17:34:06Z'
updated_date: '2026-12-24T17:34:22Z'
field_updated_at:
  status: '2026-12-24T17:34:22.722Z'
  content: '2026-12-24T17:34:21.969Z'
labels: []
dependencies: []
ordinal: 37000
workflow_history:
  - at: '2026-12-24T17:34:08Z'
    status: To Do
  - at: '2026-12-24T17:34:21Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2]}
  - at: '2026-12-24T17:34:22Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Two clones that have not fetched each other can give two tasks the same id. Backlog.md reports that with its doctor command, but ends without an error, so nothing stops it. A small test does.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A test fails and names both files when two task files have the same id
- [x] #2 It passes for the tasks there are
<!-- AC:END -->
