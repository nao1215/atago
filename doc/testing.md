# Testing

atago is tested at three levels: Go unit tests for each internal package, atago specs that run the built binary against itself and against real third-party programs, and techniques that generate or alter inputs to find cases nobody wrote down. This page says what each technique checks, where it lives, and how CI runs it.

Run the everyday checks from the repository root:

```sh
make test   # unit tests, including the generated properties
make lint   # golangci-lint for every target OS
make e2e    # the self-hosted specs and the git suite
```

## Unit tests

Every package under `internal/` has table-driven tests next to its code. `make test` runs them with coverage, and `make coverage` adds the runtime coverage of the self-hosted E2E run. The Coverage badge in the README is that merged number.

## Self-hosted E2E

[`test/e2e/atago/`](../test/e2e/atago/) holds atago specs that drive the freshly built binary: exit codes, every report format, snapshots, pty sessions, services, the loader's error codes. A behavior a user can observe is pinned here as well as in a unit test. `make e2e` runs them, and the E2E workflows run them on Linux, macOS and Windows.

## Third-party E2E

[`test/e2e/thirdparty/`](../test/e2e/thirdparty/) runs atago against real programs (git, bats, ShellSpec, rsync, lazygit, and others), and `make dogfood` against nao1215's own CLIs. These catch the gaps a spec language only shows when it meets a program it did not write. The ThirdParty and Dogfood workflows run them daily.

## Snapshots

atago's own `snapshot:` assertion is used by the self-hosted specs (for example [`snapshot_normalization.atago.yaml`](../test/e2e/atago/snapshot_normalization.atago.yaml)), so a change to rendered output shows up as a snapshot diff that has to be accepted with `--update-snapshots`. The snapshot store itself has unit and fuzz tests in [`internal/snapshot/`](../internal/snapshot/).

## Differential migrations

[`test/e2e/migration/`](../test/e2e/migration/) keeps the original Bats and ShellSpec suites next to the atago specs the migration guide turns them into. The Migration workflow runs both sides against the same programs, so the guide and atago's behavior cannot drift from what the original tools do.

## Generated properties

[`internal/report/property_test.go`](../internal/report/property_test.go) uses [rapid](https://github.com/flyingmutant/rapid) to generate whole runs: one to three suites, any mix of the seven scenario statuses, and names assembled from the characters each format has to escape (XML metacharacters, TAP's `#` and backslash, newlines, control bytes, wide runes). For every run it checks that

- the JSON report lists each scenario in order with its exact name and status, and `failures[]` holds exactly the failed, errored and xpass scenarios and the failing checks a flaky `--repeat` fold kept,
- the JUnit counters match the run and add up across suites, and an XML-legal name comes back unchanged,
- the TAP plan and points match the run one to one, no raw control byte reaches the stream, and a TAP 14 harness reads back the right directive and the original description,
- the GHA notice and the console summary carry the same tally.

The properties run in `make test` with rapid's default 100 cases. A failure prints the seed and a shrunk counterexample; rerun it with `go test ./internal/report -run <Name> -rapid.seed=<seed>`, or search longer with `-rapid.checks=10000`.

## Fuzzing

Go fuzz targets cover the inputs atago parses: spec YAML and the loader, `${...}` expansion, globs and JSON checks, the snapshot store, recorded sessions, terminal rendering and kitty graphics (`go test -list '^Fuzz' ./...` lists them). The Fuzz workflow runs each target nightly. A crasher is kept under the package's `testdata/fuzz/` as a regression input.

## Mutation testing

[gomagi](https://github.com/nao1215/gomagi) rewrites one expression at a time (a comparison, an arithmetic operator, an increment) and checks that some test fails. It holds every mutant of a package in one test binary and runs only the tests whose coverage reaches each mutant. A mutant that no test notices "lived" and marks logic no assertion looks at; some of them are equivalent (the rewrite changes nothing observable), so the score is not expected to reach 100%.

The [Mutation workflow](../.github/workflows/mutation.yml) mutates every line a pull request changes, and mutates the whole module every week in four shards. Neither run is a gate yet; the numbers below are the baseline a later gate must not fall under.

Reproduce the whole module locally with `gomagi run ./...`, one package with `gomagi run ./internal/<pkg>`, and a change with `gomagi run --diff origin/main ./...` (install it with `go install github.com/nao1215/gomagi/cmd/gomagi@latest`).

First full measurement with gomagi v0.1.0, 2026-12-01, on main at 7b07674 (4 workers on a 32-CPU machine, about 24 minutes). Score is killed / (killed + lived); not covered mutants sit on lines no test executes.

| Killed | Lived | Not covered | Timed out | Score |
|---:|---:|---:|---:|---:|
| 5862 | 1620 | 566 | 156 | 78.3% |

## Benchmarks

[`bench/himorime.yaml`](../bench/himorime.yaml) measures the binary with [himorime](https://github.com/nao1215/himorime). On a pull request the Benchmark workflow measures the base and the head in the same job and fails on a significant slowdown.
