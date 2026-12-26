---
id: LENS-79
title: Fix the wide recording of the README, which Safari does not show
status: Done
assignee: []
created_date: '2026-12-26T14:40:55Z'
updated_date: '2026-12-26T16:13:35Z'
field_updated_at:
  status: '2026-12-26T16:13:35.015Z'
  content: '2026-12-26T16:13:35.015Z'
labels: []
dependencies: []
ordinal: 72000
workflow_history:
  - at: '2026-12-26T14:40:57Z'
    status: To Do
  - at: '2026-12-26T14:50:27Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2, 3]}
  - at: '2026-12-26T16:13:35Z'
    from: In Progress
    status: Done
    checked: {ac: [4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The wide recording shows as a broken picture in Safari. Apple's picture reader refuses a GIF whose frames times width times height are more than 250 million pixels, and this one has 502 frames of 1233 by 921. As an animated PNG the same frames are read.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The wide recording of the README is read by Apple's picture reader, with every frame and at the size it had
- [x] #2 The pictures tool writes a recording as an animated PNG when its name ends in .png
- [x] #3 A test says so if a recording in docs is a GIF that Apple's reader refuses
- [x] #4 The maintainer saw the recording play on the page of the repository in Safari
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The recording keeps its 502 frames and their times: each frame of the PNG was compared with the GIF it replaces. It weighs 2.8 MB, the GIF 3.5 MB. Apple's reader reads a GIF of 220 such frames and none of 221, anywhere in the file.

The maintainer saw the recording play on the page of the repository in Safari on 2026-12-26.
<!-- SECTION:NOTES:END -->
