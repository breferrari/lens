---
id: LENS-21
title: Find notes by name and search them
status: To Do
assignee: []
created_date: '2026-12-23T17:05:00Z'
updated_date: '2026-12-23T17:22:38Z'
field_updated_at:
  content: '2026-12-23T17:22:38.474Z'
labels: []
milestone: m-0
dependencies:
  - LENS-19
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 19000
workflow_history:
  - at: '2026-12-23T17:05:02Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
LENS_NOTES and LENS_QMD_INDEX. FR-019, FR-036.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A note opens by its name
- [ ] #2 A name that is not a note lists the notes that contain it, as in the prototype
- [ ] #3 Without the settings, notes are not mentioned. With them but without qmd, Lens says so when it is needed
- [ ] #4 TestInvariant5 and 8 hold for notes and for what qmd says
- [ ] #5 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->
