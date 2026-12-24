---
id: LENS-45
title: Shape a log of what Lens decides
status: In Progress
assignee: []
created_date: '2026-12-24T21:09:12Z'
updated_date: '2026-12-24T21:39:20Z'
field_updated_at:
  status: '2026-12-24T21:39:20.572Z'
  content: '2026-12-24T21:39:20.572Z'
labels: []
dependencies: []
references:
  - specs/002-log/spec.md
ordinal: 41000
workflow_history:
  - at: '2026-12-24T21:09:14Z'
    status: To Do
  - at: '2026-12-24T21:39:20Z'
    from: To Do
    status: In Progress
    checked: {ac: [2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A log with a switch, so that what goes wrong while testing can be looked up afterwards. A new feature: spec and plan first. Off at first, switched on inside Lens with a tap, and Lens shows on every page that it records. Each line has the time and what Lens decided: a tap or key and what it became, a call to the terminal with its time and its result or error, a refusal and its reason, how many records a session had and which one counted, the pane and the app that shows it. It has room for each step of a dialog with several questions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The spec and the plan say what a line looks like, with twenty real lines from the invented world
- [x] #2 The plan says that no text of a session, prompt, answer, message or file is recorded, and which test proves it
- [x] #3 The plan says where the file is, that only the user can read it, and what happens when it is full
- [x] #4 The plan has a mark that the user can set, and pictures of the switch and the mark at 46 and 95 columns
<!-- AC:END -->
