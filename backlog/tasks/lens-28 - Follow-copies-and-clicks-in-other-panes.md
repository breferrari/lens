---
id: LENS-28
title: Follow copies and clicks in other panes
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:05:18Z'
updated_date: '2026-12-23T23:22:04Z'
field_updated_at:
  status: '2026-12-23T23:22:04.994Z'
  assignee: '2026-12-23T23:12:37.159Z'
  content: '2026-12-23T23:22:04.994Z'
labels: []
milestone: m-0
dependencies:
  - LENS-17
  - LENS-22
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 26000
workflow_history:
  - at: '2026-12-23T17:05:20Z'
    status: To Do
  - at: '2026-12-23T23:12:37Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T23:22:04Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-026 to FR-028, FR-036, story 7.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 With Follow on, what is copied, selected or clicked in another pane opens
- [x] #2 Words that are not something to open are searched for in the notes by themselves
- [x] #3 TestInvariant6: text that leads to nothing is never shown or logged, and text that is not something to open never leaves this machine
- [x] #4 A question that is being answered is never replaced
- [x] #5 TestInvariant5: what was copied is shown without control codes, where it is shown at all
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. core: an event carries a copied text in a type that prints only its length.
2. rex: tell copies, selections and clicks from the events it already hears.
3. app/follow.go: what a copied text can mean, looked for as in the prototype, from the pane it came from. Only panes in the terminal's session of Lens or of LENS_WATCH count.
4. While something is being answered, what was found waits on Home.
5. The bar: Follow on and off, and what was heard last. Compared with the saved screens.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
With Follow on, what is copied, selected or clicked in a pane beside Lens opens.

1. TestWhatIsCopiedElsewhereOpens, TestOnlyPanesOfTheSameSessionAreFollowed, TestFollowCanBeTurnedOff, TestTheLastCopyWins. On the real Rex: TestRealRexTellsWhatChanged, for a text that a program copies.
2. TestWhatIsCopiedElsewhereOpens, with a stand-in for qmd.
3. TestInvariant6WhatLeadsToNothingIsNotShownAndStaysHere, TestInvariant6PrintingACopiedTextGivesItsLength.
4. TestAQuestionIsNeverReplacedByACopy, TestACopyDoesNotHideTheWordsToSend.
5. TestInvariant5ACopyCannotReachTheTerminal.
<!-- SECTION:FINAL_SUMMARY:END -->
