---
id: LENS-34
title: Record the pictures of the README with a command
status: To Do
assignee: []
created_date: '2026-12-24T14:52:32Z'
updated_date: '2026-12-25T08:58:28Z'
field_updated_at:
  content: '2026-12-25T08:58:28.910Z'
labels: []
dependencies:
  - LENS-54
references:
  - README.md
ordinal: 49000
workflow_history:
  - at: '2026-12-24T14:52:33Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The pictures are drawn by Lens in the invented world, but by hand, and as stills. When a screen changes, the next person should be able to make them again. The recording lost the mark that shows where a tap lands, and shows nothing of what moves. After the new card of a pull request, or they would show the old one.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A command in tools/ takes a file with steps and writes a picture or an animation from the invented world
- [ ] #2 Each picture of the README has its steps file, and the command makes all of them again from today's Lens
- [ ] #3 A recording shows where each tap lands before the page answers, and Lens itself draws no such mark
- [ ] #4 A recording shows what moves: the colours of the name and of the running checks, and the cards coming in
- [ ] #5 The README also shows the board of tasks and a dialog with several questions
- [ ] #6 docs/logo.svg moves its colours as Lens does, from the rows and colours of Lens itself, without a jump, and stands still for who asks for less motion
- [ ] #7 The maintainer looked at all of them before the pull request
<!-- AC:END -->
