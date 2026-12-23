---
id: LENS-30
title: Add lens reload
status: To Do
assignee: []
created_date: '2026-12-23T17:05:23Z'
updated_date: '2026-12-23T17:22:46Z'
field_updated_at:
  content: '2026-12-23T17:22:46.610Z'
labels: []
milestone: m-0
dependencies:
  - LENS-29
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 28000
workflow_history:
  - at: '2026-12-23T17:05:26Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-040, story 10.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The installed version starts in the same pane with the same settings
- [ ] #2 A new version that cannot start leaves the old one running, and Lens says why
- [ ] #3 A reload while an answer is sent never sends it twice
- [ ] #4 TestInvariant7: during a reload no second Lens can start, and the new one owns the socket
<!-- AC:END -->
