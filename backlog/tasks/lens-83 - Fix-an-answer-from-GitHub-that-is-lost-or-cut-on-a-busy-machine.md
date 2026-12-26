---
id: LENS-83
title: Fix an answer from GitHub that is lost or cut on a busy machine
status: Done
assignee: []
created_date: '2026-12-26T15:54:35Z'
updated_date: '2026-12-26T15:54:41Z'
field_updated_at:
  status: '2026-12-26T15:54:41.167Z'
  content: '2026-12-26T15:54:41.167Z'
labels: []
dependencies: []
ordinal: 75000
workflow_history:
  - at: '2026-12-26T15:54:39Z'
    status: To Do
  - at: '2026-12-26T15:54:41Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lens read what gh wrote through a pipe, and gave up one second after gh had ended if it had not read to the end. On a machine so busy that Lens did not get its turn in that second, the answer was lost with an error, and what was read by then could be short. A test failed that way on GitHub. Measured with a program that leaves nothing running and writes 40,000 bytes: beside 60 programs that only use the processor the second ran out 10 times in 1,200, and 6 of those answers were short. For a tap that opens a pull request there is no next asking that repairs it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gh writes into files and not to Lens, so that what it wrote is whole when it has ended, with no time in which it must be read
- [x] #2 A program that gh leaves running with its output neither holds Lens up nor costs the answer
- [x] #3 The files are for this user only and have no name any more when gh starts, so nothing of an answer stays, however Lens ends
- [x] #4 A gh that writes without end is still stopped and named as too long
<!-- AC:END -->
