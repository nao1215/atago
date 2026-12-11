---
toc: true
title: Comparison
description: How atago compares with Bats-core v1.14.0, ShellSpec 0.28.1, commander v2.5.0, goss v0.4.10, runn v1.9.4, venom v1.3.0, and Microsoft TUI Test 0.0.4, feature by feature, with versions stated and claims sourced from official documentation.
---

## Which tool fits

| You are testing | Use |
|---|---|
| A CLI product: exit codes, output, generated files, snapshots, prompts and TUIs | atago |
| An HTTP or gRPC API server, with OpenAPI awareness and Go test helpers | [runn](https://github.com/k1LoW/runn) |
| A platform: one test reaches across HTTP, gRPC, Kafka, AMQP, SQL, Redis, and more | [venom](https://github.com/ovh/venom) |
| The state of a host: packages, services, ports, users, mounts (Linux first) | [goss](https://github.com/goss-org/goss) |
| Bash code your tests source and call, in process | [Bats](https://github.com/bats-core/bats-core) |
| Shell scripts as the product, with function mocks and kcov coverage | [ShellSpec](https://github.com/shellspec/shellspec) |
| A CLI from YAML, when you need XML assertions or docker nodes | [commander](https://github.com/commander-cli/commander) |
| A TUI from TypeScript, when you want to replay a failing session | [TUI Test](https://github.com/microsoft/tui-test) |

In atago the CLI is the product; HTTP, database, SSH, gRPC, browser, and mock servers are only peers the CLI talks to. atago is also the youngest tool here and still before 1.0: the spec format is versioned and every feature has a runnable example in CI, but the others have years more production use.

## At a glance

The tools that, like atago, run a command and check what happened:

| | atago | Bats | ShellSpec | commander |
|---|---|---|---|---|
| Tests are written in | YAML | Bash | shell DSL | YAML |
| Ships as | single binary | shell scripts | shell scripts | single binary |
| Windows | native | via Bash ports | Git Bash, msys2, cygwin | native |
| Drive a terminal and check the screen | yes | no | no | no |
| Snapshots with an update command | yes | no | no | no |
| Files the command created | yes | via bats-file | yes | no |
| JSON output | yes | via `jq` | via `jq` | yes |
| Mock HTTP servers | yes | no | no | no |
| Mock shell functions and commands | no | community patterns | yes | no |
| Parallel runs | yes | needs GNU parallel or rush | yes | no |
| Coverage of shell scripts | no | no | yes (kcov) | no |
| Record a first test from a real run | yes | no | no | yes |

"no" means the compared release's official documentation shows no such feature. If something is wrong, please [open an issue](https://github.com/nao1215/atago/issues).

## Every feature, side by side

Columns are atago v0.23.0, Bats-core v1.14.0, ShellSpec 0.28.1, and commander v2.5.0. Open a group to see its rows.

{{< details summary="Writing and running tests" >}}

| | atago | Bats | ShellSpec | commander |
|---|---|---|---|---|
| Tests are written in | YAML | Bash | shell DSL (POSIX) | YAML |
| Ships as | single binary | shell scripts (needs Bash) | shell scripts (needs a POSIX shell) | single binary |
| System under test | any executable | anything Bash can drive | shell scripts, functions, and commands | any executable |
| Windows | native, incl. ConPTY terminals | via Bash ports (e.g. Git Bash) | Git Bash, msys2, cygwin | native |
| CI setup on GitHub Actions | [setup-atago](https://github.com/nao1215/setup-atago): prebuilt binary, checksum-verified, Linux/macOS/Windows | [bats-action](https://github.com/bats-core/bats-action): installs Bats and its libraries | no (install script) | no (binary download) |
| Editor completion for the test format | JSON Schema | no | no | no |
| Record a first test from a real run | `atago record`, incl. `--pty` | no | no | `commander add` |
| Generate docs from tests | `atago doc` / `explain` / `list` | no | no | no |

{{< /details >}}

{{< details summary="Assertions" >}}

| | atago | Bats | ShellSpec | commander |
|---|---|---|---|---|
| Exit code | exact, `not:`, `in:` | `run -N`, `run !`, `$status` | `The status should ...` | `exit-code` |
| stdout / stderr as separate streams | always captured separately | `run --separate-stderr` | `The output` / `The error` | `stdout` / `stderr` |
| contains / exact / regex | built in | Bash conditionals (richer via [bats-assert](https://github.com/bats-core/bats-assert)) | `include` / `equal` / `match pattern` | `contains` / `exactly` / `lines` / `line-count` / `not-contains` |
| Output whose line order is not guaranteed | `permutation_of:` / `subset_of:` line relations | via `sort` in the test body | via `sort` in the test body | no |
| JSON output | JSONPath matchers built in | via `jq` | via `jq` | GJSON paths built in |
| YAML output | built in | no | no | no |
| XML output | no | no | no | XPath built in |
| Files the command created | `file:` / `dir:` incl. recursive trees and the executable bit; `changes:` for permission changes | via [bats-file](https://github.com/bats-core/bats-file) | file/path matchers built in | no (`file` compares output against a file) |
| Exact set of files a run touched | `changes:` workdir diff | no | no | no |
| Image / PDF content | format, dimensions, similarity / pages, text | no | no | no |
| Wall-clock duration bounds | `duration:` | no (`--timing` reports only) | no | `timeout` limit only |

{{< /details >}}

{{< details summary="Interactive terminals and snapshots" >}}

| | atago | Bats | ShellSpec | commander |
|---|---|---|---|---|
| PTY sessions (expect/send, named keys) | built in, Windows ConPTY too | no | no | no |
| Asserts on the rendered screen (TUIs) | `screen:` / `expect_screen:` | no | no | no |
| Snapshot testing with normalization and an update command | `snapshot:` + `atago snapshot update` | no (hand-written `diff`) | no (hand-written compare) | no |

{{< /details >}}

{{< details summary="Environment and test doubles" >}}

| | atago | Bats | ShellSpec | commander |
|---|---|---|---|---|
| Isolated temp workdir per test | automatic, always | opt-in (`$BATS_TEST_TMPDIR`) | opt-in (`$SHELLSPEC_TMPBASE`) | `dir:` config |
| Env isolation | `clear_env` / `pass_env` / `sandbox_home` | manual | manual | `inherit-env` toggle |
| Mock HTTP servers with request asserts | built in | no | no | no |
| Mock/stub shell functions and commands | no | community patterns (e.g. PATH shims) | built in | no |
| Background services with readiness probes | built in | no | no | no |
| Steps on other systems | db / ssh / grpc / browser | no | no | ssh and docker nodes |

{{< /details >}}

{{< details summary="Suite mechanics" >}}

| | atago | Bats | ShellSpec | commander |
|---|---|---|---|---|
| Parameterized tests | `matrix:` | no (per-case, or `bats_test_function`) | `Parameters` | no |
| Generated inputs (property-based) | `forall:` seeded generators with pinned `examples:`, one instance per row | no | no | no |
| Retry / polling | `retry:` re-runs the command until an assert passes | `$BATS_TEST_RETRIES` re-runs the whole test | no | `retries` + `interval` |
| Tags and filtering | `tags:`, `--tag` / `--skip-tag` / `--filter` | `# bats test_tags=`, `--filter-tags` (v1.8+) | `--tag`, focus (`fIt`), patterns | test-name filter |
| Parallel execution | `--parallel`, built in | `--jobs` (needs GNU parallel or rush) | built in | no |
| A known bug tracked in CI | `expect_fail:` (XFAIL, red on XPASS) | no | `Pending` | no |
| Flake detection | `--repeat`, `--retry-failed` reports flaky | no | no | no |
| Coverage of shell scripts | no | no | kcov integration built in | no |
| Report formats | console / JSON / JUnit / GHA / TAP | pretty / TAP / TAP13 / JUnit | documentation / TAP / JUnit / custom | no |

{{< /details >}}

## TUI applications: atago and TUI Test

[TUI Test](https://github.com/microsoft/tui-test) from Microsoft is the closest tool to atago at driving a real terminal. Its tests are TypeScript that sits beside the rest of a Node project, and it can replay a failing session from a trace, which atago cannot. The comparison is with 0.0.4, the latest stable release; the [0.1.0 betas](https://github.com/microsoft/tui-test/releases) are a Rust rewrite with a different design.

{{< details summary="TUI Test 0.0.4 and atago v0.23.0, row by row" >}}

| | atago v0.23.0 | TUI Test 0.0.4 |
|---|---|---|
| Tests are written in | YAML | TypeScript / JavaScript |
| Ships as | single binary | npm package (Node 16.6+, or Bun on macOS/Linux) |
| Terminal emulation | [charmbracelet/x/vt](https://github.com/charmbracelet/x), in-process | [xterm.js](https://xtermjs.org/) |
| Isolation | fresh workdir and PTY per scenario | fresh terminal context (terminal + PTY) per test |
| Named keys, typing, submit | `send:` with a named-key vocabulary | `keyPress` and per-key helpers, `submit`, `write` |
| Mouse | clicks, drags, wheel, as SGR 1006 reports | `mouseDown` / `mousePress` / `mouseTo` / `mouseUp` |
| Resize mid-session | `resize:` | `resize()` |
| Assert on visible text | `expect_screen:` / `screen:` | `getByText(...)` with `toBeVisible` |
| Assert on colors and styling | `attrs:`: fg, bg, bold, italic, underline, reverse, blink | `toHaveFgColor` / `toHaveBgColor` |
| Screen snapshots | `snapshot:` with normalization and `atago snapshot update` | `toMatchSnapshot` |
| Retry / flake handling | `expect:` / `expect_screen:` wait until the output or screen matches; `--repeat`, `--retry-failed`, flake reported | `retries`, auto-wait before assertions |
| Parallel execution | `--parallel` | `workers` |
| What a failure leaves behind | `--artifacts-dir` writes the actual and expected payloads | traces record everything the terminal received, replayed with `show-trace` |
| Replaying the session itself | no | traces, via `show-trace` |
| Authoring a first test from a real session | `atago record --pty` writes the spec | no |
| Windows | native, ConPTY | supported (Bun on macOS/Linux only) |
| Shells driven | any executable, shell or not | cmd, Windows PowerShell, PowerShell, bash, git-bash, fish, zsh, xonsh |

{{< /details >}}

## Other tools you might be weighing

| Tool | What it is | atago differs in |
|---|---|---|
| [aruba](https://github.com/cucumber/aruba) v2.4.1 | CLI testing for Cucumber, RSpec, and Minitest, in Ruby | YAML that runs without code; aruba suits a team that already writes Ruby tests |
| expect | the classic Tcl tool for scripting interactive programs, and the ancestor of every expect/send API | a spec runner adds assertions, isolation, and reports |
| [cram](https://github.com/aiiie/cram), [prysk](https://github.com/prysk/prysk) 0.20.0 | snapshot tests of command lines in `.t` files | snapshots kept apart from structured checks, with volatile output normalized |
| [testscript](https://github.com/rogpeppe/go-internal) v1.15.0 | txtar scripts inside `go test`, from `cmd/go`'s own tests | runs any binary from outside, in any language |
| [shUnit2](https://github.com/kward/shunit2) v2.1.8 | xUnit for shell scripts | the [migration guide](/migrate/) applies as for Bats and ShellSpec |
| [trycmd](https://github.com/assert-rs/trycmd) v0.15.2 | CLI snapshot tests from Markdown inside `cargo test` | runs any binary from outside, in any language |
| Jest, Vitest, pytest, Cucumber | general test frameworks, driving a CLI through a subprocess helper you maintain | no helper to write; Jest's snapshots are prior art for atago's |

atago tests the `bats` CLI itself from the outside, too: its TAP output, selection flags, formatters, and setup and teardown are pinned at [/real-world/bats/](/real-world/bats/). The [migration guide](/migrate/) maps Bats and ShellSpec constructs to atago, and CI runs both the originals and the migrations.

## Versions compared and sources

The other projects were checked against their official documentation and release pages on 2026-08-14 (TUI Test on 2026-09-12), and atago at its v0.23.0 release.

| Tool | Release compared | Released |
|------|------------------|----------|
| [atago](https://github.com/nao1215/atago) | v0.23.0 | 2026-09-21 |
| [Bats-core](https://github.com/bats-core/bats-core) | v1.14.0 | 2026-07-21 |
| [ShellSpec](https://github.com/shellspec/shellspec) | 0.28.1 | 2021-01-11 |
| [commander](https://github.com/commander-cli/commander) | v2.5.0 | 2023-03-28 |
| [goss](https://github.com/goss-org/goss) | v0.4.10 | 2026-07-26 |
| [runn](https://github.com/k1LoW/runn) | v1.9.4 | 2026-06-30 |
| [venom](https://github.com/ovh/venom) | v1.3.0 | 2026-01-06 |
| [TUI Test](https://github.com/microsoft/tui-test) | 0.0.4 | 2026-04-04 |

- Bats-core: [writing tests](https://bats-core.readthedocs.io/en/stable/writing-tests.html), [usage](https://bats-core.readthedocs.io/en/stable/usage.html), [releases](https://github.com/bats-core/bats-core/releases)
- ShellSpec: [shellspec.info](https://shellspec.info/), [README](https://github.com/shellspec/shellspec), [releases](https://github.com/shellspec/shellspec/releases)
- commander: [README](https://github.com/commander-cli/commander), [releases](https://github.com/commander-cli/commander/releases)
- goss: [README](https://github.com/goss-org/goss), [releases](https://github.com/goss-org/goss/releases)
- runn: [README](https://github.com/k1LoW/runn), [releases](https://github.com/k1LoW/runn/releases)
- venom: [README](https://github.com/ovh/venom), [releases](https://github.com/ovh/venom/releases)
- TUI Test: [README at 0.0.4](https://github.com/microsoft/tui-test/blob/0.0.4/README.md), [beta README](https://github.com/microsoft/tui-test/blob/main/README.md), [releases](https://github.com/microsoft/tui-test/releases)
- atago: the [reference](/reference/) and the [runnable examples](/cookbook/#every-feature-has-a-runnable-spec) behind every claim
