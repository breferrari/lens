---
id: LENS-106
title: Say in the rules where research goes
status: Done
assignee: []
created_date: '2026-12-27T21:25:16Z'
updated_date: '2026-12-27T21:36:03Z'
field_updated_at:
  status: '2026-12-27T21:36:03.020Z'
  content: '2026-12-27T21:36:03.021Z'
labels: []
dependencies: []
ordinal: 96000
workflow_history:
  - at: '2026-12-27T21:25:18Z'
    status: To Do
  - at: '2026-12-27T21:25:23Z'
    from: To Do
    status: In Progress
  - at: '2026-12-27T21:36:03Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The rules say where tasks, questions, decisions and features live, and nothing about research. Research for the plan of a feature is in that feature's research.md already. Research that belongs to no feature yet has no place. The rules are to name one, and what such a note is. A change to the rules needs the word of the maintainer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 AGENTS.md says that research for a feature's plan is that feature's research.md, and that research which belongs to no feature yet is a note in docs/research/, named by its date and its subject
- [x] #2 It says that a note gives a source for each claim, says what it could not verify, has a task, states facts and decides nothing
- [x] #3 The maintainer said yes to the text
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The maintainer said yes to the text on 2026-12-27. The two reports that were in docs/ before stay there, because the README and other documents link to them.
<!-- SECTION:NOTES:END -->
