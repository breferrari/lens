---
id: LENS-7
title: Capture the other permission prompts
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T16:13:38Z'
updated_date: '2026-12-23T16:19:37Z'
field_updated_at:
  status: '2026-12-23T16:19:37.724Z'
  assignee: '2026-12-23T16:13:44.381Z'
  content: '2026-12-23T16:19:37.724Z'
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
  - at: '2026-12-23T16:19:37Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
LENS-4 showed that Lens can read questions and shell commands safely. Permission to edit or create a file, fetch a page, search the web, read outside the folder or use an MCP tool was not tried, so Lens would refuse them. They are common, so they decide how useful answering from Lens is.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each kind is captured from a throwaway session, or the report says why not
- [x] #2 The report says for each kind whether Rex's record and the screen can be compared, and what Lens must refuse
- [x] #3 Zero wrong sends among the kinds it can answer, checked against what Claude Code did
- [x] #4 The report lists which answers grant a lasting permission, for invariant 4
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Capture each kind at 100 and 50 columns, with Rex's record. 2. Extend the throwaway reader and run it on every capture. 3. Answer fresh prompts of each kind and check what happened. 4. Add to the report.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Edits, new files, pages, reads outside the project, web searches and MCP tools can all be answered safely when Rex's record and the screen agree. 0 wrong answers in 33, so 0 in 73 with LENS-4. Every answer besides yes and no grants a lasting permission. Prompts longer than the pane are refused. The report is docs/reading-a-question.md.
<!-- SECTION:FINAL_SUMMARY:END -->
