---
id: LENS-73
title: Begin the counts of all tasks in one column
status: Done
assignee: []
created_date: '2026-12-25T22:57:12Z'
updated_date: '2026-12-25T23:01:10Z'
field_updated_at:
  status: '2026-12-25T23:01:10.633Z'
  content: '2026-12-25T23:01:10.633Z'
labels: []
dependencies:
  - LENS-70
references:
  - specs/001-first-version/spec.md
ordinal: 67000
workflow_history:
  - at: '2026-12-25T22:57:14Z'
    status: To Do
  - at: '2026-12-25T23:01:10Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Under Tasks, 'checked' begins further left behind two pieces than behind three. The bars of the pull requests share a common width already. Decided by the maintainer from a picture.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The pieces of the criteria share one width, so '0 of 2 checked' and '0 of 3 checked' begin in the same column on every card of the section
- [x] #2 The pieces of one bar and its gaps stay equal, and what is left over stays empty at the end
- [x] #3 It holds at 46, 137 and 288 columns, and a task with more criteria than columns keeps its smooth bar
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The bar of a task has 17 columns on every card, which three pieces fill, and more criteria than that are one smooth bar. TestTheBarOfTheCriteria checks where the count begins for 1 to 60 criteria at 46, 137 and 288 columns, and TestThePiecesAndTheGapsAreEqual the pieces.
<!-- SECTION:FINAL_SUMMARY:END -->
