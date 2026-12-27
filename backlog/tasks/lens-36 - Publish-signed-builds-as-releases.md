---
id: LENS-36
title: Publish signed builds as releases
status: To verify
assignee: []
created_date: '2026-12-24T15:31:49Z'
updated_date: '2026-12-27T11:47:39Z'
field_updated_at:
  status: '2026-12-27T11:47:39.225Z'
  content: '2026-12-27T11:47:39.225Z'
labels: []
dependencies: []
references:
  - docs/releasing.md
priority: medium
type: task
ordinal: 34000
workflow_history:
  - at: '2026-12-24T15:31:52Z'
    status: To Do
  - at: '2026-12-24T19:38:30Z'
    from: To Do
    status: In Progress
  - at: '2026-12-24T19:51:47Z'
    checked: {ac: [2, 4]}
  - at: '2026-12-26T03:14:24Z'
    checked: {ac: [1]}
  - at: '2026-12-26T22:47:50Z'
    from: In Progress
    status: To verify
  - at: '2026-12-27T11:16:00Z'
    from: To verify
    status: In Progress
  - at: '2026-12-27T11:47:39Z'
    from: In Progress
    status: To verify
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
So that nobody needs Go to run Lens. Lens reads the keyboard and taps through macOS only today (internal/tty), so the first builds are for the Mac: arm64 and amd64. The private key never enters the repository. Where it is kept is the maintainer's decision, before this starts. Not before Lens is on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A tag makes a GitHub release with a build for each kind of Mac and a file with their checksums
- [x] #2 Each release has a signature that Lens can check with a public key built into it, with Go's own library only
- [ ] #3 A person can install Lens with the steps in the README on a Mac without Go
- [x] #4 lens says which version it is
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Tried in a scratch clone with a throwaway key: both builds, the checksums, the signature, and the refusals. Two builds of one commit are the same. The settings on GitHub are made and keys.txt has the two public keys. Open: the first release. It shows that the private keys on GitHub belong to them (1), and then the README gets the steps to install (3).

Criterion 1: release v0.1.0 of 2026-12-25 came from a tag on main and has a build for each kind of Mac, SHA256SUMS and SHA256SUMS.sig. The coordinator checked that day that the signature verifies with the built-in key.

Moved back from To verify: the README has no steps to install a released build yet, so the open criterion cannot be tried. To build: the steps for a released build in the README (download, check against SHA256SUMS, make it runnable, where to put it, first start), each tried against a release with Go out of the path. Then To verify.

The README has the steps for a released build. Tried on 2026-12-27 against v0.2.1 on a Mac with an Apple chip, with Go out of the path: the download, the check against SHA256SUMS (it said OK), making it a program, and lens version (it said lens v0.2.1). Not tried: the start in a Rex pane, because another Lens was running and only one runs at a time, and a Mac with an Intel chip. To try, on a Mac without Go: follow the steps under Run it in the README from the first line to the start in a pane.
<!-- SECTION:NOTES:END -->
