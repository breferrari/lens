---
id: LENS-67
title: Show what the other panes mention in one line each
status: To Do
assignee: []
created_date: '2026-12-25T15:57:22Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 61000
workflow_history:
  - at: '2026-12-25T15:57:24Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The mentions are boxes today, and many of them nobody would tap. The maintainer decided on lines without boxes. Lens hides only what is too much or not relevant, and some paths are not relevant.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Each has one line, and two on a phone: sign, name, what it is, how it stands, the session that named it and how long ago
- [ ] #2 What has a card further up is not said twice. It is a small chip with how it stands, under a name that says so
- [ ] #3 Something that could matter but of which Lens knows nothing more is a chip under earlier: a file of a project that it cannot find, or a pull request that it cannot look up
- [ ] #4 A socket, a path in a temporary folder, and a path that begins with ../ and leads to nothing that Lens can open are not there at all
<!-- AC:END -->
