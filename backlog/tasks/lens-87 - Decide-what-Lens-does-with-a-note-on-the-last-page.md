---
id: LENS-87
title: Decide what Lens does with a note on the last page
status: In Progress
assignee: []
created_date: '2026-12-26T16:09:31Z'
updated_date: '2026-12-26T16:16:18Z'
field_updated_at:
  status: '2026-12-26T16:16:18.727Z'
  content: '2026-12-26T16:16:18.727Z'
labels: []
dependencies: []
references:
  - docs/reading-a-question.md
ordinal: 78000
workflow_history:
  - at: '2026-12-26T16:09:36Z'
    status: To Do
  - at: '2026-12-26T16:16:18Z'
    from: To Do
    status: In Progress
    checked: {ac: [3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When own words are replaced by a listed answer in a dialog with several questions, the real program keeps the old words on the last page, in a row of their own below that answer, as a note. Four captures show it. Lens refuses such a page, so a person who changes own words to a listed answer in Lens cannot submit there and has to go to the pane. It is not known what the program sends with the answers when such a page is submitted: none was submitted. Until this is decided, Lens says of such a page that an answer does not fit into its line, which is not what is the matter.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 It is known, from a capture or a record of the real program, what is sent when a page with a note is submitted
- [ ] #2 The maintainer decided whether Lens shows the note and lets the user submit
- [x] #3 What Lens says when it refuses such a page names the note
<!-- AC:END -->
