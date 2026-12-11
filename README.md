<!-- ALL-CONTRIBUTORS-BADGE:START - Do not remove or modify this section -->
[![All Contributors](https://img.shields.io/badge/all_contributors-3-orange.svg?style=flat-square)](#contributors-)
<!-- ALL-CONTRIBUTORS-BADGE:END -->

[![Build](https://github.com/nao1215/atago/actions/workflows/build.yml/badge.svg)](https://github.com/nao1215/atago/actions/workflows/build.yml)
[![UnitTest](https://github.com/nao1215/atago/actions/workflows/unit_test.yml/badge.svg)](https://github.com/nao1215/atago/actions/workflows/unit_test.yml)
![Coverage](https://raw.githubusercontent.com/nao1215/octocovs-central-repo/main/badges/nao1215/atago/coverage.svg)
[![Gitleaks](https://github.com/nao1215/atago/actions/workflows/gitleaks.yml/badge.svg)](https://github.com/nao1215/atago/actions/workflows/gitleaks.yml)
[![Trivy](https://github.com/nao1215/atago/actions/workflows/trivy.yml/badge.svg)](https://github.com/nao1215/atago/actions/workflows/trivy.yml)
[![govulncheck](https://github.com/nao1215/atago/actions/workflows/govulncheck.yml/badge.svg)](https://github.com/nao1215/atago/actions/workflows/govulncheck.yml)
[![Gosec](https://github.com/nao1215/atago/actions/workflows/gosec.yml/badge.svg)](https://github.com/nao1215/atago/actions/workflows/gosec.yml)
[![reviewdog](https://github.com/nao1215/atago/actions/workflows/reviewdog.yml/badge.svg)](https://github.com/nao1215/atago/actions/workflows/reviewdog.yml)
[![tested with atago](https://img.shields.io/badge/tested%20with-atago-7c3aed?logo=data:image/svg%2Bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCI%2BPHBhdGggZmlsbD0iI2ZmZiIgZD0iTTMuNiA0LjIgMTEuOSAxMmwtOC4zIDcuOC0xLjktMi4yTDcuOSAxMiAxLjcgNi40eiIvPjxyZWN0IGZpbGw9IiNmZmYiIHg9IjEyLjYiIHk9IjE3LjIiIHdpZHRoPSI5LjciIGhlaWdodD0iMi44IiByeD0iMS40Ii8%2BPC9zdmc%2B&logoColor=white)](https://github.com/nao1215/atago)
[![measured with himorime](https://img.shields.io/badge/measured%20with-himorime-d9480f?logo=data:image/svg%2Bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCI%2BPHBhdGggZmlsbD0ibm9uZSIgc3Ryb2tlPSIjZmZmIiBzdHJva2Utd2lkdGg9IjIuNCIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiBkPSJNNC4yIDE4LjVBOSA5IDAgMSAxIDE5LjggMTguNSIvPjxwYXRoIGZpbGw9Im5vbmUiIHN0cm9rZT0iI2ZmZiIgc3Ryb2tlLXdpZHRoPSIyLjQiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCIgZD0iTTEyIDE0LjUgMTYuNSA5Ii8%2BPGNpcmNsZSBmaWxsPSIjZmZmIiBjeD0iMTIiIGN5PSIxNC41IiByPSIyLjIiLz48L3N2Zz4=&logoColor=white)](https://github.com/nao1215/himorime)
[![Go Reference](https://pkg.go.dev/badge/github.com/nao1215/atago.svg)](https://pkg.go.dev/github.com/nao1215/atago)
[![GitHub Downloads (all assets, all releases)](https://img.shields.io/github/downloads/nao1215/atago/total)](https://github.com/nao1215/atago/releases)
[![License](https://img.shields.io/github/license/nao1215/atago)](./LICENSE)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/nao1215/atago/badge)](https://scorecard.dev/viewer/?uri=github.com/nao1215/atago)

<p align="center">
  <img src="./doc/img/atago-logo.jpg" alt="atago logo" width="400" />
</p>

atago tests real CLI behavior from plain YAML: commands, files, snapshots, services, and interactive terminals. It runs your actual binary, written in any language, and asserts what a user observes. You write no test code and no shell DSL.

Documentation: https://nao1215.github.io/atago/

![demo](./doc/img/demo.gif)

## First run

If you have Go, paste this. It records a real run of a command you already have and replays it as a test:

```shell
go run github.com/nao1215/atago@latest record --out demo.atago.yaml -- git --version
go run github.com/nao1215/atago@latest run demo.atago.yaml
```

```text
.

PASSED  1 scenario: 1 passed, 0 failed, 0 errored, 0 skipped (4ms)
```

`record` runs `git --version` once and writes a spec from what it observed: the exit code, the version line on stdout, and an empty stderr. `run` replays it. Open `demo.atago.yaml` to tighten the checks.

Then point it at your own tool:

```shell
atago record --out mytool.atago.yaml -- mytool convert input.txt  # turn a real run into a spec
atago run mytool.atago.yaml                                       # replay it as a test
atago run --report junit specs/                                   # or run a whole suite in CI
```

`atago record --pty -- <command>` does the same for an interactive tool: you drive one session by hand in a real terminal, and atago writes a `pty:` step that replays it. `atago init` scaffolds a blank spec instead.

## Why atago?

| You are testing | Use |
|-----------------|-----|
| An HTTP/gRPC API server (scenario-based API testing) | [runn](https://github.com/k1LoW/runn) |
| A whole platform (integration suites across HTTP, gRPC, Kafka, databases, and more) | [venom](https://github.com/ovh/venom) |
| Shell functions and scripts (BDD-style unit tests) | [ShellSpec](https://shellspec.info/) |
| Bash scripts (TAP-style tests) | [Bats](https://github.com/bats-core/bats-core) |
| A CLI product: exit codes, output, generated files, snapshots, interactive prompts and TUIs | atago |

The [comparison](https://nao1215.github.io/atago/comparison/) goes feature by feature, and the [migration guide](https://nao1215.github.io/atago/migrate/) maps Bats and ShellSpec constructs to atago one to one.

## Real CLIs tested with atago

atago tests itself, the author's Go tools, and unmodified third-party binaries from git and jq to fzf, htop, yazi, redis, terraform, openssl, and ffmpeg. The [real-world index](https://nao1215.github.io/atago/real-world/) has their specs and generated behavior docs.

## Install

```shell
go install github.com/nao1215/atago@latest      # Go
brew install --cask nao1215/tap/atago           # Homebrew
yay -S atago-bin                                # AUR (or paru -S atago-bin)
scoop bucket add nao1215 https://github.com/nao1215/scoop-bucket
scoop install atago                             # Scoop
aqua g -i nao1215/atago && aqua i               # aqua
mise use -g aqua:nao1215/atago                  # mise
```

The [install page](https://nao1215.github.io/atago/install/) explains each of these and how to verify a release. The [release page](https://github.com/nao1215/atago/releases) also has prebuilt archives and `.deb`, `.rpm`, and `.apk` packages. Building from source needs Go 1.26.12 or later. CI runs atago on Linux, macOS, and Windows.

## Writing specs

A spec is a YAML file of scenarios. atago runs each scenario in its own temporary directory, runs your binary there, and checks what it left behind:

```mermaid
flowchart LR
  spec["spec.atago.yaml"] --> run["atago run"]
  run --> dir["one temp dir<br/>per scenario"]
  dir --> cmd["your binary<br/>(run, pty, services)"]
  cmd --> checks["checks<br/>exit code, output,<br/>files, snapshots, screen"]
  checks --> report["report<br/>console, junit, json, gha, tap"]
```

### Exit code, stdout, and stderr

```yaml
version: "1"
suite:
  name: example
scenarios:
  - name: echo greets the world
    steps:
      - run:
          shell: true            # portable: echo is a shell builtin on Windows
          command: echo "hello atago"
      - assert:
          exit_code: 0
          stdout:
            contains: atago
          stderr:
            empty: true
```

`atago run` takes spec files and directories, and searches directories recursively for `*.atago.yaml`. Scenarios run concurrently:

```shell
$ atago run ./specs
............

PASSED  12 scenarios: 12 passed, 0 failed, 0 errored, 0 skipped (1.4s)
```

When a check fails, atago prints what was expected and what happened:

```text
FAILED: demo / greeting matches its golden  (demo.atago.yaml)

Step:
  assert stdout snapshot

Command:
  mytool greet

Diff (-expected +actual):
  --- snapshot (golden)
  +++ actual
  @@ -1,3 +1,3 @@
   hello
  -WORLD
  +world
   bye

Hint:
  stdout did not match snapshot "snaps/greeting.txt" (update with --update-snapshots if intended)

FAILED  1 scenario: 0 passed, 1 failed, 0 errored, 0 skipped (3ms)
```

### Generated files and snapshots

`file:` and `dir:` check what the command wrote, and `snapshot:` compares output with a golden file you commit:

```yaml
scenarios:
  - name: the generator writes the expected files
    steps:
      - run:
          command: mytool generate --out site
      - assert:
          file:
            path: site/index.html
            contains:
              - "<html"
      - assert:
          stdout:
            snapshot: snapshots/generate.txt   # record/refresh with `atago snapshot update`
```

![snapshot](./doc/img/snapshot.gif)

Before comparing, atago removes ANSI colors and replaces temp paths, UUIDs, timestamps, ports, and CRLF, so a snapshot does not change from run to run. Add `scrub:` rules for values of your own that change. `atago snapshot update` records the snapshots again.

A `fixture:` step writes input files into the scenario's directory first, from `content:` (inline text), `base64:`, `from:` (an existing file), or `symlink:`.

### Interactive prompts and TUIs

A `pty` step runs the command in a real pseudo-terminal (a ConPTY on Windows). It waits for text with `expect` and types with `send`:

```yaml
scenarios:
  - name: the init wizard completes
    steps:
      - pty:
          command: mytool init
          session:
            - expect: "Project name:"
            - send: "demo\n"
            - expect: "created demo/"
      - assert:
          exit_code: 0
```

For a full-screen TUI, `expect_screen:` waits until the rendered screen shows something, and `screen:` checks the last screen after the program exits:

```yaml
      - pty:
          command: mytool dashboard
          session:
            - expect_screen:
                contains: "Ready"
                stable_for: 100ms
            - send: "q"
      - assert:
          screen:
            contains: "Summary"
```

[Getting started](https://nao1215.github.io/atago/getting-started/) lists the named keys and the Windows notes, and [pty](examples/pty.atago.yaml) and [pty_portable](examples/pty_portable.atago.yaml) are runnable examples.

### More checks

Each of these has a runnable example. The [cookbook](doc/cookbook.md) explains the details and the limits on each platform.

| To check | Example |
|---|---|
| How often a match occurs, and file sizes | [count_and_size](examples/count_and_size.atago.yaml) |
| That output is byte for byte the same on every run | [deterministic](examples/deterministic.atago.yaml) |
| A known bug, kept in CI as an expected failure | [expect_fail](examples/expect_fail.atago.yaml) |
| Shared settings, and building the binary under test | [project_manifest](examples/project_manifest.atago.yaml) |
| Generated inputs, the same on every machine | [forall](examples/forall.atago.yaml) |
| JSON Lines output, also across several pages | [json_lines](examples/json_lines.atago.yaml), [json_lines_pages](examples/json_lines_pages.atago.yaml) |
| A PTY step repeated a bounded number of times | [pty_repeat](examples/pty_repeat.atago.yaml) |
| Pictures drawn in the terminal | [terminal_images](examples/terminal_images.atago.yaml), [screen_image_regions](examples/screen_image_regions.atago.yaml) |
| Where text sits on the screen, and how wide it is | [screen_geometry](examples/screen_geometry.atago.yaml) |
| Peak memory (RSS) | [peak_rss](examples/peak_rss.atago.yaml) |
| How long a step or a screen wait took | [step_timing](examples/step_timing.atago.yaml) |
| Time limits taken from HTTP response headers | [duration_variables](examples/duration_variables.atago.yaml) |
| Requests your CLI sent through to a live server | [observing_proxy](examples/observing_proxy.atago.yaml) |

### When your CLI talks to a server

The same YAML can call the servers your CLI depends on (HTTP, gRPC, SSH, a database, a headless browser) and can start a mock server or a background service for the CLI to talk to.

```shell
$ atago init --list-templates
browser   drive a headless Chrome; assert page content (needs Chrome on PATH)
cli       run a command; assert exit code/stdout/stderr (runs as-is)
db        run SQL; assert on rows via bundled SQLite (runs as-is)
grpc      call a unary gRPC method via server reflection (edit target first)
http      call an HTTP API; assert status and JSON body (edit base_url first)
mock      stub an HTTP API offline and assert what the client sent (needs curl on PATH)
services  test against a background server: readiness, retry, teardown (runs as-is)
ssh       run a command on a remote host over SSH (edit host/user first)

Scaffold one with: atago init --template <name>
```

Every feature has a commented, runnable spec under [examples/](examples/), and CI runs them on Linux, macOS, and Windows. The [cookbook](https://nao1215.github.io/atago/cookbook/) has more than 90 recipes, indexed by task.

## Use it in CI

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

[setup-atago](https://github.com/nao1215/setup-atago) installs a released binary, and other CI systems can use the `ghcr.io/nao1215/atago` image. `--report` writes `json`, `junit`, `gha`, or `tap`.

`--retry-failed N` runs a failed scenario again. A scenario that passes only on a retry is reported as flaky, and the run still fails unless you pass `--allow-flaky`. `--repeat N` runs each scenario N times to find flaky ones before CI does:

```shell
atago run --ci --retry-failed 2 ./specs          # retry, report instability loudly, still fail
atago run --ci --retry-failed 2 --allow-flaky ./specs  # ...and keep CI green when that is accepted
atago run --repeat 20 --filter "race prone" ./specs   # flake detection
```

`--filter`, `--tag`, `--skip-tag`, and `--rerun-failed` choose which scenarios run, and `--fail-fast` stops at the first failure. With `--ci`, a selection that matches nothing fails the run, so a typo in a tag cannot skip the whole suite. The [CI page](https://nao1215.github.io/atago/ci/) covers these flags, GitLab, `--artifacts-dir`, and secret masking.

## Review specs without running them

![review](./doc/img/review.gif)

```shell
atago explain spec.atago.yaml            # what a spec does, in words
atago doc --out docs/specs.md ./specs    # Markdown documentation of a suite
atago manifest ./specs                   # a stable JSON summary for tools
atago list ./specs                       # suites, scenarios, and tags
```

Each one validates the specs first and exits 2 on a schema error, so any of them works as a lint step. Spec errors carry a code such as `ATG2201`, explained in the [error reference](https://nao1215.github.io/atago/errors/).

## More

- [schema/atago.schema.json](schema/atago.schema.json) gives YAML editors completion and validation. `atago init` and `atago record` add the header to the specs they write.
- An [Agent Skill](skills/atago/SKILL.md) for Claude Code and Codex is in `skills/atago`.
- `atago completion <bash|zsh|fish|powershell>` prints a completion script.
- The [reference](https://nao1215.github.io/atago/reference/) lists every subcommand, flag, and spec key.

## Exit codes

| Code | Meaning                   |
|------|---------------------------|
| `0`  | all scenarios passed      |
| `1`  | one or more failed        |
| `2`  | spec error (YAML syntax or schema/semantic validation) |
| `3`  | CLI-invocation error (unknown subcommand, bad flag, no matching spec files, or, with `--ci`, a selection that matches no scenario) |
| `4`  | execution error           |
| `5`  | internal error            |
| `6`  | security policy violation |

## The name

atago (愛宕) is named for Mount Atago in Kyoto, whose shrine enshrines a deity of fire prevention. A test runner has the same job: catch the sparks before a project catches fire.

## Testing

| Technique | Bug class caught here |
|---|---|
| [Unit tests](doc/testing.md#unit-tests) | Wrong results from one package |
| [Self-hosted E2E](doc/testing.md#self-hosted-e2e) | Behavior a user of the binary sees |
| [Third-party E2E](doc/testing.md#third-party-e2e) | Spec features that break on real programs |
| [Snapshots](doc/testing.md#snapshots) | Unreviewed changes to rendered output |
| [Differential migrations](doc/testing.md#differential-migrations) | Drift from what Bats and ShellSpec do |
| [Generated properties](doc/testing.md#generated-properties) | Report formats that disagree, miscount, or break on names with markup or control characters |
| [Fuzzing](doc/testing.md#fuzzing) | Panics and broken invariants on malformed specs and output |
| [Mutation testing](doc/testing.md#mutation-testing) | Logic no assertion looks at |
| [Benchmarks](doc/testing.md#benchmarks) | Slowdowns between the base and the head |

## Contributing

Issues and pull requests are welcome; see [CONTRIBUTING.md](./CONTRIBUTING.md). A GitHub Star also motivates development.

## License

atago is licensed under the [MIT License](./LICENSE).

## Contributors ✨

Thanks goes to these wonderful people ([emoji key](https://allcontributors.org/docs/en/emoji-key)):

<!-- ALL-CONTRIBUTORS-LIST:START - Do not remove or modify this section -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->
<table>
  <tbody>
    <tr>
      <td align="center" valign="top" width="14.28%"><a href="https://debimate.jp/"><img src="https://avatars.githubusercontent.com/u/22737008?v=4?s=75" width="75px;" alt="CHIKAMATSU Naohiro"/><br /><sub><b>CHIKAMATSU Naohiro</b></sub></a><br /><a href="https://github.com/nao1215/atago/commits?author=nao1215" title="Code">💻</a> <a href="https://github.com/nao1215/atago/commits?author=nao1215" title="Documentation">📖</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://rafaeldominiquini.ddns.net/"><img src="https://avatars.githubusercontent.com/u/1180808?v=4?s=75" width="75px;" alt="Rafael Baboni Dominiquini"/><br /><sub><b>Rafael Baboni Dominiquini</b></sub></a><br /><a href="#platform-Dominiquini" title="Packaging/porting to new platform">📦</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/team-humaki"><img src="https://avatars.githubusercontent.com/u/327779464?v=4?s=75" width="75px;" alt="team-humaki"/><br /><sub><b>team-humaki</b></sub></a><br /><a href="https://github.com/nao1215/atago/pull/663" title="Code">💻</a></td>
    </tr>
  </tbody>
</table>

<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->
