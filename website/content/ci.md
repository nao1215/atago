---
toc: true
title: Use it in CI
description: Run atago suites in CI with JUnit/JSON/TAP/GitHub reports, loud retries for flaky scenarios, repeat-based flake detection, expected failures for known bugs, kept artifacts, and secret masking.
---

Real E2E suites flake on timing, ports, and external tools. `--retry-failed N` runs a failed scenario again in a fresh workdir, up to N times. A scenario that passes only on a retry is reported as flaky, so a retry never hides the instability, and it still fails the run unless you pass `--allow-flaky`.

![A failed scenario is retried; one that passes on a retry is FLAKY and fails the run unless --allow-flaky is given](/img/diagrams/retry.svg)

```shell
atago run --ci --retry-failed 2 ./specs          # retry, report instability loudly, still fail
atago run --ci --retry-failed 2 --allow-flaky ./specs  # ...and keep CI green when that is accepted
atago run --repeat 20 --filter "race prone" ./specs   # flake detection
```

`--repeat N` runs each scenario N times to find flakiness before it reaches CI; an `expect_fail:` scenario still runs once. The machine reports follow the exit code:

| A flaky scenario | junit | tap | gha | json |
|---|---|---|---|---|
| fails the run | `<failure>` | `not ok` | `::error` | an entry in `failures[]` |
| with `--allow-flaky` | `<flakyFailure>` | `ok` with a diagnostic | `::warning` | `status: "flaky"`, not in `failures[]` |

## Keep a known bug in CI

A known bug you have not fixed yet belongs in CI too. Mark its scenario `expect_fail:`, and the reproduction runs on every commit instead of rotting in a directory CI never runs.

![A scenario marked expect_fail: a failure is XFAIL and keeps the run green, a pass is XPASS and turns the run red, an execution error stays an error](/img/diagrams/expect-fail.svg)

When the bug is fixed, the scenario passes, which is XPASS, and the run turns red so you remember to remove `expect_fail:`. An execution error is still an error, so a spec that stops running is not mistaken for a bug that is still there.

```shell
atago run --ci ./specs                 # an XPASS fails the build: promote the spec
atago run --ci --allow-xpass ./specs   # the warning without the red build
```

| | junit | tap | gha | json |
|---|---|---|---|---|
| XFAIL | `<skipped>` | `# TODO` | a notice | `status: "xfail"`, not in `failures[]` |
| XPASS | `<failure>` | `# TODO` | an error annotation | `status: "xpass"` |

Both carry an `expect_fail` object in json. With `--allow-xpass` every failure-level signal follows the exit code (no `<failure>`, no `::error`, nothing in `failures[]`), so a green build never shows a failed test.

## Install atago in CI

[setup-atago](https://github.com/nao1215/setup-atago) installs a released binary:

```yaml
name: behavior-specs
on: [push, pull_request]
jobs:
  atago:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: nao1215/setup-atago@v0
      - run: atago run --ci --report gha ./specs
```

On GitLab CI, or any CI that starts from a container image, use the published GHCR image. Its entrypoint is `atago` itself, so clear it for the CI runner to start its shell:

```yaml
image:
  name: ghcr.io/nao1215/atago:latest
  entrypoint: [""]

stages: [test]

behavior-specs:
  stage: test
  script:
    - atago run --ci --report junit ./specs > junit.xml
  artifacts:
    when: always
    reports:
      junit: junit.xml
```

The image contains only `atago` and `ca-certificates`. If your scenarios drive `git`, `jq`, a browser, or your own CLI binary, build `FROM ghcr.io/nao1215/atago:latest` and add those tools on top.

## Reports and flags

- `--report json|junit|gha|tap` picks the report format; the JSON shape is stable and versioned ([sample JSON](/samples/report.json), [JUnit](/samples/report.junit.xml), [TAP](/samples/report.tap)).
- A spec file that fails to load runs no scenario, so every format names it rather than leaving the document green: junit gets a testsuite whose `load` testcase is an `<error>`, tap a `not ok` point counted in the plan, gha an `::error` annotation, and json a `load_failures` array carrying the path and the diagnostic (omitted when there are none). A pipeline that judges the run from the report file, not from the exit code, sees the dropped file.
- When standard error is not a terminal, as in a CI log, a run that has written nothing for 30 seconds prints one progress line on standard error, such as `atago: 37/120 scenarios done, running: <name>, 1m30s elapsed`, and repeats it after each further quiet 30 seconds. A short run prints nothing extra, and standard output (where a report may go) never gets the line.
- Warnings (a deprecated key, ATG2109; a weak matcher, ATG2110) are printed when the specs load and counted at the end. Under `--report gha` each one is a `::warning` annotation on its line, written when the specs load, and the count a `::notice` annotation, and nothing about them goes to standard error, so the job log does not show them twice.
- `--ci` enables deterministic, color-free output. It also turns an empty selection into a hard error: a `--filter`/`--tag`/`--skip-tag` that matches no scenario fails the run (exit 3) instead of passing an empty suite, so a typo cannot silently disable your specs. Without `--ci` the same case is a warning that still exits 0.
- `--fail-fast` stops scheduling new scenarios at the first outcome that fails the run: a failed assertion, an execution error, an XPASS, or a scenario that only passed on a retry (unless `--allow-xpass`/`--allow-flaky` made it green). Scenarios already in flight finish; the rest of the loaded scenarios are reported as `skipped after fail-fast`, so the summary shows how much of the suite ran. Specs not loaded yet are left out of the report.
- `--artifacts-dir DIR` saves the payloads a failed assertion compared, plus a failed scenario's service logs and the requests its own mock servers recorded, so you can review a failure after the job ends. atago never clears the directory, so two runs pointed at it (for example one per `--tag`) leave both runs' files for a single upload. A scenario that fails again overwrites its own earlier files.
- Environment variable names listed under `secrets:` are masked as `***` in all reports and snapshots. That covers the value a command, service, or pty session actually receives, so `env: {API_TOKEN: "${token}"}` masks the captured token, not only a value written literally in the spec or exported by the caller.

## Run the suite on more than one OS

A CLI that ships binaries for three platforms has three behaviors to check, and the ones that differ are exactly the ones nobody writes a spec for: path separators, line endings, the shell, the exit code a signal produces. A matrix costs one block:

```yaml
name: behavior-specs
on: [push, pull_request]
jobs:
  atago:
    strategy:
      fail-fast: false
      matrix:
        os: [ubuntu-latest, macos-latest, windows-latest]
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v7
      - uses: nao1215/setup-atago@v0
      - run: atago run --ci --report gha ./specs
```

Two habits keep the Windows leg from turning red on the first commit. Skip what is POSIX-only (a `signal:` step, a symlink fixture, a permission assertion) with `skip: {os: windows}` instead of deleting the scenario, so the report says which platform it applies to. And keep `shell: true` commands out of the specs where you can: `run.env:`, `run.stdin:`, and `run.stdout_to:` cover the variable prefixes and redirects most specs reach for a shell to get, and a command built from argv runs unchanged on all three. Where a POSIX shell really is needed, `ATAGO_SHELL` points atago at the bash that ships with Git for Windows, which is preinstalled on the GitHub runner:

```yaml
      - run: atago run --ci --report gha ./specs
        env:
          ATAGO_SHELL: ${{ runner.os == 'Windows' && 'C:\Program Files\Git\bin\bash.exe' || '' }}
```

[Platform support](/reference/#platform-support) is the full list of what differs.

## Review specs without running them

`explain` describes what a spec does, `doc` generates Markdown (with fixtures, expected payloads, and golden files inlined), `manifest` emits a stable JSON summary for tooling, and `list` shows scenarios, tags, and artifacts. Each loads and validates the spec first and exits 2 on a schema error, so any of them works as a lint step in CI:

![atago explain and doc rendering a spec](/img/review.gif)

```shell
atago explain spec.atago.yaml
atago doc --out docs/specs.md ./specs
atago manifest ./specs
atago list ./specs
```

The [real-world pages](/real-world/) on this site are `atago doc` output, committed and drift-tested.
