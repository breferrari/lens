---
id: LENS-30
title: Add lens reload
status: Done
assignee: []
created_date: '2026-12-23T17:05:23Z'
updated_date: '2026-12-23T23:14:29Z'
field_updated_at:
  content: '2026-12-23T23:14:29.734Z'
  status: '2026-12-23T23:14:29.734Z'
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
  - at: '2026-12-23T23:14:29Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-040, story 10.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The installed version starts in the same pane with the same settings
- [x] #2 A new version that cannot start leaves the old one running, and Lens says why
- [x] #3 A reload while an answer is sent never sends it twice
- [x] #4 TestInvariant7: during a reload no second Lens can start, and the new one owns the socket
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestInvariant7ReloadKeepsOneLensInThePane installs three versions over a running Lens: one that fails, one that is gone when it is needed, and one that works. The last one first tries to start another Lens, and cannot. TestAReloadNeverSendsTwice covers an answer before, during and after the reload.
<!-- SECTION:NOTES:END -->
