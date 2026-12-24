---
id: LENS-18
title: Open files, folders and code
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:52Z'
updated_date: '2026-12-23T18:02:04Z'
field_updated_at:
  status: '2026-12-23T18:02:04.267Z'
  assignee: '2026-12-23T17:47:09.379Z'
  content: '2026-12-23T18:02:04.267Z'
labels: []
milestone: m-0
dependencies:
  - LENS-9
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 16000
workflow_history:
  - at: '2026-12-23T17:04:54Z'
    status: To Do
  - at: '2026-12-23T17:47:09Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T18:02:04Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6, 7, 8]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The reader that everything else opens into. FR-019 to FR-022, story 5.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Text, code with colours, a file at a line, and folders open and match the saved screens
- [x] #2 Back and Next return to the same place
- [x] #3 Too large and binary files are named, not drawn
- [x] #4 Without bat, code still opens, without colours
- [x] #5 TestInvariant5: control codes in a file do nothing
- [x] #6 Home lists what was opened earlier, and each entry opens at the same place
- [x] #7 The keys 1 to 9 open an entry of a list
- [x] #8 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
The shape:

- core/document.go: Document is data that a part hands to a screen. Title, second line, then either lines (spans with a style, a hanging indent, broken or cut) or a list of entries, each with the Ref it opens. Also the marked line, where to start, and one remark. Style and Color move to core, because reader and screen both need them and may import only core.
- core/ref.go: Ref names something that can be opened: kind, name, line. Two can be compared with ==, so it can sit in an Action. FindRefs finds them in a text, by the prototype's rule. Only files have a kind yet; issues, addresses and notes are recognised and lead nowhere until their tasks.
- internal/reader: Files opens a file or folder. Markdown makes lines of a text.
- internal/screen/document.go: draws a document. Tap areas for entries and for names in a text, on or beside them.
- internal/app: a map from kind to what opens it. Opening runs beside the loop with a time limit. Going anywhere else cancels it. Pages keep their document and scroll. When the user comes back, the page shows at once and is read again beside it. If that fails, the page says so.

The way to a file today: a file name in what a session last said. Also from an entry of a folder.

Decided on the way:

- Links between files as in the prototype: absolute, from home, then the folders of the panes, the notes and the code. Added at the end: the folder of the file itself. In a session, its own folder comes first.
- A link that leaves the project opens. Only the user's tap opens it, it is only shown, and the second line has the full path.
- Colours in tests come from saved output of bat 0.26 for the invented cart.ts. A small script stands in for bat, so the arguments and the reading are tested without it.
- The invented files move from the program that saves the screens to internal/world/reference, so both use the same.

Order, each test first: core, reader, screen, app, main, comparison with the saved screens at both widths.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Evidence, by criterion:

1. TestDocumentsLookLikeThePrototype, TestTheWayToAFileLooksLikeThePrototype
2. TestBackAndNextComeToTheSamePlace, TestAPageFarBackIsReadAgain
3. TestWhatIsNotDrawnIsNamed, TestAPipeOrADeviceDoesNotHang
4. TestWithoutBatCodeOpensWithoutColours: missing, failing, hanging and incomplete
5. TestInvariant5NoCodeOfAFileIsLeft, TestInvariant5AFileCannotReachTheTerminal, TestInvariant5InvisibleMarksAreTakenOut
6. TestHomeOpensAgainWhatWasOpenedEarlier, TestOpenedEarlierLooksLikeThePrototype
7. TestAListOpensByKeyAndByTap
8. The same as 1, and home-end from 6. Left out: the bar, and for code-plain the line above it, both in the plan. For home-end, the button for the pictures (LENS-20), which something else stands in for.

Changed from the plan above: Clean stays as it was. The reader of questions refuses a question with an invisible character, so it has to see it. Text that is only read goes through core.Readable, which takes those out too.
<!-- SECTION:NOTES:END -->
