---
id: LENS-72
title: Show each mentioned thing once, and not again if it has a card
status: To Do
assignee: []
created_date: '2026-12-25T22:56:49Z'
updated_date: '2026-12-25T22:57:25Z'
field_updated_at:
  content: '2026-12-25T22:57:25.752Z'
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
The maintainer saw six lines under 'Mentioned in your other panes', of which almost none should be a line. When everything that is mentioned already has a card further up, the section should nearly disappear. What is behind it: two mentions are compared by their text, so one commit written with 7 and with 9 characters is two. A worktree always gets a line, and its name is the text as it was written, so it can be a whole path. The pull request was new: GitHub had answered about its number, but the list of open pull requests did not have it yet. Lens does not know yet which commits belong to a pull request.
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
- [ ] #8 If GitHub says that a mentioned number is an open pull request that Lens has not in its list, Lens asks for the list again at once, and not only a minute later
- [ ] #9 A pull request whose card is hidden behind 'more pull requests' keeps its line, because no card is to be seen
<!-- AC:END -->
