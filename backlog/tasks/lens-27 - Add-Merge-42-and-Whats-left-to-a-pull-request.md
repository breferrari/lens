---
id: LENS-27
title: 'Add "Merge #42" and "What''s left?" to a pull request'
status: Done
assignee: []
created_date: '2026-12-23T17:05:16Z'
updated_date: '2026-12-23T22:49:09Z'
field_updated_at:
  content: '2026-12-23T22:49:09.608Z'
  status: '2026-12-23T22:49:09.608Z'
labels: []
milestone: m-0
dependencies:
  - LENS-23
  - LENS-26
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 25000
workflow_history:
  - at: '2026-12-23T17:05:18Z'
    status: To Do
  - at: '2026-12-23T22:49:09Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lens merges nothing itself. FR-024, story 4.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestInvariant4: the confirming button names the pull request by number and the session
- [x] #2 With two sessions in the repository the user chooses, and with none there is no button that sends
- [x] #3 Only a pull request that can be merged offers it
- [x] #4 TestInvariant2, 3 and 13 hold here too: never over a draft, only into a certain pane, only after two taps
- [x] #5 The exact words are shown before the confirming tap
- [x] #6 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
With several sessions the first tap says what, the second says who, and the bar sends. The words can take two rows, because "What is left before #42 can merge? Short answer." does not fit into one at 50 columns. A long session name gets nearly the whole bar; if it still has no room, nothing can be sent. Sending was tested in the invented world.
<!-- SECTION:NOTES:END -->
