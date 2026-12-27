---
id: LENS-102
title: Let the page of a task to verify say whose move it is and take the answer
status: In Progress
assignee: []
created_date: '2026-12-27T11:16:33Z'
updated_date: '2026-12-27T11:37:07Z'
field_updated_at:
  status: '2026-12-27T11:37:07.639Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The page of a task that is To verify shows a tag with the status, the criteria as cards with the open one marked next, and one button to open its file. Nothing says that it is the reader who is to try it, nothing says what to try, and there is nothing to tap to say that it works or that it does not. The maintainer could not act on it. The page is to say whose move it is and take the answer. The maintainer sees it drawn, with invented content, before it is final.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The page says in words that the task waits for your try, not only the name of the status
- [ ] #2 The open criterion is marked as the thing to try, not as next
- [ ] #3 A button for it works ticks that criterion with the edit Lens already has, and sets the task Done when it was the last
- [ ] #4 A button for it does not opens the field to write what was seen, puts those words on the task as a note and moves it back to In Progress
- [ ] #5 Both buttons can be hit with a thumb, and each edit takes two taps like the others
- [ ] #6 The same two answers are on the row of the task in the group To verify on Home, or the pull request says why they do not fit there
- [ ] #7 The maintainer has seen it drawn with invented content
<!-- AC:END -->
