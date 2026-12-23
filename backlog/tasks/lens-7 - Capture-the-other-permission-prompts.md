---
id: LENS-7
title: Capture the other permission prompts
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-23T16:13:38Z'
updated_date: '2026-12-23T16:13:44Z'
field_updated_at:
  status: '2026-12-23T16:13:44.381Z'
  assignee: '2026-12-23T16:13:44.381Z'
  content: '2026-12-23T16:13:44.381Z'
labels: []
dependencies: []
priority: high
type: spike
ordinal: 7000
workflow_history:
  - at: '2026-12-23T16:13:41Z'
    status: To Do
  - at: '2026-12-23T16:13:44Z'
    from: To Do
    status: In Progress
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
LENS-4 showed that Lens can read questions and shell commands safely. Permission to edit or create a file, fetch a page, search the web, read outside the folder or use an MCP tool was not tried, so Lens would refuse them. They are common, so they decide how useful answering from Lens is.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Each kind is captured from a throwaway session, or the report says why not
- [ ] #2 The report says for each kind whether Rex's record and the screen can be compared, and what Lens must refuse
- [ ] #3 Zero wrong sends among the kinds it can answer, checked against what Claude Code did
- [ ] #4 The report lists which answers grant a lasting permission, for invariant 4
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Capture each kind at 100 and 50 columns, with Rex's record. 2. Extend the throwaway reader and run it on every capture. 3. Answer fresh prompts of each kind and check what happened. 4. Add to the report.
<!-- SECTION:PLAN:END -->
