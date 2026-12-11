---
toc: true
title: Reference
description: atago subcommands, scenario selection flags, snapshot updating and scrub rules, the JSON Schema for editors, the skill for coding agents, shell completion, and the exit code contract.
---

## Subcommands

| Command | Does |
|---------|------|
| `atago run` | run specs and report results |
| `atago record` | run a command once and write a spec from what it observed (`--pty` for interactive sessions) |
| `atago init` | scaffold a spec (`--template` for browser, cli, db, grpc, http, mock, services, ssh; `cli` is the default) |
| `atago snapshot update` | record or refresh golden files |
| `atago explain` | describe what a spec does without running it, or what an `ATG` code means (`atago explain ATG2201`) |
| `atago doc` | generate Markdown from specs, with fixtures and golden files inlined |
| `atago manifest` | emit a stable JSON summary of specs for tooling |
| `atago list` | show scenarios, tags, and artifacts |
| `atago completion` | print a shell completion script |
| `atago version` | print the atago version |
| `atago help` | print usage (`atago <command> --help` for one command's flags) |

`explain`, `doc`, `manifest`, and `list` load and validate the spec first and exit 2 on a schema error, so any of them works as a lint step in CI.

## Selecting scenarios

| Flag | Selects or changes |
|------|--------------------|
| `--filter NAME` | scenarios whose name contains `NAME`; repeatable, and comma-separated for OR (`--filter a,b` equals `--filter a --filter b`) |
| `--tag T` / `--skip-tag T` | scenarios with or without tag `T`, matched exactly; comma-separated and repeatable (`atago list` shows the tags) |
| `--parallel N` | how many scenarios run at once |
| `--fail-fast` | after the first outcome that fails the run, stop scheduling that spec's scenarios and start no new spec (a spec already running in parallel keeps scheduling its own) |
| `--rerun-failed` | only the scenarios the previous run recorded as failed in `.atago/last-failed.json` |
| `--verbose` | trace every command, capture, and assertion verdict, for passing scenarios too |

Under `--ci`, a selection that matches no scenario fails the run (exit 3). Flags may go before, after, or between the paths (`atago run ./specs --report json` and `atago run --report json ./specs` are the same command), and `--` ends flag parsing so a path spelled like a flag can still be named. In `atago record`, everything after `--` is the recorded program's own command line.

## Snapshot testing

`snapshot` matchers compare output against committed golden files after normalizing ANSI colors, temp paths, UUIDs, timestamps, ports, and CRLF. Record or refresh them with:

```shell
atago snapshot update spec.atago.yaml
```

For other volatile values (auto-increment IDs, request identifiers, epoch times), spec-wide `scrub:` rules rewrite each regex match to a placeholder before the compare, after `secrets:` masking:

```yaml
scrub:
  - {pattern: 'id=\d+', placeholder: 'id=<ID>'}
```

See the [scrub example](https://github.com/nao1215/atago/blob/main/examples/scrub.atago.yaml).

## Spec file keys

Every key a spec file accepts, from the committed [JSON Schema](https://github.com/nao1215/atago/blob/main/schema/atago.schema.json) that also drives editor completion. Indentation shows nesting, and a linked type (like [step](#spec-step)) has its own section.

All keys belong to spec format version `1`, the only one so far, so every spec starts with `version: "1"`. Since is the atago release that introduced the key (`unreleased` means merged to main but not yet tagged).

### Relative paths

A relative path resolves against one of two directories, and the key says which. What the spec author commits sits beside the spec; what the command under test reads or writes sits in the scenario's workdir.

| Resolves against | Keys |
| --- | --- |
| The spec file's directory (committed inputs and goldens) | `fixture.from`, `snapshot`, `image.similar_to` (falling back to the workdir), mock route `body_file` |
| The scenario workdir (what the run produced) | `fixture.path`, `file.path`, `file.equals_file`, `dir.path`, `image.path`, `pdf.path`, `run.cwd`, `run.stdin.file`, `http.body_file`, `cdp` `upload.file`, `service.ready.file`, `json_lines.set.file` |

So `fixture.from: testdata/in.csv` copies a committed file into the workdir, while `file.equals_file: in.csv` compares against a file in the workdir, such as one a fixture wrote there. The two keys keep different names because they read from different places. `body_file` is the one key that reads from either: an `http` step sends a workdir file, and a mock route serves a file beside the spec. When a relative path names no file, the error says which directory it resolved against and the path atago tried, and points at a file of that name in the other directory.

### Keys that keep different names

Some keys look alike across blocks and keep different names on purpose. Writing one where the other belongs is refused with a hint that names the right key.

| Keys | Why they differ |
| --- | --- |
| `run.stdin.file`, `cdp` `upload.file`, `service.ready.file` | `file` picks the kind of source or check, next to `base64`, `log`, `store`, or `delay`. It is not `path`. |
| `pty` `repeat.count`/`max_count`; `retry.times`; `send.times` | a repeat counts iterations (`count`, or `max_count` with `until`), as the min/max range keys do; a retry and a key press count repetitions with `times`. |
| `json` `length`; `dir` and `screen.images` `count` | `length` measures a JSON array, object, or string; `count` counts entries, images, or matcher occurrences. |
| runner `base_url` (http), `target` (grpc), `host` (ssh) | each protocol's own word for its address. |
| `rows` | under `assert`, a `query` result as JSON; on a `pty` step, the terminal height. |
| `text` | on a `cdp` action, captures an element's text; on `pdf`, the extracted text; on `store.from.file`, the whole file. |
| `fixture.from`; `json_lines.set.from` | a fixture copies a file beside the spec; a set takes inline values. |

### Range keys

Bounds come in two families, chosen by what is bounded:

- A count of things (`count`, `size`, the width and height of an image, the pages of a PDF, the entries of a directory, recorded images) is bounded with `min_*` and `max_*`. Both are inclusive: `min_count: 2` allows 2.
- A compared value (a `json` or `yaml` number, a `duration`) is bounded with `gt`, `gte`, `lt`, and `lte`, so the author chooses whether the bound itself is allowed.

In either family a lower and an upper bound may be set together to bound a range, for example `{path: $.ms, gte: 10, lt: 500}` or `{min_count: 1, max_count: 3}`. Two lower bounds or two upper bounds are refused. A `json`/`yaml` bound is compared with the digits it is written with, so `gte: 9007199254740993` and `gt: 0.1` mean exactly those numbers rather than the nearest float; it must be finite (`.nan` and `.inf` are refused when the spec loads), and an observed `NaN` is not a number, so it fails every bound.

### Deprecated keys

A key that is renamed keeps its old spelling as a deprecated alias. A deprecated key keeps working, with the same meaning, at least until atago v1.0.0. Using one prints a warning (ATG2109) and never changes a result or an exit code.

The warning is printed when the specs load, before the first scenario runs, once for each place the key is written, as `file:line:col: warning: ATG2109: "old" is deprecated; use "new" instead`, and under `--ci` too it stays a warning. The run closes standard error with one line counting the warnings per code, such as `atago run: warnings: 3 (ATG2109: 2, ATG2110: 1)`, and prints no such line when there are none. A human sees each warning once: under `--report gha` it is only the `::warning` annotation on the line, written when the specs load, and the count is a `::notice` annotation, with nothing on standard error; every other format prints the line on standard error. `tap` keeps no copy in the stream, since TAP consumers often drop comments. The JSON report's `warnings` array and the suite's `system-err` in `junit` carry the warnings as data for tools. `atago explain` and `atago doc` name each deprecated key a spec uses, with its replacement. In the tables below, a deprecated key is marked **Deprecated** and its description names the key to use instead.

| Deprecated key | Use instead | Deprecated in |
| --- | --- | --- |
| `fixture.file` → `path` | `path` | v0.31.0 |

A key can also keep its name and change what it does at v1.0.0. Until then it works as it always did and warns the same way (ATG2109), naming the key that keeps today's meaning:

| Key | Today | From v1.0.0 | To keep today's meaning | Warns since |
| --- | --- | --- | --- | --- |
| `file.equals` → `equals_bytes` | compares the bytes exactly | compares with CRLF read as LF and one trailing newline ignored, as `equals` on `stdout` does | `equals_bytes` | v0.31.0 |
| `file.not_equals` → `not_equals_bytes` | fails only on identical bytes | compares with CRLF read as LF and one trailing newline ignored, so content that differs only in line endings counts as equal and the check fails where it passed before | `not_equals_bytes` | v0.31.0 |

Today, on `stdout`, `stderr`, `body`, and the other streams, `equals`/`not_equals` read CRLF as LF and ignore one trailing newline, and on a `file:` they still compare the bytes exactly until v1.0.0. From v1.0.0, `equals` and `not_equals` mean the same on every target (`stdout`, `stderr`, `body`, `file`, ...), and `equals_bytes` and `not_equals_bytes` are the byte-exact comparisons on every target. `equals_file`, which compares two files, stays byte-exact.

A value can be deprecated too: it keeps working, with the same meaning, at least until atago v1.0.0, and each place it is written warns the same way (ATG2109), naming the form that does the same:

| Value | Does | Write instead | Warns since |
| --- | --- | --- | --- |
| `pty.send: ""` → `{key: ctrl-d}` | sends Ctrl-D (0x04, end of input) | `send: {key: ctrl-d}`, which sends the same byte | v0.33.0 |

A `send` whose `${name}` expands to the empty string is not warned about, and sends Ctrl-D like the literal `""`.

### Matchers that say little

`rows` (a `query` result) and `message` (a `grpc` response) always hold one JSON document on one line, `[]` or `{}` when nothing came back. A few stream matchers have nothing to check there, and writing one prints a warning (ATG2110) the same way a deprecated key does; the assertion still runs as written.

| Matcher on `rows` or `message` | Why it says little | Write instead |
| --- | --- | --- |
| `line` | the document is one line | `json: [{path: ...}]` |
| `empty` | never empty, so `empty: true` cannot pass and `empty: false` always does | `json: [{path: $, length: 0}]` |
| `permutation_of`, `subset_of` | they compare lines, and there is one, so they act as `equals` | `json`, or `equals` |
| `json_lines` | one document, not JSON Lines | `json` |

`value` is not checked: a `cdp` `text` action captures plain text, where every matcher has something to say.

### Store keys that select nothing

A `store` captures one value with its selector: `json`, `matches`, or `trim` on a stream source, and `json` or `text` on `file`. A store source still reads the assertion keys it has always accepted, but they select nothing, and writing one prints a warning (ATG2112) the same way a deprecated key does; the store captures what its selector picks.

| Written under `store.from` | What happens | Write instead |
| --- | --- | --- |
| `contains`, `line`, `count`, `empty`, `equals`, ... next to a selector | ignored: `{matches: x, contains: REQUIRED, line: 2}` captures the first match in the whole stream | an `assert` step before the store; a `matches` pattern that finds the line |
| a comparison in `json` (`{path: $.n, equals: 3}`) | ignored: the store captures the value at `path` | an `assert` with the same `json` check |
| `exists`, `contains`, `size`, ... on `file` | ignored | an `assert` with `file:` |
| `text: false` on `file` | captures the whole file, as `text: true` does | `text: true`, or a `json` path |

{{< spec-reference >}}

## Directory manifest

An `atago.project.yaml` holds settings for a whole directory of specs:

```yaml
env:
  MYTOOL_REGISTRY: "http://127.0.0.1:8080"
defaults:
  run:
    sandbox_home: true
fixtures_dir: testdata
```

It can also declare the binary under test:

```yaml
subject:
  name: mytool
  artifact: bin/mytool
  build:
    command: "go build -o ${artifact} ."
    cwd: ".."
profiles:
  cover:
    build:
      command: "go build -cover -covermode=atomic -coverpkg=./... -o ${artifact} ."
      cwd: ".."
    env:
      GOCOVERDIR: "${env:GOCOVERDIR}"
```

`atago run` builds it once per invocation, before any scenario, and prepends the artifact's directory to `PATH`. `--profile NAME` swaps in that profile's whole `build` block, `cwd` included, and layers its `env`. A failing build, or one that exits 0 without writing `${artifact}`, is a run-level error and no scenario executes.

atago uses the nearest manifest walking up from a spec, so `atago run ./e2e` and `atago run ./e2e/one.atago.yaml` resolve the same configuration. Precedence is host < project < suite < scenario < step for `env`, and a spec file's own `defaults:` beat the manifest's. `fixtures_dir` resolves against the manifest's directory and must exist at load time. `atago explain` prints the manifest that applied and the resolved fixtures directory. Its own schema is [atago.project.schema.json](https://github.com/nao1215/atago/blob/main/schema/atago.project.schema.json).

| Variable | Is |
|----------|----|
| `${workdir}` | this scenario's isolated temp directory, the only one it owns |
| `${suitedir}` | the suite's scratch directory, shared by `suite.setup` and every scenario |
| `${specdir}` | the directory holding the spec file (read-only input) |
| `${fixtures}` | the manifest's `fixtures_dir` (read-only input); unset when no manifest declares one |
| `${scenario}` | the running scenario's name as reports print it, including a matrix or forall row |

The four directories are absolute, because a scenario does not run where its spec lives. `${scenario}` gives each scenario its own label without repeating its name, for example `suite: {env: {COVERAGE_NAME: "e2e/${scenario}"}}`. A name can hold quotes and spaces, so pass it through `env:` or `stdin:` rather than a command line. A matrix key, forall variable, or `store` named `scenario` takes precedence over it.

## Editor support (JSON Schema)

With the YAML language server, [schema/atago.schema.json](https://github.com/nao1215/atago/blob/main/schema/atago.schema.json) gives completion and validation for step types, every matcher, and the `${workdir}` / `${env:NAME}` / `${name}` / `$${...}` expansion rules. `atago init` and `atago record` write this header as the first line of every spec they generate. For an existing spec, add it with the absolute URL, which resolves in any project:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/nao1215/atago/main/schema/atago.schema.json
version: "1"
```

The report and manifest outputs have schemas too: [report.schema.json](https://github.com/nao1215/atago/blob/main/schema/report.schema.json) and [manifest.schema.json](https://github.com/nao1215/atago/blob/main/schema/manifest.schema.json).

## Coding agents

[skills/atago](https://github.com/nao1215/atago/tree/main/skills/atago) is an Agent Skill: a `SKILL.md` with short references for a minimal spec, the common matchers, and reading a failure. Its rule is the loop: write a spec, run `atago run`, fix until it passes. Its specs and commands run in CI.

- Claude Code: copy `skills/atago` to `~/.claude/skills/atago`.
- Codex: copy `skills/atago` to `~/.codex/skills/atago`.

## Platform support

atago runs on Linux, macOS, and Windows. CI runs the unit suite on every OS, the self-hosted E2E suite on Linux and macOS, and on Windows both under the native `cmd.exe` and under a POSIX shell. The differences are listed below.

`skip:` and `only:` gate on the host as Go names it: `linux`, `darwin`, `windows`, `freebsd`, `openbsd`, and `netbsd`. The BSDs are separate values because, for example, FreeBSD `ps` and OpenBSD `ps` print different things. `bsd` is not a value, and neither is `dragonfly`, where atago does not build. atago ships no binary for the three BSDs; `go install` builds one.

| Behavior | Linux / macOS | Windows |
|----------|---------------|---------|
| `shell: true` | `/bin/sh -c`, resolved absolutely so the program under test cannot supply it | `%SystemRoot%\System32\cmd.exe /S /C`, resolved the same way. `ATAGO_SHELL` overrides on both |
| `signal:` steps | delivers `TERM`, `INT`, `HUP`, `USR1`, `USR2`, `KILL` to the service's process group | not supported, since Windows has no POSIX signals. Gate with `skip: {os: windows}` |
| cancel / timeout teardown | kills the whole process group | kills the whole process tree (`taskkill /T`) |
| what a command leaves running | a service, run step, `pty:` session, or `exec:` helper runs as the leader of its own process group. A process it leaves in the group (a launcher's server, a `&` helper) is stopped when the scenario ends: `SIGTERM`, then `SIGKILL` after 2s, reported as a teardown failure. A `signal:` wait lasts until every member has exited. A process that leaves the group (`setsid`, a daemon that double-forks into its own session) is outside what atago can follow | a service's leftovers are ended through its job object. A run step's or `exec:` helper's tree is killed on timeout or cancel only |
| `pty:` steps and `atago record --pty` | a real pty | a ConPTY, which needs Windows 10 version 1809 or later. `record --pty` cannot auto-detect a password prompt there, because a ConPTY exposes no echo state, so convert a secret send to `${env:...}` by hand |
| `pty: {graphics: kitty}` | the same pty | a ConPTY hosted by the Windows Terminal console host (OpenConsole, from Microsoft's MIT-licensed ConPTY package) instead of the one built into Windows, which drops the kitty graphics protocol on its way through. atago embeds it for amd64 and arm64 and writes it to `%LOCALAPPDATA%\atago` on first use; a build for any other architecture reports the step as unsupported on the platform |
| `file: {executable: ...}` | the mode bits | the file extension against `PATHEXT`, which is what Windows uses to decide what it runs by name. There is no execute bit to read |
| `fixture: {mode: ...}` | sets the permission bits | no effect, since Windows has no POSIX permissions |
| `fixture: {symlink: ...}` | always available | needs Developer Mode or an elevated process |
| `changes:` | compares content, symlink target, kind, and permission bits | compares content, symlink target, and kind. Permissions are left out: Go synthesizes a mode from the read-only attribute, so including it would make one spec report a different delta per OS |
| `sandbox_home: true` (run, pty, service) | redirects `HOME` and the XDG base directories, points `XDG_RUNTIME_DIR` at its own `${workdir}/.atago-runtime` (mode 0700), and does not pass on the inherited `DBUS_SESSION_BUS_ADDRESS`. An `env` the spec writes (step, scenario, suite, or `defaults`) can still set it, and the loader warns (ATG2111) at that key unless the value mentions `${workdir}`. A D-Bus client can still find the bus through the X11 display (with `DISPLAY` kept) or, on macOS, through launchd. `DISPLAY` and `WAYLAND_DISPLAY` are kept; setting them to `""` in `env` gives them empty values | redirects `USERPROFILE`, `APPDATA`, `LOCALAPPDATA`, `HOMEDRIVE`, `HOMEPATH` |
| `clear_env: true` | starts from an empty environment plus `pass_env` | the same, plus `SystemRoot`, `SystemDrive`, `TEMP`, `TMP`, and `PATHEXT`, without which a process cannot start at all |

### How a command is split into argv

Without `shell: true`, atago splits `run.command` itself. On every OS, both quote kinds group an argument and are stripped, and `\"` inside a double-quoted group is a literal quote. Other backslashes differ. On Windows they stay literal, because they are path separators, so `"C:\dir\x"`, `"\\server\share"` and `"a\\b"` arrive unchanged. On Linux and macOS the string goes through [go-shellwords](https://github.com/mattn/go-shellwords), whose escapes are C-style, so `\t` becomes a tab and `C:\dir\x` loses its backslashes. Write an argument with quotes or backslashes in single quotes, where nothing is an escape.

On Windows, a double-quoted path ending in a backslash (`"C:\dir\"`) turns its closing quote into a literal one, so the argument never closes and atago reports `ATG4001`. Write that path in single quotes.

### Choosing the shell

`shell: true` runs the platform's own interpreter, so a command written for `/bin/sh` does not run under `cmd.exe`. Either keep the command portable (`echo` and `exit` are builtins of both, and `run.env:`, `run.stdin:`, `run.stdout_to:` replace variable prefixes and redirects), or point atago at the shell you want:

```shell
ATAGO_SHELL='C:\Program Files\Git\bin\bash.exe' atago run ./e2e
```

`ATAGO_SHELL` takes an absolute path, or a name found on `PATH`, on either platform. atago picks the calling convention from the name: `/S /C` for `cmd.exe`, `-c` for anything else, which covers the bash that ships with Git for Windows and MSYS2 as well as PowerShell. With a POSIX shell on Windows, `${workdir}`, `${specdir}`, and `${atago}` expand to backslash paths that the shell reads as escapes, so interpolate them into argv-form commands (`shell: false`) instead of shell commands.

## Shell completion

`atago completion <bash|zsh|fish|powershell>` prints a completion script for your shell.

## Exit codes

| Code | Meaning                   |
|------|---------------------------|
| `0`  | no unexpected failures: every scenario passed, was skipped, or was an XFAIL (an `expect_fail:` scenario that failed as declared) |
| `1`  | one or more failed (including an XPASS: an `expect_fail:` scenario that passed, unless `--allow-xpass`) |
| `2`  | spec error (YAML syntax or schema/semantic validation) |
| `3`  | CLI-invocation error (unknown subcommand, bad flag, no matching spec files, or, with `--ci`, a selection that matches no scenario) |
| `4`  | execution error           |
| `5`  | internal error            |
| `6`  | security policy violation |

`Ctrl-C`/`SIGTERM` stops the run cleanly: in-flight processes, services, and sessions are torn down, partial results are reported, and the run exits `4`.

Errors also carry a diagnostic code such as `ATG2201`, whose first digit is the exit code, so `ATG2xxx` always exits 2. Codes stay the same when a message is reworded. [Error codes](/errors/) lists what each one means, what to change, and which families carry codes today. Assertion failures (exit 1) carry no code. `atago explain ATG2201` prints the same entry in the terminal, and the JSON report has a `code` field on each failure for grouping by cause.
