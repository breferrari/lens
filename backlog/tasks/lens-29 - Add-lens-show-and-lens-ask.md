---
id: LENS-29
title: Add lens show and lens ask
status: Done
assignee: []
created_date: '2026-12-23T17:05:21Z'
updated_date: '2026-12-23T23:05:41Z'
field_updated_at:
  status: '2026-12-23T23:05:41.541Z'
  content: '2026-12-23T23:05:41.541Z'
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
  - at: '2026-12-23T23:05:41Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6, 7]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-028 to FR-030, story 8, and the contract for commands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Both work as in the contract, with --title and with pictures as options, and fail when Lens is not running
- [x] #2 An answer goes only to the asking session, at rest, after two taps, and Type it types without sending
- [x] #3 TestInvariant7: only the same user can reach Lens
- [x] #4 A question that is being answered is never replaced
- [x] #5 TestInvariant2, 3 and 13 hold here too: never over a draft, only into a certain pane, only after two taps
- [x] #6 TestInvariant5: what an agent asks or shows is shown without control codes
- [x] #7 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The pane is found by what the terminal calls it inside (REX_BLOCK for Rex), so a request cannot name a session. While an agent still works, an option can be marked, but not sent. What comes while something is being answered waits on Home. Tried from end to end with the real commands in the invented world.
<!-- SECTION:NOTES:END -->
