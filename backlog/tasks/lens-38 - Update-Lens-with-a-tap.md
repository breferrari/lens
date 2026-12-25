---
id: LENS-38
title: Update Lens with a tap
status: To Do
assignee: []
created_date: '2026-12-24T15:31:55Z'
updated_date: '2026-12-25T15:57:56Z'
field_updated_at:
  content: '2026-12-25T15:57:56.042Z'
labels: []
dependencies:
  - LENS-37
  - LENS-65
references:
  - specs/001-first-version/spec.md
priority: medium
type: task
ordinal: 36000
workflow_history:
  - at: '2026-12-24T15:31:57Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lens types into live sessions, so a file that is not verified must never run. Nothing happens without a tap. The new version starts through lens reload, which exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The tap downloads the release, checks checksum and signature, replaces the file and reloads in the same pane
- [ ] #2 A wrong checksum, a wrong or missing signature, or a broken download changes nothing, and Lens says why
- [ ] #3 An older version is refused, also when its signature is right
- [ ] #4 If the new version does not start, the old one is still there and Lens says how to go back
- [ ] #5 Nothing is downloaded or replaced without a tap
<!-- AC:END -->
