# Feature Specification: A log of what Lens decides

**Feature Branch**: `shape-the-log`

**Created**: 2026-12-24

**Status**: Draft

**Input**: "A log with a debug switch, so that what the maintainer finds while testing is captured in detail. It records what Lens decided, not what was said."

It is a tool for those who develop Lens, not a feature for everybody. So it is switched on only when Lens is started, with `lens --debug`, and nothing inside Lens offers it.

## User Scenarios & Testing

### User Story 1 - Find out why something did not work (Priority: P1)

I test Lens on my phone, started with `lens --debug`, and something does not do what I expect. Whoever looks into it reads what I tapped, what Lens made of it, what the terminal answered and why Lens refused, in the order it happened. They find the moment by the time on each line.

**Why this priority**: Today a fault seen on a phone leaves nothing behind but a sentence above the bar.

**Independent Test**: In the invented world, let the terminal refuse to show a pane. The log has the tap, the refusal in the words of the terminal, and how long it took.

**Acceptance Scenarios**:

1. **Given** I started Lens without `--debug`, **When** I use it, **Then** nothing is recorded, there is no file, and nothing on the screen speaks of a log.
2. **Given** I started it with `lens --debug`, **When** I open any page, **Then** a red dot at its top left shows that Lens records.
3. **Given** it records, **When** I tap "Go to pane" and the app refuses, **Then** the log has my tap with the button and the page, and the refusal word for word.
4. **Given** it records, **When** Lens offers no answers to a prompt, **Then** the log has the reason.
5. **Given** it records, **When** I quit Lens, **Then** the last line says so, and the file stays.

### User Story 2 - Nothing private leaves my sessions (Priority: P1)

Lens reads my panes and what my sessions said. The log must not become a copy of that, so that I can hand it to somebody without reading all of it first.

**Why this priority**: Without this the log is worse than none.

**Independent Test**: Use all of Lens in an invented world where every text holds a word that is nowhere else. The log has none of those words.

**Acceptance Scenarios**:

1. **Given** it records, **When** I open sessions, answer, write, copy, search and read files, **Then** the log has no text of a session, a prompt, an answer, a message, a file, a pull request or a note, and no name of a file or project.
2. **Given** I tapped an answer, **When** Lens types it, **Then** the log shows that both are the same, without saying what it is.

### User Story 3 - Know where the file is (Priority: P2)

When Lens starts to record, it says so once above the bar, with the place of the file. So I can tell it to the session that looks into it.

**Independent Test**: Start Lens with `--debug`. The sentence is there, and the file is where it says.

**Acceptance Scenarios**:

1. **Given** I start Lens with `lens --debug`, **When** its first page is there, **Then** it says above the bar "debug: Lens writes down what it does in ~/Library/Logs/Lens/lens.log".

### Edge Cases

- **The file cannot be written**, because the disk is full or the folder is closed: Lens stops recording and says why. Nothing else fails because of it.
- **The file is full:** see FR-008.
- **Lens restarts in place** with `lens reload`: the new version starts in the same way, so it goes on recording if the one before did.
- **A pane of a few rows or columns** has the dot too.
- **A call to the terminal is stopped** because its time is over or Lens ends: its line says so. If Lens is killed, the line of a call that was still open is missing, and it is never written as if it had ended.
- **Two Lens panes** cannot run, so there is one writer.

## Requirements

### Functional Requirements

- **FR-001**: Lens MUST record only if it was started with `lens --debug`, and then from its first line to its end. Started without it, Lens MUST record nothing, make no file and show nothing of a log. Nothing inside Lens switches it on or off.
- **FR-002**: While it records, every page MUST show that with a red dot in the first column of its first row. The dot takes no row and moves nothing.
- **FR-003**: It MUST record these, one line each:
  - a tap, a key or a finger that drags the page, and what it became: which button, on which page, or why it did nothing;
  - a command or script of the terminal: its name, how long it took, and its result or its error in the terminal's own words;
  - a script that types: how it ended, and which check stopped it;
  - a refusal of Lens, with its reason;
  - a crash: what kind of fault it was, and where in the code. What Go prints about it is gone with the pane;
  - what Lens saw of a session, each time that changed: how many records there were, their kinds and states, whether each has an id, and which one counted;
  - at the beginning of a recording: the version and commit of Lens, the terminal and its version, the size of the pane, the app that shows it with its version, the depth of colour, and whether pictures are drawn. What Lens learns only a moment after its start may be in a second line;
  - each change of the pane's size or of the app that shows it, because one recording can go from the phone to the computer.
- **FR-004**: It MUST have room for every step of a dialog with several questions: how many there are and how each was recognised, which is open, which answer was tapped for which question, each key or text sent with the check before it, what the dialog showed after it, and how the submit ended. From these lines alone it MUST be possible to show that what was tapped is what was sent.
- **FR-005**: A line MUST be written where the thing happens, after its result is known. A line MUST NOT say that something was done when it was not, or when Lens cannot tell.
- **FR-006**: The log MUST NOT hold the text of a session, a prompt, an answer, a message, a copy, a file, a note or a pull request, nor the name of a session, a file or a project. For these it has the kind, the length, and a short sign. The sign is the same for the same text within one recording, and says nothing about the text to somebody who has only the file.
- **FR-007**: The file MUST be on this computer, readable by the user only. Lens MUST NOT send it anywhere.
- **FR-008**: It MUST NOT grow beyond 10 MB. When the file has 5 MB, it becomes the older one of two and a new one begins. What the older one held before is gone, and the new one says at its start that it goes on.
- **FR-009**: When it starts to record, Lens MUST say so once above the bar, and where the file is.
- **FR-010**: When a line cannot be written, Lens MUST stop recording and say why. The dot MUST go at the same time.
- **FR-011**: When it is off, it MUST cost nothing that can be noticed.

### Key Entities

- **Recording**: from a start with `lens --debug` to the end of that Lens, or to a line that cannot be written. It has a beginning and its own signs for texts. After `lens reload` a new one begins.
- **Line**: a time, what happened, and a few facts about it, each with a name.
- **Sign**: stands for a text that must be recognised again but not read.

## Success Criteria

- **SC-001**: A fault that the maintainer sees on the phone can be explained from the log, if they say about when it was, without asking what was tapped.
- **SC-002**: In the invented world, where every text from outside holds a word of its own, none of these words reaches the log, over every kind of page and every action.
- **SC-003**: Recording takes one word more at the start, and nothing after it.
- **SC-004**: With a dialog of several questions, the maintainer's own run shows question by question that what was tapped is what was sent.

## Assumptions

- The user reads the log with help. It is one line per event and can be read by a person, but Lens has no page for it.
- What the terminal says about an error is written as it is, because its exact words matter most. Lens hands texts to the terminal in a way that its errors do not repeat. FR-006 is tested with errors too.
