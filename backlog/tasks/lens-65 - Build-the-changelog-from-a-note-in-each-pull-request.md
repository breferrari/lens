---
id: LENS-65
title: Build the changelog from a note in each pull request
status: Done
assignee: []
created_date: '2026-12-25T15:57:17Z'
updated_date: '2026-12-27T11:12:04Z'
field_updated_at:
  status: '2026-12-27T11:12:04.628Z'
  content: '2026-12-26T22:59:42.839Z'
labels: []
dependencies: []
priority: high
ordinal: 59000
workflow_history:
  - at: '2026-12-25T15:57:19Z'
    status: To Do
  - at: '2026-12-25T16:04:40Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T16:07:10Z'
    checked: {ac: [1, 2, 3, 4, 5, 6]}
  - at: '2026-12-26T22:06:54Z'
    checked: {ac: [7]}
  - at: '2026-12-26T22:59:42Z'
    checked: {ac: [8]}
  - at: '2026-12-27T11:12:04Z'
    from: In Progress
    status: Done
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A release lists the titles of its pull requests today. Once Lens says that a new version is ready, its notes are read inside Lens, on a phone, at the moment of deciding. So they have to be short, in the words of a user, and something that Lens can read. It has to be there before v0.2.0, and before Lens shows an update on Home. v0.1.0 keeps the notes it has.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Before it is built, the maintainer or their coordinator knows where a note stands and what it looks like, who writes the headline of a release and where, and how the notes of several versions are shown to somebody who skipped some
- [x] #2 A change has its note in a small file of its own, in the pull request that makes it, so that two of them never meet in one file
- [x] #3 A note is New, Better or Fixed, and one sentence that says what the user sees or can do. It fits into two lines at 46 columns
- [x] #4 A change without a note is not in the changelog, and no check fails because of it
- [x] #5 A release has a headline of one line that says what it is about
- [x] #6 A note can say that the user has to do something themselves. Those come first
- [x] #7 A release makes three things from the same files: CHANGELOG.md, the text of the GitHub release, and a file of notes among the files of the release
- [x] #8 The file of notes is in SHA256SUMS, so the signature covers it. Lens shows it only if that is right, and makes its text safe to draw like any text from outside
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
docs/releasing.md explains the files. Tried in a scratch repository: the commands of the workflows, and how GitHub draws the text; an @name in a note becomes no mention. Open: how CHANGELOG.md and the headline get onto main, which the maintainer decides, and a real release that shows all three files (7). Lens does not show the notes yet: ReadNotes checks and cleans them, and LENS-37 uses it (8).

2026-12-26: v0.2.0 was the first release after the changelog. It has the three things from the same 23 notes: CHANGELOG.md on main, the text of the release on GitHub with the headline, and notes.json among its files, listed in SHA256SUMS.
<!-- SECTION:NOTES:END -->
