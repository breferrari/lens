---
id: SHOP-1
title: >-
  Say in the basket that a parcel is late: the carrier told us so, and "soon" is
  no answer for people who wait for it
status: In Progress
assignee:
  - '@ana'
  - '@bo'
created_date: '2026-12-24T21:56:10Z'
updated_date: '2026-12-24T21:56:21Z'
field_updated_at:
  status: '2026-12-24T21:56:13.130Z'
  content: '2026-12-24T21:56:21.112Z'
labels:
  - basket
  - mail
dependencies: []
references:
  - src/basket.go
priority: high
ordinal: 1000
workflow_history:
  - at: '2026-12-24T21:56:10Z'
    status: To Do
  - at: '2026-12-24T21:56:13Z'
    from: To Do
    status: In Progress
    checked: {ac: [1]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
People write to us because the basket says nothing.

## What they see today

A date that is over.

```
## not a heading
```
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The basket shows the new day
- [ ] #2 Without a new day it says that the carrier did not tell us
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 The help page says it too
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Ask the carrier
2. Show the day
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The carrier answers in two forms.
<!-- SECTION:NOTES:END -->

## Comments

<!-- COMMENTS:BEGIN -->
author: @bo
created: 2026-12-24T21:56:16Z

---

Which day counts?

---
<!-- COMMENTS:END -->

## Questions & answers

<!-- SECTION:QUESTIONS:BEGIN -->
### Q1

Asked 2026-12-24T21:56:21Z

> Which time zone?
<!-- SECTION:QUESTIONS:END -->
