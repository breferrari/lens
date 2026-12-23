---
id: LENS-3
title: Bring in the invented world as a test setup
status: To Do
assignee: []
created_date: '2026-12-23T14:49:38Z'
labels: []
dependencies:
  - LENS-1
priority: high
type: task
ordinal: 3000
workflow_history:
  - at: '2026-12-23T14:49:39Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fake sessions, projects, Rex and gh, so tests and pictures never touch real work. The scripts that made the README pictures are the starting point.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Tests run with no Rex, no gh and no network
- [ ] #2 Every file was checked for private text before it was committed
- [ ] #3 It can show a question, a permission prompt, a multi-select, free text and an unsent draft
<!-- AC:END -->
