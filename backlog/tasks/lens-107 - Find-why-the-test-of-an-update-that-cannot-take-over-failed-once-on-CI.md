---
id: LENS-107
title: Find why the test of an update that cannot take over failed once on CI
status: In Progress
assignee: []
created_date: '2026-12-27T21:51:55Z'
updated_date: '2026-12-27T21:52:02Z'
field_updated_at:
  status: '2026-12-27T21:52:02.829Z'
labels: []
dependencies: []
ordinal: 96000
workflow_history:
  - at: '2026-12-27T21:51:56Z'
    status: To Do
  - at: '2026-12-27T21:52:02Z'
    from: To Do
    status: In Progress
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
TestAnUpdateThatCannotTakeOverSaysHowToGoBack failed once on GitHub, on a pull request that changed only the rules and a task file. It took 93 seconds there, with shuffle seed 1798407624698585000. The test said that Install v0.2.0 did not come while it waited for the page after a tap at row 19, after 1 tap, and the screen it printed was still Home. The same test passed on main at the commit before. So it depends on timing on the CI machine, or on order. The cause is to be found, not only the run repeated: the test is to be made faster or the cause removed, and no wait is to be raised.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The cause of the failure is found and written down here: the test, or Lens itself, and if Lens, what a person would meet
- [ ] #2 The cause is removed, without a longer wait and without a change the user sees
- [ ] #3 The test passes with that shuffle seed, and many times in a row with the race detector
<!-- AC:END -->
