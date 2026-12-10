# Items page

The scenarios of the page served by `main.go`. The recipe `tests/venom/items-page.yml` proves them; each of its test cases starts with the id of the scenario it proves.

## User Story 1: keep a short list of items

**As a** visitor, **I want** to type an item and see it in a list, **so that** I can keep a short list.

**Acceptance Scenarios**:

1. **US1-AS1** — **Given** the page is open, **When** it has loaded, **Then** its title and its heading are "Items".
2. **US1-AS2** — **Given** the page is open, **When** I type "milk" in the input and press Add, **Then** the list has one item, "milk", and the message "No items yet" is gone.
3. **US1-AS3** — **Given** the page is open and nothing was added, **When** I look at the list, **Then** it has no item and the message "No items yet" is shown.
4. **US1-AS4** *(negative)* — **Given** the page is open, **When** I press Add with an empty input, **Then** no item is added and the message "No items yet" is still shown.
