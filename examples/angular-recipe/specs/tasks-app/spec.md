# Tasks app

The scenarios of a small Angular single-page app: a task list that loads after the page opens, and an About page reached through the app's own router.

## User Story 1: keep a list of tasks

1. **US1-AS1** — **Given** the app is open on its task page, **When** the list has loaded, **Then** two tasks are shown and the count says "2 tasks".
2. **US1-AS2** — **Given** the list has loaded, **When** I type "buy milk" and press Add, **Then** the list has three tasks and the count says "3 tasks".
3. **US1-AS3** *(negative)* — **Given** the list has loaded, **When** I press Add with an empty input, **Then** no task is added.
4. **US1-AS4** — **Given** the list has loaded, **When** I press Remove on "write the spec", **Then** one task is left and the count says "1 task".

## User Story 2: move between pages

1. **US2-AS1** — **Given** the task page is open, **When** I follow the About link, **Then** the address ends with /about and the page title is "About", without the page reloading.
2. **US2-AS2** — **Given** the About page is open, **When** I go back in the browser, **Then** the task page is shown again with its list.
