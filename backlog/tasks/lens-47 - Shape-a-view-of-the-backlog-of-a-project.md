---
id: LENS-47
title: Shape a view of the backlog of a project
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-24T21:09:19Z'
updated_date: '2026-12-24T22:21:37Z'
field_updated_at:
  status: '2026-12-24T22:21:37.327Z'
  assignee: '2026-12-24T22:03:16.833Z'
  content: '2026-12-24T22:21:31.086Z'
labels: []
dependencies:
  - LENS-46
ordinal: 43000
workflow_history:
  - at: '2026-12-24T21:09:21Z'
    status: To Do
  - at: '2026-12-24T22:03:16Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-24T22:21:37Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A project with a Backlog.md folder gets a tile on Home with its counts and the task in progress, a board for a narrow pane with one column at a time, and a page for each task. One list shows what is in progress in all projects that Lens knows. Reading only. It follows the work without a refresh, and a session and its task link to each other. A new feature: spec and plan first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The spec says whether Lens reads the files or asks the backlog command, with what was tried, and works without the command
- [x] #2 It says how tasks on other branches show, whether a workspace of Backlog.md says which projects belong together, and whether the pinned version changes
- [x] #3 It says where the list over all projects is, and whether milestones and decisions are in the first cut
- [x] #4 Pictures of the tile, the list, the board and a task at 46 and 95 columns, with two invented projects
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The spec and the plan are in specs/004-backlog-view. The maintainer approved both on 2026-12-24 and answered the three questions; the answers are in the spec.
<!-- SECTION:NOTES:END -->
