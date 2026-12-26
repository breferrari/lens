---
id: LENS-32
title: Replace the prototype on main
status: Done
assignee: []
created_date: '2026-12-23T17:05:29Z'
updated_date: '2026-12-26T22:11:27Z'
field_updated_at:
  status: '2026-12-26T22:11:27.428Z'
  content: '2026-12-26T22:11:27.428Z'
labels: []
milestone: m-0
dependencies:
  - LENS-31
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
ordinal: 30000
workflow_history:
  - at: '2026-12-23T17:05:31Z'
    status: To Do
  - at: '2026-12-24T14:45:22Z'
    from: To Do
    status: In Progress
    checked: {ac: [2, 4]}
  - at: '2026-12-26T16:03:47Z'
    checked: {ac: [3]}
  - at: '2026-12-26T22:11:27Z'
    from: In Progress
    status: Done
    checked: {ac: [1]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SC-009.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The maintainer used Lens for three working days, on the computer and the phone, without going back
- [x] #2 The README describes the Go version and lists every command it runs
- [x] #3 Every row in the tables of the spec was checked in the running program
- [x] #4 The maintainer said yes to the switch
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The maintainer decided on 2026-12-24 to switch now, before the three working days of criterion 1 were over. Criterion 3 is not done as a whole yet. The pictures in the README are new, drawn by the Go version in the invented world.

Criterion 3, on 2026-12-24: the program built from main ran in the invented world, at 104 and 50 columns, and in a Rex session of its own with typing switched off. Every row of the tables was tried by tap, key or command and behaves as the spec says, except one: Follow with a real copy in another pane, which needs a person at the Rex app. Turning Follow on and off was tried.

On 2026-12-26 every row of the six tables of the spec was checked in the running program, in the invented world: 40 rows, 39 hold. One did not in part: Status? did not reach a session that works, which LENS-85 fixes. Four rows have a part that only a real terminal or a phone shows: Follow by a real copy, pictures as they are drawn, a real zoom, and a finger that scrolls. Two rows are behind what was decided later, and Home has the worktrees above what was mentioned, where the spec has them below: those are with the maintainer.

2026-12-26, the maintainer on the tasks that needed their own use or look: "i have also been using, they're fine".
<!-- SECTION:NOTES:END -->
