---
id: LENS-78
title: Make the tests of the app cheaper to run
status: Done
assignee: []
created_date: '2026-12-26T02:26:37Z'
updated_date: '2026-12-26T02:26:49Z'
field_updated_at:
  status: '2026-12-26T02:26:49.106Z'
  content: '2026-12-26T02:26:49.106Z'
labels: []
dependencies: []
ordinal: 71000
workflow_history:
  - at: '2026-12-26T02:26:39Z'
    status: To Do
  - at: '2026-12-26T02:26:49Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The tests of internal/app took 544 s to over 600 s on GitHub, at the limit of 10 minutes for a package, so a pull request failed there without a fault of its own. On the invented clock a test waits no time, but Lens draws the whole screen 30 times a second on Home, and under the race detector each drawing cost about 5 ms. The limit stays as it is.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The package takes about half the time on three processors, with no assertion or expected value changed
- [x] #2 The same frames come at the same moments: the saved screens match
<!-- AC:END -->
