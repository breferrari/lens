---
id: LENS-44
title: Say why a pane is not shown, on every device
status: Done
assignee: []
created_date: '2026-12-24T21:09:09Z'
updated_date: '2026-12-26T22:11:21Z'
field_updated_at:
  content: '2026-12-26T22:11:21.716Z'
  status: '2026-12-26T22:11:21.716Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/plan.md
ordinal: 40000
workflow_history:
  - at: '2026-12-24T21:09:11Z'
    status: In Progress
  - at: '2026-12-24T21:09:31Z'
    checked: {ac: [1, 2, 3]}
  - at: '2026-12-26T22:11:21Z'
    from: In Progress
    status: Done
    checked: {ac: [4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Go to pane asks the Rex app to change the tab. An app may refuse, and Rex can report success when nothing changed. What Lens said about it was cut at the edge of a narrow pane, and it asked where it should tell.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A refusal names the setting to turn on, and is there whole at 40 to 50 columns, on every page
- [x] #2 When Rex reports success and nothing can have changed, Lens says so
- [x] #3 In the same tab, a Lens that fills it gives way to the pane
- [x] #4 Tried on Rex for iOS: the same tab, the same tab with Lens in Full, another tab, another session
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-26, the maintainer on the tasks that needed a try on the phone: "i have tried them all in my phone and they work".
<!-- SECTION:NOTES:END -->
