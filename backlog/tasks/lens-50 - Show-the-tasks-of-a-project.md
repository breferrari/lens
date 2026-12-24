---
id: LENS-50
title: Show the tasks of a project
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-24T22:25:47Z'
updated_date: '2026-12-24T22:57:34Z'
field_updated_at:
  content: '2026-12-24T22:57:24.984Z'
  status: '2026-12-24T22:57:34.749Z'
labels: []
dependencies:
  - LENS-47
documentation:
  - specs/004-backlog-view/plan.md
type: feature
ordinal: 44000
workflow_history:
  - at: '2026-12-24T22:25:49Z'
    status: In Progress
  - at: '2026-12-24T22:57:24Z'
    checked: {ac: [1, 2, 3, 4, 5, 6]}
  - at: '2026-12-24T22:57:34Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Build specs/004-backlog-view: one section on Home with a card for each project, a board with one column at a time, a page for each task, and the way between a session and its task. Lens reads the files itself and changes nothing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Home has a card for each project of Backlog.md with its counts and its tasks in progress, and nothing for a project without it
- [x] #2 The board shows one column at a time and says in how many worktrees Lens looked
- [x] #3 The page of a task has all its parts, and the names in it can be tapped
- [x] #4 A session and its task lead to each other
- [x] #5 A change on disk is there without a refresh, and a file that cannot be read is named with the reason
- [x] #6 The invented world has two projects with tasks and one without, and the whole Lens is driven through them
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The reader and the joining are in internal/backlog and internal/core/tasks.go, the pages in internal/screen/tasks.go, and the looking in internal/app/tasks.go and board.go. The invented world has the tasks in files that git does not see, so its commits and changes stay the same.
<!-- SECTION:NOTES:END -->
