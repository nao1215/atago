## Contributing to atago
Thank you for building atago with us.
Every report, patch, test, and review helps turn an early repository into a
reliable project. Let's keep the code, docs, and release process clear and
predictable together.

## Contributing as a Developer
### 1. Start with clear communication
- Bug report: Use the issue template and include reproducible steps, expected behavior, and actual behavior.
- New feature: Open an issue first so we can agree on direction before implementation.
- Bug fix or improvement: Open a PR with a clear problem statement and solution summary.

### 2. Keep the quality bar high
- Add or update unit tests when you add features or fix bugs.
- Avoid regressions on supported OSes (Linux, macOS, Windows).
- Keep CLI behavior, file handling, and error messages clear and consistent.

### 3. Run checks before opening a PR
```shell
make build
make test
make lint
make e2e
```

`make vet` runs `go vet` and `make fmt` formats the Go sources. `make test` also
generates `cover.out` and `cover.html` locally (unit tests only).

`make lint` runs golangci-lint once per target OS (`GOOS=linux`, `darwin`, `windows`, `freebsd`, `openbsd`, `netbsd`), and CI enforces the same six legs. A linter only ever analyzes the files that build for the GOOS it runs under, so a Linux-only pass never opens the Windows halves of the pty, service, and command runners at all.

`make coverage` reports the fuller picture: it combines unit-test coverage with
the self-hosted E2E coverage. The E2E half runs a `go build -cover` atago binary
and collects its runtime coverage via `GOCOVERDIR`, then merges both into the
same `cover.out` (`go tool cover -func` prints the total; `cover.html` is the
HTML report). Scratch data lives under `.coverage/` (gitignored). This is the
heavier target used by the Coverage CI job; `make test` / `make e2e` stay fast.

`make e2e` builds the binary and runs atago against its own self-hosted specs in
`test/e2e/atago/` plus the git suite in `test/e2e/thirdparty/git/`. atago is also
dogfooded against real CLIs with `make dogfood` and the per-tool
`make dogfood-<tool>` targets; bugs found while dogfooding become regression
tests. The README demos are recorded with
[charmbracelet/vhs](https://github.com/charmbracelet/vhs) from `doc/vhs/*.tape`
(regenerate with `make demo`).

When you change a spec under `test/e2e/`, regenerate the committed behavior
docs with `make docs` (guarded by `TestDocs_E2EDocsInSync`) and the site with
`make site`. The specs under `examples/` are linked from the README and tested
by `examples_test.go`: a new example must be registered there as hermetic
(executed in CI) or validate-only.

### 4. Install developer tools
```shell
make tools
```

### 5. Update documentation when behavior changes
- Keep `README.md` accurate for user-facing behavior.
- Update `CHANGELOG.md` under `## [Unreleased]` for changes worth calling out in releases.
- If the release process changes, update [doc/RELEASE.md](./doc/RELEASE.md).

## Releasing
Maintainers cut releases by pushing a `v*` tag. The workflow and follow-up
checks are documented in [doc/RELEASE.md](./doc/RELEASE.md).

## Need help?
See [SUPPORT.md](./.github/SUPPORT.md) for where to ask questions and report
problems.

## Contributing Outside of Coding
You can still help a lot even if you are not writing code:

- Give atago a GitHub Star
- Open issues with clear reproduction steps
- Review pull requests
- Sponsor the project

## AI assistants

You may use an LLM to write a contribution. Do not add a `Co-authored-by:` trailer or a "Generated with" line for an AI tool. A pull request that has one is closed, because it shows this file was not read.
