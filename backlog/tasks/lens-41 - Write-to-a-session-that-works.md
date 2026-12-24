---
id: LENS-41
title: Write to a session that works
status: Done
assignee: []
created_date: '2026-12-24T20:42:30Z'
updated_date: '2026-12-24T20:42:42Z'
field_updated_at:
  status: '2026-12-24T20:42:42.613Z'
  content: '2026-12-24T20:42:42.613Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 39000
workflow_history:
  - at: '2026-12-24T20:42:32Z'
    status: To Do
  - at: '2026-12-24T20:42:42Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Claude Code takes a message at any time. The maintainer decided it on 2026-12-24, after using Lens. FR-012 and FR-013 say what is checked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 What the user wrote is typed and sent while the session works
- [x] #2 Nothing is typed if a prompt opens between the tap and the typing, or if there is a draft
- [x] #3 A session with a subagent or a command in the background is known, and its question can be answered
<!-- AC:END -->
