---
id: LENS-21
title: Find notes by name and search them
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:05:00Z'
updated_date: '2026-12-23T22:33:51Z'
field_updated_at:
  status: '2026-12-23T22:33:51.095Z'
  assignee: '2026-12-23T22:30:41.021Z'
  content: '2026-12-23T22:33:51.095Z'
labels: []
milestone: m-0
dependencies:
  - LENS-19
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 19000
workflow_history:
  - at: '2026-12-23T17:05:02Z'
    status: To Do
  - at: '2026-12-23T22:30:41Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T22:33:51Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
LENS_NOTES and LENS_QMD_INDEX. FR-019, FR-036.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A note opens by its name
- [x] #2 A name that is not a note lists the notes that contain it, as in the prototype
- [x] #3 Without the settings, notes are not mentioned. With them but without qmd, Lens says so when it is needed
- [x] #4 TestInvariant5 and 8 hold for notes and for what qmd says
- [x] #5 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. FindRefs: [[a note]] is a RefNote; a text that names nothing Lens opens is a RefSearch.
2. internal/notes opens a note by its name, and lists what qmd finds for a text.
3. The loop asks in turn, as the prototype does: what the name says it is, a note by that name, then the search.
4. Compare notes-found at 50 and 104 columns; add a note and a search to the leak test; update the plan.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
[[A name]] opens the note, and a name or text that is nothing to open lists the notes with its words, by qmd.

1. TestANoteOpensByItsName, TestANameInATextOpensTheNote.
2. TestANameThatIsNoNoteListsTheNotesAsInThePrototype, TestWhatIsNothingToOpenIsSearchedFor.
3. TestWithoutTheSettingsNotesAreNotMentioned, TestInvariant8LensSaysThatItCouldNotLookInTheNotes.
4. TestInvariant5 and TestInvariant8 in internal/notes and internal/app.
5. notes-found at 50 and 104 columns, by taps. home-not-found shows copied text, which comes with LENS-28: RefSearch is there for it.

The shape of qmd's answers was checked with qmd 2.5.3 on invented notes in an empty home folder.
<!-- SECTION:FINAL_SUMMARY:END -->
