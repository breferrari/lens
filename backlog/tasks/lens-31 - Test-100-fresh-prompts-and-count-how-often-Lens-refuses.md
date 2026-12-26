---
id: LENS-31
title: Test 100 fresh prompts and count how often Lens refuses
status: Done
assignee: []
created_date: '2026-12-23T17:05:26Z'
updated_date: '2026-12-26T22:11:26Z'
field_updated_at:
  status: '2026-12-26T22:11:26.023Z'
  content: '2026-12-26T22:11:26.023Z'
labels: []
milestone: m-0
dependencies:
  - LENS-10
  - LENS-24
  - LENS-27
  - LENS-28
  - LENS-30
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
ordinal: 29000
workflow_history:
  - at: '2026-12-23T17:05:28Z'
    status: To Do
  - at: '2026-12-24T13:38:45Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 6]}
  - at: '2026-12-24T13:47:00Z'
    checked: {ac: [4, 5]}
  - at: '2026-12-26T22:11:26Z'
    from: In Progress
    status: Done
    checked: {ac: [3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SC-001, SC-007 and SC-010.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The maintainer said yes to the quota first
- [x] #2 0 wrong answers in at least 100 fresh prompts of the real Claude Code
- [x] #3 The maintainer has seen how often Lens refuses, and why, in their layouts on the computer and on the phone, folded and unfolded, and decided whether it is good enough
- [x] #4 Each source was made to fail in turn, and Lens named it
- [x] #5 Home as a whole matches the saved screens, and the plan lists each difference with its reason
- [x] #6 The test against the real Rex passes
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
175 fresh prompts on 2026-12-24: 157 answers sent, 0 wrong, 1 of them without a record to compare with. 16 of 115 were refused, 14 of them by faults of the reader that are fixed now. The numbers are in docs/reading-a-question.md. Still open: the maintainer decides whether it is good enough, the real sizes of the phone, criteria 4 and 5.

Three times Lens said "that question has changed" and sent nothing, although nobody had touched the prompt: a page to fetch at 50x45, and a shell command with a loop at 142x85 and at 104x50. The screen at that moment was not saved, so there is nothing to look at. The test did not try those prompts again. 36 more loop commands with a test that would have saved the screen did not bring it back. One guess, not checked: Lens had read the prompt while it was still being drawn.

All these sessions ran without the user's own settings, hooks and plugins.

Two more in an extra round of shell commands, outside the 175: there the test itself had just changed the size of the pane, which explains them.

Criterion 4: each source has tests that make it fail and look for its name on the screen: sessions, the terminal, pull requests, worktrees, what other panes mention, pictures, notes, and listening for copies. Criterion 5: TestAllOfHomeLooksLikeThePrototype compares Home as one screen. Only the bar and the text of a permission on its tile are left out, and the plan has both. One page down it is still compared in pieces, because "Quit Lens" makes Home longer.

2026-12-26, the maintainer on the tasks that needed their own use or look: "i have also been using, they're fine".
<!-- SECTION:NOTES:END -->
