---
id: LENS-64
title: Let a sign say by its motion what is true
status: To Do
assignee: []
created_date: '2026-12-25T15:57:14Z'
labels: []
dependencies: []
ordinal: 58000
workflow_history:
  - at: '2026-12-25T15:57:16Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Every sign of something that works breathes slowly today, so motion says little. The maintainer decided on two motions with one meaning each: turning says that something is running, and breathing says look here. What Lens cannot know is left out and named.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Before it is built, the maintainer or their coordinator knows whether Lens can see that a session waits on a long command, which signs turn well in the terminals that Lens runs in, and what the sign that fills does to the card of a pull request
- [ ] #2 A sign stands still if nothing runs and nothing is asked: a finished session, a pull request that is ready or fails, and a task in progress that no session works on now
- [ ] #3 It turns if something runs: a session that works, checks that run, and a task that a session works on
- [ ] #4 It breathes if the user is asked: a question, a permission, or a task with a question
- [ ] #5 It turns and breathes if something runs and is worth a look: a working session with 90 percent of its context or more, checks of which one has failed already, and a session that waits on something slow
- [ ] #6 A sign that fills says how far the criteria of a task or the checks of a pull request are. It stands still, and breathes while they still move. A session has none, because nobody knows how far it is
- [ ] #7 Nothing moves where the user wants no motion
<!-- AC:END -->
