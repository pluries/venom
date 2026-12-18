# 🐍 Venom

Venom is a CLI (Command Line Interface) that aims to create, manage and run your integration tests with efficiency.

<a href="https://github.com/pluries/venom/releases/latest"><img alt="GitHub release" src="https://img.shields.io/github/v/release/pluries/venom.svg?logo=github&style=flat-square&include_prereleases"></a>
[![GoDoc](https://godoc.org/github.com/ovh/venom?status.svg)](https://godoc.org/github.com/ovh/venom)
[![Go Report Card](https://goreportcard.com/badge/github.com/ovh/venom)](https://goreportcard.com/report/github.com/ovh/venom)
[![Discussions](https://img.shields.io/badge/Discussions-OVHcloud-brightgreen)](https://github.com/ovh/venom/discussions)
<a href="https://gitpod.io/#https://github.com/ovh/venom"><img src="https://img.shields.io/badge/Contribute%20with-Gitpod-908a85?logo=gitpod" alt="Contribute with Gitpod"/></a>
 
# Table of contents

- [🐍 Venom](#-venom)
- [Table of contents](#table-of-contents)
- [Overview](#overview)
- [Installing](#installing)
  - [Install from binaries](#install-from-binaries)
- [Updating](#updating)
- [Docker image](#docker-image)
- [Use it from Claude Code](#use-it-from-claude-code)
- [CLI Usage](#cli-usage)
  - [Run test suites in a specific order](#run-test-suites-in-a-specific-order)
  - [Globstar support](#globstar-support)
  - [Variables](#variables)
    - [Variable Definitions Files](#variable-definitions-files)
    - [Environment Variables](#environment-variables)
  - [Arguments](#arguments)
    - [Define arguments with environment variables](#define-arguments-with-environment-variables)
  - [Use a configuration file](#use-a-configuration-file)
  - [Trust model](#trust-model)
- [Concepts](#concepts)
  - [TestSuites](#testsuites)
  - [Executors](#executors)
    - [User defined executors](#user-defined-executors)
  - [Variables](#variables-1)
    - [Testsuite variables](#testsuite-variables)
    - [Variable helpers](#variable-helpers)
  - [Use outputs from a test step as input of another test step](#use-outputs-from-a-test-step-as-input-of-another-test-step)
  - [Builtin venom variables](#builtin-venom-variables)
    - [Secrets variables](#secrets-variables)
  - [Assertions](#assertions)
    - [Keywords](#keywords)
      - [`Must` keywords](#must-keywords)
      - [User assertions](#user-assertions)
    - [Using logical operators](#using-logical-operators)
- [Write and run your first test suite](#write-and-run-your-first-test-suite)
- [Export tests report](#export-tests-report)
- [Advanced usage](#advanced-usage)
  - [Debug your testsuites](#debug-your-testsuites)
  - [Skip testcase and teststeps](#skip-testcase-and-teststeps)
  - [Iterating over data](#iterating-over-data)
- [FAQ](#faq)
  - [Common errors with quotes](#common-errors-with-quotes)
- [Use venom in CI/CD pipelines](#use-venom-in-cicd-pipelines)
- [Hacking](#hacking)
  - [How to compile?](#how-to-compile)
  - [How to test?](#how-to-test)
    - [Unit tests:](#unit-tests)
    - [Integration tests:](#integration-tests)
- [Contributing](#contributing)
- [License](#license)

# Overview

Venom allows you to handle integration tests the same way you code your application.
With Venom, testcases will be managed as code: the readability of the tests means that the tests are part of the code reviews. Thanks to that, writing and executing testsuites becomes easier for developers and teams.

Concretely, you have to write a testsuite in a YAML file.
Venom runs executors (scripts, HTTP Request, web, IMAP, etc.) and applies assertions. 
It can also generate xUnit result files.

<img src="./venom.gif" alt="Venom Demonstration">

# Installing

## Install from binaries

Every release of this fork is published at https://github.com/pluries/venom/releases/latest. It holds one executable per platform:
`venom.linux-amd64`, `venom.linux-arm64`, `venom.linux-arm`, `venom.linux-386`, `venom.darwin-amd64`, `venom.darwin-arm64`,
`venom.linux-ppc64le`, `venom.windows-amd64.exe`, `venom.freebsd-amd64` and `venom.openbsd-amd64`, plus the checksum list `SHA256SUMS`, its signature `SHA256SUMS.p7s` and the timestamp token of that signature, `SHA256SUMS.p7s.tsr`.

Example for Linux:

```bash
$ curl -L -o venom https://github.com/pluries/venom/releases/latest/download/venom.linux-amd64
$ chmod +x venom && sudo mv venom /usr/local/bin/venom
$ venom -h
```

### Verify the download

The checksum list is signed with a Certum code-signing certificate, and the Windows executable also carries an Authenticode signature.
You need `sha256sum` and `openssl`, nothing else:

```bash
$ curl -LO https://github.com/pluries/venom/releases/latest/download/SHA256SUMS
$ curl -LO https://github.com/pluries/venom/releases/latest/download/SHA256SUMS.p7s
$ sha256sum -c SHA256SUMS --ignore-missing
$ openssl cms -verify -inform DER -in SHA256SUMS.p7s -content SHA256SUMS -binary -purpose any
```

The first check compares your file with the list, the second proves that the list was signed by the maintainer's certificate.

# Updating

This fork has no `venom update` command. The upstream command downloaded the latest release of the upstream project
without checking a checksum or signature (#2296). To update, download the new executable from
https://github.com/pluries/venom/releases/latest and [verify it](#verify-the-download), or build the tag yourself (`go build ./cmd/venom`).
Then check the version:

```bash
$ venom version
```

# Docker image

Instead of installing (and updating) Venom locally, Venom can be started as a Docker image with the following commands.
The image of this fork is `ghcr.io/pluries/venom`.

Considering your testsuites are in `./tests` directory in your current directory and your test library is under `./tests/lib`, the results will be available under the `results` directory.

```bash
$ mkdir -p results
$ docker run --mount type=bind,source=$(pwd)/tests,target=/workdir/tests --mount type=bind,source=$(pwd)/results,target=/workdir/results ghcr.io/pluries/venom:latest
```

Each release also has its own image tag, for example `ghcr.io/pluries/venom:v1.5.0-pluries.1`. Use a release tag in a pipeline so that the image does not change under you.

The image runs as root on purpose. The `tests` and `results` folders are bind-mounted from your machine, and a user without root rights could not write to a folder it does not own.

# Use it from Claude Code

The `venom-pluries` skill lets Claude Code work with Venom Pluries in your project, step by step, and it asks which of these you want before it starts:

- **Install a checked release.** The install script checks the checksum, the signature and the signer's fingerprint before it installs anything.
- **Write a first suite for your own service.** Read calls only, a variable for every address and credential, the secrets declared, then a run, then a proof that the suite can fail. Any executor works, not only HTTP and gRPC: the skill reads that executor's documentation at your pinned version first.
- **Add it to CI** for GitHub Actions, GitLab CI, Jenkins or Azure Pipelines.
- **Write and check web or mobile recipes** with `venom recipe check`.
- **Read a suite you already have** (from skill version 1.1.0): it explains what each step checks and proposes a new case as a difference, which it writes only after your answer.
- **Convert acceptance criteria or a Gherkin feature file** (from skill version 1.1.0): one test case per criterion or scenario, named with its id; a Scenario Outline gives one case per Examples row. What it cannot convert is listed with the reason, and it never guesses an assertion.
- **Check a feature, keep it as a recipe** (from skill version 1.2.0): before you push a web or mobile feature, it drives the running app with the web executor (Playwright) or the mobile executor (Appium), writes one test case per scenario of your spec, proves each case can fail, runs `venom recipe check`, and offers to run the recipe in your CI.

Three complete examples are in the repository: [`examples/web-recipe`](https://github.com/pluries/venom/tree/master/examples/web-recipe) (a small page, its spec and a recipe you can run), [`examples/angular-recipe`](https://github.com/pluries/venom/tree/master/examples/angular-recipe) (an Angular single-page app: data that arrives after the page opens, and the app's router) and [`examples/mobile-recipe`](https://github.com/pluries/venom/tree/master/examples/mobile-recipe) (two recipes, for a Flutter counter app and a small notes app, checked without a device).

You approve every command that downloads or runs something. It never puts a credential in a file and refuses what looks like a production address.

Install it at a release tag, never from the default branch:

```bash
$ npx skills add pluries/venom#skill-v1.3.4 --skill venom-pluries
```

The tool sends anonymous usage data unless you set `DISABLE_TELEMETRY=1` first, and skills run with the permissions of your agent: read the `SKILL.md` in the installed folder before you use it. More on the page [Use it from Claude Code](https://venom.pluries.dev/skill.html).

# CLI Usage

`venom` CLI is composed of several commands:

```bash
$ venom -h
Venom - RUN Integration Tests

Usage:
  venom [command]

Available Commands:
  help        Help about any command
  run         Run Tests
  version     Display Version of venom: venom version

Flags:
  -h, --help   help for venom

Use "venom [command] --help" for more information about a command.
```

You can see the help of a command with `venom [command] -h`:

```bash
$ venom run -h

run integration tests

Usage:
  venom run [flags]

Examples:
  Run all testsuites containing in files ending with *.yml or *.yaml: venom run
  Run a single testsuite: venom run mytestfile.yml
  Run a single testsuite and export the result in JSON format in test/ folder: venom run mytestfile.yml --format=json --output-dir=test
  Run a single testsuite and export the result in XML and HTML formats in test/ folder: venom run mytestfile.yml --format=xml --output-dir=test --html-report
  Run a single testsuite and specify a variable: venom run mytestfile.yml --var="foo=bar"
  Run a single testsuite and load all variables from a file: venom run mytestfile.yml --var-from-file variables.yaml
  Run all testsuites containing in files ending with *.yml or *.yaml with verbosity: VENOM_VERBOSE=2 venom run

  Notice that variables initialized with -var-from-file argument can be overrided with -var argument

  More info: https://github.com/ovh/venom

Flags:
      --format string           --format:json, tap, xml, yaml (default "xml")
  -h, --help                    help for run
      --html-report             Generate HTML Report
      --lib-dir string          Lib Directory: can contain user executors. example:/etc/venom/lib:$HOME/venom.d/lib
      --output-dir string       Output Directory: create tests results file inside this directory
      --parallel int            Number of test files to run at the same time. 1 (default) runs them one after another (default 1)
      --stop-on-failure         Stop running Test Suite on first Test Case failure
      --strict-variables        Fail a step that names an unknown variable
      --var stringArray         --var cds='cds -f config.json' --var cds2='cds -f config.json'
      --var-from-file strings   --var-from-file filename.yaml --var-from-file filename2.yaml: yaml, must contains a dictionary
  -v, --verbose count           verbose. -v (INFO level in venom.log file), -vv to very verbose (DEBUG level) and -vvv to very verbose with CPU Profiling
```

## Run test suites in a specific order

- `venom run 01_foo.yml 02_foo.yml` will run 01 before 02. 
- `venom run 02_foo.yml 01_foo.yml` will run 02 before 01.

If you want to sort many testsuite files, you can use standard commands, example:

```bash
venom run `find . -type f -name "*.yml"|sort`
```

## Run several test files at the same time

By default `venom` runs one test file at a time. `--parallel N` runs up to `N` of them at once:

```bash
$ venom run --parallel 4
```

Integration tests spend most of their time waiting on other systems, and that wait is what this
shares out. On eight files that each wait, measured: **3.4× faster at `--parallel 4`, 5.6× at
`--parallel 8`**.

The unit is the **file**: the test cases inside a file, and the steps inside a case, still run one
after another, because a step passes its values to the next one. Running a single file with
`--parallel 4` therefore changes nothing.

**How much you gain depends on whether your files actually wait.** About 0.35 s of every run is
fixed — starting up, parsing, writing the reports — and no worker count removes it. On venom's own
`tests/` suites, which are short and mostly do not wait, `--parallel 4` is only about 1.2× faster.
Expect a real gain when your files sit waiting on a service, and little when they do not.

Two things to know:

- **Every console line is tagged with the file it came from**, so the output of files running at
  the same time can still be read:

  ```
  [exec.yml]   • exec testsuite (tests/exec.yml)
  [vars.yml]   • vars testsuite (tests/vars.yml)
  [exec.yml]   	• stdin PASS
  [vars.yml]   	• set PASS
  ```

  Lines from different files do interleave — they are not grouped — but each one says who wrote it,
  and a line is never split between two files. Follow a single file with `grep`:
  `venom run --parallel 4 | grep '^\[exec.yml'`. With `--parallel 1` there is no tag at all and the
  output is exactly what it has always been. The log file is unaffected either way: every line
  there is already tagged with its test file.
- **`--stop-on-failure` stops the whole run.** When a test file fails, no further file is started;
  the files already running are left to finish, so every file that started still reports a result.
  Files that never started are reported as skipped. In earlier versions this flag only skipped the
  remaining test cases of the file that failed, and the run continued with the next file.

`-vvv` cannot be combined with `--parallel 2` or more: CPU profiling is process-wide, so it cannot
produce one profile per file running at the same time. The run stops at startup and says so.

## Globstar support

The `venom` CLI supports globstar:

```
$ venom run ./foo/b*/**/z*.yml
```

## Variables

To specify individual variables on the command line, use the `--var` option when running the `venom run` commands:

```bash
$ venom run --var="foo=bar"
$ venom run --var='foo_list=["biz","buz"]'
$ venom run --var='foo={"biz":"bar","biz":"barr"}'
```

The `--var` option can be used many times in a single command.

### Variable Definitions Files

To set a lot of variables, it is more convenient to specify their values in a variable definitions file. This file is a YAML dictionary. You have to specify that file on the command line with `--var-from-file`:

```bash
venom run --var-from-file variables.yaml
```

### Environment Variables

As a fallback for the other ways of defining variables, `venom` tool searches the environment of its own process for environment variables named `VENOM_VAR_` followed by the name of a declared variable.

```bash
$ export VENOM_VAR_foo=bar
$ venom run *.yml
```

You can also define the environment variable and run your testsuite in one line:

```bash
$ VENOM_VAR_foo=bar venom run *.yml
```

## Arguments

You can define arguments on the command line using the flag name.

Flags are listed in the result of help command.

List of available flags for `venom run` command:

```
Flags:
      --format string           --format:json, tap, xml, yaml (default "xml")
  -h, --help                    help for run
      --html-report             Generate HTML Report
      --lib-dir string          Lib Directory: can contain user executors. example:/etc/venom/lib:$HOME/venom.d/lib
      --output-dir string       Output Directory: create tests results file inside this directory
      --parallel int            Number of test files to run at the same time. 1 (default) runs them one after another (default 1)
      --stop-on-failure         Stop running Test Suite on first Test Case failure
      --strict-variables        Fail a step that names an unknown variable
      --var stringArray         --var cds='cds -f config.json' --var cds2='cds -f config.json'
      --var-from-file strings   --var-from-file filename.yaml --var-from-file filename2.yaml: yaml, must contains a dictionary
  -v, --verbose count           verbose. -vv to very verbose and -vvv to very verbose with CPU Profiling
```

### Define arguments with environment variables

You can also define the arguments with environment variables:

```bash
# is the same as
VENOM_FORMAT=json venom run my-test-suite.yml

# is equivalent to
venom run my-test-suite.yml --format=json
```

Flags and their equivalent with environment variables usage:

- `--format="json"` flag is equivalent to `VENOM_FORMAT="json"` environment variable
- `--lib-dir="/etc/venom/lib:$HOME/venom.d/lib"` flag is equivalent to `VENOM_LIB_DIR="/etc/venom/lib"` environment variable
- `--output-dir="test-results"` flag is equivalent to `VENOM_OUTPUT_DIR="test-results"` environment variable
- `--stop-on-failure` flag is equivalent to `VENOM_STOP_ON_FAILURE=true` environment variable
- `--strict-variables` flag is equivalent to `VENOM_STRICT_VARIABLES=true` environment variable
- `--var foo=bar` flag is equivalent to `VENOM_VAR_foo='bar'` environment variable
- `--var-from-file fileA.yml fileB.yml` flag is equivalent to `VENOM_VAR_FROM_FILE="fileA.yml fileB.yml"` environment variable
- `--parallel 4` flag is equivalent to `VENOM_PARALLEL=4` environment variable
- `-v` flag is equivalent to `VENOM_VERBOSE=1` environment variable
- `-vv` flag is equivalent to `VENOM_VERBOSE=2` environment variable

It is possible to set `NO_COLOR=1` environment variable to disable colors from output.

## Use a configuration file

You can define the Venom settings using a configuration file `.venomrc`. This configuration file should be placed in the current directory or in the `home` directory.

```yml
variables: 
  - foo=bar
variables_files:
  - my_var_file.yaml
stop_on_failure: true
strict_variables: true
format: xml
output_dir: output
lib_dir: lib
verbosity: 3
parallel: 4
```

Please note that the command line flags override the configuration file. The configuration file overrides the environment variables.

## Trust model

Venom has no sandbox. A test suite is code, and it runs with the rights of the user who runs venom.

- Test suites, user executors in `lib/` and Go plugins (`lib/*.so`) all run with your rights. Only run a suite you would run as a script.
- Never put a step's result, or any value you do not control, into a `script:` or into SQL text without quoting it. A step result can contain anything, and venom does not escape it for a shell or for SQL.
- In CI, do not run suites from unreviewed forks or pull requests, and do not make secrets available to such runs.
- A secret declared in `secrets` or in `.venomrc` is hidden in reports, logs and the console. Only the declared values are hidden.
- The `ssh`, `imap` and `smtp` executors do not check the server's identity by default. Venom logs a warning once per run when that is the case. To turn the check on, set `knownhosts` or `hostkey` on an `ssh` step, and `verifytls: true` (under `auth:` for `imap`) together with `withtls: true` on an `imap` or `smtp` step.
- The `web` executor ignores HTTPS certificate errors by default. Set the `verifyTls` variable to `true` to make the browser reject an invalid certificate. See [executors/web](executors/web/README.md).


# Concepts

## TestSuites

A test suite is a collection of test cases that are intended to be used to test a software program to show that it has a specified set of behaviors.
A test case is a specification of the inputs, execution conditions, testing procedure, and expected results that define a single test to be executed to achieve a particular software testing objective, such as to exercise a particular program path or to verify compliance with a specific requirement.

In `venom` the testcases are executed sequentially within a testsuite. Each testcase is an ordered set of steps. Each step is based on an `executor` that enables some specific kind of behavior.

In `venom` a testsuite is written in one `YAML` file respecting the following structure:

```yaml

name: Title of TestSuite
description: A detailed description of the TestSuite, in markdown.
testcases:
- name: TestCase with default value, exec cmd. Check if exit code != 1
  steps:
  - script: echo 'foo'
    type: exec

- name: Title of First TestCase
  steps:
  - script: echo 'foo'
    assertions:
    - result.code ShouldEqual 0
  - script: echo 'bar'
    assertions:
    - result.systemout ShouldNotContainSubstring foo
    - result.timeseconds ShouldBeLessThan 1

- name: GET http testcase, with 5 seconds timeout
  steps:
  - type: http
    method: GET
    url: https://eu.api.ovh.com/1.0/
    timeout: 5
    assertions:
    - result.body ShouldContainSubstring /dedicated/server
    - result.body ShouldContainSubstring /ipLoadbalancing
    - result.statuscode ShouldEqual 200
    - result.timeseconds ShouldBeLessThan 1

- name: Test with retries and delay in seconds between each try
  steps:
  - type: http
    method: GET
    url: https://eu.api.ovh.com/1.0/
    retry: 3
    retry_if: # (optional, lets you early break unrecoverable errors)
    - result.statuscode ShouldNotEqual 403
    delay: 2
    assertions:
    - result.statuscode ShouldEqual 200

```

### HTTP multipart form

`multipart_form` sends the request body as `multipart/form-data`. It cannot be combined with `body` or `bodyFile`. See the [HTTP executor](https://github.com/pluries/venom/tree/master/executors/http) for the full field list.

Each key is a form field. A value is either a single string, or a list of strings
to send the same field name once per item (e.g. a repeated `files` part for a multi-file upload).

A value starting with `@` is the path of a file to upload, resolved from the current
working directory. Append `;type=<content-type>` to set the Content-Type of that part;
it defaults to `application/octet-stream`. This mirrors curl's `-F field=@path;type=...`.

```yaml
- name: upload files
  steps:
  - type: http
    method: POST
    url: https://httpbin.org/post
    multipart_form:
      description: "a plain text field"
      tags:
        - "first"
        - "second"
      files:
        - "@./testdata/report.pdf;type=application/pdf"
        - "@./testdata/notes.txt;type=text/plain"
    assertions:
    - result.statuscode ShouldEqual 200
```

## Executors

* **amqp**: https://github.com/pluries/venom/tree/master/executors/amqp
* **couchbase**: https://github.com/pluries/venom/tree/master/executors/couchbase
* **dbfixtures**: https://github.com/pluries/venom/tree/master/executors/dbfixtures
* **exec**: https://github.com/pluries/venom/tree/master/executors/exec `exec` is the default type for a step
* **grpc**: https://github.com/pluries/venom/tree/master/executors/grpc
* **http**: https://github.com/pluries/venom/tree/master/executors/http
* **imap**: https://github.com/pluries/venom/tree/master/executors/imap
* **kafka** https://github.com/pluries/venom/tree/master/executors/kafka
* **mcp**: https://github.com/pluries/venom/tree/master/executors/mcp
* **mobile**: https://github.com/pluries/venom/tree/master/executors/mobile
* **mongo**: https://github.com/pluries/venom/tree/master/executors/mongo
* **mqtt** https://github.com/pluries/venom/tree/master/executors/mqtt
* **odbc**: https://github.com/pluries/venom/tree/master/executors/plugins/odbc
* **ovhapi**: https://github.com/pluries/venom/tree/master/executors/ovhapi
* **rabbitmq**: https://github.com/pluries/venom/tree/master/executors/rabbitmq
* **readfile**: https://github.com/pluries/venom/tree/master/executors/readfile
* **redis**: https://github.com/pluries/venom/tree/master/executors/redis
* **smtp**: https://github.com/pluries/venom/tree/master/executors/smtp
* **sql**: https://github.com/pluries/venom/tree/master/executors/sql
* **ssh**: https://github.com/pluries/venom/tree/master/executors/ssh
* **web**: https://github.com/pluries/venom/tree/master/executors/web

`odbc` and your own `lib/*.so` executors are Go plugins: they only load into the exact venom and Go version they were
built with, so rebuild them after every upgrade (see [executors/plugins](executors/plugins/README.md)).

### User defined executors

You can define an executor with a single YAML file. This is a good way to abstract technical or functional behaviors and reuse them in complex testsuites.

Example:

file `lib/customA.yml`:

```yml
executor: hello
input:
  myarg: {}
steps:
- script: echo "{\"hello\":\"{{.input.myarg}}\"}"
  assertions:
  - result.code ShouldEqual 0
  vars:
    hello:
      from: result.systemoutjson.hello
    all:
      from: result.systemoutjson
output:
  display:
    hello: "{{.hello}}"
  all: "{{.all}}"
```

file `testsuite.yml`:

```yml
name: testsuite with a user executor
testcases:
- name: testA
  steps:
  - type: hello
    myarg: World
    assertions:
    - result.display.hello ShouldContainSubstring World
    - result.alljson.hello ShouldContainSubstring World
```

Notice the variable `alljson`. All variables declared in output are automatically converted into JSON format with the suffix `json`. In the example above, two implicit variables are available: `displayjson.hello` and `alljson`.

Venom will load user-defined executors from the directory `lib/` relative to the testsuite path. You can add executor source paths using the flag `--lib-dir`. 
Note that all folders listed with `--lib-dir` will be scanned recursively to find `.yml` files as user executors.

User executors stay fast on long test cases. Measured on one machine against the latest upstream code (a test case of 2,000 steps, each calling a user executor that calls a second one that calls a third, which reads a small file):

| Suite variables | Upstream | This fork |
|---|---|---|
| small | 102 to 122 s | 4.8 to 5.5 s |
| one 90 KB suite variable | 62 to 134 s | 4.9 to 6.4 s |

With 300 steps the two were close, so the difference comes from long test cases. This is one scenario, not a general speed claim, and the cause of the upstream slowdown has not been established.

A retry does not recover a user executor step from a failure of one of its inner steps. With `retry: 2` on a step that uses a user executor, an inner step that fails on the first attempt keeps the step failed, even if every later attempt passes (with or without a `timeout`). A built-in executor behaves differently: only the last attempt decides. To retry something flaky, put `retry` on the inner step inside the user executor, or use a built-in executor for it.

The user defined executors work with templating, you can check the templating result in `venom.log`. In this file, if you see an error such as `error converting YAML to JSON: yaml: line 14: found unexpected end of stream`, you probably need to adjust indentation with the templating function `indent`. 

Example:

```yml
name: testsuite with a user executor multilines
testcases:
- name: test
  steps:
  - type: multilines
    script: |
      # test multilines
      echo "5"
    assertions:
    - result.alljson ShouldEqual 5
```

using this executor:

```yml
executor: multilines
input:
  script: "echo 'foo'"
steps:
- type: exec
  script: {{ .input.script | nindent 4 }}
  assertions:
  - result.code ShouldEqual 0
  vars:
    all:
      from: result.systemoutjson
output:
  all: '{{.all}}'
```


```bash
# lib/*.yml files will be loaded as executors.
$ venom run testsuite.yml 

# executors will be loaded from /etc/venom/lib, $HOME/venom.d/lib and lib/ directory relative to testsuite.yml file.
$ venom run --lib-dir=/etc/venom/lib:$HOME/venom.d/lib testsuite.yml 
```

## Variables

### Testsuite variables

You can define variables at the `testsuite` level.

```yaml
name: myTestSuite
vars:
  foo: foo
  biz:
    bar: bar
  aString: '{"foo": "bar"}'

testcases:
- name: first-test-case
  steps:
  - type: exec
    script: echo '{{.foo}} {{.biz.bar}}'
    assertions:
    - result.code ShouldEqual 0
    - result.systemout ShouldEqual "foo bar"

- name: foobar
  steps:
  - script: echo '{{.aString}}'
    info: value of aString is {{.aString}}
    assertions:
    - result.systemoutjson.foo ShouldEqual bar
...
```

Each user variable used in testsuite must be declared in this section. You can override its value at runtime in a number of ways:
- Individually, with the `--var` command line option.
- In variable definitions files, either specified on the command line `--var-from-file`.
- As environment variables.



### Fail a step on an unknown variable

By default, venom leaves a `{{.name}}` it does not know as written in the step, so a misspelt variable such as
`{{.nmae}}` is sent as text and the test can pass. With `--strict-variables`, a step that names an unknown variable
fails before it runs, and the message names the step and the variable:

```
step #2: unknown variable(s) "nmae"
```

The setting is off by default and applies to the whole run. Set it with `--strict-variables`,
`VENOM_STRICT_VARIABLES=true`, or `strict_variables: true` in `.venomrc`.

These are never reported: variables set by an earlier step or by `vars`, range variables (`key`, `value`, `index`),
`venom.*` variables, expressions that use `default` or `ternary`, and `{{.result...}}` (venom resolves those after the
step has run, in `info`, assertions and extracted variables). Unknown helper names are not checked.

One limit: venom first reads the whole file and evaluates every expression made only of letters, digits, `.`, `-`, `_`,
`"`, `|` and spaces at the step level. An expression with any other character, such as `{{ printf "%s" .a }}` or
`{{.url | trimSuffix "/"}}`, is evaluated when the file is read, before the steps run, so strict mode does not see it
and a misspelt variable in it still gives an empty or wrong value without an error.

A step that needs the text `{{.something}}` to reach another tool unchanged, such as `docker ... --format '{{.ID}}'`,
fails in strict mode. Venom has no escape for literal double braces, so leave the setting off for such a suite.

### Variable helpers

Available helpers and some examples:

- `abbrev`
- `abbrevboth`
- `trunc`
- `trim`
- `upper`: {{.myvar | upper}}
- `lower`: {{.myvar | lower}}
- `title`
- `untitle`
- `substr`
- `repeat`
- `trimall`
- `trimAll`
- `trimSuffix`
- `trimPrefix`
- `nospace`
- `initials`
- `randAlphaNum`
- `randAlpha`
- `randASCII`
- `randNumeric`
- `swapcase`
- `shuffle`
- `snakecase`
- `camelcase`
- `quote`
- `squote`
- `indent`
- `nindent`
- `replace`: {{.myvar | replace "_" "."}}
- `plural`
- `default`: {{.myvar | default ""}}
- `empty`
- `coalesce`
- `toJSON`
- `toPrettyJSON`
- `b64enc`
- `b64dec` {{.result.bodyjson | b64enc}}
- `escape`: replace ‘_‘, ‘/’, ‘.’ by ‘-’

More examples are available [here](https://github.com/pluries/venom/tree/master/variable_helpers.md)

## Use outputs from a test step as input of another test step

To be able to reuse a property from a teststep in a following testcase or step, you have to extract the variable, as the following example. 

After the first step execution, `venom` extracts a value using a regular expression `foo with a ([a-z]+) here` from the content of the `result.systemout` property returned by the `executor`.
Then this variable can be reused in another test, with the name `testA.myvariable` with `testA` corresponding to the name of the testcase. A default value could also be supplied if the variable can't be extracted from the output, which can commonly happen when parsing JSON output.

```yaml
name: MyTestSuite
testcases:
- name: testA
  steps:
  - type: exec
    script: echo 'foo with a bar here'
    vars:
      myvariable:
        from: result.systemout
        regex: foo with a ([a-z]+) here
        default: "somevalue"

- name: testB
  steps:
  - type: exec
    script: echo {{.testA.myvariable}}
    assertions:
    - result.code ShouldEqual 0
    - result.systemout ShouldContainSubstring bar
```

## Builtin venom variables

```yaml
name: MyTestSuite
testcases:
- name: testA
  steps:
  - type: exec
    script: echo '{{.venom.testsuite}} {{.venom.testsuite.filename}} {{.venom.testcase}} {{.venom.teststep.number}} {{.venom.datetime}} {{.venom.timestamp}} {{.venom.testcase.totalSteps}} {{.venom.testsuite.totalSteps}}'
    # will display something as: MyTestSuite MyTestSuiteWithVenomBuiltinVar.yml testA 0 2018-08-05T21:38:24+02:00 1533497904 3 5

```

Builtin variables:

* {{.venom.datetime}}
* {{.venom.executable}}
* {{.venom.libdir}}
* {{.venom.outputdir}}
* {{.venom.testcase}}
* {{.venom.testcase.totalSteps}}
* {{.venom.teststep.number}}
* {{.venom.testsuite.name}}
* {{.venom.testsuite.filename}}
* {{.venom.testsuite.filepath}}
* {{.venom.testsuite.shortName}}
* {{.venom.testsuite.workdir}}
* {{.venom.testsuite}}
* {{.venom.testsuite.totalSteps}}
* {{.venom.timestamp}}


### Secrets variables

Example:

```yml
name: Your Testsuite
vars:
  foo : this-value-is-secret
secrets:
  - foo
testcases:
- name: myvar_first
  steps:
  - type: exec
    script: "echo myvar {{.foo}}"
```

The value `this-value-is-secret` will not be printed in your console, `venom.log` and `...dump.json` files.

#### What is hidden, and what is not

Venom hides a secret by its value, wherever the run would print or write it: console, `venom.log`, the reports and the `...dump.json` files, in step output, names, assertion texts and error messages.

Hidden:

- every value declared in `secrets:` (suite) or in `secrets` of `.venomrc`;
- the base64 form of that value, and for `basic_auth_password` the base64 of `user:password`;
- the slug form venom gives it inside a test case name (only when it is at least 4 characters long);
- the URL-encoded forms: query (`a+b%21`) and path (`a%20b%21`), when they differ from the value and are at least 4 characters long.

Not hidden:

- a value you did not declare, even when it came from a secret source;
- any other transformation: hex, HTML entities, a hash, a signature, a value cut into pieces or joined with other text, a JSON-escaped form.

When a step can print a secret in another form, avoid printing it, or declare the transformed value in `secrets:` as well.

## Assertions

### Keywords

* ShouldEqual - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldEqual.yml)
* ShouldNotEqual - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotEqual.yml)
* ShouldAlmostEqual - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldAlmostEqual.yml)
* ShouldNotAlmostEqual - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotAlmostEqual.yml)
* ShouldBeNil - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeNil.yml)
* ShouldNotBeNil - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotBeNil.yml)
* ShouldBeTrue - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeTrue.yml)
* ShouldBeFalse - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeFalse.yml)
* ShouldBeZeroValue - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeZeroValue.yml)
* ShouldBeGreaterThan - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeGreaterThan.yml)
* ShouldBeGreaterThanOrEqualTo - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeGreaterThanOrEqualTo.yml)
* ShouldBeLessThan - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeLessThan.yml)
* ShouldBeLessThanOrEqualTo - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeLessThanOrEqualTo.yml)
* ShouldBeBetween - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeBetween.yml)
* ShouldNotBeBetween - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotBeBetween.yml)
* ShouldBeBetweenOrEqual - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeBetweenOrEqual.yml)
* ShouldNotBeBetweenOrEqual - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotBeBetweenOrEqual.yml)
* ShouldContain - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldContain.yml)
* ShouldNotContain - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotContain.yml)
* ShouldJSONContain - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldJSONContain.yml)
* ShouldNotJSONContain - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotJSONContain.yml)
* ShouldJSONContainWithKey - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldJSONContainWithKey.yml)
* ShouldJSONContainAllWithKey - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldJSONContainAllWithKey.yml)
* ShouldNotJSONContainWithKey - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotJSONContainWithKey.yml)
* ShouldContainKey - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldContainKey.yml)
* ShouldNotContainKey - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotContainKey.yml)
* ShouldBeIn - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeIn.yml)
* ShouldNotBeIn - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotBeIn.yml)
* ShouldBeEmpty - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeEmpty.yml)
* ShouldNotBeEmpty - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotBeEmpty.yml)
* ShouldBeArray - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeArray.yml)
* ShouldBeMap - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeMap.yml)
* ShouldHaveLength - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldHaveLength.yml)
* ShouldStartWith - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldStartWith.yml)
* ShouldNotStartWith - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotStartWith.yml)
* ShouldEndWith - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldEndWith.yml)
* ShouldNotEndWith - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotEndWith.yml)
* ShouldBeBlank - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldBeBlank.yml)
* ShouldNotBeBlank - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotBeBlank.yml)
* ShouldContainSubstring - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldContainSubstring.yml)
* ShouldNotContainSubstring - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotContainSubstring.yml)
* ShouldEqualTrimSpace - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldEqualTrimSpace.yml)
* ShouldNotExist - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotExist.yml)
* ShouldHappenBefore - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldHappenBefore.yml)
* ShouldHappenOnOrBefore - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldHappenOnOrBefore.yml)
* ShouldHappenAfter - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldHappenAfter.yml)
* ShouldHappenOnOrAfter - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldHappenOnOrAfter.yml)
* ShouldHappenBetween - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldHappenBetween.yml)
* ShouldTimeEqual - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldTimeEqual.yml)
* ShouldMatchRegex - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldMatchRegex.yml)
* ShouldJSONEqual - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldJSONEqual.yml)
* ShouldNotJSONEqual - [example](https://github.com/pluries/venom/tree/master/tests/assertions/ShouldNotJSONEqual.yml)

#### `Must` keywords

All the above assertions keywords also have a `Must` counterpart which can be used to create a required passing assertion and prevent test cases (and custom executors) to run remaining steps.

Example:
```yml
- steps:
  - type: exec
    script: exit 1
    assertions:
      - result.code MustEqual 0
  # Remaining steps in this context will not be executed
```

#### User assertions

It is possible to use the [user defined executors syntax](#user-defined-executors) and prefixing your executor name with `Should` to create a new "user assertion" keyword. 

Example:
```yml
# lib/ShouldBeHttp2XX.yml
executor: ShouldBeHttp2XX
steps:
  - assertions:
    - a ShouldBeGreaterThanOrEqualTo 200
    - a ShouldBeLessThan 300
```

You may also include additional steps like a regular user defined executor.

User assertions are executed in an entirely clean context, containing only the following variables:
- `a`: the left operand
- `b`: the (first) right operand
- `argv`: the right operands

If you need to be compatible with the `input` syntax of user defined executors, you could use the `argv` as the default value and access these through the regular `input.*` syntax. 
```yaml
input:
  test: "{{.argv.argv1}}"
```

To call a registered user assertions, just use its registered name in the `assertions` array, like any built-in assertion keyword.

```yml
# test.yml
testcases:
- steps:
  - type: http
    url: https://example.com
    assertions:
    - result.statuscode ShouldBeHttp2XX
```

### Using logical operators

While assertions use `and` operator implicitly, it is possible to use other logical operators to perform complex assertions.

Supported operators are `and`, `or` and `xor`.

```yml
- name: Assertions operators
  steps:
  - script: echo 1
    assertions:
      - or:
        - result.systemoutjson ShouldEqual 1 
        - result.systemoutjson ShouldEqual 2
      # Nested operators
      - or:
        - result.systemoutjson ShouldBeGreaterThanOrEqualTo 1
        - result.systemoutjson ShouldBeLessThanOrEqualTo 1
        - or:
          - result.systemoutjson ShouldEqual 1
```

More examples are available in [`tests/assertions_operators.yml`](/tests/assertions_operators.yml).

# Write and run your first test suite 

To understand how Venom is working, let's create and run a first testsuite together.

The first assertions that we will do, in this testsuite, are to check whether the site we want to test (a public REST API, OVHcloud API for example):
- is accessible (respond with a 200 status code)
- responds in less than 5 seconds
- returns a valid response (which is in JSON format)

First, create your testsuite in a file called `testsuite.yml` for example.
Open it in your favorite editor or IDE and fill it with this content:

```yaml
name: APIIntegrationTest

vars:
  url: https://eu.api.ovh.com

testcases:
- name: GET http testcase, with 5 seconds timeout
  steps:
  - type: http
    method: GET
    url: {{.url}}/1.0/
    timeout: 5
    assertions:
    - result.statuscode ShouldEqual 200
    - result.timeseconds ShouldBeLessThan 1
    - result.bodyjson ShouldContainKey apis
    - result.body ShouldContainSubstring /dedicated/server
    - result.body ShouldContainSubstring /ipLoadbalancing
```

Then, run your testsuite with the following command:

```bash
$ venom run 

 • APIIntegrationTest (testsuite.yml)
 	• GET-http-testcase-with-5-seconds-timeout SUCCESS
```

You wrote and executed your first testsuite with the HTTP executor! :)

# Export tests report

You can export your testsuite results as a report in several available formats: xUnit (XML), JSON, YAML, TAP.

You can specify the output directory with the `--output-dir` flag and the format with the `--format` flag (XML by default):

```bash
$ venom run --format=xml --output-dir="."

# html export
$ venom run --output-dir="." --html-report
```

Reports exported in XML can be visualized with an xUnit/jUnit Viewer, directly in your favorite CI/CD stack for example in order to see results run after run.

# Advanced usage

## Debug your testsuites

A *venom.log* file is generated for each `venom run` command.

There are two ways to debug a testsuite:
 - use `-v` flag on venom binary.
   - `$ venom run -v test.yml` will output details for each step
   - `$ venom run -vv test.yml` will generate *dump.json* files for each teststep.
   - `$ venom run -vvv test.yml` will generate *pprof* files, one CPU and one memory profile per
     test file, named `pprof_cpu_profile_<file>.prof` and `pprof_mem_profile_<file>.prof` in the
     output directory. Open them with `go tool pprof`. Profiling is per file so you can see which
     suite is slow, which is why `-vvv` cannot be combined with `--parallel 2` or more: Go's CPU
     profiler is process-wide.
 - use `info` keyword in your teststep:
`test.yml` file:
```yml
name: Exec testsuite
testcases:
- name: testA
  steps:
  - type: exec
    script: echo 'foo with a bar here'
    info:
      - this a first info
      - and a second...
- name: cat json
  steps:
  - script: cat exec/testa.json
    info: "the value of result.systemoutjson is {{.result.systemoutjson}}"
    assertions:
    - result.systemoutjson.foo ShouldContainSubstring bar
```

```bash
$ venom run test.yml

# output:

 • Exec testsuite (exec.yml)
  • testA SUCCESS
    [info] this a first info (exec.yml:8)
    [info] and a second... (exec.yml:9)
  • testB SUCCESS
  • sleep 1 SUCCESS
  • cat json SUCCESS
    [info] the value of result.systemoutjson is map[foo:bar] (exec.yml:34)
```

## Skip testcase and teststeps

It is possible to skip `testcase` according to some `assertions`. For instance, the following example will skip the last testcase.

```yaml
name: "Skip testsuite"
vars:
  foo: bar

testcases:
- name: init
  steps:
  - type: exec
    script: echo {{.foo}}
    assertions:
    - result.code ShouldEqual 0
    - result.systemout ShouldContainSubstring bar

- name: do-not-skip-this
  skip: 
  - foo ShouldNotBeEmpty
  steps:
  - type: exec
    script: exit 0

- name: skip-this
  skip: 
    - foo ShouldBeEmpty
  steps:
  - type: exec
    script: command_not_found
    assertions:
    - result.code ShouldEqual 0

```

A `skip` statement may also be placed at steps level to partially execute a testcase. If one condition from the skip block is not true, it's skipped.

If all steps from a testcase are skipped, the testcase itself will also be treated as "skipped" rather than "passed"/"failed".

```yaml
name: "Skip testsuite"
vars:
  foo: bar

testcases:
- name: skip-one-of-these
  steps:
  - name: do-not-skip-this
    type: exec
    script: exit 0
    assertions:
    - result.code ShouldEqual 0
    skip:
    - foo ShouldNotBeEmpty
  - name: skip-this
    type: exec
    script: exit 1
    assertions:
    - result.code ShouldEqual 0
    skip:
    - foo ShouldBeEmpty

```

## Iterating over data

It is possible to iterate over data using `range` attribute.

The following data types are supported, each exposing contextual variables `.index`, `.key` and `.value`:

- An array where each value will be iterated over (`[]interface{}`)
  - `.index`/`.key`: current iteration index
  - `.value`: current iteration item value
- A map where each key will be iterated over (`map[string]interface{}`)
  - `.index`: current iteration index
  - `.key`: current iteration item key
  - `.value`: current iteration item value
- An integer to perform target step `n` times (`int`)
  - `.index`/`.key`/`.value`: current iteration index
- A templated string which results in one of the above typing (`string`)
  - It can be either inherited from vars file, or interpolated from a previous step result

For instance, the following example will iterate over an array of two items containing maps:
```yaml
- name: range with hardcoded array
  steps:
  - type: exec
    range:
      - actual: hello
        expected: hello
      - actual: world
        expected: world
    script: echo "{{.value.actual}}"
    assertions:
    - result.code ShouldEqual 0
    - result.systemout ShouldEqual "{{.value.expected}}"
```

More examples are available in [`tests/ranged.yml`](/tests/ranged.yml).

# FAQ

## Common errors with quotes

If you have this kind of error:

```
err:unable to parse file "foo.yaml": error converting YAML to JSON: yaml: line 8: did not find expected key
```

this is probably because you try to use a json value instead of a string. You should have more details in `venom.log` file.

Wrong:

```yml
...
vars:
  body: >-
      {
        "the-attribute": "the-value"
      }
...
steps:
- type: http
  body: "{{.body}}"
...
```

OK:


```yml
...
vars:
  body: >-
      {
        "the-attribute": "the-value"
      }
...
steps:
- type: http
  body: '{{.body}}'
...
```

Note the simple quote on the value of `body`.

# Use venom in CI/CD pipelines

Venom can be used in dev environment or on your CI server.
To display properly the venom output, you probably will have to export the environment variable `IS_TTY=true` before running venom.

# Hacking

[How to write your own executor?](https://github.com/pluries/venom/tree/master/executors#venom-executor)

## How to compile?
```bash
$ make build
```

## How to test?

### Unit tests:

```bash
make test
```

### Integration tests:

Prepare the stack:

```bash
make build OS=linux ARCH=amd64
cp dist/venom.linux-amd64 tests/venom
cd tests
make start-test-stack  # (wait a few seconds)
make build-test-binary-docker
```

Run integration tests:

```bash
make run-test
```

Run the suites from `tests/`: the suites reach the stack through `{{.stackHost}}`, whose default (`localhost`) is
in `tests/.venomrc`, and venom reads that file from the current directory. To run them against a stack on another
machine, pass its address: `make start-test-stack STACK_HOST=<address>` and `make run-test STACK_HOST=<address>`.

Cleanup:

```bash
make clean
make stop-test-stack
```

# Contributing

<a href="https://gitpod.io/#https://github.com/ovh/venom"><img src="https://img.shields.io/badge/Contribute%20with-Gitpod-908a85?logo=gitpod" alt="Contribute with Gitpod"/></a>

Please read the [contributing guide](./CONTRIBUTING.md) to learn about how you can contribute to Venom ;-).
There is no small contribution, don't hesitate!

Our awesome contributors:

<a href="https://github.com/ovh/venom/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=ovh/venom" />
</a>

# License

Copyright 2026 OVH SAS

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
