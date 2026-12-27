---
id: LENS-49
title: Record what Lens decides
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-24T22:11:34Z'
updated_date: '2026-12-27T14:45:12Z'
field_updated_at:
  status: '2026-12-24T23:39:49.208Z'
  assignee: '2026-12-24T22:11:53.925Z'
  content: '2026-12-27T14:45:12.843Z'
labels: []
milestone: 002-log
dependencies:
  - LENS-45
references:
  - specs/002-log/spec.md
ordinal: 44000
workflow_history:
  - at: '2026-12-24T22:11:37Z'
    status: To Do
  - at: '2026-12-24T22:11:53Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 3, 4]}
  - at: '2026-12-24T23:39:49Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The log of specs/002-log: lens --debug writes one line for each thing that Lens decides, and never a text from outside.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lens --debug writes the lines of contracts/line.md, and a red dot shows it on every page
- [x] #2 No text of a session, prompt, answer, message, copy or file is in the file, shown by a test that uses them
- [x] #3 Started without --debug there is no file and nothing on the screen
- [x] #4 The file is readable by the user only, stays below 10 MB, and recording stops with a reason when it cannot be written
<!-- AC:END -->
