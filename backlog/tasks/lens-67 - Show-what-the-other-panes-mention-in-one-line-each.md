---
id: LENS-67
title: Show what the other panes mention in one line each
status: Done
assignee: []
created_date: '2026-12-25T15:57:22Z'
updated_date: '2026-12-25T16:19:20Z'
field_updated_at:
  status: '2026-12-25T16:19:20.194Z'
  content: '2026-12-25T16:19:20.194Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 61000
workflow_history:
  - at: '2026-12-25T15:57:24Z'
    status: To Do
  - at: '2026-12-25T16:03:12Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T16:19:20Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The mentions are boxes today, and many of them nobody would tap. The maintainer decided on lines without boxes. Lens hides only what is too much or not relevant, and some paths are not relevant.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each has one line, and two on a phone: sign, name, what it is, how it stands, the session that named it and how long ago
- [x] #2 What has a card further up is not said twice. It is a small chip with how it stands, under a name that says so
- [x] #3 Something that could matter but of which Lens knows nothing more is a chip under earlier: a file of a project that it cannot find, or a pull request that it cannot look up
- [x] #4 A socket, a path in a temporary folder, and a path that begins with ../ and leads to nothing that Lens can open are not there at all
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Home has a line for each thing the other panes mention that Lens knows more about, and chips for the rest.

1. TestMentionsAreLinesAndChips at 46, 137 and 288 columns, TestHowLongAgoSomethingWasNamed.
2. TestMentionsAreLinesAndChips, TestAPullRequestWithoutACardHasALine.
3. TestWhatIsNotWorthAPlace, TestWhatIsKnownAboutAMention. Lens does not ask GitHub by itself about a number, so merged pull requests and issues are chips.
4. TestWhatIsNotWorthAPlace.
<!-- SECTION:FINAL_SUMMARY:END -->
