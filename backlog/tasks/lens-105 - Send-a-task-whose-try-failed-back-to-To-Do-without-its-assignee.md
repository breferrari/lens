---
id: LENS-105
title: Send a task whose try failed back to To Do, without its assignee
status: To Do
assignee: []
created_date: '2026-12-27T14:51:14Z'
updated_date: '2026-12-27T14:51:28Z'
field_updated_at:
  content: '2026-12-27T14:51:28.512Z'
labels: []
dependencies: []
references:
  - specs/004-backlog-view/spec.md
ordinal: 95000
workflow_history:
  - at: '2026-12-27T14:51:17Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On the page of a task to verify, the button It does not puts the words on the task as a note and sets it In Progress, and the assignee stays. The rule for the result of a try says that a fault sends the task back to To Do with the assignee cleared, and the note kept, so that anybody can take it. As it is, the task looks held until somebody finishes the record by hand. The button is to follow the rule. The skill that takes the next task has a sentence about finishing that record: it goes when this is built.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 It does not sets the task To Do, clears its assignee and keeps the note, in one run of the tool
- [ ] #2 The page, the send button and the toast say To Do where they said In Progress
- [ ] #3 The spec of the backlog view says so
- [ ] #4 The sentence about finishing the record of a failed try is gone from the skill that takes the next task
<!-- AC:END -->
