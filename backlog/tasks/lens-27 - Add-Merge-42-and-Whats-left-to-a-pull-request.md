---
id: LENS-27
title: 'Add "Merge #42" and "What''s left?" to a pull request'
status: To Do
assignee: []
created_date: '2026-12-23T17:05:16Z'
updated_date: '2026-12-23T17:22:43Z'
field_updated_at:
  content: '2026-12-23T17:22:43.135Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lens merges nothing itself. FR-024, story 4.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestInvariant4: the confirming button names the pull request by number and the session
- [ ] #2 With two sessions in the repository the user chooses, and with none there is no button that sends
- [ ] #3 Only a pull request that can be merged offers it
- [ ] #4 TestInvariant2, 3 and 13 hold here too: never over a draft, only into a certain pane, only after two taps
- [ ] #5 The exact words are shown before the confirming tap
- [ ] #6 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->
