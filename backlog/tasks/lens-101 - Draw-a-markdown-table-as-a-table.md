---
id: LENS-101
title: Draw a markdown table as a table
status: Done
assignee: []
created_date: '2026-12-27T11:07:29Z'
updated_date: '2026-12-27T11:59:59Z'
field_updated_at:
  status: '2026-12-27T11:59:59.054Z'
  content: '2026-12-27T11:59:59.054Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 91000
workflow_history:
  - at: '2026-12-27T11:07:31Z'
    status: To Do
  - at: '2026-12-27T11:38:16Z'
    from: To Do
    status: In Progress
  - at: '2026-12-27T11:59:59Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Where Lens draws markdown, a table comes out as its source: a row of pipes, the row of dashes, then each row with its pipes, uneven, while headings are drawn properly. The maintainer saw it in the text of a pull request. A table is to be drawn as one, in the look Lens already has, wherever Lens draws markdown and on the width of a phone too.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A table has its columns aligned, with a rule or border in the look Lens already has, and no pipes or row of dashes from the source
- [x] #2 The header row is told apart from the others when it has text, and is not drawn when all its cells are empty
- [x] #3 A cell too long for the width is wrapped inside its column, and the grid holds
- [x] #4 It holds in the text of a pull request, the text of a task and the last text of a session
- [x] #5 It holds on the width of a phone
- [x] #6 The tests and pictures use invented content
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The maintainer pointed at Glow from Charm as something to take from. To check against the sources before building, and to say here which was taken and why. Glow is the program; it draws markdown with the library Glamour, which turns a whole document into one styled string. Lens has its own reader that gives paragraphs, which the screen draws in its own look, so Glamour would replace that and bring a parser and a syntax highlighter as new dependencies. The smaller take: Lip Gloss v2, already a dependency, has a table package (present in the version in use). So the reader learns a table paragraph and the screen draws it with that package in the colours of Lens. If Glamour turns out to be the better fit, say so before building: it changes how all text is drawn, and that is for the maintainer to decide.

Taken: Lens's own reader learns a table paragraph (core.Table, internal/reader/table.go) and the screen draws it itself (internal/screen/table.go). Glamour was not taken: it gives one styled string in place of paragraphs and brings new modules. The table of Lip Gloss 2 was read and tried, and not taken either: it always cuts the head to one row (constructHeaders truncates it), its columns are counted by the ansi package and not by the widths of Rex, and it gives a string with codes, so a name in a cell could not be tapped. Edges stand only between the columns, because an edge around it is what a card looks like and a phone needs the columns.
<!-- SECTION:NOTES:END -->
