---
id: LENS-35
title: Try a styling library on one screen
status: To Do
assignee: []
created_date: '2026-12-24T15:31:39Z'
labels: []
dependencies: []
references:
  - .specify/memory/constitution.md
priority: medium
type: spike
ordinal: 33000
workflow_history:
  - at: '2026-12-24T15:31:41Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer wants to see what a library for styling (Lip Gloss) could do for the looks. It is a redesign of one screen, Home or a pull request, and not a copy: clearly better, not dressed differently. On a branch that is not merged. Invariant 9 allows no modules, and the trial may break it on its branch only. Whether the invariant changes is the maintainer's decision after seeing the pictures. The library only makes styled text: the loop, the taps by position and the icons stay as they are. Its runtime, Bubble Tea, is not part of this. Not before Lens is on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Its documentation says whether it can be used without its runtime, and the result is written down with the source
- [ ] #2 One screen is redesigned: the block logo and its colours stay, what needs the user is at the top, every action is a button for a thumb, every tap works by position
- [ ] #3 Pictures show it beside today's screen at 50 and 104 columns
- [ ] #4 What it adds to go.mod and to the size of the program is written down
<!-- AC:END -->
