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

The [mobile executor page](https://github.com/pluries/venom/tree/master/executors/mobile) lists every variable and how to set up the Mac.

## Run it

Copy `android.vars.example.yml` or `ios.vars.example.yml` to `android.vars.yml` or `ios.vars.yml`, and fill in the `<...>` values. Keep that file out of git:
it names your host, your key and your app. Then, from this folder:

```bash
venom run --var-from-file ios.vars.yml tests/venom/counter.yml
```

## The HTML report

Add `--html-report --output-dir results` to the run command to get a single-file report that you can open in a browser or send to a colleague: the suites, the cases
with their result and the tabs of each step. The file is `results/test_results.html`, and git ignores the `results` folder.

```bash
venom run --var-from-file ios.vars.yml tests/venom/counter.yml --html-report --output-dir results
```

The report needs a run, and the run needs your device, so this example has no screenshot.

## Check the recipe without a device

The check reads the files; it needs no Appium and no device:

```bash
venom recipe check --specs-dir specs --coverage counter-app tests/venom
```

It prints `no finding` and lists both scenarios as proven. In the check, "proven" means that the test case is not skipped and holds an assertion that reads the app. It does not mean that the recipe ran:
only a run against a device does.

## What was proven, and when

This recipe is the reference recipe of the project, adapted to its own spec. It was run on 2026-11-18 on iOS 26.5 (a simulator) and on Android 14 (an emulator), and each negative control failed as it
should. It was not re-run for this example, and the example folder itself was only checked with `venom recipe check`. If you run it on another version of Appium, a driver or a device,
you are the first to do so.
