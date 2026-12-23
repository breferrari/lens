---
id: LENS-29
title: Add lens show and lens ask
status: In Progress
assignee: []
created_date: '2026-12-23T17:05:21Z'
updated_date: '2026-12-23T22:51:35Z'
field_updated_at:
  content: '2026-12-23T17:22:45.355Z'
  status: '2026-12-23T22:51:35.992Z'
labels: []
milestone: m-0
dependencies:
  - LENS-20
  - LENS-26
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 27000
workflow_history:
  - at: '2026-12-23T17:05:23Z'
    status: To Do
  - at: '2026-12-23T22:51:35Z'
    from: To Do
    status: In Progress
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-028 to FR-030, story 8, and the contract for commands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Both work as in the contract, with --title and with pictures as options, and fail when Lens is not running
- [ ] #2 An answer goes only to the asking session, at rest, after two taps, and Type it types without sending
- [ ] #3 TestInvariant7: only the same user can reach Lens
- [ ] #4 A question that is being answered is never replaced
- [ ] #5 TestInvariant2, 3 and 13 hold here too: never over a draft, only into a certain pane, only after two taps
- [ ] #6 TestInvariant5: what an agent asks or shows is shown without control codes
- [ ] #7 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->
