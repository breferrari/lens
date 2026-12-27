---
id: LENS-102
title: Let the page of a task to verify say whose move it is and take the answer
status: To verify
assignee: []
created_date: '2026-12-27T11:16:33Z'
updated_date: '2026-12-27T12:33:33Z'
field_updated_at:
  status: '2026-12-27T12:28:48.733Z'
  content: '2026-12-27T12:33:33.029Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 92000
workflow_history:
  - at: '2026-12-27T11:16:35Z'
    status: To Do
  - at: '2026-12-27T11:37:07Z'
    from: To Do
    status: In Progress
  - at: '2026-12-27T12:28:48Z'
    from: In Progress
    status: To verify
    checked: {ac: [1, 2, 3, 4, 5, 6]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The page of a task that is To verify shows a tag with the status, the criteria as cards with the open one marked next, and one button to open its file. Nothing says that it is the reader who is to try it, nothing says what to try, and there is nothing to tap to say that it works or that it does not. The maintainer could not act on it. The page is to say whose move it is and take the answer. The maintainer sees it drawn, with invented content, before it is final.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The page says in words that the task waits for your try, not only the name of the status
- [x] #2 The open criterion is marked as the thing to try, not as next
- [x] #3 A button for it works ticks that criterion with the edit Lens already has, and sets the task Done when it was the last
- [x] #4 A button for it does not opens the field to write what was seen, puts those words on the task as a note and moves it back to In Progress
- [x] #5 Both buttons can be hit with a thumb, and each edit takes two taps like the others
- [x] #6 The same two answers are on the row of the task in the group To verify on Home, or the pull request says why they do not fit there
- [ ] #7 The maintainer has seen it drawn with invented content
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
To try: open the page of a task that is To verify. The head says that it waits for your try, a box says what to try and what each answer does, and the open criterion says try this. Tap It works twice: the criterion is ticked, and the task is Done when it was the last. On another one tap It does not, write what you saw and send it: the words are a note on the task and it is back In Progress. The row of the task on Home did not get the two answers: it is one line high with the next task right below it, so two buttons there could not be hit. A tap on the row opens the page.

In a pane below 18 rows the page says whose try it is as a line of text and has no buttons, like the other edits there. The maintainer saw the drawn page with invented content on 2026-12-27 and said that it looks good. The look at the real thing is the open criterion.
<!-- SECTION:NOTES:END -->
