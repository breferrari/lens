---
id: LENS-36
title: Publish signed builds as releases
status: To Do
assignee: []
created_date: '2026-12-24T15:31:49Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
priority: medium
type: task
ordinal: 34000
workflow_history:
  - at: '2026-12-24T15:31:52Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
So that nobody needs Go to run Lens. Lens reads the keyboard and taps through macOS only today (internal/tty), so the first builds are for the Mac: arm64 and amd64. The private key never enters the repository. Where it is kept is the maintainer's decision, before this starts. Not before Lens is on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A tag makes a GitHub release with a build for each kind of Mac and a file with their checksums
- [ ] #2 Each release has a signature that Lens can check with a public key built into it, with Go's own library only
- [ ] #3 A person can install Lens with the steps in the README on a Mac without Go
- [ ] #4 lens says which version it is
<!-- AC:END -->
