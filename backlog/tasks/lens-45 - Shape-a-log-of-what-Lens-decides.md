---
id: LENS-45
title: Shape a log of what Lens decides
status: Done
assignee: []
created_date: '2026-12-24T21:09:12Z'
updated_date: '2026-12-27T14:45:12Z'
field_updated_at:
  status: '2026-12-24T23:39:47.730Z'
  content: '2026-12-27T14:45:12.053Z'
labels: []
milestone: 002-log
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
  - at: '2026-12-24T22:03:05Z'
    checked: {ac: [4]}
  - at: '2026-12-24T22:08:42Z'
    checked: {ac: [1]}
  - at: '2026-12-24T23:39:47Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A log for those who develop Lens, so that what goes wrong while testing can be looked up afterwards. Spec and plan first. It is switched on only when Lens is started, with `lens --debug`, and then records until Lens ends. A red dot on every page shows it, and Lens says once at the start where the file is. Each line has the time and what Lens decided: a tap or key and what it became, a call to the terminal with its time and its result or error, a refusal and its reason, how many records a session had and which one counted, the pane and the app that shows it. It has room for each step of a dialog with several questions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The spec and the plan say what a line looks like, with twenty real lines from the invented world
- [x] #2 The plan says that no text of a session, prompt, answer, message or file is recorded, and which test proves it
- [x] #3 The plan says where the file is, that only the user can read it, and what happens when it is full
- [x] #4 The plan says how recording is switched on, how every page shows it, and how the user learns where the file is
<!-- AC:END -->
