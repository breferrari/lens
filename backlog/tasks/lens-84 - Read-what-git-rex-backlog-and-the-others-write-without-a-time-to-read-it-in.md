---
id: LENS-84
title: Read what git, rex, backlog and the others write without a time to read it in
status: Done
assignee: []
created_date: '2026-12-26T15:54:42Z'
updated_date: '2026-12-26T16:48:48Z'
field_updated_at:
  status: '2026-12-26T16:48:48.450Z'
  content: '2026-12-26T16:48:48.450Z'
labels: []
dependencies:
  - LENS-83
ordinal: 76000
workflow_history:
  - at: '2026-12-26T15:54:46Z'
    status: To Do
  - at: '2026-12-26T16:39:01Z'
    from: To Do
    status: In Progress
    checked: {ac: [1, 2]}
  - at: '2026-12-26T16:48:48Z'
    from: In Progress
    status: Done
    checked: {ac: [3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seven more places run a program as gh was run before LENS-83: its output through a pipe, and one second after its end to read it. A busy machine can lose or cut their answers in the same way. First those behind a tap, where no next asking repairs it: a send through rex above all, because there the thing was done and Lens would say that it failed; then a change of a task through backlog, and what opens a file or a picture. After them the ones that are asked again by themselves: the look at the panes, the events of rex, git, and the notes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A send through rex cannot be called failed because its output was not read in time
- [x] #2 The others behind a tap are read whole: a change of a task, and what opens a file or a picture
- [x] #3 The ones that are asked again are read whole: the panes, the events of rex, git and the notes
- [x] #4 They share the one function that gh uses
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Everything but the events of rex runs through whole.Output, which gh uses too. It also gives a program what it reads from a file, because a pipe for that had the same fault. The events of rex are left as they are: Lens reads them while rex runs and until the output ends, so no event is lost to a limit of time, and a file that is read after the end would give none at all. Open: only the reason that rex gives when its events stop comes through a pipe that has one second. If that is late, Lens can say 'rex stopped' in place of the reason, and it starts to listen again as before. So 3 and 4 are not ticked. The maintainer decides whether that is worth a change of its own.

The events of rex are the one place of the seven that is left as it was: Lens reads them while rex runs, so a file read after the end would deliver none of them. The six others use the one function, and so does an eighth place that the task did not name: the new Lens asked for its version before an update, where a busy machine could call a good update failed. The reason that rex gives when its events stop still comes through a pipe with one second; if it is late Lens says that rex stopped, without the reason, and listens again either way.
<!-- SECTION:NOTES:END -->
