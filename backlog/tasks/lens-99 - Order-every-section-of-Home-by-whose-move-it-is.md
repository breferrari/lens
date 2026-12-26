---
id: LENS-99
title: Order every section of Home by whose move it is
status: Done
assignee: []
created_date: '2026-12-26T22:21:36Z'
updated_date: '2026-12-26T23:08:24Z'
field_updated_at:
  status: '2026-12-26T23:08:24.628Z'
  content: '2026-12-26T23:08:24.628Z'
labels: []
dependencies: []
ordinal: 89000
workflow_history:
  - at: '2026-12-26T22:21:38Z'
    status: To Do
  - at: '2026-12-26T23:08:24Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer asked how the order of the cards on Home is decided, for tasks, pull requests, sessions and worktrees. One rule for all sections, the one that already orders the tasks inside the card of a project. First the user's move: waits on the user, failing, ready to merge, changes that nobody works on. Then what moves now: a session works there, checks run. Then what is quiet. Inside each of the three the order is fixed, by name and then by folder, never by what moved last, so a card changes its place only when its state changes. Sessions stay as they are, and among those at rest the one that finished last is first. Pull requests: failing, ready to merge, checks running, the rest. Projects with tasks: one with a task that waits on the user, one with a task that a session works on now, then by name. Projects with worktrees: one with a worktree that has changes and no session, one that a session works in, then the quiet ones. Nothing moves under a finger, and one column on the phone has the same order.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each section of Home has the three steps in that order, and by name inside each
- [x] #2 A card changes its place only when its state changes
- [x] #3 Nothing moves under a finger
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Pull requests were in that order already, by their stage. Nothing moves under a finger: that was held before by the loop, which draws calmly while a finger is down, and is not changed. A worktree that does not merge or cannot be read, and one in which a session waits, count as the user's move too.
<!-- SECTION:NOTES:END -->
