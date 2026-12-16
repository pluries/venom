# Example: a web recipe with Venom

A tiny web app (`main.go`, one page, no database), the scenarios of that page (`specs/items-page/spec.md`) and the recipe that proves them
(`tests/venom/items-page.yml`). A recipe is an ordinary venom suite whose steps drive a page with the `web` executor, which runs on
Playwright. Each test case starts with the id of the scenario it proves, and `venom recipe check` ties the two together.

The page has a heading, an input, an Add button, a list and a message "No items yet":

- **US1-AS1**: the page shows its title and its heading.
- **US1-AS2**: an item typed in the input is added to the list, and the message goes away.
- **US1-AS3**: the list is empty before anything is added.
- **US1-AS4** *(negative)*: an empty input adds no item.

## Run it

You need Go and a Playwright browser, once per machine:

```bash
go run github.com/mxschmitt/playwright-go/cmd/playwright@v0.6201.1 install --with-deps chromium
```

Then, from this folder:

```bash
go run .                                   # the app, on 127.0.0.1:8081 (ADDR changes it)
venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081     # in a second terminal
```

All four cases pass. Measured on one machine on 2026-12-10 with the earlier block-style file, the run took about 7 seconds once the app was up.

The recipe is written in YAML's flow style, the same way as the Angular example: a step is one line, not a block of six. It has 56 lines where the first version had 111, with the same four cases, steps and assertions (both files parse to equal structures). The steps are not any easier to run for it, only shorter to read; a long step is one line of up to about 130 characters.

## The HTML report

Add `--html-report --output-dir results` to the run command to get a single-file report that you can open in a browser or send to a colleague: the suites, the cases
with their result and the tabs of each step. The file is `results/test_results.html`, and git ignores the `results` folder.

```bash
venom run tests/venom/items-page.yml --var appUrl=http://127.0.0.1:8081 --html-report --output-dir results
```

![The HTML report of the items page recipe: four cases, all passing](report.png)

The screenshot is the report of this example's own run, taken on 2026-12-11 with venom built from this repository on top of v1.5.0-pluries.2. The example was copied to a neutral folder
first, so that no user name or machine path shows.

## Prove that it can fail

A recipe that passes proves nothing until you have seen it fail. This is the negative control: for each test case, copy the recipe, change one
expected value that comes from the app (for example `result.text ShouldEqual milk` to `bread`), run the copy, and see it fail on that case.
Leave the original file as it is. Each of the four cases was proven this way on 2026-12-10 on the block-style file, and again on 2026-12-16 on this compact file, each on its own case, with `venom recipe check --specs-dir specs --coverage items-page tests/venom` reporting no finding. The report picture above is of the run of 2026-12-11 of the block-style file; it was not made again.

## Check the recipe

The check reads the files; it needs no browser:

```bash
venom recipe check --specs-dir specs --coverage items-page tests/venom
```

It prints `no finding` and lists every scenario as proven by a test case. A case whose name starts with an id that the spec does not have, a case with no
assertion on a value read from the app, or a literal address in the recipe is reported.

## How it was written

The elements carry a `data-testid`, so the recipe finds them with the `TESTID` locator and not with a CSS path that breaks when the page is restyled.
The address of the page is the variable `appUrl`, given at run time; the recipe holds no other address. See the [Recipes page](https://venom.pluries.dev/recipes.html)
for the layout, the locators and the proof steps.
