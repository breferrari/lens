---
id: LENS-38
title: Update Lens with a tap
status: Done
assignee: []
created_date: '2026-12-24T15:31:55Z'
updated_date: '2026-12-26T22:11:28Z'
field_updated_at:
  status: '2026-12-25T23:56:49.964Z'
  content: '2026-12-26T22:11:28.787Z'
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
  - at: '2026-12-25T23:28:57Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T23:56:49Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lens types into live sessions, so a file that is not verified must never run. Nothing happens without a tap. The new version starts through lens reload, which exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The tap downloads the release, checks checksum and signature, replaces the file and reloads in the same pane
- [x] #2 A wrong checksum, a wrong or missing signature, or a broken download changes nothing, and Lens says why
- [x] #3 An older version is refused, also when its signature is right
- [x] #4 If the new version does not start, the old one is still there and Lens says how to go back
- [x] #5 Nothing is downloaded or replaced without a tap
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-26, the first update on a real release, by the maintainer: a Lens built from the source of main before v0.2.0 showed the tile for v0.2.0 after a restart, with 'this one: built from the source'. Two taps installed it and it restarted in its pane. Checked afterwards: the file says lens v0.2.0, its checksum is the one in the release's SHA256SUMS, the same process runs the new program, and the old file is kept beside it. Not reported: whether the tile was gone afterwards, what the screen said about what is new, and how the bar of the download ended.

2026-12-26, the maintainer on the same update: after the second tap it just restarted, with no update tile, straight to Home, and nothing said what is new in v0.2.0. Nothing was said about the bar of the download.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Two taps on the tile of a newer release install it: the first says what will happen, the second is on a button that names the version. Lens downloads it with gh, checks the signature and the checksum, keeps the old program as lens.old and restarts as after lens reload. If anything is wrong nothing changes and the tile says why. If the new version cannot start, the old one goes on and the tile has the command to go back. TestLensUpdatesItself does all of it with the real program in the invented world. The download has no bar, because gh does not say how far it is.
<!-- SECTION:FINAL_SUMMARY:END -->
