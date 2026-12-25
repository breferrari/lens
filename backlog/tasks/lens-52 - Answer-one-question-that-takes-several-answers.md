---
id: LENS-52
title: Answer one question that takes several answers
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-25T00:01:20Z'
updated_date: '2026-12-25T00:04:13Z'
field_updated_at:
  content: '2026-12-25T00:04:13.184Z'
labels: []
dependencies:
  - LENS-51
references:
  - specs/003-several-questions/spec.md
ordinal: 46000
workflow_history:
  - at: '2026-12-25T00:01:22Z'
    status: In Progress
  - at: '2026-12-25T00:04:13Z'
    checked: {ac: [1, 2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Such a question has a row that submits in place of a last page, so it was refused. The maintainer asked for it on 2026-12-25.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each step of the captures at 46 columns is read as index.json says
- [x] #2 In the invented world two answers are ticked and submitted, and the session gets exactly the expected keys
<!-- AC:END -->
