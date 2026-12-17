# Example: a mobile recipe with Venom

A recipe for the Flutter counter app (the template that `flutter create` writes), its scenarios (`specs/counter-app/spec.md`) and the recipe that proves them
(`tests/venom/counter.yml`). The `mobile` executor drives a native or hybrid Android or iOS app through an Appium 3 server. Each test case starts with
the id of the scenario it proves, and `venom recipe check` ties the two together.

- **US1-AS1**: the increment button is found by its accessibility id.
- **US1-AS2**: the counter shows 1 after one tap.

## What you provide

Venom does not install or start any of this, and neither does the `venom-pluries` skill:

- an **Appium 3** server with the **UiAutomator2** driver (Android) or the **XCUITest** driver (iOS), listening on the loopback address of its host;
- an emulator, a simulator or a device that Appium can see;
- a host you name, reached over **SSH** when Appium does not run on your machine (an iOS simulator needs a Mac);
- the app itself: run `flutter create venom_flutter` and build it for the simulator or the emulator. The recipe finds the button by the accessibility id `Increment`,
  which the template sets.

A second recipe, for a notes app with five cases, follows the counter in the section "A second recipe: the notes app" below.

The [mobile executor page](https://github.com/pluries/venom/tree/master/executors/mobile) lists every variable and how to set up the Mac.

## Run it

Copy `android.vars.example.yml` or `ios.vars.example.yml` to `android.vars.yml` or `ios.vars.yml`, and fill in the `<...>` values. Keep that file out of git:
it names your host, your key and your app. Then, from this folder:

```bash
venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

## A second recipe: the notes app

The counter has two cases. The notes app has five, and each one starts the app again. Its source is one file, `app/main.dart`: an Add button that adds "Note 1", "Note 2", ..., a count ("0 notes", "1 note"), and a done toggle and a delete button on each note. Its scenarios are in `specs/notes-app/spec.md` (`US2-AS1` to `US2-AS5`, so that no id is used twice in this example) and its recipe is `tests/venom/notes.yml`:

- **US2-AS1**: a new app shows "0 notes" and "No notes yet".
- **US2-AS2**: one tap on Add shows "1 note" and "Note 1".
- **US2-AS3**: two taps on Add show "2 notes".
- **US2-AS4**: the done toggle makes the note read "Note 1 (done)".
- **US2-AS5** *(negative)*: the delete button removes the note: "Note 1" is no longer on the screen (a `waitFor` in the state `absent`) and "No notes yet" is back.

To build the app, make a project with `flutter create --org dev.venomtest --project-name venom_notes notes_app`, replace its `lib/main.dart` with `app/main.dart`, and build it for the emulator or the simulator as for the counter. The app ids are `dev.venomtest.venom_notes` (Android) and `dev.venomtest.venomNotes` (iOS): copy your variables file and set `mobile.appId` to the one of your platform. Then:

```bash
venom run --var-from-file android.vars.yml tests/venom/notes.yml
venom recipe check --specs-dir specs --coverage notes-app tests/venom
```

**There is no text field in this app, on purpose.** The first version had one, and the recipe could not find it: Flutter exposes the label of a text field to Android as a hint, not as an accessibility id, so `accessibilityId` finds nothing (the view hierarchy showed `hint="New note"` and an empty `content-desc`). The buttons and the texts are found by the label of a `Semantics` or by the text they show, on both platforms. A recipe that must type into a Flutter field needs another locator, `uiautomator` or `xpath` on Android, and it is no longer the same recipe on both platforms.

What was run, and when: the app was built with Flutter 3.47.8 on the Mac and installed by hand on an Android 14 emulator and an iOS 26.5 simulator; Appium 3.9.0 was reached through a port forward. On 2026-12-17 the recipe passed 5 of 5 cases on each platform, `venom recipe check` reported no finding with the five scenarios proven, and five negative controls, one changed expected value each, were run on each platform: each failed on its own case and the other four passed. The `mobile.ssh` staging of the app was not exercised, and no report picture was made for this recipe.

## The HTML report

Add `--html-report --output-dir results` to the run command to get a single-file report that you can open in a browser or send to a colleague: the suites, the cases
with their result and the tabs of each step. The file is `results/test_results.html`, and git ignores the `results` folder.

```bash
venom run --var-from-file ios.vars.yml tests/venom/counter.yml --html-report --output-dir results
```

The variable examples above set `mobile.report: [snapshot, screenshot]`, so each step of the report has an **Attachments** tab: the view hierarchy of the screen
as text, and a picture of the device (see [the mobile executor page](https://github.com/pluries/venom/tree/master/executors/mobile) for the setting and its limits).
A picture of the device can show what the app displays and what a step typed, and a report is made to be shared: turn the setting off, or do not publish the
report, when the screen can show a secret.

![The HTML report of the counter recipe: the Attachments tab of one step, with the start of the view hierarchy and the picture of the device showing 1](report.png)

The screenshot is the report of this example's own run on the Android emulator, taken on 2026-12-13 with venom built from this repository on top of v1.5.0-pluries.2. The example was
copied to a neutral folder first, so that no user name or home folder shows. In the report, the hierarchy box and the picture are shown in full; for the screenshot, a copy
of the report limits the height of both so that they fit in one screen.

## Check the recipe without a device

The check reads the files; it needs no Appium and no device:

```bash
venom recipe check --specs-dir specs --coverage counter-app tests/venom
```

It prints `no finding` and lists both scenarios as proven. In the check, "proven" means that the test case is not skipped and holds an assertion that reads the app. It does not mean that the recipe ran:
only a run against a device does.

## What was proven, and when

This recipe is the reference recipe of the project, adapted to its own spec. It was run on 2026-11-18 on iOS 26.5 (a simulator) and on Android 14 (an emulator), and each negative control failed as it
should. It was run again for this example on 2026-12-13, from the files of this folder, on an Android 14 emulator and on an iOS 26.5 simulator, both behind a Mac, with Appium 3.9.0
(`uiautomator2` 8.7.2, `xcuitest` 12.22.3): both cases passed on each. The two negative controls, one changed expected value per case, were run on Android on 2026-12-13 and on iOS on 2026-12-15 (spec 030), and on each platform each failed on its own case.

What that run was not:

- The app was installed on the emulator and on the simulator by hand, and the recipe ran with `mobile.appId` only. The executor's own path, `mobile.app`
  copied to the Mac through `mobile.ssh`, was not exercised by it.
- Appium was reached through a port forward from a machine that cannot reach the Mac directly, not through `mobile.ssh`.
- It was one run of two cases on the Flutter template, on one emulator and one simulator. If you run it on another version of Appium, a driver or a device, you are the first to do so.
