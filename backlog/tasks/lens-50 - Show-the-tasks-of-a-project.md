---
id: LENS-50
title: Show the tasks of a project
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-24T22:25:47Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Build specs/004-backlog-view: one section on Home with a card for each project, a board with one column at a time, a page for each task, and the way between a session and its task. Lens reads the files itself and changes nothing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Home has a card for each project of Backlog.md with its counts and its tasks in progress, and nothing for a project without it
- [ ] #2 The board shows one column at a time and says in how many worktrees Lens looked
- [ ] #3 The page of a task has all its parts, and the names in it can be tapped
- [ ] #4 A session and its task lead to each other
- [ ] #5 A change on disk is there without a refresh, and a file that cannot be read is named with the reason
- [ ] #6 The invented world has two projects with tasks and one without, and the whole Lens is driven through them
<!-- AC:END -->
