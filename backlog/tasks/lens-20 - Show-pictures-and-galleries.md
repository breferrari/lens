---
id: LENS-20
title: Show pictures and galleries
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:57Z'
updated_date: '2026-12-23T21:40:42Z'
field_updated_at:
  content: '2026-12-23T21:40:42.390Z'
  status: '2026-12-23T21:40:42.390Z'
  assignee: '2026-12-23T21:40:42.390Z'
labels: []
milestone: m-0
dependencies:
  - LENS-18
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 18000
workflow_history:
  - at: '2026-12-23T17:05:00Z'
    status: To Do
  - at: '2026-12-23T21:40:42Z'
    from: To Do
    status: In Progress
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-022, FR-039.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Pictures open in every format the prototype opens, and fit the pane
- [ ] #2 A folder that is mostly pictures opens as a gallery
- [ ] #3 Home has the button for the folder of pictures, and LENS_PICTURES changes the folder
- [ ] #4 Without the helpers, Lens says what is missing
- [ ] #5 No temporary picture is left after Lens ends
- [ ] #6 TestInvariant8: a folder that cannot be read is not shown as empty
- [ ] #7 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
The shape:

- core.Image is a picture as data: the bytes of a PNG and its size in pixels. A Document can be one picture, and an Item of its list can have one, which makes the list a gallery.
- internal/reader makes them. magick draws every format but SVG, rsvg-convert draws SVG. The bytes go in and out through pipes, and magick is told that it may write no temporary file. So nothing can be left behind, however Lens ends.
- What a picture is, is read from its first bytes, never from its name alone. Only the formats of the prototype reach a helper, each under its own name.
- Pictures that were made stay in memory up to a limit, so that coming back to a gallery starts no command.
- internal/screen places them, and internal/tty is the only part that writes the codes. It takes them away before anything else is drawn in their place, on a new size, and when Lens ends or crashes.
- The folder of pictures is a kind of Ref of its own. The loop counts what is in it beside itself, as a Source, so a folder that cannot be read says so.
<!-- SECTION:PLAN:END -->
