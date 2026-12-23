---
id: LENS-4
title: Find out whether Lens can always tell which question is open
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-23T14:49:39Z'
updated_date: '2026-12-23T16:10:31Z'
field_updated_at:
  status: '2026-12-23T15:59:10.975Z'
  assignee: '2026-12-23T15:59:10.975Z'
  content: '2026-12-23T16:10:31.407Z'
labels: []
dependencies:
  - LENS-2
  - LENS-3
priority: high
type: spike
ordinal: 4000
workflow_history:
  - at: '2026-12-23T14:49:39Z'
    status: To Do
  - at: '2026-12-23T15:59:10Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T16:10:31Z'
    checked: {ac: [1, 2, 4, 5, 6, 7]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
If this is not reliable, answering by tap is not safe. Compare Rex's program status (blocked) with what the screen shows. The screens come from a throwaway Claude Code session, as AGENTS.md allows, because invented ones prove nothing about the real program.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Covered: question, permission prompt, multi-select, free text, a question that changes just before the answer, an unsent draft
- [x] #2 The report says what works, what does not, and how a wrong read is prevented
- [ ] #3 The maintainer has seen the result before any feature spec is written
- [x] #4 The pass mark is zero wrong sends. Refusing is acceptable, and the report says how often it happens
- [x] #5 Also covered: two identical prompts in a row, a pane too small to show the whole question, an ordinary numbered list, a resumed session, and a pane whose Claude has exited
- [x] #6 The gap between the check and the key is measured, and the report says what a late key does
- [x] #7 The report says how Lens notices a screen it does not know, so that it stops offering answers and says so
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Start a throwaway Claude Code session in an empty folder and its own Rex session. 2. Capture every case in the criteria: screen, Rex's status record and the session file. 3. Try a reader against the captures, and against screens that must be refused. 4. Measure the gap between check and key, and what a late key does. 5. Report, then stop for the maintainer.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The report is docs/reading-a-question.md. Open: criterion 3.
<!-- SECTION:NOTES:END -->
