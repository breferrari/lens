---
id: LENS-86
title: Read an answer that runs over its line on the last page
status: Done
assignee: []
created_date: '2026-12-26T16:09:16Z'
updated_date: '2026-12-26T16:09:30Z'
field_updated_at:
  status: '2026-12-26T16:09:30.691Z'
  content: '2026-12-26T16:09:30.691Z'
labels: []
dependencies: []
ordinal: 77000
workflow_history:
  - at: '2026-12-26T16:09:20Z'
    status: To Do
  - at: '2026-12-26T16:09:30Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On the last page of a dialog with several questions Lens refused an answer that was longer than its line. In a narrow pane, as on a phone, that comes soon. The real program goes on in the row below, in the column where the answer began, leaves two columns free at the right edge and breaks between two words. Lens reads that where it is certain.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An answer over two rows is read against a capture of the real program, and is what was chosen
- [x] #2 What is not certain is still refused: a third row, a first row that is full to its edge, a second row whose first word had room above, and signs that may be two columns wide
- [x] #3 The document on reading a question says how a long answer is laid out, with the capture that shows each part
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
One capture shows a long answer, at 46 columns. That the width and the breaks hold for every row rests on four more captures, where a note is wrapped. No capture shows own words or a single listed answer that is wrapped as the answer itself.
<!-- SECTION:NOTES:END -->
