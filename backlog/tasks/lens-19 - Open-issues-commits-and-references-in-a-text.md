---
id: LENS-19
title: Open issues, commits and references in a text
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:54Z'
updated_date: '2026-12-23T18:18:16Z'
field_updated_at:
  content: '2026-12-23T18:18:16.870Z'
  status: '2026-12-23T18:18:16.870Z'
  assignee: '2026-12-23T18:18:16.870Z'
labels: []
milestone: m-0
dependencies:
  - LENS-18
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 17000
workflow_history:
  - at: '2026-12-23T17:04:57Z'
    status: To Do
  - at: '2026-12-23T18:18:16Z'
    from: To Do
    status: In Progress
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-019, story 5.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Issues, pull requests and commits open, with comments and checks as in the prototype
- [ ] #2 Tapping a reference in a text, or just beside it, opens it
- [ ] #3 A number that exists in several repositories asks which one
- [ ] #4 LENS_CODE works as in the prototype
- [ ] #5 When GitHub does not answer, Lens says so
- [ ] #6 TestInvariant5 and 8 hold for what GitHub and git say
- [ ] #7 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
The shape:

- core: two kinds of Ref, an issue (or pull request) and a commit. FindRefs finds both, also a link to GitHub. Ref gets In: where to look first. A page passes it on to what it names of its own kind, so #39 in a pull request means its own repository first.
- internal/github: opens a number through gh, only with "pr view" and "issue view". A name may say the repository, or a project in LENS_CODE. Otherwise every repository of the other panes is asked, once each. One answer opens, several become a list. "Not there" and "did not answer" are told apart, and only the first may look like nothing.
- internal/git: opens a commit, and finds which folders belong to the same repository.
- main.go joins them with the reader's Markdown and its colours.
- internal/app: numbers and commits are looked for in the folders of the panes only, as in the prototype, not in the notes.
- internal/world: the stand-in for gh learns issues, --repo, and how gh says that something is not there. Issue 39 moves there from the program that saves the screens.

Order, each test first: core, world, git, github, app, main, comparison with the saved screens.
<!-- SECTION:PLAN:END -->
