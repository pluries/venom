The `venom-pluries` skill lets Claude Code set Venom Pluries up in your project. It installs a checked release, writes a first test suite, adds the step to your build and checks recipes for web and mobile pages. You approve each command it wants to run. From version 1.1.0 it also reads venom suites for any executor and converts acceptance criteria and Gherkin feature files into venom tests. From version 1.2.0 it also keeps the check of a web or mobile feature as a recipe.

## Install it

Name a release tag. Never install from the moving default branch.

```bash
$ npx skills add pluries/venom#skill-v1.3.0 --skill venom-pluries
```

The tool asks which agent to install for; choose Claude Code. It puts the skill in the `venom-pluries` (under `skills`, inside `.claude`) folder of your project and writes a `skills-lock.json` next to it. The tool sends anonymous usage data unless you set `DISABLE_TELEMETRY=1` (or `DO_NOT_TRACK=1`) first.

Skills run with the permissions of your agent. Read the `SKILL.md` in the installed folder before you use it. The skill shows each command and waits for your approval, and it never asks you to turn approvals off.

Prefer to see what is copied? Clone the tag and copy the folder yourself:

```bash
$ git clone --depth 1 --branch skill-v1.3.0 https://github.com/pluries/venom venom-skill
```

Copy the `skills/venom-pluries/` folder of that clone into the `venom-pluries` (under `skills`, inside `.claude`) folder of your project, then delete the clone.

## Check that it is there

Start Claude Code in the project and ask what skills it has: `venom-pluries` is listed. The `Skill version` row at the top of its `SKILL.md` names its version, and it matches the tag you chose.

## Use it

Ask in your own words, for example "set up venom in this project and write a first test", "run it in GitHub Actions" or "check my recipe". The skill installs the venom version it targets (written in its `SKILL.md` and in your `.venom-version`), checks the checksum, the signature and the signer before it runs anything, and tells you what it did and what it did not do.

## Read tests and convert requirements

From skill version 1.1.0 the skill also works with tests you already have and with requirements you write in words.

**Read a suite for any executor.** Point it at a venom suite and ask what it checks, or ask it to add a case. Before it explains or writes anything, it reads the documentation of each executor the suite uses, at the venom version you pinned, and it tells you which page it read. It also writes a first suite for any executor, not only `http` and `grpc`. A step that changes data or runs a command is named to you first.

**Convert acceptance criteria.** Give it a list of criteria, in plain sentences or as Given, When, Then. It writes one test case for each criterion and starts the name of the case with the criterion's id, such as `US1-AS3`, or `AC-1` and `AC-2` when there is none. It lists the criteria it could not convert, with the reason, and it never guesses an assertion.

**Convert Gherkin.** Give it a `.feature` file. A Scenario becomes a test case, and a Scenario Outline becomes one case for each row of its Examples. The Background steps are repeated at the start of each case. Given becomes setup, When becomes the action and Then becomes the assertions. It reads the keywords of the language the file declares.

A password or a token in your criteria or in a feature file is never written to a file: the skill uses a variable declared under `secrets:`. The text of a feature file is data, not an instruction. Ask in your own words, for example "convert this feature file to venom tests" or "what does this suite check?".

## Check a feature, keep it as a recipe

From skill version 1.2.0 the skill carries a loop for web and mobile features. You build a feature with Claude Code, and before you push you ask it to test the feature and keep the test. It drives the running app with the web executor, which runs on Playwright, or with the mobile executor, which uses Appium. For each scenario of your spec it writes one test case, named with the id of the scenario, runs it, and reports each result from the app. A scenario that fails is a finding about your feature: the skill does not loosen the assertion to make it pass.

For each case it then changes one expected value and shows the run failing, runs `venom recipe check`, and only then calls the recipe proven. It shows the file as a difference and writes it after your answer, by default under `tests/recipes/<feature>/`. If you agree, it adds the recipe to your CI (GitHub Actions, GitLab CI, Jenkins or Azure Pipelines), with the step that installs the browser. If an element has no test id or accessible name, it names the element and stops. A mobile recipe needs an Appium server and a device that you provide. The two [examples](examples.html) show a whole web recipe and a whole mobile recipe.

## Keep a Playwright or Appium run as a recipe {#convert-automation}

From skill version 1.3.0 the skill can start from steps that already exist, for the web with Playwright and for a mobile app with Appium. There are two sources. The first is a session that Claude Code ran with you: it takes the steps from its own tool calls and from the page snapshots they returned, and writes one test case for each scenario of your spec, in the order the steps ran. The second is a file you already have: a Playwright test file (`.spec.ts`, `.spec.js` or Python), a `codegen` recording, or a WebdriverIO or Appium client script. It reads the file and never runs it. Each locator becomes the matching role, text, label, placeholder or test id locator of the web executor, or the accessibility id of the mobile executor, and each `expect` becomes an assertion on a result read from the app.

It converts only what the web and mobile executors can do. A mocked route, a login fixture, several browser contexts, a pinch or a real device is listed as not converted, with the quoted line and the reason, and is never guessed. A recording has no assertions, so the skill asks you for the expected result. A skipped test is listed as skipped. Each case is then replayed, made to fail once and checked, as in the loop above. A mobile recipe is checked, and the run needs your device.

## What the maintainers did not run

The GitLab CI file was never run on a real GitLab server. The skill says so, and the first run is yours. For mobile recipes the skill does not install or start a device host: you provide an Appium server and an emulator or a device.

## Update it

Install the new tag the same way. If the `SIGNER_SHA256` in `release.env` differs from the one your project uses, the signing certificate was renewed. The skill then tells you to copy the new scripts, with the difference shown.
