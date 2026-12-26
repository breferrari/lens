# Feature Specification: Answer a dialog with several questions

**Feature Branch**: `shape-several-questions`

**Created**: 2026-12-24

**Status**: Approved, built

**Input**: "Claude Code can ask 2 to 4 questions in one dialog. Each question with its own answers, moving from one to the next, and the last step that submits."

This is a feature of its own. [The first version](../001-first-version/spec.md) is approved and built, and says that such a dialog is refused (FR-008). With this feature FR-008 points here.

## User Scenarios & Testing

### User Story 1 - Answer one question after the other (Priority: P1)

An agent asks three things at once. I open its page in Lens and see the titles of all three, and the first question with its answers. I tap one and confirm. The next question comes. After the last one I see all my answers together, tap "Submit" and confirm.

**Why this priority**: Without this, such a dialog can only be answered in its own pane, with a keyboard.

**Independent Test**: In the invented world, answer a dialog with three questions of one answer each. The session gets exactly what was tapped, once.

**Acceptance Scenarios**:

1. **Given** a dialog with three questions, **When** I open it, **Then** I see the three titles and "Submit", which one is open, which have an answer, and the open question with all its answers.
2. **Given** I tapped an answer, **When** I have not confirmed, **Then** nothing was typed.
3. **Given** I confirm, **When** the dialog has taken the answer, **Then** its title has a mark, and I see the question that is open in the dialog now.
4. **Given** all questions have an answer, **When** the last step is open, **Then** I read each question with its answer before I can submit, and "Submit 3 answers" needs a tap and a confirm.
5. **Given** the last step is open and a question has no answer, **When** I look at it, **Then** Lens names that question and offers no submit.
6. **Given** I submitted, **When** the dialog is gone, **Then** Lens says that it was submitted. If Lens cannot tell, it says that, and does not submit again.

### User Story 2 - Go back and change an answer (Priority: P1)

I see the second question and want to change the first. I tap its name, confirm, and choose again.

**Why this priority**: On the last step I may notice a mistake. Without a way back only the pane would help.

**Independent Test**: Answer two questions, go back to the first, choose another answer, submit. The session gets the later one.

**Acceptance Scenarios**:

1. **Given** the second question is open, **When** I tap "‹ Pages" and confirm "Open Pages again", **Then** the first question is open here and in the pane, with my answer marked.
2. **Given** I choose another answer there, **When** I come to the last step, **Then** it shows the new one.
3. **Given** I go back and forth without choosing, **When** I come to the last step, **Then** no answer has changed.

### User Story 3 - Nothing goes to the wrong question (Priority: P1)

The dialog can change while I read: somebody turns the page in the pane, answers there, or closes it.

**Why this priority**: Two questions of one dialog have the same record, so the rule that protects a single question is not enough.

**Independent Test**: In the invented world, turn the page between the tap and the confirm, and between the look and the key. Nothing is typed.

**Acceptance Scenarios**:

1. **Given** I chose an answer to the first question, **When** the second is opened in the pane before I confirm, **Then** nothing is typed, my choice is gone, and Lens shows the second and says what happened.
2. **Given** the same, **When** both questions have the same text and the same answers, **Then** still nothing is typed. Claude Code does not allow this today, and Lens does not count on it.
3. **Given** the dialog was submitted or closed in the pane, **When** I confirm, **Then** nothing is typed, and Lens says that it is not open any more.
4. **Given** a question was answered in the pane, **When** I look at Lens, **Then** within a few seconds it shows that.
5. **Given** the last step shows an answer that I did not choose in Lens, **When** I read it, **Then** Lens says that it is not from here.
6. **Given** I answered in my own words and then chose a listed answer instead, **When** I read the last step, **Then** I see both, the words as "Note: only in May", because the dialog sends both.

### User Story 4 - Own words and several answers (Priority: P2)

One question of the dialog takes my own words, or more than one answer.

**Why this priority**: The dialog is of use without it, because such a question can be answered in the pane and the others here.

**Independent Test**: A dialog with one question for several answers and one answered in own words. Both arrive as they were chosen.

**Acceptance Scenarios**:

1. **Given** a question with a row for own words, **When** I write there and confirm, **Then** exactly that is the answer, also if it begins with a digit.
2. **Given** a question that takes several answers, **When** I tap two of them, **Then** both are marked and nothing is typed. The confirming button names both.
3. **Given** I confirm, **When** something else changes in the dialog after the first of the two keys, **Then** the second is not typed, and Lens says which ones are ticked.
4. **Given** a question that Lens cannot answer, **When** I open it, **Then** I read why, and can go to the other questions and to the pane.

### Edge Cases

- **Lens restarts, or I leave the page and come back:** the dialog keeps what was answered, so Lens shows where it stands.
- **A key did nothing:** the dialog looks as before. Lens says that the answer was not taken, and types it again only after two new taps.
- **The dialog is half drawn:** Lens waits until two looks are the same.
- **The titles do not fit into the pane, or have a mark that Lens does not know:** it refuses the whole dialog and says why.
- **Two questions have the same title:** they are told apart by their place.
- **A page is longer than its pane:** that question is refused, as a single question is.
- **A new dialog opens right after the submit:** Lens says so, as it does today.
- **I write my own words while somebody turns the page:** the words stay in the field, and are not sent.

## Requirements

### Functional Requirements

**Seeing**

- **FR-001**: Lens MUST show all titles in the order of the dialog, which question is open, and which have an answer. It MUST take this from the dialog each time, never from its own memory.
- **FR-002**: The page MUST show the question that is open in the dialog, with everything a single question shows, and no other.
- **FR-003**: While the page is open, Lens MUST notice within 3 seconds when the dialog was changed in its pane.

**Certainty**

- **FR-004**: Lens MUST offer answers only if it is certain which question is open. The first one MUST agree with the terminal's record. Every other MUST be the one that the line of titles marks as open, seen the same in two looks, while the record stayed the same.
- **FR-005**: Before each key, Lens MUST check in the same moment that the record is the same and that the whole dialog on screen is as it was when the user chose: titles, marks, question, answers and cursor. If anything differs, it types nothing.
- **FR-006**: A tap MUST belong to one question of one dialog. A tap for another question of the same dialog does nothing.

**Answering**

- **FR-007**: Choosing an answer, going to another question and submitting MUST each take a tap and a confirm. One confirm goes one step.
- **FR-008**: The confirming button MUST say what happens: "Choose it", "Open Pages again", "Submit 3 answers". Where it does not fit, as in the bar of a low pane, it says "Do it", and the whole words are above it.
- **FR-009**: After each key, Lens MUST look at what the dialog shows. It says that a question is answered only if its mark is there. Otherwise it says that the answer was not taken, or that it cannot tell.
- **FR-010**: Lens MUST NOT type a key a second time by itself.
- **FR-011**: For several answers to one question, the user marks them all, and one confirm that names them types one key for each. FR-005 holds before each key. The only things that may differ from what the user saw are the ticks made just now, the mark behind the title, and the cursor. Otherwise Lens stops and says what is ticked.
- **FR-012**: Own words follow the rules for a single question. Where the row has text already, or the question takes several answers, they are written in the pane.

**The last step**

- **FR-013**: It MUST show each question with its answer as the dialog shows it, whole, before submit is offered. Own words that a listed answer replaced are [sent with it as a note](../../docs/reading-a-question.md#a-note-below-an-answer), so the note MUST be shown too.
- **FR-014**: Submit MUST be offered only if every question has an answer. The dialog itself takes it earlier, so Lens MUST refuse it.
- **FR-015**: Lens MUST compare the last step with what was chosen in Lens, and say it for each answer that is not from here or not the same. It MUST say the same of a note whose words were not written in Lens for that question.
- **FR-016**: Lens MUST say that it was submitted only if the dialog is gone and nothing says that it was declined.

**What stays refused**

- **FR-017**: The whole dialog is refused, with its text, the reason and a way to its pane, if the titles, the marks or the open question cannot be read for certain.
- **FR-018**: One question is refused, while the others can be answered, if it does not fit its pane or has a form that no capture shows. "Chat about this" and answers with a preview belong here. An answer on the last step that is longer than its line is read if it goes on in one more row and [nothing about it is uncertain](../../docs/reading-a-question.md#a-long-answer-on-the-last-page), and so is a note below an answer. Otherwise the last step belongs here too.
- **FR-019**: One question that is alone and takes several answers is answered like a dialog with one question. In place of a last page it has a row that submits. Lens MUST show what is ticked before it submits, and there is no way back from that step in Lens.

**The log**

- **FR-020**: While the [log](../002-log/spec.md) records, each step MUST be in it, so that it shows for each question that what was tapped is what was typed.

### Key Entities

- **Dialog**: two to four questions and a last step, under one record.
- **Step**: a question or the last step. It has a title, a place, and whether it has an answer.
- **Move**: going one step to the left or right.

## Success Criteria

- **SC-001**: No wrong answer: 0 in every capture, and 0 in at least 30 fresh dialogs of the real program, each compared with what Claude Code recorded.
- **SC-002**: From its page, a dialog with three questions takes eight taps: two for each question and two to submit.
- **SC-003**: Every step can be used at 46 columns, with no title, answer or button cut off.
- **SC-004**: A page that was turned before the last look gets no key.

## Assumptions

- The dialog is as the captures show it: [the question report](../../docs/reading-a-question.md#several-questions-in-one-dialog). The 30 fresh dialogs of SC-001 use the maintainer's quota, so they need their yes.
- Leaving a dialog is not a button in Lens. Escape declines all questions at once, and the pane has it.
- The maintainer accepted a gap of about 0.3 ms between the last check and the key for a single question. For a page of a dialog it is the same, because the screen is read once more last: [the plan](./plan.md#the-gap-before-the-key).
