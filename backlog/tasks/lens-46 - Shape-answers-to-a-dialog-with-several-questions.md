---
id: LENS-46
title: Shape answers to a dialog with several questions
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-24T21:09:16Z'
updated_date: '2026-12-24T23:39:48Z'
field_updated_at:
  status: '2026-12-24T23:39:48.497Z'
  assignee: '2026-12-24T22:51:12.902Z'
  content: '2026-12-24T22:51:12.902Z'
labels: []
dependencies:
  - LENS-45
ordinal: 42000
workflow_history:
  - at: '2026-12-24T21:09:18Z'
    status: To Do
  - at: '2026-12-24T22:51:12Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 3]}
  - at: '2026-12-24T23:39:48Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
One dialog can ask two to four questions, with a page for each and a last page that submits. Lens refuses it and shows its text only (FR-008). Wanted: each question with its own answers, from one to the next, and then the submit. It needs a change of the spec, and captures of the real dialog with its last page.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/reading-a-question.md explains the real dialog, from captures: each page, the last one, and what each key does
- [x] #2 The spec says how each question is recognised and what is checked before each key
- [x] #3 The plan lists what the log says of each step, so that it shows that what was tapped is what was sent
<!-- AC:END -->
