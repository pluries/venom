# Example: a recipe for an Angular single-page app

A small Angular app (`src/`, two routes), the scenarios of its pages (`specs/tasks-app/spec.md`) and the recipe that proves them (`tests/venom/tasks-app.yml`). A recipe is an
ordinary venom suite whose steps drive a page with the `web` executor, which runs on Playwright. Each test case starts with the id of the scenario it proves, and `venom recipe check`
ties the two together.

A single-page app is different from a static page. Its content is drawn in the browser, so a plain fetch of `/tasks` returns an empty `<app-root>`. Its data arrives after the page opens,
and its links move through the app's own router without a reload. The recipe shows how to handle that:

- **US1-AS1**: the task list appears once it has loaded. The recipe waits for a task with `waitFor` before it asserts anything.
- **US1-AS2**: a typed task is added and the count follows.
- **US1-AS3** *(negative)*: an empty input adds no task.
- **US1-AS4**: a task is removed with its own Remove button, found by its accessible name.
- **US2-AS1**: the About link opens the About page through the router; the recipe asserts on `result.url` and `result.title`.
- **US2-AS2**: going back in the browser history returns to the task page with its list.

## Run it

You need **Node 22.22.3 or newer** (the Angular 22 command line refuses to start with an older one), Go (for the Playwright browser), and the venom binary. Once per machine, install the browser:

```bash
go run github.com/mxschmitt/playwright-go/cmd/playwright@v0.6201.1 install --with-deps chromium
```

Then, from this folder:

```bash
npm install
npx ng serve                                 # the app, on http://localhost:4200
venom run tests/venom/tasks-app.yml --var appUrl=http://127.0.0.1:4200     # in a second terminal
```

All six cases pass. The app needs to be up when the recipe starts: if it is not, the first case fails on its first navigation, which is the honest result.

## The HTML report

Add `--html-report --output-dir results` to the run command to get a single-file report that you can open in a browser or send to a colleague: the suites, the cases
with their result and the tabs of each step. The file is `results/test_results.html`, and git ignores the `results` folder.

```bash
venom run tests/venom/tasks-app.yml --var appUrl=http://127.0.0.1:4200 --html-report --output-dir results
```

## Prove that it can fail

A recipe that passes proves nothing until you have seen it fail. This is the negative control: for each test case, copy the recipe, change one expected value that comes from the app (for example
`result.text ShouldEqual "2 tasks"` to `"5 tasks"`), run the copy, and see it fail on that case. Leave the original file as it is.

## Check the recipe

The check reads the files; it needs no browser:

```bash
venom recipe check --specs-dir specs --coverage tasks-app tests/venom
```

It prints `no finding` and lists every scenario as proven by a test case. "Proven" here means that the case is not skipped and holds an assertion that reads the app; the negative control above is what shows that it can fail.

## How it was written

- **Waiting.** `find` does not wait: it counts what exists now. Every case that reads data first waits for the element that proves the data has arrived, with `waitFor` and a `syncTimeout`.
- **Handles.** The elements carry a `data-testid` where they have no role, and the buttons and links are found by their role and accessible name (`Add`, `Remove write the spec`, `About`). The recipe uses no CSS path, which breaks when the app is restyled.
- **The router.** The About link is clicked, not navigated to by address, so the case proves the router. The recipe reads `result.url` and `result.title` after the navigation, and the Back action (`historyAction: back`) goes through the browser history.
- **The address** of the app is the variable `appUrl`, given at run time; the recipe holds no other address. See the [Recipes page](https://venom.pluries.dev/recipes.html) for the layout, the locators and the proof steps.

## What was run

On 2026-12-11, on one machine, with Node 22.22.3: the recipe of this folder (79 lines, written in YAML's flow style, one step on one line or two; the block style it replaced took 222) was run headless against the app served with `ng serve` on port 4300 (4200 was in use; the commands above use 4200). The six cases passed, each of six copies with one changed expected value failed on exactly its own case, and `venom recipe check --specs-dir specs --coverage tasks-app tests/venom` printed no finding and listed the six scenarios as proven.
The first run of these cases was on 2026-12-10, on the file in the block style before it was made compact: six passes in about 13 seconds and six negative controls; that run is not claimed for this file.
The app served was a copy whose `src/`, `specs/` and Angular configuration have the same content as this folder's, compared apart from line endings. The `npm install` of this folder was **not** run: the copy used the Angular 22.3 packages of an existing install on that machine, which are the versions `package.json` names. Nothing else was run: not a production build, not a headed browser, not another browser, not another operating system.
