---
id: LENS-5
title: Save the prototype's screens as the reference
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T14:49:39Z'
updated_date: '2026-12-23T17:24:28Z'
field_updated_at:
  status: '2026-12-23T17:24:28.605Z'
  assignee: '2026-12-23T17:09:46.254Z'
  content: '2026-12-23T17:24:28.605Z'
labels: []
milestone: m-0
dependencies:
  - LENS-3
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
type: task
ordinal: 5000
workflow_history:
  - at: '2026-12-23T14:49:39Z'
    status: To Do
  - at: '2026-12-23T17:09:46Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T17:24:28Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The look stays. The Go version is compared with these.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every prototype screen is saved from the invented world at 50 and 104 columns, with colours
- [x] #2 A test can compare a Go screen with its reference and name the first cell that differs
- [x] #3 The screens and their heights are listed first, and the clock is fixed so that times do not differ between runs
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. List the screens first. The list is `Screens` in internal/world/reference, each with its height at 50 and at 104 columns, and what it shows. The usual heights are 40 rows at 50 columns and 44 at 104. Two more heights cover the layouts that depend on height: 30 (no large logo, one row of mentions) and 16 (a bar of one row, answers side by side).
   - Home: as it opens, scrolled, at its end, nobody waiting, low, short, GitHub failing, Follow off, text copied elsewhere, after an answer
   - A session: every kind in world.Kinds, asked at rest, unreadable question, no pane, short pane, an answer chosen, the question changed
   - Work: a pull request that can be merged, one that cannot, one without a session, its answer chosen; worktrees; changes, untracked only, none; a commit; an issue; a number in several repositories
   - Reading: folder, markdown, code, code at a line, code without bat, a picture, a gallery, too big, binary, search in the notes
   - Commands: lens show with a title; lens ask with text and with pictures, before and after choosing, and sent
2. A small cell type, a readable file format, a small terminal that turns escape codes into cells, and the comparison. Tests first. These use nothing outside Go's library.
3. A command run by hand starts the unchanged prototype in a new invented world for each screen, drives it with taps and keys, and saves the result. A file loaded with node --import fixes the clock and the size of the terminal. With -check it compares with what was saved and writes nothing.
4. go test only reads the saved files: all are there, at the listed size, and name nothing of the machine they were made on.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The prototype's 52 screens are saved at 50 and at 104 columns, with every cell's letter, colours and style, and the place of every picture. Tests compare with reference.Check(t, name, got), which names the first cell that differs.

Evidence:
- #1: TestEveryScreenIsSaved finds all 104 files at the size in the list. The world had no issue, no failing gh, no session outside Rex and no unreadable question, so the command that saves the screens adds these to its own copy of the world.
- #2: TestDiffNamesTheFirstCell and TestCheckUsesTheReferenceOfThatWidth.
- #3: the list is Screens in internal/world/reference/screens.go. Saving again and comparing with -check gave no difference, also while the machine was busy.

Left out: the passing 'looking…' state, which lasts only while something loads. If gh fails for every project, the prototype shows no pull requests and says nothing, so the saved screen has gh failing for one of them.

Code and changes are coloured by bat 0.26 with its own theme. Another version may colour them differently when the screens are saved again. go test does not run bat.
<!-- SECTION:FINAL_SUMMARY:END -->
