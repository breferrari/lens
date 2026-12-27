---
id: LENS-107
title: Find why the test of an update that cannot take over failed once on CI
status: Done
assignee: []
created_date: '2026-12-27T21:51:55Z'
updated_date: '2026-12-27T21:55:31Z'
field_updated_at:
  status: '2026-12-27T21:55:31.133Z'
  content: '2026-12-27T21:55:31.133Z'
labels: []
dependencies: []
ordinal: 96000
workflow_history:
  - at: '2026-12-27T21:51:56Z'
    status: To Do
  - at: '2026-12-27T21:52:02Z'
    from: To Do
    status: In Progress
  - at: '2026-12-27T21:55:31Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
TestAnUpdateThatCannotTakeOverSaysHowToGoBack failed once on GitHub, on a pull request that changed only the rules and a task file. It took 93 seconds there, with shuffle seed 1798407624698585000. The test said that Install v0.2.0 did not come while it waited for the page after a tap at row 19, after 1 tap, and the screen it printed was still Home. The same test passed on main at the commit before. So it depends on timing on the CI machine, or on order. The cause is to be found, not only the run repeated: the test is to be made faster or the cause removed, and no wait is to be raised.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The cause of the failure is found and written down here: the test, or Lens itself, and if Lens, what a person would meet
- [x] #2 The cause is removed, without a longer wait and without a change the user sees
- [x] #3 The test passes with that shuffle seed, and many times in a row with the race detector
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The cause was the test. The screen in the log of the failed run has the line of the update tile on row 21, and the tap went to row 19: two rows had come in above it, which is what the question of a task of the second project takes. The helper that waits for a whole Home before a tap waited for the pull requests and for a task of one project. Lens reads the board of each project on its own, so the tasks of the other one can come later and move what is below. The tap landed on a heading, which opens nothing and refuses nothing, and the test waited out its time. The helper now waits for the tasks of both projects. No wait is longer. A person meets only this: a tile that moves in the instant of a tap is missed, and the next tap takes. The failure was not reproduced by chance: the proof is the two rows in the log and the code that reads each project apart. The test passed 20 times in a row with the race detector, and the package passed with the seed of the failed run.
<!-- SECTION:NOTES:END -->
