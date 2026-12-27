---
id: LENS-101
title: Draw a markdown table as a table
status: To Do
assignee: []
created_date: '2026-12-27T11:07:29Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 91000
workflow_history:
  - at: '2026-12-27T11:07:31Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Where Lens draws markdown, a table comes out as its source: a row of pipes, the row of dashes, then each row with its pipes, uneven, while headings are drawn properly. The maintainer saw it in the text of a pull request. A table is to be drawn as one, in the look Lens already has, wherever Lens draws markdown and on the width of a phone too.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A table has its columns aligned, with a rule or border in the look Lens already has, and no pipes or row of dashes from the source
- [ ] #2 The header row is told apart from the others when it has text, and is not drawn when all its cells are empty
- [ ] #3 A cell too long for the width is wrapped inside its column, and the grid holds
- [ ] #4 It holds in the text of a pull request, the text of a task and the last text of a session
- [ ] #5 It holds on the width of a phone
- [ ] #6 The tests and pictures use invented content
<!-- AC:END -->
