---
id: LENS-35
title: Give Lens the look and the motion of the new prototype
status: Done
assignee: []
created_date: '2026-12-24T15:31:39Z'
updated_date: '2026-12-24T17:35:41Z'
field_updated_at:
  status: '2026-12-24T17:35:41.525Z'
  content: '2026-12-24T17:35:41.525Z'
labels: []
dependencies: []
references:
  - .specify/memory/constitution.md
priority: medium
type: feature
ordinal: 33000
workflow_history:
  - at: '2026-12-24T15:31:41Z'
    status: To Do
  - at: '2026-12-24T16:00:39Z'
    from: To Do
    status: In Progress
  - at: '2026-12-24T16:26:58Z'
    checked: {ac: [1]}
  - at: '2026-12-24T16:58:31Z'
    checked: {ac: [2]}
  - at: '2026-12-24T17:35:41Z'
    from: In Progress
    status: Done
    checked: {ac: [3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The maintainer chose the look of the prototype on the branch prototype/look, with its motion, for every page. It is the measure: where Lens differs from it, that is a defect, unless the maintainer agreed. Where real data needs something that it does not show, a picture comes first. It is drawn with Bubble Tea, Lip Gloss and Bubbles (decision-3). Taps, the Rex bridge, the picture icons and all that Lens does today go on working. The dialogs of an update belong to LENS-37 and LENS-38. It began as a trial of one screen on the branch try-lip-gloss, which is not merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Bubble Tea runs the program, with every screen as it was before
- [x] #2 Home, the bar, the dialog before quitting and the toast are as in the prototype, with their motion, at 50, 66 and 95 columns
- [x] #3 Every other page has the same look and motion, after the maintainer or the coordinator saw pictures
- [x] #4 Nothing that Lens could do before is missing
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Trial on the branch try-lip-gloss, behind LENS_LOOK=try. Lip Gloss v2.1.1 works without the Bubble Tea runtime, as its README says under Standalone: it returns styled text, which Lens turns into cells. go.mod gets 1 direct and 15 indirect modules. The program grows from 7.3 to 8.5 MB. Tests of today's look pass unchanged. The rule against dependencies fails there, as it should.

Bubble Tea has the terminal and the loop. A tap is matched in Update with the frame that was drawn last, because the order of what View.OnMouse sends is not certain. Old and new were compared in Rex, in the invented world: no cell differs on Home, after scrolling and on a question.

Home is compared with frames of the prototype, cell by cell. What the prototype does not show is listed in the plan of 001-first-version. Behaviour tests run with App.Still, so that they see each page at rest; motion_test.go runs with the motion on.

The other pages were shown as pictures at 50 and 95 columns before they were built. A question is compared with the prototype cell by cell. The pages that it does not show are checked for every word of the first prototype's saved screens. What they have that the prototype does not is listed in the plan of 001-first-version.
<!-- SECTION:NOTES:END -->
