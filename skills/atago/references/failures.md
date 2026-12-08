# Reading a failure

## A failed assertion (exit 1)

<!-- verify: spec shout.atago.yaml -->
```yaml
version: "1"
suite:
  name: shout
scenarios:
  - name: greets in capitals
    steps:
      - run:
          shell: true
          command: echo hello
      - assert:
          stdout:
            equals: HELLO
```

<!-- verify: run exit=1 -->
```shell
atago run shout.atago.yaml
```

<!-- verify: output -->
```text
F

FAILED: shout / greets in capitals  (shout.atago.yaml)

Step:
  assert stdout equals exact text

Command:
  echo hello

Expected:
  HELLO

Actual:
  hello

Hint:
  stdout did not equal the expected text

FAILED  1 scenario: 0 passed, 1 failed, 0 errored, 0 skipped (3ms)
```

A `run` step whose exit code no assert states has to exit 0. When it does not, the failure is on that step: `Step: run exits 0`, `Actual: exit code 3`, with the tail of its stderr. If the non-zero exit is the expected outcome, add `exit_code: 3` (or `{not: 0}`) to the assert after the step; otherwise fix the command. A step its timeout kills fails as `Step: run completes before its timeout` unless the assert after it says `timed_out: true`.

Read it top down: the suite and scenario, the step that failed, the command it ran, then expected against actual. When a failed scenario has more failing checks than one, the last line counts them: `FAILED  10 scenarios (14 failed checks): ...`. Output of several lines is shown as a unified diff (`-expected +actual`). Decide which side is wrong. If the program is wrong, fix the program. If the expectation is wrong, fix the spec. Do not loosen the matcher until it passes.

To see every command, its output, and each assertion verdict, run `atago run --verbose shout.atago.yaml`.

Two more sections can follow a failure:

- `Earlier step:` an earlier `pty` step exited non-zero and no `exit_code` assertion checks it. The block names the step and its exit code and shows the last 10 lines (at most 2 KB) of its stderr. That step is usually the cause; fix it first, or add `exit_code:` to it if the non-zero exit is expected.
- `no match in:` under `Actual:` a `json`/`yaml` path selected nothing; the first 500 bytes of the document follow, so compare the path with the keys that are really there.

On a log (stderr is not a terminal) a run that writes nothing for 30 seconds prints `atago: 37/120 scenarios done, running: <name>, 1m30s elapsed` on stderr. It is progress, not a failure.

## A spec error (exit 2)

<!-- verify: spec typo.atago.yaml invalid -->
```yaml
version: "1"
suite:
  name: typo
scenarios:
  - name: a misspelled key
    steps:
      - run:
          command: sort
          sell: true
```

<!-- verify: run exit=2 -->
```shell
atago run typo.atago.yaml
```

<!-- verify: output -->
```text
typo.atago.yaml: ATG2005: [9:11] unknown field "sell"
   6 |     steps:
   7 |       - run:
   8 |           command: sort
>  9 |           sell: true
                 ^
hint: did you mean "shell"?
```

The line is `file: code: [line:column] message`. The code explains itself:

<!-- verify: run -->
```shell
atago explain ATG2005
```

<!-- verify: output -->
```text
ATG2005  the spec sets a key the schema does not define
```

`atago explain` also takes a spec path and describes what the spec does without running it. `atago list`, `atago doc`, and `atago manifest` load and validate the spec first, so each of them exits 2 on a spec error too.

## Codes

- The first digit of `ATGxxxx` is the exit code: `ATG2xxx` is a spec error, `ATG3xxx` a command-line error, `ATG4xxx` an execution error.
- Common ones: `ATG2003` YAML syntax (quote a value that contains `: `), `ATG2005` unknown key, `ATG2102` a step with more than one action, `ATG2201` a required key is missing, `ATG2305` a regular expression that does not compile.
- Every code, with what to change: https://nao1215.github.io/atago/errors/.

## Warnings (exit unchanged)

A line such as `old.atago.yaml:6:19: warning: ATG2109: ...` never fails the run, but fix it when you touch the spec. atago prints these when it loads the specs, before any scenario runs, and closes stderr with a count such as `warnings: 453 (ATG2109: 450, ATG2110: 3)`. Under `--report gha` they appear only as `::warning` annotations, with the count as a `::notice`.

- `ATG2109` `"file" is deprecated; use "path" instead`: rename the key (`fixture: {file: x}` becomes `fixture: {path: x}`).
- `ATG2109` `"equals" on file compares the bytes exactly`: on a `file:`, `equals`/`not_equals` still compare the bytes exactly until v1.0.0; from v1.0.0 they compare as on `stdout`. Write `equals_bytes` on that `file:` block (`not_equals` becomes `not_equals_bytes`) to keep the byte-exact comparison.
- `ATG2110` on `rows` or `message`: replace the matcher with a `json` check such as `{path: $, length: 0}`.
- `ATG2112` under `store.from`: the key selects nothing; move the check to an `assert` before the store, and keep only `json`, `matches`, or `trim` (`json` or `text: true` on a file).

`atago explain <spec>` lists every warning in the spec.

## A missing snapshot

A `snapshot:` whose golden file does not exist fails with `Actual: missing`. Record it with `atago snapshot update <spec>`, read the new file, and commit it.
