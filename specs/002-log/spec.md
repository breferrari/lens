# Feature Specification: A log of what Lens decides

**Feature Branch**: `shape-the-log`

**Created**: 2026-12-24

**Status**: Draft

**Input**: "A log with a debug switch, so that what the maintainer finds while testing is captured in detail. It records what Lens decided, not what was said."

## User Scenarios & Testing

### User Story 1 - Find out why something did not work (Priority: P1)

I use Lens on my phone and something does not do what I expect. I had switched the log on before, with a tap. Whoever looks into it reads what I tapped, what Lens made of it, what the terminal answered and why Lens refused, in the order it happened.

**Why this priority**: Today a fault seen on a phone leaves nothing behind but a sentence above the bar.

**Independent Test**: In the invented world, let the terminal refuse to show a pane. The log has the tap, the refusal in the words of the terminal, and how long it took.

**Acceptance Scenarios**:

1. **Given** Lens has just started, **When** I do nothing, **Then** nothing is recorded and there is no file.
2. **Given** I tap "Record" at the end of Home, **When** I use Lens, **Then** every page shows that it records.
3. **Given** it records, **When** I tap "Go to pane" and the app refuses, **Then** the log has my tap with the button and the page, and the refusal word for word.
4. **Given** it records, **When** Lens offers no answers to a prompt, **Then** the log has the reason.
5. **Given** it records, **When** I tap "Stop", **Then** nothing more is recorded, and the file stays.

### User Story 2 - Say "here" (Priority: P1)

It did not work just now. I tap "mark", which is in the same place on every page while Lens records. The line it writes says which page I was on, so nobody has to guess the moment from my description.

**Why this priority**: A log of an afternoon is of little use without the moment.

**Independent Test**: Tap "mark" on each kind of page. Each tap gives one line with that page.

**Acceptance Scenarios**:

1. **Given** it records, **When** I tap "mark", **Then** one line says that the user marked it and on which page, and Lens says "marked".
2. **Given** it does not record, **When** I look at any page, **Then** there is no "mark".

### User Story 3 - Nothing private leaves my sessions (Priority: P1)

Lens reads my panes and what my sessions said. The log must not become a copy of that, so that I can hand it to somebody without reading all of it first.

**Why this priority**: Without this the log is worse than none.

**Independent Test**: Use all of Lens in an invented world where every text holds a word that is nowhere else. The log has none of those words.

**Acceptance Scenarios**:

1. **Given** it records, **When** I open sessions, answer, write, copy, search and read files, **Then** the log has no text of a session, a prompt, an answer, a message, a file, a pull request or a note, and no name of a file or project.
2. **Given** I tapped an answer, **When** Lens types it, **Then** the log shows that both are the same, without saying what it is.

### User Story 4 - Hand it over (Priority: P2)

The end of Home shows where the file is. A tap copies that place, so I can paste it to the session that looks into it.

**Independent Test**: Tap "Copy path" and paste.

**Acceptance Scenarios**:

1. **Given** there is a file, **When** I tap "Copy path", **Then** its whole path is in the clipboard of the device I tapped on, and Follow does not open the file.

### Edge Cases

- **The file cannot be written**, because the disk is full or the folder is closed: Lens stops recording and says why. Nothing else fails because of it.
- **The file is full:** see FR-009.
- **Lens restarts in place** with `lens reload`: it goes on recording. After a normal start it is off.
- **A pane of a few rows or columns** has no room for "mark" beside the title. The sign that it records stays, and is the button.
- **A call to the terminal is stopped** because its time is over or Lens ends: its line says so. If Lens is killed, the line of a call that was still open is missing, and it is never written as if it had ended.
- **Two Lens panes** cannot run, so there is one writer.

## Requirements

### Functional Requirements

- **FR-001**: The log MUST be off after a start. A tap MUST switch it on and off on every device. A setting for a start from the command line MAY switch it on too.
- **FR-002**: While it records, every page MUST show that.
- **FR-003**: It MUST record these, one line each:
  - a tap, key or scroll and what it became: which button, on which page, or why it did nothing;
  - a command or script of the terminal: its name, how long it took, and its result or its error in the terminal's own words;
  - a script that types: what it checked and which check stopped it;
  - a refusal of Lens, with its reason;
  - what Lens saw of a session, each time that changed: how many records there were, their kinds and states, whether each has an id, and which one counted;
  - in the first line of a recording: the version and commit of Lens, the terminal and its version, the size of the pane, the app that shows it with its version, the depth of colour, and whether pictures are drawn;
  - each change of the pane's size or of the app that shows it, because one recording can go from the phone to the computer.
- **FR-004**: It MUST have room for every step of a dialog with several questions: how many there are and how each was recognised, which is open, which answer was tapped for which question, each key or text sent with the check before it, what the dialog showed after it, and how the submit ended. From these lines alone it MUST be possible to show that what was tapped is what was sent.
- **FR-005**: A line MUST be written where the thing happens, after its result is known. A line MUST NOT say that something was done when it was not, or when Lens cannot tell.
- **FR-006**: The log MUST NOT hold the text of a session, a prompt, an answer, a message, a copy, a file, a note or a pull request, nor the name of a session, a file or a project. For these it has the kind, the length, and a short sign. The sign is the same for the same text within one recording, and says nothing about the text to somebody who has only the file.
- **FR-007**: "Mark" MUST be in the same place on every page while it records. It takes one tap, because nothing is typed anywhere.
- **FR-008**: The file MUST be on this computer, readable by the user only. Lens MUST NOT send it anywhere.
- **FR-009**: It MUST NOT grow beyond 10 MB. When the file has 5 MB, it becomes the older one of two and a new one begins. What the older one held before is gone, and the new one says at its start that it goes on.
- **FR-010**: Lens MUST show the whole path of the file, and a tap MUST copy it.
- **FR-011**: When a line cannot be written, Lens MUST stop recording and say why. The sign that it records MUST go at the same time.
- **FR-012**: When it is off, it MUST cost nothing that can be noticed.

### Key Entities

- **Recording**: from switching it on to switching it off. It has a beginning and its own signs for texts.
- **Line**: a time, what happened, and a few facts about it, each with a name.
- **Sign**: stands for a text that must be recognised again but not read.

## Success Criteria

- **SC-001**: A fault that the maintainer marks on the phone can be explained from the log, without asking what was tapped.
- **SC-002**: In the invented world, where every text from outside holds a word of its own, none of these words reaches the log, over every kind of page and every action.
- **SC-003**: Switching it on takes one tap from the end of Home, and marking takes one tap from anywhere.
- **SC-004**: With a dialog of several questions, the maintainer's own run shows question by question that what was tapped is what was sent.

## Assumptions

- The user reads the log with help. It is one line per event and can be read by a person, but Lens has no page for it.
- What the terminal says about an error is written as it is, because its exact words matter most. Lens hands texts to the terminal in a way that its errors do not repeat. FR-006 is tested with errors too.
- Lens keeps no log of crashes this way. Go prints those itself.
