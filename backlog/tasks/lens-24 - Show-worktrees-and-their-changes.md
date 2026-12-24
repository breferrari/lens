---
id: LENS-24
title: Show worktrees and their changes
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:05:08Z'
updated_date: '2026-12-23T22:56:15Z'
field_updated_at:
  status: '2026-12-23T22:56:15.531Z'
  assignee: '2026-12-23T22:44:38.648Z'
  content: '2026-12-23T22:56:15.532Z'
labels: []
milestone: m-0
dependencies:
  - LENS-23
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 22000
workflow_history:
  - at: '2026-12-23T17:05:10Z'
    status: To Do
  - at: '2026-12-23T22:44:38Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T22:56:15Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-025, story 6.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each project shows its worktrees, the changed ones first, with branch, number of changes and pull request
- [x] #2 A missing folder is named as missing
- [x] #3 The changes of a worktree open, and Browse the files works
- [x] #4 TestInvariant5 and 8 hold for what git says
- [x] #5 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. git: the worktrees of a repository with their branch and the number of changes, and a page with the changes of one. It only reads
2. github: the branch of each pull request, to name it beside its worktree
3. app: ask every 30 seconds, on Home and on the page of a project, which updates by itself
4. screen: the tiles on Home. Compare with the saved screens and list the differences in the plan
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Evidence, by criterion:
1. TestTheWorktreesOfAProject, TestThePageOfAProjectUpdatesByItself
2. The same two
3. TestTheChangesOfAWorktree, TestAFileInTheChangesIsTheOneOfThatWorktree, TestWorktreesLookLikeThePrototype, and TestNothingIsLeftRunning
4. TestInvariant5ChangesAreOnlyText, TestInvariant8AWorktreeGitCannotRead, TestInvariant8HomeSaysWhatGitDidNotSay
5. TestWorktreesLookLikeThePrototype, TestHomeLooksLikeThePrototype. The differences are in the plan
<!-- SECTION:NOTES:END -->
