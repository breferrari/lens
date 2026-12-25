---
id: LENS-74
title: Count in the header everything that waits on the user
status: To Do
assignee: []
created_date: '2026-12-25T22:57:15Z'
labels: []
dependencies:
  - LENS-69
references:
  - specs/001-first-version/spec.md
ordinal: 68000
workflow_history:
  - at: '2026-12-25T22:57:17Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The header says '1 waiting on you' while Tasks says '1 waits on you' for a task as well, so two things wait and the header counts one. Decided by the maintainer from a picture. The section 'Waiting on you' stays for sessions, because the task is shown under Tasks with its 'answer'.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The first count of the header is the sessions that wait and the tasks that wait on the user, by the mark in the task itself, as Tasks counts them
- [ ] #2 Who waits is named after the number, as many as there is room for, sessions and tasks alike
- [ ] #3 The header says 'nothing waiting' only if no session and no task waits
- [ ] #4 On a phone the number counts both too
<!-- AC:END -->
