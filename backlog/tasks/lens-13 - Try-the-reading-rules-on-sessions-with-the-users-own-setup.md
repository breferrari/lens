---
id: LENS-13
title: Try the reading rules on sessions with the user's own setup
status: To Do
assignee: []
created_date: '2026-12-23T17:04:38Z'
updated_date: '2026-12-23T17:48:37Z'
field_updated_at:
  content: '2026-12-23T17:48:37.112Z'
labels: []
milestone: m-0
dependencies:
  - LENS-8
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: spike
ordinal: 12000
workflow_history:
  - at: '2026-12-23T17:04:40Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
All captures come from safe mode, without a status line, hooks or plugins. This finds out what those change before the reader is built on it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The maintainer said yes before their real sessions are read
- [ ] #2 Nothing is sent, and only counts and reasons are kept, never a capture
- [ ] #3 The report says how often the rules refuse and why, and whether lines outside the prompt change by themselves
- [ ] #4 If the rules have to change, the report and the plan say how
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Look for these, which the captures cannot show: a prompt whose middle lines are redrawn or covered (file contents, tool arguments and descriptions stand only on the screen, so a missing line is not noticed), a status line of more than 4 lines or with a full line of its own, MCP tools with a title of their own, a warning above the question of a shell prompt, and paths shown with ~. Count how often each leads to a refusal.
<!-- SECTION:NOTES:END -->
