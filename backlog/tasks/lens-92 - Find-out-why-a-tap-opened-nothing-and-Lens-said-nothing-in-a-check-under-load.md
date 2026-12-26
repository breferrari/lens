---
id: LENS-92
title: Find out why a tap opened nothing and Lens said nothing, in a check under load
status: Done
assignee: []
created_date: '2026-12-26T18:20:43Z'
updated_date: '2026-12-26T19:18:52Z'
field_updated_at:
  status: '2026-12-26T19:18:52.831Z'
  content: '2026-12-26T19:18:52.831Z'
labels: []
dependencies: []
ordinal: 82000
workflow_history:
  - at: '2026-12-26T18:20:47Z'
    status: To Do
  - at: '2026-12-26T19:18:52Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On 2026-12-26 a full check failed: seven tests of the whole program each waited two minutes for a page that did not open after a tap. Three runs of tests went on together on one machine then: the full check, and two runs of package tests in another worktree, at a load of about 40. The picture each time: the tap was sent, no page opened, Lens said nothing, and the test's helper waited, because it taps again only when Lens says that the row moved. The cause was not found. Alone the tests pass; beside 60 programs that only use the processor they pass; two runs of the same tests started together pass. The first question to answer: can a tap that opens nothing and says nothing happen to a person, outside tests? Next step: read what such a tap leaves in the debug log, in a run that is made to fail again. No wait is to be raised.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 It is known whether a tap can open nothing and say nothing outside tests
- [x] #2 The cause is found, or what was tried is written down so that nobody tries it again
- [x] #3 No wait was raised to make it pass
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Found on 2026-12-26. Lens was not at fault: in the failed runs its log has no tap at all, neither taken nor refused, and the test says of itself that it sent none. Two faults of the tests' helper, both mended: it waited until a read from Lens ended exactly with a frame, which on a busy machine does not come, so one look took 91 seconds; and it kept all that Lens ever drew in a string that was copied at each read, so its reading fell behind. The helper now gives the screen whole frames only and keeps what was drawn without copying, and it says what it waited for, how many taps it sent and the end of the log when a page does not come. The load came from the check script of the one who ran it, which ran the tests of the app a second time beside all tests; the check of the repository does not. Tried and taken back: to look at the screen while the reading is behind. Then the test taps where a thing was, and opens another thing or nothing. What is left: a machine so busy that the test cannot read as fast as Lens draws fails after 90 seconds, and says why.
<!-- SECTION:NOTES:END -->
