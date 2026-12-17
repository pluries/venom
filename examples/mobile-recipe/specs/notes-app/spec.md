# Notes app

The scenarios of the small notes app in `app/main.dart` (a Flutter app: an Add button that adds "Note 1", "Note 2", ..., a count, and a done toggle and a delete button on each note). The recipe `tests/venom/notes.yml` proves them; each of its test cases starts with the id of the scenario it proves.

## User Story 2: keep a list of notes

**As a** user, **I want** to add notes, mark them done and delete them, **so that** I keep track of what I have to do.

**Acceptance Scenarios**:

1. **US2-AS1** — **Given** the app has started, **When** I look at the screen, **Then** it shows "0 notes" and "No notes yet".
2. **US2-AS2** — **Given** the app has started, **When** I tap the Add button once, **Then** it shows "1 note" and "Note 1".
3. **US2-AS3** — **Given** the app has started, **When** I tap the Add button twice, **Then** it shows "2 notes".
4. **US2-AS4** — **Given** a note was added, **When** I tap its done toggle, **Then** the note reads "Note 1 (done)".
5. **US2-AS5** *(negative)* — **Given** a note was added, **When** I tap its delete button, **Then** "Note 1" is no longer on the screen and "No notes yet" is back.
