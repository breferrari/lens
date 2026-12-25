---
id: LENS-72
title: Show each mentioned thing once, and not again if it has a card
status: To Do
assignee: []
created_date: '2026-12-25T22:56:49Z'
labels: []
dependencies:
  - LENS-67
references:
  - specs/001-first-version/spec.md
ordinal: 66000
workflow_history:
  - at: '2026-12-25T22:56:51Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer saw six lines under 'Mentioned in your other panes', of which almost none should be a line. When everything that is mentioned already has a card further up, the section should nearly disappear. What is behind it: two mentions are compared by their text, so one commit written with 7 and with 9 characters is two. A worktree always gets a line, and its name is the text as it was written, so it can be a whole path. A pull request gets a line if its card is hidden behind 'more pull requests', or as long as GitHub has answered about its number but the list of open pull requests does not have it yet. Which of the two the maintainer saw is still to be found out. Lens does not know yet which commits belong to a pull request.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 One commit is one mention, at whatever length its id is written. The newest naming gives the session and the time
- [ ] #2 A pull request that has a card is only a small button under 'has a card', with its state. It moves there when its card appears after it was mentioned
- [ ] #3 A worktree that has its place under Worktrees is only a small button under 'has a card' too
- [ ] #4 A thing is called by its name, never by a whole local path
- [ ] #5 A commit that Lens knows to belong to a pull request, as its head, one of its commits or its merge commit, has no line. It counts as a mention of that pull request, in its line or in its small button
- [ ] #6 A commit of no known pull request keeps its line
- [ ] #7 When everything mentioned has a card, the section is its heading and one row of small buttons, as far as they fit
<!-- AC:END -->
