---
id: LENS-98
title: Give tasks that wait only for the maintainer's try a status of their own
status: Done
assignee: []
created_date: '2026-12-26T22:12:15Z'
updated_date: '2026-12-26T22:48:03Z'
field_updated_at:
  content: '2026-12-26T22:48:03.411Z'
  status: '2026-12-26T22:48:03.411Z'
labels: []
dependencies: []
ordinal: 88000
workflow_history:
  - at: '2026-12-26T22:12:20Z'
    status: To Do
  - at: '2026-12-26T22:42:44Z'
    checked: {ac: [3, 4, 5, 6]}
  - at: '2026-12-26T22:48:03Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer saw ten tasks in progress on Home and asked whether they were stale. Nine were merged and waited only for a criterion that the maintainer alone can close. In progress was true by status and said the wrong thing. Decided: a status between In Progress and Done, To verify. A task goes there when all that can be built is merged and every open criterion needs the maintainer. In Progress then means that somebody builds. Lens shows that status under its own heading in the card of a project on Home, one short line for each task: number, title, and what is to be tried, which is the open criterion cut to the row. The header and the line of tasks count them apart from in progress. The page of the board gets the column. Lens reads the statuses from the configuration of each project and assumes nothing about ours: a backlog without that status looks as today. These tasks do not go into Waiting on you.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The backlog has the status To verify between In Progress and Done, and the rule for it is written where the other rules for a status are
- [x] #2 The tasks that are in that state are moved
- [x] #3 The card of a project on Home has them under their own heading, one line each with number, title and what is to be tried
- [x] #4 The header and the line of tasks count them apart from in progress
- [x] #5 The page of the board has the column
- [x] #6 A project without that status is drawn as before
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-26: the rule is in the next-task skill. Its sentence for AGENTS.md waits for the maintainer's word. Moved to To verify: LENS-36, LENS-53 and LENS-70, whose open criteria need only the maintainer. A task that depends on one in To verify stays blocked in Backlog.md until that one is Done.
<!-- SECTION:NOTES:END -->
