---
id: LENS-64
title: Let a sign say by its motion what is true
status: Done
assignee: []
created_date: '2026-12-25T15:57:14Z'
updated_date: '2026-12-25T20:26:09Z'
field_updated_at:
  status: '2026-12-25T17:54:23.345Z'
  content: '2026-12-25T20:26:09.851Z'
labels: []
dependencies: []
ordinal: 58000
workflow_history:
  - at: '2026-12-25T15:57:16Z'
    status: To Do
  - at: '2026-12-25T17:13:03Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T17:54:14Z'
    checked: {ac: [1, 2, 3, 4, 5, 6, 7]}
  - at: '2026-12-25T17:54:23Z'
    from: In Progress
    status: Done
  - at: '2026-12-25T20:25:58Z'
    checked: {ac: [8, 9, 10]}
  - at: '2026-12-25T20:26:09Z'
    checked: {ac: [10]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Every sign of something that works breathes slowly today, so motion says little. The maintainer decided on two motions with one meaning each: turning says that something is running, and breathing says look here. What Lens cannot know is left out and named.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Before it is built, the maintainer or their coordinator knows whether Lens can see that a session waits on a long command, which signs turn well in the terminals that Lens runs in, and what the sign that fills does to the card of a pull request
- [x] #2 A sign stands still if nothing runs and nothing is asked: a finished session, a pull request that is ready or fails, and a task in progress that no session works on now
- [x] #3 It turns if something runs: a session that works, checks that run, and a task that a session works on
- [x] #4 It breathes if the user is asked: a question, a permission, or a task with a question
- [x] #5 A sign that fills says how far the criteria of a task or the checks of a pull request are. It stands still, and breathes while they still move. A session has none, because nobody knows how far it is
- [x] #6 With few colours the signs still turn, and one that breathes stands in full colour
- [x] #7 Checks that run turn with the same half-circle as a session. A pull request of which a check has failed leads with a cross, and breathes while others still run
- [x] #8 The small button of a task or a pull request on another card says by its sign how far its criteria or checks are. Beside a bar there is no such sign
- [x] #9 That Lens itself is busy has a sign of its own, small and before words, which is never the first sign of a card, a small button or a count
- [x] #10 It turns and breathes if something runs and is worth a look: a working session with 90 percent of its context or more, and a session that waits on something slow
<!-- AC:END -->
