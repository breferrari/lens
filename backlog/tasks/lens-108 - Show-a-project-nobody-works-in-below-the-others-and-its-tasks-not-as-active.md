---
id: LENS-108
title: Show a project nobody works in below the others, and its tasks not as active
status: To Do
assignee: []
created_date: '2026-12-27T23:09:49Z'
labels: []
dependencies: []
ordinal: 97000
workflow_history:
  - at: '2026-12-27T23:09:51Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On Home, the card of a project is drawn the same whether a session works in it or not. A project that is there only because a workspace names it looks as if work is going on: its card stands first, and its tasks in progress have the sign and the bar of work under way. The maintainer, on seeing the Lens card first with no session in it: "if no session is working, tasks shouldn't be shown as active or at the top of the list". Refers to specs/004-backlog-view/spec.md, which this task edits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The cards of projects with a session in them come first, in the order they have today; the cards of projects without one come after them
- [ ] #2 In a card without a session, a task that is In Progress is not drawn as work under way: no sign of activity and no bar, and it says that nobody is on it
- [ ] #3 The header of Home and the heading of TASKS count as in progress only tasks of projects with a session, and say apart how many are in progress with nobody on them
- [ ] #4 Tasks to verify are shown as before in every card, since they wait for the maintainer and not for a session
- [ ] #5 A session that starts in such a project moves its card up and draws its tasks as active on the next reading, and the other way round when the last session there ends
- [ ] #6 The spec of the backlog view says this, and a saved screen shows a project with a session beside one without
<!-- AC:END -->
