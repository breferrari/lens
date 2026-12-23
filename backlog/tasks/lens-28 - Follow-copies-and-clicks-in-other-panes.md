---
id: LENS-28
title: Follow copies and clicks in other panes
status: To Do
assignee: []
created_date: '2026-12-23T17:05:18Z'
updated_date: '2026-12-23T17:22:44Z'
field_updated_at:
  content: '2026-12-23T17:22:44.269Z'
labels: []
milestone: m-0
dependencies:
  - LENS-17
  - LENS-22
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 26000
workflow_history:
  - at: '2026-12-23T17:05:20Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-026 to FR-028, FR-036, story 7.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 With Follow on, what is copied, selected or clicked in another pane opens
- [ ] #2 Words that are not something to open are searched for in the notes by themselves
- [ ] #3 TestInvariant6: text that leads to nothing is never shown or logged, and text that is not something to open never leaves this machine
- [ ] #4 A question that is being answered is never replaced
- [ ] #5 TestInvariant5: what was copied is shown without control codes, where it is shown at all
<!-- AC:END -->
