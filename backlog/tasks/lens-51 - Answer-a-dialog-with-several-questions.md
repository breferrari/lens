---
id: LENS-51
title: Answer a dialog with several questions
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-24T22:51:05Z'
updated_date: '2026-12-27T14:45:13Z'
field_updated_at:
  status: '2026-12-26T15:41:53.345Z'
  assignee: '2026-12-24T22:51:10.457Z'
  content: '2026-12-27T14:45:13.606Z'
labels: []
milestone: 003-several-questions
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
  - at: '2026-12-26T15:41:53Z'
    from: In Progress
    status: Done
    checked: {ac: [7]}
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
- [x] #7 30 fresh dialogs of the real program are answered without a wrong answer, after the maintainer's yes
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
On 2026-12-26, with the maintainer's yes, 35 fresh dialogs of the real program were asked in five sessions of their own, at 142, 104, 100, 50 and 46 columns. 30 were submitted, with 89 answers, and each is what the program recorded: questions with one answer, with several, own words, and answers changed after going back. 5 were refused on the last page at 50 and 46 columns, because an answer was longer than its line, and nothing was sent for them. The two runs before proved nothing: the program that drove Lens was at fault, and it was first rehearsed in the invented world this time.
<!-- SECTION:NOTES:END -->
