---
id: LENS-17
title: Answer a prompt with two taps
status: In Progress
assignee: []
created_date: '2026-12-23T17:04:49Z'
updated_date: '2026-12-23T22:12:01Z'
field_updated_at:
  content: '2026-12-23T21:40:54.152Z'
  status: '2026-12-23T22:12:01.948Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
What Lens is for. FR-006 to FR-011, FR-016, story 2.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 From Home: open, choose, confirm. Lens then says what happened, and never sends again by itself
- [ ] #2 What cannot be answered shows the prompt, the reason and a button to its pane
- [ ] #3 TestInvariant1 and 13: a prompt that changed sends nothing and forgets the choice, and one tap or key never sends
- [ ] #4 TestInvariant3: no button that types when the pane is not certain
- [ ] #5 TestInvariant4: a lasting permission shows its whole rule on the button, also at 50 columns
- [ ] #6 On the terminal without Status there are no answers, with the reason
- [ ] #7 The waiting tile on Home shows what is asked, as in the prototype: the command, or the question
<!-- AC:END -->
