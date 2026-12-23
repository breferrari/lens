---
id: LENS-17
title: Answer a prompt with two taps
status: Done
assignee: []
created_date: '2026-12-23T17:04:49Z'
updated_date: '2026-12-23T22:19:31Z'
field_updated_at:
  status: '2026-12-23T22:19:31.914Z'
  content: '2026-12-23T22:19:31.914Z'
labels: []
milestone: m-0
dependencies:
  - LENS-12
  - LENS-16
  - LENS-15
  - LENS-13
  - LENS-33
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
ordinal: 15000
workflow_history:
  - at: '2026-12-23T17:04:51Z'
    status: To Do
  - at: '2026-12-23T22:12:01Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T22:19:31Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6, 7]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
What Lens is for. FR-006 to FR-011, FR-016, story 2.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 From Home: open, choose, confirm. Lens then says what happened, and never sends again by itself
- [x] #2 What cannot be answered shows the prompt, the reason and a button to its pane
- [x] #3 TestInvariant1 and 13: a prompt that changed sends nothing and forgets the choice, and one tap or key never sends
- [x] #4 TestInvariant3: no button that types when the pane is not certain
- [x] #5 TestInvariant4: a lasting permission shows its whole rule on the button, also at 50 columns
- [x] #6 On the terminal without Status there are no answers, with the reason
- [x] #7 The waiting tile on Home shows what is asked, as in the prototype: the command, or the question
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Tested with recorded questions of the real program in the invented world, from Home to the typed key. A live session was not answered. Once sent, the choice is gone: sending again takes two new taps. A question that could be read is read again when something changes and every 20 seconds, and always checked again before anything is typed.
<!-- SECTION:NOTES:END -->
