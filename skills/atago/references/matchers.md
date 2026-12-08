# Common matchers

An `assert:` step checks one or more targets: `exit_code`, `stdout`, `stderr`, `file`, `dir`, and more. Every target set in one step must hold. A `run` step that no assert states the exit code of has to exit 0; write `exit_code` (`2`, `{not: 0}`, `{in: [1, 2]}`) on a command that should fail, and `timed_out: true` on one a timeout is meant to kill. The full list of keys: https://nao1215.github.io/atago/reference/#spec-file-keys.

The spec below runs green as written. Each scenario shows one group of matchers.

<!-- verify: spec matchers.atago.yaml -->
```yaml
version: "1"
suite:
  name: matchers
scenarios:
  - name: text matchers on a stream
    steps:
      - run:
          shell: true
          command: echo release 1.2.3 ready
      - assert:
          exit_code: 0
          stderr:
            empty: true
          # contains, not_contains, matches, and not_matches can be set together.
          stdout:
            contains: ready
            not_contains: [error, panic]
            matches: '[0-9]+\.[0-9]+\.[0-9]+'
      # equals is the whole stream, with CRLF read as LF and one trailing
      # newline ignored; equals_bytes compares the bytes as captured.
      - assert:
          stdout:
            equals: release 1.2.3 ready
      # line narrows the stream to one 1-based line before matching.
      - assert:
          stdout:
            line: 1
            matches: '^release '
      # count bounds how many times a contains or matches occurs.
      - assert:
          stdout:
            contains: ready
            count: 1

  - name: exit code sets
    steps:
      - run:
          shell: true
          command: exit 2
      - assert:
          exit_code:
            in: [0, 2]
      - assert:
          exit_code:
            not: 1

  - name: files, JSON, and directories
    steps:
      - fixture:
          path: out/report.json
          content: |
            {"name":"ada","items":[1,2,3]}
      # A file takes the stdout matchers; the text matchers combine with
      # each other and with exists.
      - assert:
          file:
            path: out/report.json
            exists: true
            contains: ada
            not_contains: error
      # A whole-file comparison is byte for byte: equals_bytes, not_equals_bytes.
      - fixture:
          path: out/crlf.txt
          content: "a\r\n"
      - assert:
          file:
            path: out/crlf.txt
            equals_bytes: "a\r\n"
      - assert:
          file:
            path: out/crlf.txt
            not_equals_bytes: "a\n"
      # json takes a JSONPath and a check, or a list of them. A lower bound
      # (gt/gte) and an upper bound (lt/lte) can bound a range together.
      - assert:
          file:
            path: out/report.json
            json:
              - {path: "$.name", equals: ada}
              - {path: "$.items", length: 3}
              - {path: "$.items[0]", gte: 1, lt: 10}
      - assert:
          dir:
            path: out
            contains: [report.json]
            not_contains: [secret.key]

  - name: permission bits
    skip: {os: windows}   # Windows keeps no POSIX permission bits
    steps:
      - fixture:
          path: deploy.sh
          content: "#!/bin/sh\n"
          mode: "0750"
      - assert:
          file:
            path: deploy.sh
            mode: "0750"
            executable: true
```

<!-- verify: run -->
```shell
atago run matchers.atago.yaml
```

More matchers, one runnable spec each:

- `snapshot:` and `scrub:`, golden files: examples/snapshot.atago.yaml, examples/scrub.atago.yaml.
- `permutation_of` and `subset_of`, lines in any order: examples/run_and_assert.atago.yaml.
- `size`, `min_count`, `max_count`: examples/count_and_size.atago.yaml.
- `screen.images` with `min_count`/`max_count`, `min_frames`/`max_frames`, `min_fps`/`max_fps` (`max_frames: 0` means the image holds still): examples/pty_screen.atago.yaml and the reference.
- `json` with `gt`, `lt`, and `yaml`: examples/json_and_yaml.atago.yaml.
- `pty:` sessions and `screen:` for prompts and TUIs: examples/pty.atago.yaml, examples/pty_screen.atago.yaml.
- `store:` and `${name}`, a value from one step used in a later one: examples/store_and_variables.atago.yaml.

The examples live at https://github.com/nao1215/atago/tree/main/examples.

Traps:

- `matches`, `not_matches`, and a pty `expect:` are Go regular expressions. Escape `[`, `(`, `.`, and `?` when you mean them literally. Write them in single quotes so YAML keeps the backslashes.
- A `file:` assert takes the `stdout:` matchers plus `exists`, `executable`, `mode`, `equals_file`, and the size bounds. `contains`, `not_contains`, `matches`, and `not_matches` combine, and `exists` and `executable` combine with them. Any other content matcher (`equals_bytes`, `json`, `snapshot`, ...) stands alone (`ATG2104`). The text matchers read a file as written, CRLF and a trailing newline included. Compare a whole file with `equals_bytes` or `not_equals_bytes`. `mode: "0644"` checks the permission bits exactly (POSIX only).
- On `stdout`, `stderr`, `body`, and the other streams, `equals`/`not_equals` read CRLF as LF and ignore one trailing newline; `equals_bytes`/`not_equals_bytes` compare the bytes exactly. On a `file:`, `equals`/`not_equals` still compare the bytes exactly until v1.0.0 and warn (`ATG2109`); from v1.0.0 they compare as on `stdout`. Write `equals_bytes`/`not_equals_bytes` for a byte-exact file check. `equals_file` stays byte-exact.
- Range keys: a count (`count`, `size`, entries, pages, images, frames) uses inclusive `min_*`/`max_*`; a compared value (`json`/`yaml` numbers, `duration`) uses `gt`/`gte`/`lt`/`lte`. One lower and one upper bound may be set together; two of the same side are refused.
- `rows` and `message` are one line of JSON: check them with `json` or `equals`, not `line`, `empty`, `permutation_of`, `subset_of`, or `json_lines` (`ATG2110`).
- Look-alike keys differ by block, and an unknown-key error names the right one: `stdin`/`upload`/`ready` take `file` (not `path`); a pty `repeat` takes `count`/`max_count`, `retry` and `send` take `times`; `json` measures with `length`, `dir` and images count with `count`; runners take `base_url` (http), `target` (grpc), `host` (ssh).
- Relative paths: `fixture.from` and a mock's `body_file` read beside the spec; everything else (`http.body_file`, `stdin.file`, `equals_file`, ...) reads the scenario workdir. To use a committed file there, copy it in with `fixture: {path: x, from: x}`.
- `empty: false` asserts the stream is not empty.
- A list under `contains` is one matcher: every element must be present.
