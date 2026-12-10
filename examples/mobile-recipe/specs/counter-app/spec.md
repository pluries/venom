# Counter app

The scenarios of the Flutter counter app (the template that `flutter create` writes). The recipe `tests/venom/counter.yml` proves them; each of its test cases starts with the id of the scenario it proves.

## User Story 1: count taps

**As a** user, **I want** a button that counts my taps, **so that** I see how many times I pressed it.

**Acceptance Scenarios**:

1. **US1-AS1** — **Given** the app has started, **When** I look for the increment button by its accessibility id "Increment", **Then** it is found and can be read.
2. **US1-AS2** — **Given** the app has started, **When** I tap the increment button once, **Then** the counter shows 1.
