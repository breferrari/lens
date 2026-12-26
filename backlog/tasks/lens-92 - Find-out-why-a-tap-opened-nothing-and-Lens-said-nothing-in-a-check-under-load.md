---
id: LENS-92
title: Find out why a tap opened nothing and Lens said nothing, in a check under load
status: To Do
assignee: []
created_date: '2026-12-26T18:20:43Z'
labels: []
dependencies: []
ordinal: 82000
workflow_history:
  - at: '2026-12-26T18:20:47Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On 2026-12-26 a full check failed: seven tests of the whole program each waited two minutes for a page that did not open after a tap. Three runs of tests went on together on one machine then: the full check, and two runs of package tests in another worktree, at a load of about 40. The picture each time: the tap was sent, no page opened, Lens said nothing, and the test's helper waited, because it taps again only when Lens says that the row moved. The cause was not found. Alone the tests pass; beside 60 programs that only use the processor they pass; two runs of the same tests started together pass. The first question to answer: can a tap that opens nothing and says nothing happen to a person, outside tests? Next step: read what such a tap leaves in the debug log, in a run that is made to fail again. No wait is to be raised.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 It is known whether a tap can open nothing and say nothing outside tests
- [ ] #2 The cause is found, or what was tried is written down so that nobody tries it again
- [ ] #3 No wait was raised to make it pass
<!-- AC:END -->
