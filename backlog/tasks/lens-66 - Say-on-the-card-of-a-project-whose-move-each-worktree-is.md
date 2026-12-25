---
id: LENS-66
title: Say on the card of a project whose move each worktree is
status: Done
assignee: []
created_date: '2026-12-25T15:57:20Z'
updated_date: '2026-12-25T17:52:19Z'
field_updated_at:
  status: '2026-12-25T17:52:19.323Z'
  content: '2026-12-25T17:52:19.323Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 60000
workflow_history:
  - at: '2026-12-25T15:57:22Z'
    status: To Do
  - at: '2026-12-25T17:13:31Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T17:52:13Z'
    checked: {ac: [1]}
  - at: '2026-12-25T17:52:19Z'
    from: In Progress
    status: Done
    checked: {ac: [2, 3, 4, 5, 6, 7, 8, 9]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The card of a project's worktrees only counts them today. The maintainer decided what it says instead. Yellow is only for what is the user's to do. Lens has no button that deletes a worktree: it shows what can go, and a session removes it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each worktree with changes has a row with its name in bold: when it was last touched, how many files, lines added and removed, commits that are not pushed, whether it is behind main, its session, its task and its pull request with how that stands, and a way to its changes. The rest are counted
- [x] #2 The sign says whose move it is: teal if a session works in it, yellow if it has changes and nobody works on it, red with the file if it does not merge cleanly into main, and grey if it is left over or untouched
- [x] #3 Commits that are not pushed are grey if a session has the worktree, and yellow if nobody does
- [x] #4 A file that two worktrees changed is named on both in yellow. Of several, two are named and the rest counted
- [x] #5 A worktree whose pull request is merged or closed is called left over only if Lens can tie its branch to that pull request. The head counts them, with the room they take on the disk, which is measured rarely and only for them
- [x] #6 The main checkout is the first row and is called where you work, with its changed files and how far it is behind origin
- [x] #7 The order is: does not merge, shares a file, has nobody, and then by when it was last touched
- [x] #8 A long line goes on in the next row, and a file has a row of its own and is never cut
- [x] #9 What Lens cannot know is left out, and said before it is built
<!-- AC:END -->
