---
id: LENS-51
title: Answer a dialog with several questions
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-24T22:51:05Z'
updated_date: '2026-12-24T23:39:39Z'
field_updated_at:
  status: '2026-12-24T22:51:10.457Z'
  assignee: '2026-12-24T22:51:10.457Z'
  content: '2026-12-24T23:39:39.081Z'
labels: []
dependencies:
  - LENS-46
references:
  - specs/003-several-questions/spec.md
type: feature
ordinal: 45000
workflow_history:
  - at: '2026-12-24T22:51:07Z'
    status: To Do
  - at: '2026-12-24T22:51:10Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 3, 4, 5]}
  - at: '2026-12-24T23:39:39Z'
    checked: {ac: [6]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The feature of specs/003-several-questions: each question of a dialog is answered on its own page in Lens, one confirmed step at a time, with a way back and a last page that submits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every page of the captures is read as index.json says, and a page that is not certain is refused with its reason
- [x] #2 In the invented world a dialog with three questions is answered, one answer is changed, and it is submitted: the session gets exactly the expected keys, once
- [x] #3 A page that was turned between look, tap, confirm and key gets no key
- [x] #4 Own words and several answers arrive as they were chosen, where the captures prove them
- [x] #5 The lines of the log prove for each question that what was tapped is what was sent
- [x] #6 send.lua passes on the real Rex with tools/test-rex
- [ ] #7 30 fresh dialogs of the real program are answered without a wrong answer, after the maintainer's yes
<!-- AC:END -->
