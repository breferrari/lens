---
id: LENS-20
title: Show pictures and galleries
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:57Z'
updated_date: '2026-12-23T21:59:59Z'
field_updated_at:
  status: '2026-12-23T21:59:59.653Z'
  assignee: '2026-12-23T21:40:42.390Z'
  content: '2026-12-23T21:59:59.653Z'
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
  - at: '2026-12-23T21:59:59Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6, 7]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-022, FR-039.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Pictures open in every format the prototype opens, and fit the pane
- [x] #2 A folder that is mostly pictures opens as a gallery
- [x] #3 Home has the button for the folder of pictures, and LENS_PICTURES changes the folder
- [x] #4 Without the helpers, Lens says what is missing
- [x] #5 No temporary picture is left after Lens ends
- [x] #6 TestInvariant8: a folder that cannot be read is not shown as empty
- [x] #7 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
How each criterion was checked:

1. TestTheRealHelpersDrawEveryFormat opens PNG, JPEG, GIF, WebP, HEIC, TIFF and SVG with the real helpers, also under a wrong name. It is skipped where they are not installed, as in CI. TestAPictureKeepsItsShape and TestPicturesStayInTheirPlace: a picture fits, and covers no text and no button, in panes from 2 to 128 columns and up to 49 rows.
2. TestAFolderOfPicturesIsAGallery: half of the files is enough, as in the prototype.
3. TestHomeHasAButtonForThePictures, TestTheFolderOfPicturesIsBesideLens, and TestNoPictureIsLeft, which opens the folder in LENS_PICTURES through the button in the whole program.
4. TestWithoutTheHelpersItSaysWhatIsMissing.
5. Pictures go through pipes and are never written to a file. TestTheRealHelpersDrawEveryFormat runs the helpers where the system refuses them any write. TestNoPictureIsLeft compares the files before and after q, SIGTERM, SIGHUP and SIGKILL.
6. TestInvariant8 in reader, screen and app.
7. picture and gallery are compared whole, except for the bar. home-end is compared from MORE down to the button that quits, now with nothing left out. What the prototype has above it comes with other tasks.

Seen in a real Rex 1.0.1 pane in the invented world: the gallery opens, and Rex says that it no longer has a picture after the code that clears them.

For the maintainer:

- FR-022 says that files over 2 MB are not drawn. The prototype draws larger pictures, and photos are often larger. So a picture has a limit of its own, 100 MB. The plan says so. FR-022 itself is unchanged.
- Large pictures take a while to send. See research.md. Sending each picture only once and then moving it would make scrolling a gallery lighter. Rex can do that. The prototype does not, so it is not in here.
- A photo that says it has to be turned is not turned, as in the prototype.
<!-- SECTION:NOTES:END -->
