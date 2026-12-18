Small examples show what Venom Pluries suites look like: a first suite for an HTTP API and for a gRPC service, and a recipe for a web page, for an Angular single-page app and for a mobile app. Each one is its own folder with a README that says how to run it. The data in them is made up.

## An HTTP API

A tiny HTTP API with two endpoints and no database. `GET /health` answers 200 and a status of ok. `GET /items` needs a bearer token and answers a list of two items, or 401 without the token. The suite takes the address and the token as variables, declares the token under `secrets:` so that reports hide it, and uses only read calls. The `.venomrc` file turns on `strict_variables`, so a typo in a variable name fails the step.

Run it from the folder of the example. [Open the example on GitHub](https://github.com/pluries/venom/tree/master/examples/http-api).

```bash
$ go run .
$ export VENOM_VAR_token=sample-token
$ venom run tests/venom/first.yml --var base_url=http://127.0.0.1:8080
```

The token is a made-up value for the example. Never write a real credential into a suite.

## A gRPC service

A tiny gRPC server that serves the standard health service `grpc.health.v1.Health` with server reflection on. The grpc executor reaches a server through reflection, so the server must have it enabled. The first test checks that `Check` with an empty service name answers `SERVING`, and the second checks that an unknown service name answers the status `NotFound`.

Run it from the folder of the example. [Open the example on GitHub](https://github.com/pluries/venom/tree/master/examples/grpc-service).

```bash
$ go run .
$ venom run tests/venom/first.yml --var grpc_address=127.0.0.1:50051
```

## A web recipe

A tiny web page with a heading, an input, an Add button and a list, its four scenarios in a spec, and a recipe that proves them with the `web` executor, which runs on Playwright. Each test case starts with the id of its scenario. The elements are found by test id, and the address of the page is a variable. You need Go and a Playwright browser, installed once per machine. [Open the example on GitHub](https://github.com/pluries/venom/tree/master/examples/web-recipe).

```bash
$ go run .
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081
$ venom recipe check --specs-dir specs --coverage items-page tests/venom
```

The run took about 7 seconds on one machine. To prove that the recipe can fail, change one expected value in a copy and run the copy; the README says how. The check lists every scenario as proven.

## An Angular app

A small Angular single-page app with two routes and a task list that arrives after the page opens, its six scenarios in a spec, and a recipe that proves them. The content is drawn in the browser, so the recipe waits for the data with `waitFor`, finds elements by role, accessible name and test id, follows the app's own router and asserts on the address and the title, and goes back in the history. You need Node 22.22.3 or newer, which the Angular 22 command line requires, and a Playwright browser. [Open the example on GitHub](https://github.com/pluries/venom/tree/master/examples/angular-recipe).

```bash
$ npm install
$ npx ng serve
$ venom run tests/venom/tasks-app.yml --var appUrl=http://127.0.0.1:4200
$ venom recipe check --specs-dir specs --coverage tasks-app tests/venom
```

Each of the six cases failed on its own negative control, and the check lists every scenario as proven. The README says what was run and on what date.

## A mobile recipe

The recipe of the Flutter counter app, with its two scenarios and variable examples for Android and iOS. The `mobile` executor drives the app through an Appium 3 server. You provide the server, the device and, for an iOS simulator, a Mac reached over SSH; venom installs and starts none of it. [Open the example on GitHub](https://github.com/pluries/venom/tree/master/examples/mobile-recipe).

```bash
$ venom recipe check --specs-dir specs --coverage counter-app tests/venom
$ venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

The check needs no device. The recipe was run on iOS 26.5 and Android 14 on 2026-11-18, and run again for this example on 2026-12-13, on an Android 14 emulator and an iOS 26.5 simulator, where both cases passed. The app was installed on the device by hand, so the executor's own copy of the app through `mobile.ssh` was not exercised.

The report of that run, with the Attachments tab of one step open (the view hierarchy of the screen and a picture of the device):

![The HTML report of the mobile recipe: the Attachments tab of one step, with the view hierarchy and a picture of the device](../../examples/mobile-recipe/report.png)

The example also has a second app, a small notes list: an Add button, a count, and a done toggle and a delete button on each note, with a spec and a recipe of five cases (`US2-AS1` to `US2-AS5`). On 2026-12-17 the recipe passed on an Android 14 emulator and an iOS 26.5 simulator, and five negative controls on each platform failed on their own case. The app has no text field on purpose: Flutter shows a text field to Android as a hint, not as an accessibility id, so the recipe cannot find it. No report picture was made for this recipe, and the app was installed by hand.

## The HTML report

Venom can write its result as one HTML file. Add `--html-report --output-dir results` to the run command and open `results/test_results.html` in a browser: the suites on the left, the cases with their result and the tabs of each step. One file is easy to send to a colleague or to keep with a build. The `--format` help does not list it, and `--format html` is refused: the report has its own flag.

```bash
$ venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081 --html-report --output-dir results
```

![The HTML report of the web recipe: four cases, all passing](../../examples/web-recipe/report.png)

This is the report of the web recipe above, taken on 2026-12-11 from a neutral folder.

## Set it up in your own project

To have Claude Code write a first suite like these for your own service, install the `venom-pluries` skill. The page [Use it from Claude Code](skill.html) shows how. Claude Code can also check a new feature in the running app and keep the check as a recipe: see the same page.
