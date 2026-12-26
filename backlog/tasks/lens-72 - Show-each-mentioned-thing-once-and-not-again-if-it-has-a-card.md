---
id: LENS-72
title: Show each mentioned thing once, and not again if it has a card
status: Done
assignee: []
created_date: '2026-12-25T22:56:49Z'
updated_date: '2026-12-25T23:09:15Z'
field_updated_at:
  content: '2026-12-25T23:09:15.179Z'
  status: '2026-12-25T23:09:15.179Z'
labels: []
dependencies:
  - LENS-67
references:
  - specs/001-first-version/spec.md
ordinal: 66000
workflow_history:
  - at: '2026-12-25T22:56:51Z'
    status: To Do
  - at: '2026-12-25T23:09:15Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6, 7, 8, 9]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer saw six lines under 'Mentioned in your other panes', of which almost none should be a line. When everything that is mentioned already has a card further up, the section should nearly disappear. What is behind it: two mentions are compared by their text, so one commit written with 7 and with 9 characters is two. A worktree always gets a line, and its name is the text as it was written, so it can be a whole path. The pull request was new: GitHub had answered about its number, but the list of open pull requests did not have it yet. Lens does not know yet which commits belong to a pull request.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One commit is one mention, at whatever length its id is written. The newest naming gives the session and the time
- [x] #2 A pull request that has a card is only a small button under 'has a card', with its state. It moves there when its card appears after it was mentioned
- [x] #3 A worktree that has its place under Worktrees is only a small button under 'has a card' too
- [x] #4 A thing is called by its name, never by a whole local path
- [x] #5 A commit that Lens knows to belong to a pull request, as its head, one of its commits or its merge commit, has no line. It counts as a mention of that pull request, in its line or in its small button
- [x] #6 A commit of no known pull request keeps its line
- [x] #7 When everything mentioned has a card, the section is its heading and one row of small buttons, as far as they fit
- [x] #8 If GitHub says that a mentioned number is an open pull request that Lens has not in its list, Lens asks for the list again at once, and not only a minute later
- [x] #9 A pull request whose card is hidden behind 'more pull requests' keeps its line, because no card is to be seen
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
GitHub says which pull request a commit belongs to, in the question that Lens already asks about numbers. TestACommitAmongTheMentions (1, 5, 6), TestWhatHasACardIsOnlyAChip (2, 3, 7), TestAMentionHasNoWholePath (4), TestANewPullRequestGetsItsCardAtOnce (2, 8), TestAPullRequestWithoutACardHasALine (9), TestThePullRequestOfACommit and TestCommitsAreAskedAboutToo (5).
<!-- SECTION:FINAL_SUMMARY:END -->
