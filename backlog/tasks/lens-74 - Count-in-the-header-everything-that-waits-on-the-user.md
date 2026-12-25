---
id: LENS-74
title: Count in the header everything that waits on the user
status: Done
assignee: []
created_date: '2026-12-25T22:57:15Z'
updated_date: '2026-12-25T23:02:57Z'
field_updated_at:
  status: '2026-12-25T23:02:57.006Z'
  content: '2026-12-25T23:02:57.006Z'
labels: []
dependencies:
  - LENS-69
references:
  - specs/001-first-version/spec.md
ordinal: 68000
workflow_history:
  - at: '2026-12-25T22:57:17Z'
    status: To Do
  - at: '2026-12-25T23:02:57Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The header says '1 waiting on you' while Tasks says '1 waits on you' for a task as well, so two things wait and the header counts one. Decided by the maintainer from a picture. The section 'Waiting on you' stays for sessions, because the task is shown under Tasks with its 'answer'.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The first count of the header is the sessions that wait and the tasks that wait on the user, by the mark in the task itself, as Tasks counts them
- [x] #2 Who waits is named after the number, as many as there is room for, sessions and tasks alike
- [x] #3 The header says 'nothing waiting' only if no session and no task waits
- [x] #4 On a phone the number counts both too
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The first count is the sessions that wait and the tasks with a question together. After the names of the sessions come the numbers of the tasks. TestTheHeaderCountsTasksThatWaitToo checks it at 46, 47, 60, 137 and 288 columns, in a low pane and before the first look.
<!-- SECTION:FINAL_SUMMARY:END -->
