# Cookbook

Task-oriented YAML recipes: find what you want to do, copy the spec, replace
`mytool` with your binary. Each recipe links to a runnable, CI-tested spec
under [examples/](../examples/) that covers the same feature in full.

## Start from a recorded run

The fastest way to a first spec is not writing one. Run the tool once under
`record` and atago writes the spec from what it observed:

```shell
atago record --out convert.atago.yaml -- mytool convert input.txt
atago run convert.atago.yaml
```

The generated spec is plain YAML — the same shape as every recipe below — so
the workflow is: record the happy path, then edit the file to tighten matchers,
add failure cases, and delete asserts you don't care about:

```yaml
version: "1"
suite:
  name: recorded
scenarios:
  - name: mytool convert input.txt
    steps:
      - run:
          command: mytool convert input.txt
      - assert:
          exit_code: 0
          stdout:
            contains: "wrote output.txt"     # recorded verbatim; loosen or tighten
      - assert:
          file:
            path: output.txt
            exists: true
```

Interactive tools record too: `atago record --pty -- mytool init` captures one
hand-driven session and writes a `pty:` step that replays it.

## Test a CLI that converts images

```yaml
version: "1"
suite:
  name: image conversion

scenarios:
  - name: png to jpeg keeps the dimensions
    steps:
      # Write the input image into the isolated workdir. base64 carries raw
      # bytes that inline YAML cannot.
      - fixture:
          path: in.png
          base64: iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGNocFBoAAADhQFhC+q+qAAAAABJRU5ErkJggg==
      - run:
          command: mytool convert --format jpeg in.png out.jpg
      - assert:
          exit_code: 0
          # Decode the output and check observable properties. format is
          # sniffed from the file content, not the extension.
          image:
            path: out.jpg
            format: jpeg
            width: 1
            height: 1
      # Optionally pin pixel content against a committed baseline:
      #   image: {path: out.jpg, similar_to: golden/out.jpg, max_diff: 0.01}
```

Full spec: [image_and_pdf](../examples/image_and_pdf.atago.yaml)

## Test a CLI that generates a PDF

```yaml
version: "1"
suite:
  name: pdf generation

scenarios:
  - name: the report has the right pages, metadata, and text
    steps:
      - run:
          command: mytool report --out report.pdf
      - assert:
          exit_code: 0
          pdf:
            path: report.pdf
            pages: 2
            metadata:
              title: Quarterly       # substring match on the Info dictionary
            text:
              contains: Quarterly earnings   # extracted text
```

Full spec: [image_and_pdf](../examples/image_and_pdf.atago.yaml)

## Test a CLI that generates files

```yaml
version: "1"
suite:
  name: file generation

scenarios:
  - name: init scaffolds a project
    steps:
      - run:
          command: mytool init --name demo
      - assert:
          exit_code: 0
          # dir checks the tree shape; each listed path must exist.
          dir:
            path: demo
            contains:
              - demo.yaml
              - src/main.go
            not_contains:
              - secret.key
      - assert:
          # file checks one file's content.
          file:
            path: demo/demo.yaml
            contains: "name: demo"

  - name: a round-trip is byte-identical
    steps:
      - fixture:
          path: in.dat
          content: "DEADBEEF"
      - run:
          shell: true
          command: mytool encode in.dat enc.dat && mytool decode enc.dat out.dat
      - assert:
          # equals_file compares two runtime files byte for byte — no
          # CRLF/newline normalization.
          file:
            path: out.dat
            equals_file: in.dat
```

A `file:` assertion takes the same matchers as `stdout:`, and several of them
in one block all have to hold. The text matchers (`contains`, `not_contains`,
`matches`, `not_matches`) combine, `exists` and `executable` combine with a
content matcher, and `line: N` narrows the matchers to one line. The text
matchers read a file as written, CRLF and a trailing newline included.
`equals_bytes` and `not_equals_bytes` compare the whole file byte for byte.
On a file, `equals` and `not_equals` still compare the bytes exactly until
v1.0.0 and warn (ATG2109); from v1.0.0 they read CRLF as LF and ignore one
trailing newline, as on `stdout:`, so write the `_bytes` form for a byte-exact
check. `mode: "0600"` compares the permission bits exactly (POSIX only; skip the step on Windows),
where `executable` asks only whether the file runs.

```yaml
version: "1"
suite:
  name: generated config

scenarios:
  - name: the config is complete and carries no placeholder
    steps:
      - run:
          command: mytool init --name demo
      - assert:
          file:
            path: demo/demo.yaml
            exists: true
            contains: "name: demo"
            not_contains: TODO
            matches: '(?m)^version: [0-9]+$'
      - assert:
          file:
            path: demo/demo.yaml
            line: 1
            equals_bytes: "# generated by mytool"
      - assert:
          file:
            path: demo/demo.yaml
            yaml: {path: $.name, equals: demo}
```

Full spec: [files_and_fixtures](../examples/files_and_fixtures.atago.yaml)

## Pin exactly which files a command touches

```yaml
version: "1"
suite:
  name: workdir delta

scenarios:
  - name: build touches only its outputs
    steps:
      - fixture:
          path: config.yaml
          content: "theme: dark\n"
      - run:
          command: mytool build
      - assert:
          exit_code: 0
          # Exhaustive in both directions: every observed change must match an
          # entry, and every entry must be observed. modified: [] asserts the
          # command modified nothing.
          changes:
            created:
              - site/index.html
              - site/assets/*.css   # /-globs work
            modified: []
            deleted: []
```

Full spec: [changes](../examples/changes.atago.yaml)

## Test error handling: exit codes and stderr

```yaml
version: "1"
suite:
  name: failure modes

scenarios:
  - name: a missing input fails loudly with a useful message
    steps:
      - run:
          command: mytool convert no-such-file.png out.jpg
      - assert:
          exit_code: 2          # or `not: 0`, or a documented set: `in: [1, 2]`
          stderr:
            contains: no-such-file.png   # the message names the missing file
          stdout:
            empty: true
      # The failed run created nothing.
      - assert:
          file:
            path: out.jpg
            exists: false
```

Getting the stream wrong is easy — plenty of CLIs print their errors to stdout,
and plenty print progress to stderr. If an assertion fails on one stream while
the other holds exactly the text you asked for, atago says so in the hint and
suggests the swap, so you do not have to re-run with `--verbose` to find out.

The `exit_code` is what makes the failure the expected outcome. A `run` step
that no assert states the exit code of has to exit 0, so without it the
step above would fail on the non-zero exit before its stderr was the point.
A command that a timeout kills fails the same way unless the assert after it
says `timed_out: true`; reading its partial output or `exit_code: {not: 0}`
does not accept the kill.

Full spec: [run_and_assert](../examples/run_and_assert.atago.yaml)

## Assert an error is printed exactly once

```yaml
version: "1"
suite:
  name: no duplicate diagnostics

scenarios:
  - name: the failure is reported once, not once per layer
    steps:
      - run:
          command: mytool query --from missing.csv
      - assert:
          exit_code: 1
          stderr:
            contains: "missing.csv"
            count: 1        # exactly once: `contains` alone passes at 2 as well
      - assert:
          stderr:
            # A range where an exact number would be brittle. `max_count: 0`
            # reads as "never" and keeps the bound in the same vocabulary.
            matches: "(?m)^warning:"
            max_count: 0
```

An error logged once by the library and again by `main` is a real and easy
regression, and every presence matcher passes it — which is why specs used to
reach for `grep -c ... | wc -l` inside a shell step. `count`, `min_count`, and
`max_count` attach to the `contains` or `matches` matcher next to them, count
non-overlapping occurrences, and name the lines each occurrence landed on when
the number is wrong, so an off-by-one is diagnosable from the report. A `^`
anchor needs `(?m)` to mean "every line" rather than "the whole stream". The
count replaces only the presence check of the matcher it counts: a
`not_contains` or `not_matches` beside it still has to hold, so
`{contains: ok, count: 1, not_contains: error}` fails on `ok error`.

The same bounds work on a file (`file: {path: build.log, contains: "ERROR", count: 0}`)
and on a rendered TUI screen (`screen: {contains: "> ", count: 1}` — the cursor
marker is drawn once).

Full spec: [count_and_size](../examples/count_and_size.atago.yaml)

## Assert a failed run leaves no partial output

```yaml
version: "1"
suite:
  name: write safety

scenarios:
  - name: a failing query does not leave a half-written export
    steps:
      - run:
          shell: true
          command: "mytool export --sql 'SELECT * FROM nope' > out.csv"
      - assert:
          exit_code:
            not: 0
      - assert:
          # The observable here is the byte count, not the content: the contract
          # is "nothing was written", and `contains` has nothing to look for.
          file:
            path: out.csv
            size: 0

  - name: the real export is non-empty and stays under the ceiling
    steps:
      - run:
          command: mytool export --format parquet --out data.parquet
      - assert:
          file:
            path: data.parquet
            min_size: 1          # the portable spelling of "non-empty"
            max_size: 10485760   # a bundling or compression regression trips this
```

Sizes are counted as written — no CRLF or trailing-newline normalization, the
same rule `equals_bytes`/`equals_file` follow — and they compose with the content
matchers, so one assert can say "parses as JSON, and is under a megabyte". When
an exact `size` misses by one byte, the report names the trailing newline as the
usual cause instead of leaving you with two numbers.

Full spec: [count_and_size](../examples/count_and_size.atago.yaml)

## Feed stdin to a filter CLI

```yaml
version: "1"
suite:
  name: stdin

scenarios:
  - name: filter a document from stdin to stdout
    steps:
      - fixture:
          path: input.txt
          content: |
            beta
            alpha
      - run:
          command: mytool sort
          stdin:
            file: input.txt      # or inline: `stdin: "text"`, or binary:
                                 # `stdin: {base64: AAEC/w==}`
      - assert:
          exit_code: 0
          stdout:
            contains:
              - alpha
              - beta
```

Full spec: [stdin](../examples/stdin.atago.yaml)

## Assert on JSON or YAML output

```yaml
version: "1"
suite:
  name: structured output

scenarios:
  - name: the status command reports healthy
    steps:
      - run:
          command: mytool status --json
      # Select values with JSONPath. A list of checks under one json: all must
      # hold; gt/gte/lt/lte bound numeric values that vary run to run (a
      # lower and an upper bound together pin a range), and exists: false
      # asserts that a path selects nothing.
      - assert:
          exit_code: 0
          stdout:
            json:
              - { path: "$.status", equals: ok }
              - { path: "$.jobs", length: 3 }
              - { path: "$.uptime_seconds", gt: 0 }
              - { path: "$.latency_ms", gte: 1, lt: 500 }
              - { path: "$.error", exists: false }

  - name: yaml output uses the same path syntax
    steps:
      - run:
          command: mytool config dump
      - assert:
          stdout:
            yaml:
              path: "$.theme"
              equals: dark
```

Full spec: [json_and_yaml](../examples/json_and_yaml.atago.yaml)

## Check what a CLI wrote to a database

```yaml
version: "1"
suite:
  name: database side effects

# A db runner with a workdir-scoped SQLite file: every scenario gets its own
# isolated database. Pure-Go drivers for SQLite, PostgreSQL, and MySQL are
# bundled.
runners:
  store:
    type: db
    dsn: sqlite:${workdir}/app.db   # or postgres://... / mysql://...

scenarios:
  - name: import lands the rows
    steps:
      - fixture:
          path: users.csv
          content: |
            id,name
            1,alice
      - run:
          command: mytool import --db app.db users.csv
      - assert:
          exit_code: 0
      # query runs SQL; rows asserts on the result set as a JSON array.
      - query:
          runner: store
          sql: "SELECT name FROM users ORDER BY id"
      - assert:
          rows:
            json:
              - { path: "$", length: 1 }
              - { path: "$[0].name", equals: alice }
```

Full spec: [db](../examples/db.atago.yaml)

## Test an interactive prompt

```yaml
version: "1"
suite:
  name: interactive prompt

scenarios:
  - name: the setup wizard accepts answers
    steps:
      # pty runs the command in a real pseudo-terminal; expect waits for the
      # regexp, send types (include \n to press enter, or use named keys).
      - pty:
          command: mytool setup
          timeout: 30s
          session:
            - expect: "Project name:"
            - send: "demo\n"
            - expect: "Use defaults\\? \\[Y/n\\]"
            - send: { key: enter }
            - expect: "Done"
      - assert:
          exit_code: 0
          stdout:
            contains: Done      # the transcript is the step's stdout
```

Full spec: [pty](../examples/pty.atago.yaml) (POSIX-only inner commands), [pty_portable](../examples/pty_portable.atago.yaml) (runs on Windows too)

## Test a full-screen TUI

```yaml
version: "1"
suite:
  name: tui screen

scenarios:
  - name: the dashboard renders its header
    steps:
      - pty:
          command: mytool dashboard
          rows: 24
          cols: 80
          timeout: 10s
          session:
            - expect: "Status"
            - send: "q"
      # screen replays the transcript through a vt100 emulator and asserts on
      # the final rendered frame — what the user actually sees.
      - assert:
          screen:
            line: 1              # 1-based screen row
            contains: Status
      # Or pin the whole frame: screen: {snapshot: snapshots/dashboard.txt}
```

Full spec: [pty_screen](../examples/pty_screen.atago.yaml)

## Drive a TUI with the chords it binds

```yaml
version: "1"
suite:
  name: tui chords

scenarios:
  - name: the form walks focus backwards and edits a word
    steps:
      - pty:
          command: mytool form
          rows: 24
          cols: 80
          timeout: 10s
          session:
            - expect_screen:
                contains: "Name"
            # shift-tab (alias backtab) is the reverse-focus key every
            # form-style TUI reads; tab alone only ever moves forward.
            - send: { key: shift-tab }
            - send: "widget-alpha"
            # alt-<letter> is the ESC-prefixed Meta chord readline word
            # operations use; alt-backspace kills the word behind the cursor.
            - send: { key: alt-backspace }
            # The arrows take ctrl- and shift- modifiers for word-wise and
            # selection movement (xterm's CSI 1 ; modifier form).
            - send: { key: ctrl-left }
            - send: { key: shift-up }
            # `times` repeats a key as one write, the way a held key reaches
            # the program — sixteen presses stay one readable line.
            - send: { key: left, times: 16 }
            - send: { key: esc }
      - assert:
          screen:
            contains: "widget-"
```

Named keys exist so a session never embeds raw `\x1b` bytes. Run `atago run` on a spec with a
misspelled key to see the whole accepted vocabulary — it is a load-time error, not a keystroke that
silently does nothing.

Full spec: [pty](../examples/pty.atago.yaml)

## Assert colors on the TUI screen

A TUI's visual grammar is part of its contract: the error line is red, the selected row is
reverse-video, a `--no-color` flag really does leave the frame uncolored. `attrs:` checks how
text is drawn, alongside the matchers that check what it says.

```yaml
version: "1"
suite:
  name: tui colors

scenarios:
  - name: errors are red and the selection is highlighted
    steps:
      - pty:
          command: mytool check
          rows: 24
          cols: 80
      - assert:
          screen:
            contains: "2 problems"
            attrs:
              - { text: "ERROR", fg: red, bold: true }
              - { text: "README.md", reverse: true }   # the selected row
              - { text: "hint", fg: 244 }              # a 256-palette index
              - { text: "ok", fg: default }            # explicitly uncolored

  - name: --no-color leaves the frame uncolored
    steps:
      - pty:
          command: mytool check --no-color
          rows: 24
          cols: 80
      - assert:
          screen:
            attrs:
              - { text: "ERROR", fg: default, bold: false }
```

An entry is position-free by default: it passes when at least one occurrence of its `text` has
**every** cell carrying the demanded styling. That keeps a styling assertion from breaking each
time the layout shifts; add `row` when the position is the point. Requiring every cell is
deliberate — styling that stops halfway through a word is a real bug, and accepting it would let
exactly that through.

`bold: false` is a claim ("this must NOT be bold"), not the absence of one. `fg: default` means
the terminal's own color, which is how "no color was set" becomes something you can assert.
Colors are ANSI names (`red`, `bright-red`), 256-palette indices (`0`-`255`), or `default`.

One terminal rule worth knowing: bold text is drawn in the **bright** variant of its color, so a
program emitting `SGR 31` on bold text puts bright red on screen. `fg: red` accepts that — it
means the color the program asked for — while `fg: bright-red` stays exact.

`attrs:` works in `expect_screen:` too, so a mid-session wait can hold out for the styling and
not just the text.

Full spec: [pty_screen](../examples/pty_screen.atago.yaml)

## Test a TUI that draws images

A program that shows pictures inline asks the terminal whether it can draw them, and one that
needs them refuses to start on a terminal that says no. `graphics: kitty` makes the pty answer
like a terminal with the kitty graphics protocol and records every image the program draws for
`screen.images`. Leaving it out gives the terminal that says no, so both branches are testable.

```yaml
version: "1"
suite:
  name: image viewer

scenarios:
  - name: the thumbnails are drawn
    steps:
      - fixture: { path: photo.png, from: testdata/photo.png }
      - pty:
          command: myviewer photo.png
          graphics: kitty
          session:
            - expect_screen: { images: { min_count: 1 } }
            - send: q
      - assert:
          screen:
            contains: "photo.png"
            images:
              count: 1
              contains:
                - { max_width: 400, similar_to: testdata/photo-thumb.png, max_diff: 0.02 }

  - name: a terminal without image support is refused
    steps:
      - pty:
          command: myviewer photo.png
      - assert:
          exit_code: 2
          screen:
            contains: "cannot display images"
```

A `contains` entry holds when at least one drawn image meets every constraint it sets, by size,
transparency, or pixels (`similar_to` with `max_diff`, like the `image:` assertion). Matching is
by content rather than order, because a program that downloads images concurrently draws them in
no fixed order. `screen.images` retains transmitted images, including cached previews and images from an alternate screen that has closed. An image the program explicitly deletes (`a=d`) by id, number, id
range, or all of them leaves it, so a step that turns pictures off can assert `images: { count: 0 }`.
A delete by screen position, z-index, or animation frame is not followed, because those deletion modes are not modeled. Only directly
transmitted images (`t=d`) are recorded; without `graphics: kitty` none are, and the capability and
cell-size queries go unanswered.

Full spec: [pty_screen](../examples/pty_screen.atago.yaml)

## Click and scroll in a TUI

lazygit, yazi, htop, `fzf --mouse`, and anything built on bubbletea accept the mouse. A click
is also sometimes the only sane way to reach a target — hitting a specific pane beats walking
to it with twenty keystrokes.

```yaml
version: "1"
suite:
  name: tui mouse

scenarios:
  - name: clicking a row selects it
    steps:
      - pty:
          command: mytool browse
          rows: 24
          cols: 80
          timeout: 30s
          session:
            # Wait for the UI first: a program enables mouse tracking as it
            # starts up, and an event sent before that request is refused.
            - expect_screen:
                contains: "Files"
                stable_for: 200ms
            - send: { mouse: { row: 5, col: 12 } }        # left click
            - send: { mouse: { row: 5, col: 12, button: wheel-down } }
            - send: { mouse: { row: 3, col: 8, button: right, action: press, mods: [ctrl] } }
            - expect_screen:
                contains: "selected"
            - send: "q"
      - assert:
          exit_code: 0
```

`row`/`col` are 1-based screen cells, as a person counts them. `action` defaults to `click`,
which sends the press and its release in one write the way a real click arrives; `press` and
`release` send one half. Buttons are `left`, `middle`, `right`, `wheel-up`, and `wheel-down`.
A wheel notch has no release, so `click` on a wheel button sends a single scroll report and
`action: release` on one is a load error.

Events go out as SGR (1006) reports. If the program has not enabled mouse tracking together
with SGR encoding, atago fails the step and says which request was missing, instead of sending
bytes the program would read as garbage — a keyboard-only program wants a `send: {key: ...}`
instead.

Full spec: [pty](../examples/pty.atago.yaml)

## Test a TUI that reacts to external change

Some of what a TUI does is not caused by typing. A git client refreshes when a commit is made
outside it, a file manager shows a file another process created, a log viewer follows a file
that keeps growing. `exec:` runs one command on the host while the program is still running,
so those paths are reachable from a spec.

```yaml
version: "1"
suite:
  name: tui reacts

scenarios:
  - name: the viewer picks up a commit made outside it
    steps:
      - run:
          shell: true
          command: git init -q repo && git -C repo commit -q --allow-empty -m first
      - pty:
          command: mytool log repo
          rows: 24
          cols: 80
          timeout: 30s
          session:
            - expect_screen:
                contains: "first"
                stable_for: 200ms
            # Runs on the host while the TUI keeps running, and blocks until it
            # finishes — so by the next line the commit definitely exists and
            # the wait is on the program noticing it, not on a race.
            - exec: "git -C repo commit -q --allow-empty -m second"
            - expect_screen:
                contains: "second"
                timeout: 10s
            - send: "q"
      - assert:
          exit_code: 0
```

The command runs in the scenario workdir with the same environment the pty child got, so
`sandbox_home` and `clear_env` isolation still holds. A non-zero exit, a timeout, or a
failure to start ends the step with an error — the command is scaffolding, not the thing
under test, so a broken one must not leave the next `expect_screen` waiting out its timeout
for a change nobody made.

One interaction worth knowing: files the command writes are part of the step's workdir delta,
so a following `changes:` assert must list or `ignore:` them.

Full spec: [pty_screen](../examples/pty_screen.atago.yaml)

## Prove a TUI survives a window resize

Relayout is where full-screen TUIs break: a stale right edge, a panel that keeps its old
width, a crash on a zero-width column. `resize:` changes the terminal size while the program
is running, so that path is testable instead of fixed at whatever the step started with.

```yaml
version: "1"
suite:
  name: tui resize

scenarios:
  - name: the dashboard relayouts when the window grows
    steps:
      - pty:
          command: mytool dashboard
          rows: 24
          cols: 80
          timeout: 30s
          session:
            # Settle the screen BEFORE resizing. Output still in flight when the
            # resize lands is attributed to the old size, exactly as on a real
            # terminal, so a quiet screen is what makes the boundary clean.
            - expect_screen:
                contains: "Status"
                stable_for: 200ms
            - resize: { rows: 40, cols: 120 }
            # And settle again afterwards: the program redraws on its own
            # schedule, so wait for the wider layout rather than assuming it.
            - expect_screen:
                contains: "Last updated"    # a column that only fits at 120
                stable_for: 200ms
            - send: "q"
      - assert:
          exit_code: 0
```

The size change reaches the program the way a real terminal delivers it — `SIGWINCH` on
POSIX, a ConPTY notification on Windows — so anything that redraws on a window change
redraws. The rendered screen follows too: each part of the transcript is drawn at the size it
was produced under, so a frame written before the resize keeps the wrapping it was written
with.

Full spec: [pty_screen](../examples/pty_screen.atago.yaml)

## Paste into a REPL

A REPL that enables bracketed paste treats a pasted block as one unit: it must not run
line by line, auto-indent, or fire completion. That is a different code path from typing the
same characters, and `paste:` is how a spec reaches it.

```yaml
version: "1"
suite:
  name: repl paste

scenarios:
  - name: a pasted block runs as one unit
    steps:
      - pty:
          command: mytool repl
          timeout: 30s
          session:
            # Wait for the prompt first: the program enables bracketed paste as
            # it starts up, and a paste sent before that request fails.
            - expect: ">>> "
            - send: { paste: "total = 1 + 1\nprint(total)\n" }
            - expect: "2"
            - send: { key: ctrl-d }
      - assert:
          exit_code: 0
          stdout:
            contains: "2"
```

If the program never asks for the mode (it never writes `ESC [?2004h`), atago fails the step
and says so, instead of letting the markers arrive as literal `[200~` characters and turn up
as a puzzling failure later. For a program that does not distinguish a paste from typing, use
a plain `send:`.

Full spec: [pty](../examples/pty.atago.yaml)

## Test an API-client CLI without the network

```yaml
version: "1"
suite:
  name: offline api client

scenarios:
  - name: push sends the right request
    # A stub HTTP server on an ephemeral loopback port; ${api.url} points at it.
    mock_servers:
      - name: api
        routes:
          - method: POST
            path: /v1/reports
            status: 201
            json: { id: "r-1" }
    steps:
      - run:
          command: mytool push --endpoint ${api.url} report.txt
      - assert:
          exit_code: 0
      # The headline assertion: what did the CLI actually send?
      - assert:
          mock:
            name: api
            path: /v1/reports
            method: POST
            count: 1
            header: { name: Authorization, matches: "^Bearer " }
            body:
              json: { path: "$.title", equals: "report" }
```

Routes match on the path alone. What the client asked for in the query string, such as a search
term or a page cursor, is checked with `query:`, which takes the same matchers as `header:`:
`query: { name: q, equals: "rust lang" }` (the value is compared decoded).

The payloads a route answers with (`json:` strings, `body:`, header values) take `${name}`
expansion once every mock is listening, so a response can link back to the stub itself: a
next-page URL, a download, an image the client fetches next.

```yaml
version: "1"
suite:
  name: offline api client
scenarios:
  - name: the client follows the link it was given
    mock_servers:
      - name: api
        routes:
          - method: GET
            path: /v1/items
            json: { items: [{ id: 1, thumb: "${api.url}/img/1.png" }] }
          - method: GET
            path: /img/1.png
            body_file: testdata/1.png   # served verbatim, never expanded
    steps:
      - run:
          command: mytool items --endpoint ${api.url} --download-thumbs
      - assert:
          mock: { name: api, path: /img/1.png, method: GET, count: 1 }
```

Full spec: [mock_server](../examples/mock_server.atago.yaml)

## Count only the requests a step is about

`count:` counts every request on the path and method, and `header:`, `query:`, and `body:` read
the last of them. A client that also sends background requests to the same route (a prefetch, a
poll, a read-ahead whose timing depends on the machine) changes both. `where:` takes the same
three matchers and keeps only the requests that satisfy all of them, so the count and the
last-request matchers see just those. `min_count:` and `max_count:` bound the count where the
exact number is not part of the contract.

```yaml
version: "1"
suite:
  name: offline api client

scenarios:
  - name: opening a note fetches it twice, whatever else is read ahead
    mock_servers:
      - name: api
        routes:
          - method: POST
            path: /api/notes/show
            json: { id: "o1" }
    steps:
      - run:
          command: mytool open o1 --endpoint ${api.url}
      - assert:
          exit_code: 0
      - assert:
          mock:
            name: api
            path: /api/notes/show
            where:
              body:
                json: { path: "$.noteId", equals: "o1" }
            count: 2           # o1 was opened twice; reads of other notes are not counted
      - assert:
          mock:
            name: api
            path: /api/notes/show
            min_count: 2       # two opens plus any read-ahead
```

Full spec: [mock_server](../examples/mock_server.atago.yaml)

## Test a CLI that starts a server

```yaml
version: "1"
suite:
  name: server lifecycle

scenarios:
  - name: serve answers requests once ready
    # services start before the steps and are torn down when the scenario ends.
    services:
      - name: api
        command: mytool serve --addr 127.0.0.1:8080
        ready:
          port: 127.0.0.1:8080   # gate the steps until the port accepts
          timeout: 10s           # ...or ready: {log: "listening on"}
    steps:
      - run:
          shell: true
          command: curl -sf http://127.0.0.1:8080/health
      - assert:
          exit_code: 0
          stdout:
            contains: ok
```

A verbose server cannot grow atago's memory for the suite's lifetime: only
the newest `max_log_bytes` of a service's output are retained (default 8 MiB
— readiness excerpts and preserved log artifacts only ever need the tail).

Full spec: [services](../examples/services.atago.yaml)

## Use a server's printed address as the HTTP base URL

An HTTP runner's `base_url` is expanded when each HTTP step runs, so it can
reference a value captured after a service starts. This already works in
v0.25.2; the address does not have to be known when the YAML is loaded.

For a CLI that binds port 0 and prints `Listening on http://127.0.0.1:PORT`,
redirect stdout to a scenario-local file, wait for the complete address line,
and capture the URL before the first HTTP step:

```yaml
version: "1"
suite:
  name: dynamically assigned HTTP port
runners:
  api:
    type: http
    base_url: ${api_url}
scenarios:
  - name: the server chooses a free port
    skip: {os: windows}  # this recipe uses POSIX redirection and cat
    services:
      - name: server
        shell: true
        command: mytool serve --addr 127.0.0.1:0 > server.log
        ready:
          file: server.log
          timeout: 10s
    steps:
      - run:
          command: cat server.log
          retry:
            times: 50
            interval: 100ms
            until:
              exit_code: 0
              stdout:
                matches: &address_line '(?m)^Listening on (http://127[.]0[.]0[.]1:[0-9]+)\r?\n'
      - store:
          name: api_url
          from:
            stdout:
              matches: *address_line
      - http:
          runner: api
          method: GET
          path: /health
      - assert:
          status: 200
          body: {contains: ok}
```

Adapt the command and regex to the CLI's actual output, and ensure it flushes
the address line after binding. `ready.file` waits for nonempty output; the
retry then waits for a full newline-terminated address, so startup chatter or
a partially written port number cannot be mistaken for the final URL. `store`
uses the regex's first capture group, dropping the prefix and newline. Each
scenario has its own workdir and port, and atago stops the service at teardown.

`ready.log` only gates readiness; it does not expose regex captures as variables.
With stdout redirected, the address is in `server.log`, so use the file gate
shown above instead. `ready.store` is a shorter alternative when the service
publishes a file containing only the address: it captures that file's trimmed
content directly. See [suite-wide service addresses](#hand-a-suite-wide-services-address-to-every-scenario)
for that pattern. Neither approach requires a new runner option or a fixed port.

A fixture's content can reference a `ready.store` value as well, for a client config that names the server's address. The fixtures at the top of `steps:` are written before the services start, so a service can read its own config at startup; from the first of them that references a value a service stores, they are written once the services are ready.

## Test graceful shutdown

```yaml
version: "1"
suite:
  name: graceful shutdown

scenarios:
  - name: the server cleans up on SIGTERM
    skip:
      os: windows        # signal steps are POSIX-only
    services:
      - name: server
        command: mytool serve
        ready:
          log: "listening on"
    steps:
      # signal targets a service atago started — race-free under --parallel,
      # unlike kill/killall by process name. wait fails loudly if the process
      # never exits.
      - signal:
          service: server
          signal: TERM
          wait:
            timeout: 5s
      # The evidence of a clean shutdown: whatever your server leaves behind.
      - assert:
          file:
            path: server.log
            contains: "graceful shutdown complete"
```

`wait` lasts until every process of the service's process group has exited, so
a launcher script that dies on `TERM` while its worker keeps running does not
count as a shutdown. The exit status is then judged: the service must exit 0 or
be killed by the signal the step sent, so a shutdown that crashes or exits
non-zero fails the step. A handler that runs `exit 143` itself was not killed by
`TERM` and fails too. A server whose contract is another status states
it in the shapes of `assert.exit_code`, such as `wait: {timeout: 5s, exit_code: 3}`
or `exit_code: {in: [0, 3]}`. The status is the one of the process atago started.

A service that crashes or exits non-zero on its own while a step runs fails the
scenario at that step. An exit 0 does not, since a one-shot service may finish
its work and exit. A `suite.setup` service that crashes fails the run once, at
the first step to finish after it.

Full spec: [signal](../examples/signal.atago.yaml)

## Pin a generator's whole output tree

```yaml
version: "1"
suite:
  name: output tree

scenarios:
  - name: scaffold emits exactly the committed tree
    steps:
      - run:
          command: mytool new site
      - assert:
          exit_code: 0
          # One golden manifest line per entry (dirs, files with a sha256,
          # symlinks) replaces a ladder of per-path asserts. Refresh with:
          #   atago snapshot update spec.atago.yaml
          dir:
            path: site
            snapshot: snapshots/site_tree.txt
            ignore: ["*.log"]   # exclude noise from the walk and the manifest

  - name: recursive matchers when the exact tree is an implementation detail
    steps:
      - run:
          command: mytool new site
      - assert:
          dir:
            path: site
            recursive: true
            contains: [content/posts/hello.md]
            glob: "*.md"        # a "/"-less glob matches basenames at any depth
            min_count: 2        # bound the file total without pinning it
            max_count: 10
```

Full spec: [dir_tree](../examples/dir_tree.atago.yaml)

## Pin output with a golden file

```yaml
version: "1"
suite:
  name: golden output

# Rewrite volatile patterns the built-in normalizers (paths, UUIDs,
# timestamps, ports, ANSI colors) do not cover.
scrub:
  - {pattern: 'id=\d+', placeholder: 'id=<ID>'}

scenarios:
  - name: help output stays stable
    steps:
      - run:
          command: mytool --help
      - assert:
          stdout:
            snapshot: snapshots/help.txt
```

Record or refresh with `atago snapshot update spec.atago.yaml`.
Full spec: [snapshot](../examples/snapshot.atago.yaml), [scrub](../examples/scrub.atago.yaml)

## Poll an async result

```yaml
version: "1"
suite:
  name: polling

scenarios:
  - name: the job finishes eventually
    steps:
      - run:
          command: mytool job start
      # Re-run until the until-assertion passes or the budget is spent.
      - run:
          command: mytool job status
          retry:
            times: 20
            interval: 250ms
            until:
              stdout:
                contains: "state: done"
      - assert:
          stdout:
            contains: "state: done"
```

Full spec: [retry](../examples/retry.atago.yaml)

## Bound how long a command may take

```yaml
version: "1"
suite:
  name: timing

scenarios:
  - name: status answers fast, backoff actually waits
    steps:
      - run:
          command: mytool status
      # duration bounds the immediately preceding step. Assert orders of
      # magnitude, not milliseconds — tight bounds flake on loaded CI runners.
      - assert:
          exit_code: 0
          duration:
            lt: 10s
      - run:
          command: mytool retry --backoff 200ms
      - assert:
          duration:
            gte: 200ms     # the backoff really waited
            lt: 60s
```

Full spec: [duration](../examples/duration.atago.yaml)

## Clean up external state even when a step fails

```yaml
version: "1"
suite:
  name: cleanup

scenarios:
  - name: the created resource never leaks
    steps:
      - run:
          command: mytool create
      # Capture the id the create printed; teardown shares the same store.
      - store:
          name: rid
          from:
            stdout:
              matches: "resource-[0-9]+"
      - assert:
          stdout:
            contains: created
    # teardown always runs — pass, fail, error, or interrupt. A teardown
    # failure is reported but never changes the scenario's verdict.
    teardown:
      - run:
          command: mytool delete ${rid}
```

Full spec: [teardown](../examples/teardown.atago.yaml)

## Build the binary under test before the suite runs

`atago.project.yaml`:

```yaml
subject:
  name: mytool                       # what specs call it; mytool.exe on Windows
  artifact: bin/mytool               # written into a run-scoped scratch dir
  build:
    command: "go build -o ${artifact} ."
    cwd: ".."                        # the manifest sits under e2e/, the module above
profiles:
  cover:                             # atago run --profile cover
    build:
      command: "go build -cover -covermode=atomic -coverpkg=./... -o ${artifact} ."
      cwd: ".."                      # a profile replaces the whole build block
    env:
      GOCOVERDIR: "${env:GOCOVERDIR}"
```

The build runs **once per `atago run` invocation**, before any scenario, and the
artifact's directory goes first on `PATH` — so a spec keeps saying
`mytool convert in.png out.jpg`, the way a user invokes it, instead of an
absolute path. A build failure is a run-level error carrying the build tool's own
output: no scenario executes, because each would be testing a stale binary or
none at all. A build that exits 0 but writes nothing to `${artifact}` is caught
too, as is one that writes a file nothing can execute — otherwise every scenario
fails with "permission denied" instead of one message naming the build.

Two manifests in one run may not declare the same subject `name`: every artifact
directory shares one `PATH`, so the name would resolve to whichever was
prepended last, for both trees.

It is language-neutral because a build is just a command — the same
`atago.project.yaml`, a different build tool:

```yaml
# Rust
subject:
  name: truss
  artifact: bin/truss
  build:
    shell: true
    # cargo writes into target/, so the build has to put the binary where
    # ${artifact} points — atago checks that the artifact exists and can run.
    command: "cargo build --release --locked && cp target/release/truss ${artifact}"
```

**Coverage is a profile, not an atago feature.** Instrumenting a binary is an
alternate build command plus some environment, and that shape is the same
everywhere — Go wants `go build -cover` and `GOCOVERDIR`, Rust wants
`RUSTFLAGS="-C instrument-coverage"` and `LLVM_PROFILE_FILE`. Merging the raw
profiles afterwards is a toolchain job and stays in a script:

```shell
# Go
mkdir -p .cov/e2e
COVER=1 GOCOVERDIR=$PWD/.cov/e2e atago run --profile cover ./e2e
go tool covdata merge -i=.cov/unit,.cov/e2e -o=.cov/merged
go tool covdata textfmt -i=.cov/merged -o=coverage.out

# Rust
LLVM_PROFILE_FILE="$PWD/.cov/%p.profraw" atago run --profile cover ./e2e
llvm-profdata merge -sparse .cov/*.profraw -o .cov/merged.profdata
llvm-cov report --instr-profile=.cov/merged.profdata target/release/truss
```

atago knowing how to merge covdata would be a Go-shaped abstraction wearing a
neutral name; knowing how to run a build command is not.

Full spec: [project_manifest](../examples/project_manifest.atago.yaml)

## Configure a whole directory of specs at once

`atago.project.yaml`, beside (or above) your specs:

```yaml
env:
  MYTOOL_REGISTRY: "http://127.0.0.1:8080"   # every spec under this directory
defaults:
  run:
    sandbox_home: true      # every run step of every spec, written once
fixtures_dir: testdata      # exposed to every spec as ${fixtures}
```

and any spec beneath it:

```yaml
version: "1"
suite:
  name: cli
scenarios:
  - name: convert a committed sample
    steps:
      - run:
          # ${fixtures} is the committed corpus; ${specdir} is this spec's own
          # directory. Both are absolute, because a scenario runs in an isolated
          # temp workdir. Treat them as read-only input and write into ${workdir}.
          command: mytool convert ${fixtures}/sample.png out.jpg
      - assert:
          file:
            path: out.jpg
            exists: true
```

Some configuration belongs to a *tree* of specs rather than to one file, and a
`suite:` block cannot say "once per directory". That is why suites end up with a
shell wrapper around `atago run` — exporting a throwaway `HOME` and the XDG
variables in bash even though `sandbox_home: true` already does exactly that per
step, because the only way to apply it to 89 spec files was to repeat
`defaults:` in all 89, where file number 90 silently forgets.

The manifest is discovered by walking **up** from the spec to the nearest one, so
`atago run ./e2e` and `atago run ./e2e/cli/one.atago.yaml` resolve the same
configuration — a developer re-running one failing spec must not get a different
environment from CI. A spec file's own values always win (per key for maps, and
its own `defaults:` beat the manifest's), and `atago explain` prints which
manifest applied, because configuration that applies to a file without appearing
in it has to be visible somewhere.

It is deliberately configuration, not composition: no scenarios, no includes, no
chaining. `defaults:` is documented as "not a macro system", and the manifest
inherits that stance.

Full spec: [project_manifest](../examples/project_manifest.atago.yaml)

## Run expensive setup once for the whole suite

```yaml
version: "1"
suite:
  name: shared setup
  # setup runs once, in order, before any scenario; ${suitedir} outlives every
  # scenario workdir. A suite-level teardown: would run once after the last
  # scenario, and a suite-level service: step starts a peer shared by all.
  setup:
    - run:
        shell: true
        command: go build -o ${suitedir}/mytool ./cmd/mytool

scenarios:
  - name: every scenario runs the binary built once
    steps:
      - run:
          command: ${suitedir}/mytool --version
      - assert:
          exit_code: 0
```

Full spec: [suite_setup](../examples/suite_setup.atago.yaml)

## Hand a suite-wide service's address to every scenario

```yaml
version: "1"
suite:
  name: offline registry
  setup:
    # The port is ephemeral, so the address cannot be written in the spec — the
    # process publishes it, and `ready.store` captures what it wrote.
    - service:
        name: registry
        command: "myregistry --addr 127.0.0.1:0 --addr-file addr.txt"
        ready:
          file: addr.txt
          store: registry_addr
          timeout: 10s
  env:
    # Every scenario receives this, resolved once setup has run.
    MYTOOL_REGISTRY: "http://${registry_addr}"

scenarios:
  - name: the CLI talks to the stub registry
    steps:
      - run:
          command: mytool pull demo
      - assert:
          exit_code: 0
```

This is the shape that otherwise forces a shell wrapper around `atago run`:
start the server, poll for its address, `export` it, then invoke atago. Suite
setup already has the service and the `ready.store` capture; `suite.env` is what
carries the captured value the rest of the way.

A value that cannot resolve is never passed on as the literal text `${name}`. A
child process does not fail on that — it *uses* it, and the resulting error
arrives from the tool under test, layers away from the typo. So a scenario whose
env references an undefined name fails before it starts, naming the key, the
reference, and the names that ARE defined; and a setup child simply does not
receive an entry yet whose value the running step is still producing. Write
`$${name}` when you want the literal text.

Full spec: [suite_env_from_setup](../examples/suite_env_from_setup.atago.yaml)

## Track a known bug with an expected-failure spec

```yaml
version: "1"
suite:
  name: known bugs

scenarios:
  - name: DATE_ADD should clamp a month-end rollover
    expect_fail:
      reason: "the dialect layer normalizes Feb 31 forward instead of clamping"
      issue: "https://github.com/example/upstream/issues/123"
    steps:
      - run:
          command: mytool --sql "SELECT DATE_ADD('2026-01-31', INTERVAL 1 MONTH)"
      - assert:
          stdout:
            contains: "2026-02-28"   # what it SHOULD print once the bug is fixed
```

The usual fate of a spec that documents a bug you have not fixed yet is exile: a
second directory and a second runner script, kept out of CI so the suite stays
green. That directory rots. Nothing executes it, so a spec that stops even
*loading* is invisible, and "the upstream fix landed" gets discovered only when
someone remembers to run it by hand.

`expect_fail:` keeps the spec in the suite:

| It | Verdict | Run |
|----|---------|-----|
| fails | **XFAIL** | green — the reproduction keeps running on every commit |
| passes | **XPASS** | **red** — the bug is fixed; promote the scenario |
| errors | **ERROR** | red — the spec could not run at all |

That last row is the one that makes this safe to put in CI. `expect_fail` says
"the program gives the wrong answer", not "the spec cannot run", so a missing
binary or a broken command is still an error — folding it into XFAIL is exactly
how the exiled directory rotted.

When it turns red with XPASS, the fix has landed: delete `expect_fail:` so the
scenario becomes an ordinary guarantee, and close the issue. `--allow-xpass`
keeps the run green while you do. `reason` is required — an expected failure with
no stated reason cannot be told apart from a test somebody gave up on — and
`issue` is what makes the XPASS message actionable.

Every format carries the verdict in its own vocabulary. The console prints an
XFAIL/XPASS block with the reason and the issue; JSON records `status: "xfail"` /
`"xpass"` plus an `expect_fail` object, and keeps an XFAIL out of `failures[]`;
TAP uses the `# TODO` directive both ways (`not ok … # TODO` for an XFAIL,
`ok … # TODO` for the unexpected success); JUnit reports an XFAIL as `<skipped>`
and an XPASS as `<failure>`; GitHub Actions gets a notice and an error
annotation. Under `--allow-xpass` every failure-level signal moves together with
the exit code — JSON drops it from `failures[]`, JUnit reports no `<failure>`,
and GHA warns instead of erroring — so no dashboard shows a failed test for a
green build.

Full spec: [expect_fail](../examples/expect_fail.atago.yaml)

## Run a scenario only where it can pass

```yaml
version: "1"
suite:
  name: gating

scenarios:
  - name: skipped on windows
    skip:
      os: windows
    steps:
      - run:
          command: mytool daemon --check
      - assert:
          exit_code: 0

  - name: needs docker on the host
    only:
      command: "docker info"    # runs only when the probe exits 0
    steps:
      - run:
          command: mytool up
      - assert:
          exit_code: 0

  - name: tagged for --tag smoke / --skip-tag slow selection
    tags: [smoke]
    steps:
      - run:
          command: mytool --version
      - assert:
          exit_code: 0
```

Full spec: [select_skip_only](../examples/select_skip_only.atago.yaml)

## Run the same scenario over many inputs

```yaml
version: "1"
suite:
  name: matrix

scenarios:
  - name: "converts ${input} to ${format}"
    # One template scenario expands into one concrete scenario per row.
    matrix:
      - { input: photo.png, format: jpeg }
      - { input: photo.png, format: webp }
      - { input: icon.gif,  format: png }
    steps:
      - run:
          command: mytool convert --format ${format} ${input} out.${format}
      - assert:
          exit_code: 0
          # Matrix variables expand in paths; the conversion keeps dimensions.
          image:
            path: out.${format}
            width: 640
            height: 480
```

Full spec: [matrix](../examples/matrix.atago.yaml)

## Let atago generate the inputs

```yaml
version: "1"
suite:
  name: generated inputs

scenarios:
  - name: parsing never crashes, whatever the argument is
    # Instead of listing the inputs, declare their SHAPE: one instance runs per
    # generated row, with the row seeded as ${name} exactly as a matrix row is.
    # The kinds are int, bool, digits, alpha, alphanumeric, ascii and unicode,
    # or a fixed set with one_of. `runs:` defaults to 10.
    forall:
      vars:
        # `examples:` are values always tried, ahead of everything generated:
        # the inputs that broke the tool once, which are never a boundary of any
        # generator. They count toward `runs` and are used as written.
        text: {type: ascii, min: 0, max: 40, examples: ["--", "a b"]}
      runs: 8
    steps:
      # Generated text goes in through stdin, env, or a fixture: those channels
      # have no quoting rules, so the program receives the value as itself.
      - run:
          command: mytool parse
          stdin: "${text}"
      - assert:
          # The claim is not "it works" — it is that the tool answers rather
          # than crashing: a parse error is exit 1, a panic is not.
          exit_code:
            in: [0, 1]
          stderr:
            not_contains: "panic"

  - name: "the ${fmt} output format is accepted"
    # A fixed set is a generator too. Rows are deduplicated, so these three
    # choices are three scenarios however large `runs:` is, and referencing the
    # variable in the name makes each instance read like a test of its own.
    forall:
      vars:
        fmt: {one_of: [json, yaml, text]}
    steps:
      - run:
          command: mytool export --format ${fmt}
      - assert:
          exit_code: 0
```

The values are drawn from the spec's own seed rather than from the clock, so this is a property test that still behaves like a spec: the same file tests the same inputs on every machine and in every run, `atago list` shows them before anything runs, and a failing instance names its input — `parsing never crashes [text=a b|c]` — which is the reproduction. Bumping `seed:` is how you ask for a different draw; pinning an input you want tested forever is a `matrix:` row, not a generator.

Boundary values come first: the shortest and longest string, the ends of an integer range, both booleans, every choice. A run of eight instances therefore spends its first two on the empty argument and the longest one, which is where a CLI usually breaks.

When an instance fails an assertion, atago reruns it with smaller inputs and reports the smallest one that fails at the same step and assertion: a string cut to its minimum length, to a half, or by one character; an int moved toward 0 (or the range bound nearest to it); `true` to `false`; a choice to an earlier one. One variable changes at a time, and every candidate stays inside the variable's own `min`/`max`. The instance keeps its original name, so `--filter` and `--rerun-failed` still find it, and the report prints the smallest values quoted, ready to paste into `examples:`:

```text
  Smallest failing input (9 shrink runs):
    text: "a|" (generated: "q~a|7 x")
  Add these values to the variables' forall examples: to keep them as regression inputs.
```

Shrinking spends at most 100 extra runs per failing instance and says when that cap stopped it. A candidate that errors, times out, or fails a different assertion does not count as a smaller failure. It is skipped under `--repeat`, `--retry-failed`, and `--update-snapshots`, and for `expect_fail` scenarios.

Full spec: [forall](../examples/forall.atago.yaml)

## Capture a value in one step and reuse it

```yaml
version: "1"
suite:
  name: capture and reuse

scenarios:
  - name: create a resource, then inspect it by id
    steps:
      - run:
          command: mytool create --json
      # Capture from stdout by JSONPath (or regex with matches:, or a whole
      # trimmed value with trim: true); later steps use ${id}.
      - store:
          name: id
          from:
            stdout:
              json:
                path: "$.id"
      - run:
          command: mytool show ${id}
      - assert:
          exit_code: 0
          stdout:
            contains: ${id}
```

Full spec: [store_and_variables](../examples/store_and_variables.atago.yaml)

## Isolate the test from the host environment

```yaml
version: "1"
suite:
  name: hermetic

scenarios:
  - name: config comes from the sandboxed home, not the host
    steps:
      # clear_env starts the child from an empty environment; pass_env
      # re-admits an allowlist. sandbox_home points HOME and the XDG dirs at a
      # fresh ${workdir}/.atago-home, so ~/.config reads/writes are isolated.
      - run:
          command: mytool config set theme dark
          clear_env: true
          pass_env: [PATH]
          sandbox_home: true
      - run:
          command: mytool config get theme
          clear_env: true
          pass_env: [PATH]
          sandbox_home: true
      - assert:
          exit_code: 0
          stdout:
            contains: dark
      # The sandboxed home is a normal workdir path, so file asserts reach it.
      - assert:
          file:
            path: .atago-home/.config/mytool/config.yaml
            contains: "theme: dark"
```

Full spec: [hermetic_env](../examples/hermetic_env.atago.yaml)

On Linux, macOS and the BSDs `sandbox_home` also points `XDG_RUNTIME_DIR` at
`${workdir}/.atago-runtime` (mode 0700) and leaves the inherited
`DBUS_SESSION_BUS_ADDRESS` out, so a login that stores a token through the
Secret Service, a desktop notification, or a single-instance hand-off does not
find your session through that variable. An `env:` the spec writes (on the
step, the scenario, the suite, or in `defaults`) can still set it, and atago
warns (ATG2111) at that key unless the value mentions `${workdir}`. A
socket or lock a program keeps in `.atago-runtime` is not part of a
`changes:` delta unless an entry names a path under it.
Withholding the variable is not a
wall around the bus: with `DISPLAY` kept, a D-Bus client on X11 can read the
address from the display (the `_DBUS_SESSION_BUS_ADDRESS` property of the root
window), and on macOS a launchd-aware client can ask launchd for it.
`DISPLAY` and `WAYLAND_DISPLAY` stay, for specs that drive a clipboard or a
window; setting them to `""` in `env:` gives them empty values, which keeps an
X11 client off the display. A
service takes the same key (`services[].sandbox_home`, or
`defaults.service.sandbox_home`), so a server started for the scenario does not
read or write your `~/.config` either.

## Pin the help and misuse contract

`--help` and error handling for wrong invocations are user-facing behavior like
any other — and the cheapest place to catch an accidentally renamed subcommand
or a usage message that stopped naming the offending flag:

```yaml
version: "1"
suite:
  name: usage contract

scenarios:
  - name: --help documents every advertised subcommand
    steps:
      - run:
          command: mytool --help
      - assert:
          exit_code: 0
          stdout:
            contains:
              - "Usage:"
              - convert
              - inspect
          stderr:
            empty: true

  - name: an unknown flag fails loudly and names itself
    steps:
      - run:
          command: mytool --no-such-flag
      - assert:
          exit_code: 2                  # or `not: 0` if the code is not pinned
          stderr:
            contains: --no-such-flag    # the user learns WHAT was wrong
          stdout:
            empty: true                 # usage errors do not pollute stdout
```

Full spec: [run_and_assert](../examples/run_and_assert.atago.yaml)

## Test a CLI that reads environment variables

Set the variable on the step to test the override; use `clear_env` to prove
the documented default applies when nothing is set — otherwise a value
exported in your own shell can silently satisfy the test:

```yaml
version: "1"
suite:
  name: env config

scenarios:
  - name: the environment override wins
    steps:
      - run:
          command: mytool config show
          env:
            MYTOOL_PORT: "9090"
      - assert:
          exit_code: 0
          stdout:
            contains: "port: 9090"

  - name: without the variable the documented default applies
    steps:
      - run:
          command: mytool config show
          clear_env: true       # empty child environment: the default must hold
          pass_env: [PATH]      # keep only what launching the binary needs
      - assert:
          exit_code: 0
          stdout:
            contains: "port: 8080"
```

Full spec: [extend_host_env](../examples/extend_host_env.atago.yaml), [hermetic_env](../examples/hermetic_env.atago.yaml)

## Mask secrets in reports and snapshots

Name the variables under `secrets:` and every occurrence of their VALUES
renders as `***` in output, reports, and snapshots — so a CI token can drive a
test without ever being committed to a golden file or leaked in a failure log:

```yaml
version: "1"
suite:
  name: secret hygiene

secrets:
  - API_TOKEN               # env var names; the values get masked everywhere

scenarios:
  - name: the token drives the run but never appears in output
    steps:
      - run:
          shell: true
          command: mytool sync --verbose    # verbose mode echoes the token
      - assert:
          exit_code: 0
          stdout:
            contains: "token=***"   # masking replaced the raw value — seeing
                                    # the placeholder proves it was substituted
```

## Test a REPL

An `expect` waits for the transcript to match before the next `send` types, so
the session stays in lockstep with the program — and each `expect` scans only
past the previous match, so a recurring prompt waits for its NEXT occurrence:

```yaml
version: "1"
suite:
  name: repl

scenarios:
  - name: the REPL evaluates input and exits cleanly on EOF
    steps:
      - pty:
          command: mytool repl
          timeout: 20s
          session:
            - expect: ">>> "            # the first prompt
            - send: "1 + 2\n"
            - expect: "3"
            - expect: ">>> "            # the NEXT prompt, after the result
            - send: { key: ctrl-d }     # EOF ends the session
      - assert:
          exit_code: 0
          stdout:
            contains: "3"
```

Full spec: [pty](../examples/pty.atago.yaml), [pty_portable](../examples/pty_portable.atago.yaml)

## Prove a command is idempotent

Run it twice and pin the second run's workdir delta to nothing. `changes:`
fields are exhaustive, so empty lists assert "created nothing, modified
nothing" — a per-file `exists:` check cannot say that:

```yaml
version: "1"
suite:
  name: idempotency

scenarios:
  - name: running init twice changes nothing the second time
    steps:
      - run:
          command: mytool init --dir out
      - run:
          command: mytool init --dir out
      - assert:
          exit_code: 0
          changes:
            created: []     # the second run created nothing...
            modified: []    # ...rewrote nothing...
            deleted: []     # ...and removed nothing
```

Full spec: [changes](../examples/changes.atago.yaml)

## Assert output whose order is not guaranteed

```yaml
version: "1"
suite:
  name: order-insensitive output

scenarios:
  - name: the listing has these entries, in whatever order
    steps:
      - run:
          command: mytool list
      - assert:
          # permutation_of compares LINES as a multiset: the same lines, in any
          # order. `equals` would pin an order the tool never promised, and
          # three `contains` matchers would also pass on a fourth entry nobody
          # expected.
          stdout:
            permutation_of: "alpha\nbeta\ngamma"

  - name: --parallel changes the order and nothing else
    steps:
      # The metamorphic shape: run, remember the output, run again with the
      # input transformed in a way that must not change the result, and state
      # the relation between the two outputs.
      - run:
          command: mytool list
      - store:
          name: serial
          from:
            stdout:
              trim: true
      - run:
          command: mytool list --parallel 8
      - assert:
          stdout:
            permutation_of: "${serial}"

  - name: a filter only ever removes lines
    steps:
      - run:
          command: mytool list --filter active
      - assert:
          # subset_of is the relation a filtering flag satisfies: every line was
          # already in the reference, which may have lines the filtered run does
          # not. A line printed twice still needs two in the reference, so a
          # filter that accidentally duplicates a row is a failure.
          stdout:
            subset_of: "${serial}"
```

Both relations compare lines, not bytes: CRLF is folded the way every stream text matcher folds it, one trailing newline is not a line, and everything else — a blank line in the middle, the spaces at the start of a line — is kept as it is. They pin the whole stream, so they are used on their own rather than beside another matcher, and a failure names the difference in both directions: the lines that were missing and the lines that appeared without a counterpart.

Full spec: [run_and_assert](../examples/run_and_assert.atago.yaml)

## Prove the same input gives the same output

```yaml
version: "1"
suite:
  name: determinism

scenarios:
  - name: the report is byte-identical on every run
    steps:
      - run:
          command: mytool inspect data.csv --format json
          deterministic: {}          # 2 runs, comparing stdout and exit_code
      - assert:
          exit_code: 0
          stdout:                    # the asserts describe the FIRST run
            json:
              path: "$.rows"
              equals: 3

  - name: a failure is stable too
    steps:
      - run:
          command: mytool inspect no-such-file
          deterministic:
            runs: 3                  # capped at 10 — more is a benchmark
            compare: [exit_code, stderr]
      - assert:
          exit_code:
            not: 0
```

Nondeterministic-but-passing output is the bug every other assertion misses: a
column order that leaks map iteration, an unsorted listing, a JSON object whose
keys move. Each run satisfies the same loose matchers, so `--repeat` sees no
instability at all — and the only cheap oracle is comparing one run's bytes
against the next's, which specs used to spell as
`cmd > one && cmd > two && cmp one two` inside a shell step. A mismatch fails
the step with a unified diff between the runs, so you see *which* field moved.

`stderr` is opt-in because progress output legitimately carries timings. The
reruns add a claim; they do not change what the step means — assertions,
`store`, snapshots, and `changes:` all still describe run 1.

One honest caveat: this is only meaningful for an **effectively read-only**
command. One that appends to a log, consumes its input, or rewrites a file in
place is *expected* to differ the second time; when a rerun changes the workdir,
the failure hint says so instead of sending you after a map-order bug you do not
have. `retry:` is refused next to it — retry re-runs until the answer changes,
which is the opposite claim.

Full spec: [deterministic](../examples/deterministic.atago.yaml)

## Compare two implementations of the same command

Capture the reference output with `store:`, then assert the other path
produces exactly the same bytes — an oracle test for a rewrite, a `--fast`
flag, or an optimization that must not change behavior:

```yaml
version: "1"
suite:
  name: differential

scenarios:
  - name: the fast engine matches the classic engine byte for byte
    steps:
      - fixture:
          path: scene.json
          content: |
            {"width": 4, "height": 4, "shapes": ["box"]}
      - run:
          command: mytool render --engine classic scene.json
      - store:
          name: reference
          from:
            stdout:
              trim: true
      - run:
          command: mytool render --engine fast scene.json
      - assert:
          exit_code: 0
          stdout:
            equals: ${reference}
```

Full spec: [store_and_variables](../examples/store_and_variables.atago.yaml)

## Pin the version and completion contracts

`--version` output is an interface: release tooling greps it, bug reports quote
it. Pin its shape with a regex, and check the completion script actually
mentions your subcommands:

```yaml
version: "1"
suite:
  name: version contract

scenarios:
  - name: --version prints a semver on one line
    steps:
      - run:
          command: mytool --version
      - assert:
          exit_code: 0
          stdout:
            matches: '^mytool \d+\.\d+\.\d+'

  - name: shell completion covers every subcommand
    steps:
      - run:
          command: mytool completion bash
      - assert:
          exit_code: 0
          stdout:
            contains:
              - convert
              - inspect
```

Full spec: [run_and_assert](../examples/run_and_assert.atago.yaml)

## Simulate API failures offline

A `mock_servers:` route can answer anything — a 500, a 429, malformed JSON —
so the error paths of an API-client CLI become deterministic tests instead of
"hope the staging server is down today":

```yaml
version: "1"
suite:
  name: api failure modes

scenarios:
  - name: a 500 from the API surfaces as a clean CLI error
    mock_servers:
      - name: api
        routes:
          - method: GET
            path: /v1/data
            status: 500
            body: internal error
    steps:
      - run:
          command: mytool fetch --endpoint ${api.url}/v1/data
      - assert:
          exit_code: 1
          stderr:
            contains: "500"      # the CLI reports the upstream status...
          stdout:
            empty: true          # ...and writes nothing it would have to undo
      # The CLI called once — it did not hammer a failing endpoint.
      - assert:
          mock:
            name: api
            path: /v1/data
            method: GET
            count: 1
```

Full spec: [mock_server](../examples/mock_server.atago.yaml)

## Test a download command offline

Serve the payload from a mock route, let the CLI download it, and compare the
written file against the same bytes shipped as a fixture:

```yaml
version: "1"
suite:
  name: download

scenarios:
  - name: fetch writes exactly the served bytes
    mock_servers:
      - name: files
        routes:
          - method: GET
            path: /release/tool.bin
            body: "binary-payload-v1"
    steps:
      - fixture:
          path: expected.bin
          content: "binary-payload-v1"
      - run:
          command: mytool fetch ${files.url}/release/tool.bin --out tool.bin
      - assert:
          exit_code: 0
          file:
            path: tool.bin
            equals_file: expected.bin   # byte-for-byte, no normalization
```

Full spec: [mock_server](../examples/mock_server.atago.yaml)

## Verify server state after the CLI acts

When the CLI's job is to change a server (deploy, publish, upload), assert the
server afterwards — an `http:` step queries it directly, as an observer:

```yaml
version: "1"
suite:
  name: server side effects

runners:
  api:
    type: http
    base_url: http://127.0.0.1:8080

scenarios:
  - name: publish makes the article visible over HTTP
    services:
      - name: server
        command: mytool serve --port 8080
        ready:
          file: server.pid
          timeout: 10s
    steps:
      - fixture:
          path: draft.md
          content: "# Hello"
      - run:
          command: mytool publish draft.md
      - assert:
          exit_code: 0
      - http:
          runner: api
          method: GET
          path: /articles/hello
      - assert:
          status: 200
          header:
            name: Content-Type
            contains: application/json
          body:
            json:
              path: "$.title"
              equals: Hello
```

Full spec: [services](../examples/services.atago.yaml), [http](../examples/http.atago.yaml)

## Send output streams to files

For output too large or too binary to inline, redirect each stream to a file
and use file assertions — the same matchers, applied at rest:

```yaml
version: "1"
suite:
  name: stream redirects

scenarios:
  - name: the export lands in the file, diagnostics stay on stderr
    steps:
      - run:
          command: mytool export --all
          stdout_to: export.csv
          stderr_to: warnings.log
      - assert:
          exit_code: 0
          file:
            path: export.csv
            contains: "id,name,role"
      - assert:
          file:
            path: warnings.log
            contains: "skipped 2 archived records"
```

Full spec: [shell_and_redirect](../examples/shell_and_redirect.atago.yaml)

## Test a TUI that keeps stdout clean

A well-behaved interactive tool draws its interface on stderr and reserves
stdout for the value it was asked to produce, so `mytool pick > chosen.txt`
both shows the UI and yields a pipeable result. Both halves are one contract,
and one pty step asserts them together: redirect stdout to a file, drive the UI
through `expect_screen` (which reads the rendered terminal, so it still sees
the interface), and assert on the file afterwards:

```yaml
version: "1"
suite:
  name: tui stdout split

scenarios:
  - name: the picker paints on stderr and prints only the choice
    skip:
      os: windows
    steps:
      # shell: true is what makes `>` a redirect; the UI keeps painting on the
      # pty because it goes to stderr.
      - pty:
          shell: true
          command: mytool pick > chosen.txt
          cols: 80
          rows: 24
          session:
            - expect_screen:
                contains: "Select an item"
                stable_for: 100ms
            - send: {key: down}
            - send: {key: enter}
      - assert:
          exit_code: 0
          # Only the choice reached the pipeline: no menu, no redraws.
          file:
            path: chosen.txt
            equals_bytes: "second\n"
```

Quitting without choosing is the other half of the contract — the same spec
with `send: "q"` and `file: {path: chosen.txt, equals_bytes: ""}` proves nothing of
the interface leaked into stdout.

Full spec: [pty_stdout_split](../examples/pty_stdout_split.atago.yaml)

## Ship binary test data with fixtures

`content:` carries text; `base64:` carries exact bytes; `from:` copies a real
file committed next to the spec; `mode:` pins permissions. Pick by what the
input is, not by what is easiest to paste:

```yaml
version: "1"
suite:
  name: fixture sources

scenarios:
  - name: a real sample file drives the parser
    steps:
      - fixture:
          path: sample.dat
          from: testdata/sample.dat     # committed beside the spec
      - fixture:
          path: header.bin
          base64: iVBORw0KGgo=          # exact bytes, safe for any content
      - fixture:
          path: run.sh
          content: "#!/bin/sh\necho ok\n"
          mode: "0755"                  # executable fixture
      - run:
          command: mytool inspect sample.dat
      - assert:
          exit_code: 0
```

Full spec: [files_and_fixtures](../examples/files_and_fixtures.atago.yaml)

## Test how the CLI treats symlinks

A `symlink:` fixture creates the link inside the isolated workdir, so
follow/no-follow behavior is testable without touching the host filesystem:

```yaml
version: "1"
suite:
  name: symlinks

scenarios:
  - name: the scanner follows links to files but reports the link path
    skip:
      os: windows      # symlink creation needs privileges on Windows
    steps:
      - fixture:
          path: real.txt
          content: "payload"
      - fixture:
          path: link.txt
          symlink: real.txt
      - run:
          command: mytool scan link.txt
      - assert:
          exit_code: 0
          stdout:
            contains: link.txt      # reported under the name it was given
```

A link the command itself creates is part of the workdir delta, so `changes:`
pins it like any other path — including the negative case, where `created: []`
proves the run planted no link at all:

```yaml
version: "1"
suite:
  name: install links

scenarios:
  - name: the installer links bin/tool and touches nothing else
    skip:
      os: windows
    steps:
      - run:
          command: mytool install
      - assert:
          exit_code: 0
          changes:
            created: [bin/tool]   # the symlink itself, by the path it was given
            modified: []
            deleted: []
```

A symlink is compared by the target it names, never by the content behind it:
retargeting a link is a modification, and writing through a link is a
modification of the target file, not of the link.

Full spec: [files_and_fixtures](../examples/files_and_fixtures.atago.yaml)

## Test freshness logic with fixture timestamps

`mtime:` backdates a fixture, so "rebuild only what changed" logic has a
deterministic stale file to react to — no `sleep`, no clock games:

```yaml
version: "1"
suite:
  name: freshness

scenarios:
  - name: a stale output is rebuilt, a fresh one is left alone
    steps:
      - fixture:
          path: src/page.md
          content: "# v2"
      - fixture:
          path: out/page.html
          content: "<h1>v1</h1>"
          mtime: "2020-01-01T00:00:00Z"   # older than the source
      - run:
          command: mytool build
      - assert:
          exit_code: 0
          changes:
            modified:
              - out/page.html     # rebuilt — and nothing else was touched
            created: []
            deleted: []
```

Full spec: [files_and_fixtures](../examples/files_and_fixtures.atago.yaml), [changes](../examples/changes.atago.yaml)

## Prove the tool is binary-safe

Feed exact bytes on stdin, capture stdout to a file, and compare against the
expected bytes — any CRLF mangling, encoding pass, or stray log line breaks
the equality:

```yaml
version: "1"
suite:
  name: binary safety

scenarios:
  - name: pass-through preserves every byte
    steps:
      - fixture:
          path: expected.bin
          base64: AAEC/wDerg==
      - run:
          command: mytool passthrough
          stdin:
            base64: AAEC/wDerg==
          stdout_to: got.bin
      - assert:
          exit_code: 0
          file:
            path: got.bin
            equals_file: expected.bin
```

Full spec: [stdin](../examples/stdin.atago.yaml), [files_and_fixtures](../examples/files_and_fixtures.atago.yaml)

## Test the empty-input boundary

Empty file, empty stdin: the classic crash sites. Decide what the contract IS
(error? empty output? default?), then pin it:

```yaml
version: "1"
suite:
  name: empty inputs

scenarios:
  - name: an empty file is a clean no-op, not a crash
    steps:
      - fixture:
          path: empty.csv
          content: ""
      - run:
          command: mytool convert empty.csv out.json
      - assert:
          exit_code: 0
          stdout:
            contains: "0 records"
          file:
            path: out.json
            contains: "[]"

  - name: empty stdin fails with a pointer to --help
    steps:
      - run:
          command: mytool convert
          stdin: ""
      - assert:
          exit_code: 2
          stderr:
            contains: "no input"
```

Full spec: [stdin](../examples/stdin.atago.yaml)

## Prove multibyte text survives

Round-trip text that breaks naive byte handling — CJK, emoji, combining marks —
and require exact equality, not just "contains":

```yaml
version: "1"
suite:
  name: multibyte

scenarios:
  - name: unicode passes through unchanged
    steps:
      - run:
          command: mytool echo
          stdin: "café 😀 日本語\n"
      - assert:
          exit_code: 0
          stdout:
            equals: "café 😀 日本語\n"
```

Full spec: [stdin](../examples/stdin.atago.yaml)

## Test TTY detection

Many CLIs render progress bars on a terminal but plain lines when piped. Both
branches are contracts; `pty:` runs the real-terminal one, `run:` the piped one:

```yaml
version: "1"
suite:
  name: tty detection

scenarios:
  - name: a terminal gets the interactive rendering
    steps:
      - pty:
          command: mytool export --all
      - assert:
          exit_code: 0
          stdout:
            contains: "%"          # the progress indicator drew

  - name: a pipe gets plain machine-readable lines
    steps:
      - run:
          command: mytool export --all
      - assert:
          exit_code: 0
          stdout:
            not_matches: "[%\\r]"  # no progress art in piped output
```

Full spec: [pty](../examples/pty.atago.yaml)

## Inspect an archive the CLI produced

No archive assertion exists (yet) — list the archive with a real tool and
assert on the listing, which pins the member paths:

```yaml
version: "1"
suite:
  name: archives

scenarios:
  - name: the bundle contains exactly the advertised layout
    skip:
      os: windows     # relies on tar being on PATH
    steps:
      - run:
          command: mytool bundle --out dist.tar.gz
      - assert:
          exit_code: 0
      - run:
          shell: true
          command: tar -tzf dist.tar.gz
      - assert:
          exit_code: 0
          stdout:
            contains:
              - dist/bin/mytool
              - dist/LICENSE
            not_contains:
              - .git
```

Full spec: [shell_and_redirect](../examples/shell_and_redirect.atago.yaml)

## Test the unreadable-input failure mode

A `mode: "0000"` fixture is a file the CLI cannot open — the permission-denied
path becomes reproducible instead of needing a root-owned file on the host:

```yaml
version: "1"
suite:
  name: permission errors

scenarios:
  - name: an unreadable input names the file and fails cleanly
    skip:
      os: windows       # POSIX permission semantics
    steps:
      - fixture:
          path: locked.txt
          content: "cannot read me"
          mode: "0000"
      - run:
          command: mytool convert locked.txt out.txt
      - assert:
          exit_code: 2
          stderr:
            contains: locked.txt
          file:
            path: out.txt
            exists: false
```

Full spec: [files_and_fixtures](../examples/files_and_fixtures.atago.yaml)

## Run the command from a subdirectory

Config discovery, path resolution, and "am I inside a project?" checks all
depend on the working directory. `cwd:` runs the step from a subdirectory of
the isolated workdir:

```yaml
version: "1"
suite:
  name: working directory

scenarios:
  - name: the tool finds the project root from a nested directory
    steps:
      - fixture:
          path: mytool.yaml
          content: "name: demo"
      - fixture:
          path: src/deep/keep.txt
          content: ""
      - run:
          command: mytool status
          cwd: src/deep
      - assert:
          exit_code: 0
          stdout:
            contains: "project: demo"   # found the root two levels up
```

Full spec: [run_and_assert](../examples/run_and_assert.atago.yaml)

## Write one spec that runs on all three OSes

Prefer direct argv commands (no shell) so quoting is identical everywhere; use
`shell: true` only for shell builtins, and gate genuinely POSIX-only scenarios
instead of letting them fail on Windows:

```yaml
version: "1"
suite:
  name: portable

scenarios:
  - name: the core contract holds everywhere
    steps:
      # Direct execution: no /bin/sh vs cmd.exe quoting differences exist.
      - run:
          command: mytool convert input.txt
      - assert:
          exit_code: 0
          # contains/matches don't care about \n vs \r\n line endings within
          # a line; avoid asserting exact multi-line blocks with equals here.
          stdout:
            contains: "wrote output.txt"

  - name: the POSIX-only part is gated, not broken
    skip:
      os: windows
    steps:
      - run:
          shell: true
          command: 'test -x output.txt || echo not executable'
      - assert:
          stdout:
            contains: not executable
```

Full spec: [pty_portable](../examples/pty_portable.atago.yaml), [select_skip_only](../examples/select_skip_only.atago.yaml)

## Compare releases of your CLI with a matrix

A matrix variable can be the command itself — run the same contract against
two installed versions to catch behavior drift before shipping:

```yaml
version: "1"
suite:
  name: release comparison

scenarios:
  - name: "the convert contract holds in ${bin}"
    matrix:
      - bin: mytool-v1
      - bin: mytool-v2
    steps:
      - fixture:
          path: input.txt
          content: "hello"
      - run:
          command: ${bin} convert input.txt
      - assert:
          exit_code: 0
          file:
            path: output.txt
            contains: HELLO
```

Full spec: [matrix](../examples/matrix.atago.yaml)

## Tag scenarios and run a slice in CI

Tags split one suite into fast/slow, smoke/full, or per-feature slices —
selection happens at run time, so the spec files stay together:

```yaml
version: "1"
suite:
  name: tagged suite

scenarios:
  - name: version prints instantly
    tags: [smoke, fast]
    steps:
      - run:
          command: mytool --version
      - assert:
          exit_code: 0

  - name: a full export takes a while
    tags: [slow]
    steps:
      - run:
          command: mytool export --all
      - assert:
          exit_code: 0
```

```shell
atago run --tag smoke ./specs        # PR gate: the fast slice
atago run --skip-tag slow ./specs    # everything except the expensive ones
atago run --ci ./specs               # nightly: the whole suite
```

Full spec: [select_skip_only](../examples/select_skip_only.atago.yaml)

## Set defaults once for the whole suite

`defaults:` applies a setting to every step or scenario, so specs stop
repeating `shell: true` or a shared environment variable line by line:

```yaml
version: "1"
suite:
  name: suite defaults

defaults:
  run:
    shell: true            # every run step goes through the shell
  scenario:
    env:
      MYTOOL_NO_COLOR: "1" # every scenario gets deterministic plain output

scenarios:
  - name: steps inherit both defaults
    steps:
      - run:
          command: echo plain and shelled
      - assert:
          exit_code: 0
          stdout:
            contains: plain and shelled
```

Full spec: [defaults](../examples/defaults.atago.yaml)

## Assert a database migration's schema

Run the migration, then query the schema catalog with a `db` runner — the
bundled SQLite needs no server, and the `rows:` assertion reads the result:

```yaml
version: "1"
suite:
  name: migrations

runners:
  store:
    type: db
    dsn: sqlite:${workdir}/app.db

scenarios:
  - name: migrate creates the promised tables
    steps:
      - run:
          command: mytool migrate --db app.db
      - assert:
          exit_code: 0
      - query:
          runner: store
          sql: "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"
      - assert:
          rows:
            json:
              - { path: "$[0].name", equals: jobs }
              - { path: "$[1].name", equals: users }
```

Full spec: [db](../examples/db.atago.yaml)

## Run the CLI on a remote host over SSH

An `ssh` runner executes run steps on another machine — for a CLI whose job is
provisioning or deployment, the remote is where the observable behavior lives:

```yaml
version: "1"
suite:
  name: remote

runners:
  box:
    type: ssh
    host: staging.example.com
    user: deploy
    key_file: ~/.ssh/id_ed25519
    known_hosts: ~/.ssh/known_hosts

scenarios:
  - name: deploy leaves the service running on the box
    steps:
      - run:
          command: mytool deploy --target staging
      - assert:
          exit_code: 0
      - run:
          runner: box
          command: systemctl is-active myservice
      - assert:
          exit_code: 0
          stdout:
            contains: active
```

Full spec: [ssh](../examples/ssh.atago.yaml)

## Check a gRPC dependency after the CLI acts

A `grpc:` step calls a method through server reflection — use it to observe
the state your CLI was supposed to change:

```yaml
version: "1"
suite:
  name: grpc side effects

runners:
  registry:
    type: grpc
    target: localhost:50051

scenarios:
  - name: register makes the entry queryable over gRPC
    steps:
      - run:
          command: mytool register --name demo
      - assert:
          exit_code: 0
      - grpc:
          runner: registry
          method: registry.v1.Registry/Get
          json:
            name: demo
      - assert:
          grpc_status: 0
      - assert:
          message:
            json:
              path: "$.entry.name"
              equals: demo
```

Full spec: [grpc](../examples/grpc.atago.yaml)

## Verify a generated page in a real browser

A `cdp:` step drives headless Chrome — when the CLI generates or serves HTML,
assert what a browser actually renders, not just what the bytes contain:

```yaml
version: "1"
suite:
  name: browser verification

runners:
  web:
    type: browser

scenarios:
  - name: the built site renders its title
    services:
      - name: server
        command: mytool serve --dir site --port 8080
        ready:
          file: server.pid
          timeout: 10s
    steps:
      - run:
          command: mytool build --out site
      - assert:
          exit_code: 0
      - cdp:
          runner: web
          actions:
            - navigate: http://127.0.0.1:8080/
            - wait_visible: h1
            - text: h1
      - assert:
          value:
            contains: Welcome
```

To test a phone-width layout, configure device metrics on the runner and use
an ordered `viewport` action when the same session needs a different size:

```yaml
version: "1"
suite: {name: phone viewport}
runners:
  web:
    type: browser
    viewport: {width: 390, height: 844}
scenarios:
  - name: phone at twice the pixel density
    mock_servers:
      - name: page
        routes:
          - method: GET
            path: /page.html
            header: {Content-Type: text/html}
            body: '<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><body style="margin:0">phone</body>'
    steps:
      - cdp:
          runner: web
          actions:
            - viewport: {width: 390, height: 844, device_scale_factor: 2, mobile: true}
            - navigate: '${page.url}/page.html'
            - eval: window.innerWidth
            - screenshot: {path: phone.png}
      - assert: {value: {equals: '390'}}
      - assert: {image: {path: phone.png, width: 780}}
```

`viewport` uses CDP `Emulation.setDeviceMetricsOverride`, so it can emulate
widths below Chrome's minimum window width; `browser_args: [window-size=390,844]`
does not reliably do that. Width and height are required CSS pixel dimensions
(1–10000000). The optional `device_scale_factor` is finite and positive
(default 1), and `mobile` defaults to false. Omitting `viewport` preserves
Chrome's default metrics. Sharing the mapping between runner configuration and
the action keeps initial sizing and later resizing consistent with the existing
ordered CDP actions.

The runner applies its metrics before the first action. A `viewport` action
replaces all four metrics and persists across subsequent CDP steps in that
scenario; omitted optional fields return to their defaults. This lets one
session exercise responsive layout changes without restarting Chrome.
`mobile: true` enables mobile layout behavior, not user-agent or touch emulation.
Mobile pages need `<meta name="viewport" content="width=device-width, initial-scale=1">`
to use the device width instead of Chrome's wider mobile layout viewport.
Full-page screenshots include overflowing content: for a page without horizontal
overflow, PNG width is CSS width times `device_scale_factor`.

Full spec: [browser](../examples/browser.atago.yaml)

## Lay out specs for a growing suite

One file per contract area, a shared directory per product, tags for cost.
`atago run` takes directories, so CI never lists files:

```text
specs/
  cli/
    usage.atago.yaml        # help, version, misuse exit codes
    convert.atago.yaml      # the core command, happy + failure paths
    config.atago.yaml       # env vars, config files, defaults
  server/
    serve.atago.yaml        # services: + http asserts
    publish.atago.yaml      # side effects observed over HTTP
  interactive/
    wizard.atago.yaml       # pty: sessions
```

```shell
atago run ./specs                 # everything
atago run ./specs/cli             # one area
atago run --tag smoke ./specs     # one cost slice
atago list ./specs                # what exists, without running it
```

A spec file is also documentation: `atago doc --out docs/specs.md ./specs`
renders every scenario, fixture, and expectation as Markdown — this cookbook's
sibling [real-world docs](real-world.md) are generated exactly that way.

Names carry the behavior; the background is what a reader is missing. An
optional `description:` on the suite and on a scenario supplies it, and lands
under the matching heading in the generated Markdown:

```yaml
version: "1"
suite:
  name: mytool convert
  description: |
    What the convert command guarantees for the files it is handed.

    Anything it rejects, it rejects before writing — a failed conversion never
    leaves a half-written output behind.
scenarios:
  - name: refuses a source file it cannot parse
    description: |
      Regression for the truncation bug in 0.4.0: a malformed input exited 0
      and wrote an empty file, so a pipeline downstream saw success.
    steps:
      - fixture:
          path: broken.csv
          content: "id,name\n1,\"unterminated\n"
      - run:
          command: mytool convert broken.csv --out out.json
      - assert:
          exit_code: 1
          file:
            path: out.json
            exists: false
```

Both are optional, both are prose for whoever reads the docs, and neither
changes how the spec runs. Keep the notes that are only for whoever maintains
the spec — install steps, TODOs, why a workaround is there — in YAML comments:
those stay in the file and never reach the generated page.

## Record an interactive session instead of scripting it

You don't hand-write expect/send choreography either. `record --pty` runs the
tool in a real terminal, you drive it once by hand, and the keystrokes become a
replayable `pty:` step — a password prompt turns into an `${env:...}`
placeholder instead of a recorded secret:

```shell
atago record --pty --out wizard.atago.yaml -- mytool init
```

```yaml
version: "1"
suite:
  name: recorded wizard
scenarios:
  - name: mytool init
    steps:
      - pty:
          command: mytool init
          session:
            - expect: "Project name:"
            - send: "demo\n"
            - expect: "Password:"
            - send: "${env:MYTOOL_PASSWORD}\n"   # record masked this for you
            - expect: "created demo/"
      - assert:
          exit_code: 0
```

Recording works on Linux, macOS, and Windows (ConPTY). Trim the session to the
exchanges that matter — fewer expects means less brittleness.

## Refresh snapshots when output legitimately changes

A golden file is only as good as its update workflow. When a change is
intentional, one command re-records every snapshot the spec owns; volatile
details (temp paths, UUIDs, timestamps, ports, ANSI colors) are normalized at
compare time, so refreshed goldens stay stable across machines:

```yaml
version: "1"
suite:
  name: golden workflow

scrub:
  - {pattern: 'build [0-9a-f]{8}', placeholder: 'build <HASH>'}  # your own volatiles

scenarios:
  - name: the report matches its golden
    steps:
      - run:
          command: mytool report
      - assert:
          exit_code: 0
          stdout:
            snapshot: snapshots/report.txt
```

```shell
atago run report.atago.yaml                     # fails with a colorized diff
atago snapshot update report.atago.yaml         # accept the new output
git diff snapshots/                             # review exactly what changed
```

The failure diff and the `git diff` after updating are the same review — a
snapshot turns "is this output right?" into a code-review question.

## Pin the final TUI frame with a screen snapshot

`stdout` of a pty step is the full transcript — every redraw, every spinner
frame. `screen:` asserts the RENDERED terminal instead: what a user actually
sees after cursor movement and clears are applied. Snapshot it like any text:

```yaml
version: "1"
suite:
  name: tui frame

scenarios:
  - name: the dashboard's final frame is stable
    steps:
      - pty:
          command: mytool dashboard --once
          rows: 24
          cols: 80          # pin the geometry, or the frame wraps differently
      - assert:
          screen:
            line: 1
            contains: "MYTOOL DASHBOARD"
      - assert:
          screen:
            snapshot: snapshots/dashboard_screen.txt
```

One caveat: a TUI on the alternate screen buffer restores the primary screen at
clean exit, so capture while the UI is up (`--once` style flags help) rather
than after quitting.

Full spec: [pty_screen](../examples/pty_screen.atago.yaml)

## Wait for a live TUI frame before quitting

Some TUIs restore the primary screen on exit or redraw through brief
intermediate states. `expect_screen:` waits on the current rendered frame while
the session is still alive, and `stable_for` requires it to stay matched
continuously instead of relying on a blind sleep:

```yaml
version: "1"
suite:
  name: live tui frame

scenarios:
  - name: the dashboard becomes ready before we quit it
    steps:
      - pty:
          command: mytool dashboard
          rows: 24
          cols: 80
          session:
            - expect_screen:
                contains: "Ready"
                stable_for: 100ms
            - send: "q"
      - assert:
          exit_code: 0
      - assert:
          screen:
            contains: "Summary"
```

This is cross-platform in the right way: the wait is driven by observed redraws
on the rendered screen, not a fixed sleep tuned to one OS's terminal timing.

## Prove a dry run changes nothing

`--dry-run` has exactly one contract: describe what would happen, touch
nothing. Per-file asserts cannot state the second half ("...and nothing
else"), but an all-empty `changes:` delta can — the step created, modified,
and deleted no files at all:

```yaml
version: "1"
suite:
  name: dry run

scenarios:
  - name: --dry-run reports the plan but touches nothing
    steps:
      - fixture:
          path: notes/draft.txt
          content: "keep me\n"
      - run:
          command: mytool clean --dry-run .
      - assert:
          exit_code: 0
          stdout:
            contains: "would delete notes/draft.txt"
          # The dry-run contract, stated exhaustively: no file anywhere in the
          # workdir was created, modified, or deleted.
          changes:
            created: []
            modified: []
            deleted: []
```

Full spec: [changes](../examples/changes.atago.yaml)

## Test config precedence

Every layered-config CLI documents "flag beats environment beats file", and
each layer is usually tested alone — which is exactly how precedence bugs
hide. Pin each rung against the one below it:

```yaml
version: "1"
suite:
  name: config precedence

scenarios:
  - name: the config file sets the default
    steps:
      - fixture:
          path: config.toml
          content: |
            region = "eu-west-1"
      - run:
          command: mytool region --config config.toml
          # A stray MYTOOL_REGION on the host must not leak into this rung.
          clear_env: true
          pass_env: [PATH]
      - assert:
          exit_code: 0
          stdout:
            contains: eu-west-1

  - name: an environment variable overrides the file
    steps:
      - fixture:
          path: config.toml
          content: |
            region = "eu-west-1"
      - run:
          command: mytool region --config config.toml
          clear_env: true
          pass_env: [PATH]
          env:
            MYTOOL_REGION: us-east-2
      - assert:
          exit_code: 0
          stdout:
            contains: us-east-2

  - name: a flag overrides both
    steps:
      - fixture:
          path: config.toml
          content: |
            region = "eu-west-1"
      - run:
          command: mytool region --config config.toml --region ap-northeast-1
          clear_env: true
          pass_env: [PATH]
          env:
            MYTOOL_REGION: us-east-2
      - assert:
          exit_code: 0
          stdout:
            contains: ap-northeast-1
```

Full spec: [hermetic_env](../examples/hermetic_env.atago.yaml)

## Abort a destructive command at its confirmation prompt

The "yes" branch of a destructive command gets all the attention; the safety
branch — answer no, nothing happens — is the one users bet their data on.
Drive the prompt in a real terminal and pin the delta to empty:

```yaml
version: "1"
suite:
  name: confirmation prompt

scenarios:
  - name: answering no leaves every file in place
    steps:
      - fixture:
          path: data.db
          content: "precious\n"
      - pty:
          command: mytool purge
          timeout: 10s
          session:
            # [y/N] is a regex character class — escape it.
            - expect: 'delete 1 file\? \[y/N\]'
            - send: "n\n"
      - assert:
          # Exit-code conventions for an aborted command vary; the files ARE
          # the contract, so assert those exhaustively instead.
          changes:
            created: []
            modified: []
            deleted: []
      - assert:
          file:
            path: data.db
            contains: precious
```

Full spec: [pty](../examples/pty.atago.yaml)

## Prove color output turns off

Raw ANSI escapes leaking into piped output is a classic CLI bug. Under a
`run:` step stdout already IS a pipe, so a well-behaved tool should emit no
color even before you reach for [`NO_COLOR`](https://no-color.org/):

```yaml
version: "1"
suite:
  name: color contract

scenarios:
  - name: a pipe gets no color by default
    steps:
      - run:
          command: mytool status
      - assert:
          exit_code: 0
          stdout:
            not_matches: '\x1b\['    # no CSI escape sequence anywhere

  - name: NO_COLOR is honored even where color would be forced
    steps:
      - run:
          command: mytool status --color always
          env:
            NO_COLOR: "1"
      - assert:
          exit_code: 0
          stdout:
            not_matches: '\x1b\['
```

To test the opposite branch — color IS emitted on a terminal — run the same
command under `pty:` and assert `matches: '\x1b\['`.

Full spec: [run_and_assert](../examples/run_and_assert.atago.yaml)

## Assert a generated script is executable

A scaffolder that writes hook or build scripts makes two promises: the content
and that the file can actually be run. A `file:` assert checks one property at a
time, so stack two:

```yaml
version: "1"
suite:
  name: executable bit

scenarios:
  - name: scaffold writes a runnable build script
    skip:
      os: windows        # a .sh is not runnable by name there; see below
    steps:
      - run:
          command: mytool scaffold --with-scripts
      - assert:
          exit_code: 0
          file:
            path: bin/build.sh
            executable: true
      - assert:
          file:
            path: bin/build.sh
            contains: "#!/bin/sh"
```

`executable:` answers the platform's own question. On POSIX it reads the mode
bits; on Windows there are none — Go synthesizes a mode from the read-only
attribute — so it reads the file extension against `PATHEXT`, the same rule
Windows itself uses to decide what it will run by name, and the same rule
`subject.artifact` follows when it appends `.exe` to a build output. A spec that
asserts on a name portable in both senses — `bin/build.bat`, or the `.exe` a Go
build produces — needs no OS gate at all.

Full spec: [files_and_fixtures](../examples/files_and_fixtures.atago.yaml)

## Hunt down a flaky scenario

Flakiness survives by hiding behind retries. atago's flake tooling points the
other way — it surfaces instability instead of absorbing it:

```shell
atago run --repeat 20 flaky.atago.yaml   # run each scenario 20 times; ONE bad iteration fails the run
atago run --retry-failed 2 ./specs      # retry failures; a pass-after-fail is REPORTED as flaky and still fails the run
atago run --retry-failed 2 --allow-flaky ./specs  # ...unless the instability is known and accepted here
atago run --rerun-failed ./specs        # while bisecting: re-run only what failed last time (from .atago/last-failed.json)
```

The usual culprits, and the recipe that fixes each: sleeping instead of
polling ([Poll an async result](#poll-an-async-result)), volatile output
reaching a snapshot ([Pin output with a golden
file](#pin-output-with-a-golden-file)), host environment leaking in ([Isolate
the test from the host environment](#isolate-the-test-from-the-host-environment)),
and unpinned terminal geometry in TUI tests — set `rows:`/`cols:` on the
`pty:` step so the frame cannot wrap differently between machines.

## Stop a suite at the first red verdict

A suite that takes twenty minutes has already told you what you need to know
the moment one scenario goes red. `--fail-fast` stops scheduling new scenarios
then, across every spec file in the run:

```yaml
version: "1"
suite:
  name: long suite

scenarios:
  - name: the migration applies cleanly
    steps:
      - run:
          command: mytool migrate
      - assert:
          exit_code: 0

  - name: an export of the migrated data round-trips
    steps:
      - run:
          command: mytool export --all
      - assert:
          exit_code: 0
```

```shell
atago run --fail-fast ./specs                  # stop as soon as the run is red
atago run --fail-fast --parallel 1 ./specs     # deterministic: exactly one red scenario runs
```

Red means every outcome that decides the exit code: a failed assertion, an
execution error, an **XPASS** (an `expect_fail:` scenario whose bug is fixed),
and a scenario that only passed on a retry. `--allow-flaky` and `--allow-xpass`
make those last two green again, and then they no longer stop the run.

Scenarios already in flight finish, so under `--parallel N` up to N results
still arrive after the first failure. Everything that never started is reported
as `skipped after fail-fast` rather than silently missing, which keeps the
summary's counts honest about how much of the suite actually ran. Pair it with
[`--rerun-failed`](#hunt-down-a-flaky-scenario) to replay just what stopped the
run after a fix.

## Troubleshooting

The failures every new spec hits once, and the fast way out of each.

### "executable file not found", but the command works in your shell

`command:` runs the program directly (argv) — no shell parses the line. Shell
builtins (`echo`, `cd`, `type`, and `dir` on Windows), pipes, redirects, and
globs exist only under `shell: true`. If the binary genuinely exists on PATH,
check whether the scenario cleared its environment: `clear_env: true` drops
`PATH` too, so re-admit it with `pass_env: [PATH]`.

### atago expands a `${...}` you meant literally

`${name}` is atago's own expansion syntax — stores, matrix parameters,
`${env:NAME}`, `${workdir}`. To pass a literal `${...}` through to the command
(a shell variable, a template placeholder), escape it as `$${...}`.

### The command cannot find its input files

Every scenario runs in a fresh, isolated working directory — atago does not
run your command where you launched atago. Ship each input with a `fixture:`
step and reference it relatively (or as `${workdir}/...`); do not point at
files in your repository checkout. See
[Ship binary test data with fixtures](#ship-binary-test-data-with-fixtures).

### A snapshot passes locally and fails in CI

The built-in normalizers already cover ANSI colors, temp paths, UUIDs,
timestamps, ports, and CRLF. Anything else that varies per run — build hashes,
auto-increment IDs, durations — needs a spec-wide `scrub:` rule
([Pin output with a golden file](#pin-output-with-a-golden-file)). When output
changed on purpose, `atago snapshot update` re-records and `git diff
snapshots/` is the review.

### A pty session hangs until its timeout

Three usual causes. A `send:` without a trailing `"\n"` types the text but
never presses enter. An `expect:` is a Go regex, so a prompt like `[y/N]` is a
character class until you escape it: `\[y/N\]`. And each `expect` scans only
the transcript AFTER the previous match — expecting text that appeared earlier
in the session waits forever for a second occurrence. The session dies at
`timeout` (default 30s) with the transcript in the failure, so read what the
terminal actually showed.

A fourth cause looks like the transcript disagreeing with the failure. An
`expect` does not match the terminal's echo of the `send:` before it, so
`send: "yes\n"` followed by `expect: "yes"` waits for the program to say it,
not for your own keystrokes to appear. The echoed line is in the transcript,
which is why the failure can look wrong at first glance. This is deliberate: an
expect that matched its own send would pass whether the program was listening,
busy, or already dead. Assert on something the program produces — its prompt,
its answer, its next screen. A program that prints the input back, like a REPL
echoing a command, keeps its own copy, so that still matches.

### A `screen:` assert sees a blank screen

Most full-screen TUIs use the alternate screen buffer and restore the primary
screen when they exit cleanly — so after a clean quit there is nothing left to
assert. Capture the frame while the UI is still displayed: assert before
sending the quit key, or use a `--once`-style flag that leaves output on the
primary screen.

### The run exits 2 or 3 before any scenario runs

atago's exit codes separate "your CLI failed the test" from "the test could
not run": `1` means scenarios failed, `2` means a spec did not load (YAML
syntax or schema violation — the message points at the offending key), `3`
means atago itself was misused (unknown flag, or no spec files matched the
path). On `2`, `atago explain spec.atago.yaml` validates and describes the
spec without running anything.

### It passes on your machine and fails on a teammate's

Something from the host environment is leaking in — a config file in `$HOME`,
a locale, an exported variable. Make the scenario hermetic: `clear_env: true`
with a `pass_env:` allowlist, and `sandbox_home: true` to isolate `$HOME` and
the per-OS config/cache directories. See
[Isolate the test from the host environment](#isolate-the-test-from-the-host-environment).

### When all else fails, watch what atago actually did

`atago run --verbose` traces every command, captured stream, and per-assertion
verdict — for passing scenarios too, which is what you want while authoring.
`atago explain spec.atago.yaml` describes a spec without running it, and
`atago list` shows which scenarios and tags a path contains.

## Check JSON Lines exports and event streams

Use `json_lines: {}` on `stdout`, `stderr`, or `file` to require a JSON value on every physical line; an empty stream has zero lines and passes, a single final newline is ignored, CRLF is accepted, and blank lines fail with their 1-based line number.

`path` selects exactly one value per line using the same JSONPath syntax as `json`; missing or multiple values fail with the line number, while JSON null is a value.

`unique: true` compares JSON values with type preservation and exact numeric equality, so `1` and `1.0` are duplicates while `1` and `"1"` differ; the failure names both the first occurrence and the duplicate line.

`ordered: {direction: ascending, type: number}` requires a non-decreasing sequence, `descending` requires a non-increasing sequence, equal neighbors are allowed, and `unique` can additionally forbid them; `type: string` compares strings lexically and `type: time` compares RFC 3339 timestamps as instants, including offsets and fractional seconds.

`set.relation` is `equals` for identical distinct members, `contains` for every reference member being present in the observed set, or `subset_of` for every observed member belonging to the reference set; duplicates do not change membership, and failures list missing members and extra members with their source lines.

Exactly one reference source is required: `values` is an inline array, `file` reads a JSON array from a workdir-relative file, and `from` accepts a JSON array string such as `${ids}` captured with `store`; an empty reference array is valid.

```yaml
version: "1"
suite: {name: event export}
scenarios:
  - name: IDs are unique ordered and complete
    steps:
      - run: {command: mytool export --json-lines}
      - assert:
          stdout:
            json_lines:
              path: $.id
              unique: true
              ordered: {direction: ascending, type: number}
              set: {relation: equals, values: [1, 2, 3]}
```

The whole-stream `json_lines` matcher does not combine with `line`, occurrence counts, or another stream matcher; its own `unique`, `ordered`, and `set` checks compose and all must hold.

To compare multiple commands, capture each with `store: {name: page1, from: {stdout: {trim: false}}}` and set `json_lines.from: ['${page1}', '${page2}']`. This replaces the target stream with the listed captures, in order. Each stream contributes its physical lines: an empty capture contributes none, one final newline is ignored, and interior blank lines still fail. Line numbers in failures refer to the combined sequence, including the page boundary. Omit `from` to inspect the current stdout as before.

`ordered.path` optionally selects a different sort key per object, while the outer `path` still determines uniqueness and membership. Exactly one sort key must exist on each line. For example:

```yaml
version: "1"
suite: {name: paginated IDs follow timestamps}
scenarios:
  - name: paginated IDs follow timestamps
    steps:
      - run: {command: mytool page --json-lines}
      - store: {name: page1, from: {stdout: {trim: false}}}
      - run: {command: mytool export --json-lines}
      - store: {name: reference, from: {stdout: {trim: false}}}
      - assert:
          stdout:
            json_lines:
              from: ['${page1}']
              path: $.id
              unique: true
              ordered: {path: $.createdAt, direction: descending, type: time}
              set: {relation: subset_of, json_lines: ['${reference}']}
```

`set.json_lines` is a fourth reference source, mutually exclusive with `values`, `file`, and `from`. Its records use the outer `path` unless `set.path` overrides it. JSON types and numeric equality have the same semantics on both sides. Captured source lists must contain at least one string; a captured empty stream remains valid. Check an expected record count separately if an empty export must fail.

Runnable page example: [json_lines_pages.atago.yaml](../examples/json_lines_pages.atago.yaml).

Runnable example: [json_lines.atago.yaml](../examples/json_lines.atago.yaml).

## Repeat terminal navigation within a bound

A session `repeat` runs its `steps` with `count: N`, or uses `until` with a required `max_count: N`; both bounds must be positive and the two forms are mutually exclusive.

`steps` is a non-empty list containing only `send` and `expect_screen`, with no nesting; every wait keeps its normal timeout and `stable_for` semantics, and the enclosing PTY timeout still bounds the whole operation.

`until` is an instantaneous screen assertion checked before each iteration and after the last allowed iteration, so an already satisfied condition performs zero iterations; exhausting `max_count` fails, and failures inside the body identify the 1-based iteration and zero-based body step.

```yaml
version: "1"
suite: {name: scrolling}
scenarios:
  - name: reach the end of a list
    steps:
      - pty:
          command: mytool browse
          timeout: 30s
          session:
            - expect_screen: {contains: Items}
            - repeat:
                max_count: 100
                until: {contains: End of list}
                steps:
                  - send: {key: down}
                  - expect_screen: {contains: Items, stable_for: 50ms}
            - send: q
```

Runnable example: [pty_repeat.atago.yaml](../examples/pty_repeat.atago.yaml).

## Check image placement and animation throughput

`screen.images.where` selects pictures overlapping a region and requires their complete cell footprints to fit inside it, so `min_count` and pixel matchers can target one panel while other panels contain unrelated images; `within` instead requires every recorded picture on the screen to fit inside the region, and the two keys are mutually exclusive.

A region is either `{row: 2, col: 3, rows: 8, cols: 20}`, using 1-based cell coordinates and positive dimensions, or `{contains: Photos}`, which finds a unique literal text occurrence and the smallest surrounding ASCII or Unicode box, excluding its border; ambiguous text and missing borders fail rather than guessing a panel.

Use `min_count: 1` when a picture must exist: placement constraints alone allow zero pictures, while unknown or unsupported placements fail explicitly whenever they are encountered.

Use `max_count` to cap the pictures (`max_count: 0` asserts that none is drawn), and `max_count` on a `regions` entry to catch a block that draws its picture twice.

In `expect_screen.images`, `window` observes new image presentations for a complete positive duration and requires at least one of `min_frames`, `max_frames`, `min_fps`, or `max_fps`; a region is required, the frame bounds count distinct decoded image contents, and the fps bounds are that count divided by the requested window in seconds. All four are inclusive. A maximum caps a program that redraws more than it should: `max_frames: 0` asserts that the image holds still, and `max_fps` caps the frame rate.

Observation starts when the wait begins, using the region resolved from that screen; images already present do not count, identical retransmissions count once, image replacements arriving in one read are all seen, and an image overlapping the chosen region but spilling over its boundary fails even if it is replaced before the next screen poll.

A temporal wait may require at most 1000000 distinct frames to keep its observation memory bounded and must finish its complete window within its timeout and cannot combine with `stable_for`; place a text `expect_screen` before it when the panel is not yet drawn, and keep the panel fixed during the observation.

```yaml
version: "1"
suite: {name: image viewer}
scenarios:
  - name: frames remain inside the preview
    steps:
      - pty:
          command: mytool preview
          graphics: kitty
          session:
            - expect_screen: {contains: Preview}
            - expect_screen:
                images:
                  where: {contains: Preview}
                  min_count: 1
                  window: 2s
                  min_frames: 10
                  min_fps: 5
                  max_fps: 60
            - send: q
```

`graphics: kitty` keeps its existing capability negotiation and enables recording of kitty, sixel, and iTerm2 inline image transfers, with 10 by 20 pixel cells; a picture's partial edge cell is included in its footprint.

Kitty direct transfers and explicit placements use cursor position and `c`/`r` cell extents. Transmit-only images remain available to the existing count and pixel checks, but have no placement until shown. Crop offsets and animation-frame composition are not modeled by placement checks.

Kitty virtual placements (`U=1`) use the visible `U+10EEEE` placeholder cells. The foreground palette index or exact RGB value identifies the image; the protocol's diacritics identify source row, column, and optionally the high image-ID byte. Underline color selects the placement ID. Omitted coordinates continue the run to the left; a run with no marks also continues an aligned run above it. Explicit coordinates distinguish adjacent copies and preserve source offsets after clipping. See the [kitty placeholder protocol](https://sw.kovidgoyal.net/kitty/graphics-protocol/#unicode-placeholders).

By default, `count`, `min_count`, and `contains` use the v0.28.0 transmitted-image record: a named image counts once regardless of how many times it is placed. Cached previews and virtual images remain available after their placeholder cells are erased or the program leaves the alternate screen, so final `similar_to` checks can inspect them. Retransmitting an ID replaces its pixels; supported explicit deletes still remove records (including delete-all for virtual images). This is a record of retained transmissions, not an archive of every video frame.

Set `images: {visible: true, count: 2}` to count current tracked placements instead. With `visible: true`, each visible placeholder copy contributes one image to `count`, `min_count`, `where`, `within`, and `contains`; an uploaded virtual prototype without matching cells contributes zero. `images.regions` always uses current placements, independently of `visible`. Existing `where` and `within` assertions retain their v0.28.0 record semantics by default; use `visible: true` to check placeholder geometry. Pixel checks use the decoded uploaded image, while geometry follows the placeholders when text is cleared, overwritten, scrolled, or resized. `similar_to` is also supported inside `expect_screen.images`; baselines resolve beside the spec first, then in the scenario workdir, exactly as in final assertions. Live comparisons run when terminal output changes and at the final timeout check.

Frame windows observe changed pixels and newly drawn copies; an unchanged copy does not become a new frame just because unrelated text arrives.

Sixel decodes bounded raster data up to 4096 pixels per dimension; iTerm2 decodes single `File` inline PNG, JPEG, and GIF payloads with automatic, cell, or pixel dimensions, while multipart transfers, percentage dimensions, and playback of animated GIF frames are not interpreted.

Direct image geometry records presentation coordinates; automatic scrolling of an existing direct picture, resizing its placement, and terminal-specific clipping are not simulated, so redraw a direct picture after a scroll or resize before checking its position. Virtual kitty images follow the rendered placeholder cells instead.

### Attribute images to text blocks

`images.regions` checks every block whose start row matches `after`. Its end is the next row matching either `after` or `before`; both boundary rows are excluded. The final block must have a following boundary, so a partial post at the screen edge does not silently pass. Patterns search each rendered row independently. Missing starts, missing boundaries, and unknown placement geometry fail. An image counts only when its entire row footprint is inside the block; an image crossing a boundary counts for neither adjacent block. Regions span the screen width and do not infer side-by-side columns; use `where` for a fixed column region.

```yaml
version: "1"
suite: {name: every post has a thumbnail}
scenarios:
  - name: every post has a thumbnail
    steps:
      - pty:
          command: mytool timeline
          graphics: kitty
          session:
            - expect_screen:
                images:
                  regions:
                    - {after: '^Post ', before: '^Footer', min_count: 1}
            - send: q
```

Every region entry must pass, and `min_count` must be positive. Region checks use the complete current image list independently of `where`/`within`; other image constraints continue to compose. The existing presentation-coordinate and clipping limitations above apply. Runnable example: [screen_image_regions.atago.yaml](../examples/screen_image_regions.atago.yaml).

### Compare screen cell geometry

Both `expect_screen.geometry` and final `screen.geometry` accept a list of comparisons. `left` and `right` are either `{value: N}` or `{matches: REGEX, measure: column|end_column|width}`. `op` is `eq`, `lt`, `lte`, `gt`, or `gte`. At least one operand must select screen text.

Columns are 1-based; `end_column` is the first column after the match, so `end_column <= 20` means the text occupies only columns before 20. Width is measured from actual emulator cell positions, including wide graphemes, rather than the number of bytes or runes in the pattern. A match must cover complete graphemes: matching only the first codepoint of a ZWJ emoji fails. Regexes operate within individual rows and cannot span a line wrap.

A selector must identify exactly one match unless `occurrence` selects a 1-based occurrence in row-major order. Optional `row` restricts it to one 1-based row before counting occurrences. Missing and ambiguous matches fail. Comparisons inspect the rendered frame, not terminal write history: preserve a border or sentinel on screen and assert its column to detect visible overwrites.

```yaml
version: "1"
suite: {name: wide text fits before the border}
scenarios:
  - name: wide text fits before the border
    steps:
      - pty:
          command: mytool layout
          session:
            - expect_screen:
                geometry:
                  - left: {matches: '👨‍👩‍👧', measure: width}
                    op: eq
                    right: {value: 2}
                  - left: {matches: '漢字', measure: end_column}
                    op: lte
                    right: {matches: '│', row: 3, occurrence: 2, measure: column}
            - send: q
```

Runnable example: [screen_geometry.atago.yaml](../examples/screen_geometry.atago.yaml).

Protocol references: [kitty graphics](https://sw.kovidgoyal.net/kitty/graphics-protocol/) and [iTerm2 inline images](https://iterm2.com/documentation-images.html).

Runnable example: [terminal_images.atago.yaml](../examples/terminal_images.atago.yaml).

## Bound peak resident memory

`run.max_rss` and `pty.max_rss` set an inclusive positive upper bound in bytes on the kernel-reported peak resident set size of the launched local process, collected when it is reaped; this is an assertion, not an operating-system memory limit, and it does not periodically sample RSS.

For `run.retry` and `run.deterministic`, the bound and reported `peak_rss` use the largest peak across all executions of that step.

Linux reports this high-water value in KiB and macOS reports bytes; atago normalizes both to bytes and does not sum the simultaneously resident memory of a process tree, so start the target directly when measuring its memory rather than measuring a wrapper.

On other operating systems the process still runs and its ordinary assertions still execute, while the RSS check is skipped with a reason in the console and step report; an SSH runner is rejected at load time because atago cannot obtain the remote process's resource usage.

```yaml
version: "1"
suite: {name: memory budget}
scenarios:
  - name: export fits a 512 MiB budget
    steps:
      - run: {command: mytool export, max_rss: 536870912}
      - assert: {exit_code: 0}
```

Runnable example: [peak_rss.atago.yaml](../examples/peak_rss.atago.yaml).

## Collect step and screen-wait timings

JSON reports always include `steps` entries for executed `run`, `http`, and `pty` steps, with their zero-based `index`, `kind`, and fractional `duration_ms`; the duration covers engine execution of the step, including retries and waits, and is present even when execution fails.

Suite setup and teardown use `setup_steps` and `teardown_steps`, and scenario teardown uses `teardown_steps`; existing scenario and suite durations keep their previous meanings, and retries retain the same representative attempt as the existing scenario result.

PTY step entries include `waits`, with each executed `expect_screen` action's location, fractional `duration_ms`, and `matched` boolean, including waits inside repeat iterations and waits that time out; `record: ready_latency` optionally adds a stable label to that wait's report entry without asserting a time bound or creating a stored variable.

JUnit keeps one testcase per scenario and writes the same step timing arrays to `system-out`, preserving testcase counts; no timing assertion is needed, and `assert.duration` retains its existing semantics.

```yaml
version: "1"
suite: {name: startup latency}
scenarios:
  - name: measure first usable screen
    steps:
      - pty:
          command: mytool browse
          session:
            - expect_screen: {contains: Items, record: ready_latency}
            - send: q
```

Run `atago run --report json examples/step_timing.atago.yaml` or use `--report junit` to collect the timings from the [runnable example](../examples/step_timing.atago.yaml).

## Expand duration bounds from captured values

`assert.duration.lt`, `lte`, `gt`, and `gte` accept the same `${name}` expansion as other assertion values, so a captured number of seconds can be written as `${retry_after}s`, while a captured complete Go duration can be written as `${deadline}`.

Literal bounds are still checked at load time; templates are expanded when the assertion executes, then checked for a valid non-negative Go duration and a non-empty interval, with malformed, unresolved, or empty expansions failing the assertion at the authored file, line, and column.

The operators retain their existing strict or inclusive meanings, `lt` cannot combine with `lte`, and `gt` cannot combine with `gte`; `store` the response header before the next measurable action, then put the duration assertion immediately after that action, as required for literal bounds too.

```yaml
version: "1"
suite: {name: retry timing}
runners: {api: {type: http, base_url: "${service}"}}
scenarios:
  - name: retry waits for the advertised backoff
    steps:
      - http: {runner: api, method: GET, path: /limited}
      - store: {name: retry_after, from: {header: Retry-After}}
      - run: {command: "client retry --base-url ${service}"}
      - assert: {duration: {gte: "${retry_after}s", lt: 30s}}
```

A header containing an HTTP date needs conversion by the tested client or a different assertion; appending `s` expects a numeric seconds value, and atago does not interpret HTTP-date syntax as a Go duration.

Runnable example: [duration_variables.atago.yaml](../examples/duration_variables.atago.yaml).

## Observe requests forwarded to a live server

A `mock_servers` entry with `upstream` forwards every request to that HTTP or HTTPS origin and records it for the existing `assert.mock` matchers; `suite.setup[].mock_server` accepts the same fields for a proxy shared by the suite.

`upstream` replaces `routes` and must have no credentials, path other than `/`, query, or fragment, so forwarding preserves the client's path and query without a prefix rewrite; `${observe.url}` and `${observe.port}` identify the proxy just as they identify a canned mock server.

Method, escaped path, raw query, Host, end-to-end headers, and body are forwarded without application-level rewriting, and upstream status, end-to-end headers, body, and trailers are passed back; HTTP hop-by-hop headers and wire framing are handled by Go's reverse proxy, redirects are returned rather than followed, and automatic response decompression and environment-configured HTTP proxies are disabled.

Request and response bodies stream through the proxy, including flushed responses; observation retains at most the first 8 MiB of each request body, matching the existing mock recording limit, without truncating the forwarded body, and request counts include all observed requests in arrival order. A request whose body was not recorded whole (over the limit, a failed read, or a body the upstream did not read to the end) fails a `body` matcher or a `where.body` filter that would have to judge it, rather than judging the recorded prefix as the request.

`count`, `min_count`, `max_count`, `where`, `header`, `query`, and `body` retain their existing semantics: `where` filters recorded requests, counts apply to that selection, and the other matchers inspect its last request; a forwarding failure produces and records HTTP 502, while a request received before deferred upstream activation produces and records HTTP 503.

By default the upstream must use a loopback IP or `localhost`; `localhost` is also resolved and checked when connecting, and the proxy dials a verified loopback IP directly, preventing a second DNS lookup from changing the destination.

`allow_remote: true` explicitly permits a non-loopback upstream, while any `permissions.network.allow` policy continues to apply to the upstream host; the listener itself always binds an ephemeral IPv4 loopback port.

Scenario proxy addresses are allocated before services start, and an upstream containing variables is expanded once after service readiness, allowing `${service}` from `ready.store`; readiness probes must reach the upstream directly because a deferred proxy answers 503 until activation, and later variable changes do not retarget it.

Suite setup proxies resolve their upstream when their setup step executes, so place the upstream service and any value capture earlier in setup; invalid expanded origins fail setup with the upstream's authored source location, and malformed or disallowed literal origins fail at load time.

```yaml
version: "1"
suite: {name: observe API requests}
runners: {api: {type: http}}
scenarios:
  - name: exactly one foreground lookup
    services:
      - name: backend
        command: local-api --listen 127.0.0.1:0 --address-file address.txt
        ready: {file: address.txt, store: service}
    mock_servers:
      - name: observe
        upstream: "${service}"
    steps:
      - run: {command: "client fetch --base-url ${observe.url}"}
      - assert:
          mock:
            name: observe
            path: /api/notes
            count: 1
            where:
              query: {name: mode, equals: foreground}
```

Both features are implemented in Go and available on every supported OS; the runnable [observing_proxy.atago.yaml](../examples/observing_proxy.atago.yaml) uses an atago mock as the upstream so it needs no external server or shell.
