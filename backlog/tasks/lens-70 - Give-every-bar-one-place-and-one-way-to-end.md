---
id: LENS-70
title: Give every bar one place and one way to end
status: To Do
assignee: []
created_date: '2026-12-25T15:57:30Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 64000
workflow_history:
  - at: '2026-12-25T15:57:32Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Built already: a piece for each check on the page of a pull request, with the moving colours, a small light in each piece that runs, and red for one that failed. The still pieces for the criteria of a task, green and without gaps once all are met. The still bar for the context of a session. This task has what is missing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The card of a pull request on Home has a piece for each check too, in GitHub's order, on a row of its own with the count and the minutes. The button that opens it stands alone on the last row
- [ ] #2 A soft light passes slowly over the pieces that are done and then rests. A piece that ends fills from the left and lights up once, and one that failed does so in red and stays red
- [ ] #3 A check that waits is dark, and one that was skipped or cancelled is a low line. A piece that runs never fills by itself
- [ ] #4 If GitHub gives no count, or nothing can be counted, a light with a tail goes to and fro
- [ ] #5 Whatever completes ends in the same way: the gaps close, one light crosses, and the bar turns green with its last words. That holds for the checks of a pull request and the criteria of a task. The download of an update follows when there is one
- [ ] #6 More checks than cells are one smooth bar
- [ ] #7 Everything eases in and out, and Lens draws often enough for that while something moves, and only then
- [ ] #8 With few colours, or where the user wants no motion, the pieces stand still
<!-- AC:END -->
