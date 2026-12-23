---
id: LENS-22
title: List what the other panes mention
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:05:03Z'
updated_date: '2026-12-23T22:50:43Z'
field_updated_at:
  status: '2026-12-23T22:50:43.075Z'
  assignee: '2026-12-23T22:45:17.538Z'
  content: '2026-12-23T22:50:43.075Z'
labels: []
milestone: m-0
dependencies:
  - LENS-19
  - LENS-21
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 20000
workflow_history:
  - at: '2026-12-23T17:05:05Z'
    status: To Do
  - at: '2026-12-23T22:45:17Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T22:50:43Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-001, story 5.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Issues, files, commits and notes named in the other panes are buttons on Home, in the prototype's order
- [x] #2 Other panes are read only while Home is open
- [x] #3 LENS_WATCH works as in the prototype
- [x] #4 TestInvariant5 and 8 hold: a pane that cannot be read is not the same as one that mentions nothing
- [x] #5 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Read, a call of the terminal for the last 120 lines of many panes in one script. It only looks.
2. internal/app/mentions.go: which panes, what their text names, and what of that is there.
3. internal/screen/mentions.go: the buttons on Home, as in the prototype, and one for those that do not fit.
4. LENS_WATCH names the session whose panes are read.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Home has a button for each issue, file, commit and note that the panes beside Lens name.

1. TestWhatTheOtherPanesNameIsOnHomeTheNewestFirst, TestACommitIsThereOnlyIfARepositoryHasIt, TestWhichPanesAreRead.
2. TestOtherPanesAreReadOnlyWhileHomeIsOpen.
3. TestLensWatchNamesTheSessionToRead. It names the session whose panes are read; copies and clicks in it come with LENS-28.
4. TestInvariant5APaneCannotReachTheTerminal, TestInvariant8APaneThatCannotBeReadIsNotEmpty, TestInvariant8NothingMentionedIsNotNotRead.
5. TestMentionsLookLikeThePrototype: the section in home-end at 50 columns, home and home-low at 104.

The new script passed tools/test-rex on Rex 1.0.1.
<!-- SECTION:FINAL_SUMMARY:END -->
