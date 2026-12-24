---
id: LENS-46
title: Shape answers to a dialog with several questions
status: To Do
assignee: []
created_date: '2026-12-24T21:09:16Z'
updated_date: '2026-12-24T21:09:28Z'
field_updated_at:
  content: '2026-12-24T21:09:28.079Z'
labels: []
dependencies:
  - LENS-45
ordinal: 42000
workflow_history:
  - at: '2026-12-24T21:09:18Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
One dialog can ask two to four questions, with a page for each and a last page that submits. Lens refuses it and shows its text only (FR-008). Wanted: each question with its own answers, from one to the next, and then the submit. It needs a change of the spec, and captures of the real dialog with its last page.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/reading-a-question.md explains the real dialog, from captures: each page, the last one, and what each key does
- [ ] #2 The spec says how each question is recognised and what is checked before each key
- [ ] #3 The plan lists what the log says of each step, so that it shows that what was tapped is what was sent
<!-- AC:END -->
