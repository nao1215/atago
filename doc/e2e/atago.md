# atago Behavior Specs
## Summary
100 suites · 832 scenarios
Tags: `slow` (1)
## Contents
- [atago self-hosting / cross-platform no-shell argv tokenization (#154)](#atago-self-hosting--cross-platform-no-shell-argv-tokenization-154) — 5 scenarios
  - [a single-quoted JSON argument survives tokenization](#scenario-a-single-quoted-json-argument-survives-tokenization)
  - [a single-quoted argument with a space stays one argument](#scenario-a-single-quoted-argument-with-a-space-stays-one-argument)
  - [a block-scalar command splits on newlines like spaces](#scenario-a-block-scalar-command-splits-on-newlines-like-spaces)
  - [a folded-scalar command drops its trailing newline](#scenario-a-folded-scalar-command-drops-its-trailing-newline)
  - [an escaped double quote inside a double-quoted argument is a literal quote](#scenario-an-escaped-double-quote-inside-a-double-quoted-argument-is-a-literal-quote)
- [atago self-hosting / artifacts-dir failure payloads](#atago-self-hosting--artifacts-dir-failure-payloads) — 7 scenarios
  - [a failing stdout equals writes expected and actual sidecars](#scenario-a-failing-stdout-equals-writes-expected-and-actual-sidecars)
  - [a passing scenario writes no failure payload](#scenario-a-passing-scenario-writes-no-failure-payload)
  - [the artifacts directory is created when it does not exist](#scenario-the-artifacts-directory-is-created-when-it-does-not-exist)
  - [each repeat iteration keeps its own failure payloads](#scenario-each-repeat-iteration-keeps-its-own-failure-payloads)
  - [a file-content mismatch also writes a payload](#scenario-a-file-content-mismatch-also-writes-a-payload)
  - [a teardown failure keeps the steps failure payloads](#scenario-a-teardown-failure-keeps-the-steps-failure-payloads)
  - [two runs into one artifacts dir keep each other's files](#scenario-two-runs-into-one-artifacts-dir-keep-each-others-files)
- [atago self-hosting / variable expansion in assertion matcher values](#atago-self-hosting--variable-expansion-in-assertion-matcher-values) — 6 scenarios
  - [stdout.equals expands ${workdir}](#scenario-stdoutequals-expands-workdir)
  - [stdout.contains and not_contains expand a stored variable](#scenario-stdoutcontains-and-not_contains-expand-a-stored-variable)
  - [file.contains expands ${workdir}](#scenario-filecontains-expands-workdir)
  - [dir.path expands a stored variable](#scenario-dirpath-expands-a-stored-variable)
  - [changes entries expand a stored variable](#scenario-changes-entries-expand-a-stored-variable)
  - [screen matcher expands a stored variable](#scenario-screen-matcher-expands-a-stored-variable)
- [atago self-hosting / browser (cdp) runner](#atago-self-hosting--browser-cdp-runner) — 9 scenarios
  - [a cdp step with no actions fails validation (exit 2)](#scenario-a-cdp-step-with-no-actions-fails-validation-exit-2)
  - [a cdp step naming an undeclared runner fails validation (exit 2)](#scenario-a-cdp-step-naming-an-undeclared-runner-fails-validation-exit-2)
  - [a screenshot action without a path fails validation (exit 2)](#scenario-a-screenshot-action-without-a-path-fails-validation-exit-2)
  - [explain lists the extended cdp actions](#scenario-explain-lists-the-extended-cdp-actions)
  - [a browser-only field on a non-browser runner fails validation (exit 2)](#scenario-a-browser-only-field-on-a-non-browser-runner-fails-validation-exit-2)
  - [manifest surfaces the browser-runner configuration](#scenario-manifest-surfaces-the-browser-runner-configuration)
  - [an upload action without a file fails validation (exit 2)](#scenario-an-upload-action-without-a-file-fails-validation-exit-2)
  - [a download action without a click selector fails validation (exit 2)](#scenario-a-download-action-without-a-click-selector-fails-validation-exit-2)
  - [a navigate to a denied host is a policy violation (exit 6)](#scenario-a-navigate-to-a-denied-host-is-a-policy-violation-exit-6)
- [atago self-hosting / changes (workdir delta assertions)](#atago-self-hosting--changes-workdir-delta-assertions) — 25 scenarios
  - [a generator touches exactly the files it should (POSIX)](#scenario-a-generator-touches-exactly-the-files-it-should-posix)
  - [an unreadable directory fails the changes assertion (POSIX)](#scenario-an-unreadable-directory-fails-the-changes-assertion-posix)
  - [an unexpected creation breaks the exact contract (POSIX)](#scenario-an-unexpected-creation-breaks-the-exact-contract-posix)
  - [stdout_to counts as created, and modified nothing holds (portable)](#scenario-stdout_to-counts-as-created-and-modified-nothing-holds-portable)
  - [ignore expands ${name} like the categories beside it (portable)](#scenario-ignore-expands-name-like-the-categories-beside-it-portable)
  - [the delta over a retried step reflects only the converged attempt (POSIX)](#scenario-the-delta-over-a-retried-step-reflects-only-the-converged-attempt-posix)
  - [deleting and recreating a byte-identical file appears in no list (POSIX)](#scenario-deleting-and-recreating-a-byte-identical-file-appears-in-no-list-posix)
  - [deleting and recreating with different content is modified only (POSIX)](#scenario-deleting-and-recreating-with-different-content-is-modified-only-posix)
  - [stdout_to overwrites a fixture (modified) while stderr_to creates an empty file (POSIX)](#scenario-stdout_to-overwrites-a-fixture-modified-while-stderr_to-creates-an-empty-file-posix)
  - [a pty step feeds the delta scan just like a run step (POSIX)](#scenario-a-pty-step-feeds-the-delta-scan-just-like-a-run-step-posix)
  - [a doublestar glob pins an arbitrary-depth generated tree exactly (POSIX)](#scenario-a-doublestar-glob-pins-an-arbitrary-depth-generated-tree-exactly-posix)
  - [a stray file outside the doublestar prefix breaks the exact contract (POSIX)](#scenario-a-stray-file-outside-the-doublestar-prefix-breaks-the-exact-contract-posix)
  - [a doublestar glob matches a nested redirect target (portable)](#scenario-a-doublestar-glob-matches-a-nested-redirect-target-portable)
  - [a doublestar prefix covers both redirect streams (portable)](#scenario-a-doublestar-prefix-covers-both-redirect-streams-portable)
  - [creating a symlink is a creation](#scenario-creating-a-symlink-is-a-creation)
  - [an exhaustive created list catches an unexpected symlink](#scenario-an-exhaustive-created-list-catches-an-unexpected-symlink)
  - [retargeting a symlink is a modification](#scenario-retargeting-a-symlink-is-a-modification)
  - [writing through a symlink modifies the target only](#scenario-writing-through-a-symlink-modifies-the-target-only)
  - [removing a symlink is a deletion](#scenario-removing-a-symlink-is-a-deletion)
  - [a dangling symlink is still a creation](#scenario-a-dangling-symlink-is-still-a-creation)
  - [a changes entry naming a directory says what the path is](#scenario-a-changes-entry-naming-a-directory-says-what-the-path-is)
  - [an ignored path does not break an exhaustive delta](#scenario-an-ignored-path-does-not-break-an-exhaustive-delta)
  - [an ignored path cannot satisfy an entry that names it](#scenario-an-ignored-path-cannot-satisfy-an-entry-that-names-it)
  - [a permission-only change is a modification](#scenario-a-permission-only-change-is-a-modification)
  - [a planted fifo is a creation and is never opened](#scenario-a-planted-fifo-is-a-creation-and-is-never-opened)
- [atago self-hosting / CLI scenario selection](#atago-self-hosting--cli-scenario-selection) — 9 scenarios
  - [filter selects by a name substring](#scenario-filter-selects-by-a-name-substring)
  - [filter is OR across a comma-separated list](#scenario-filter-is-or-across-a-comma-separated-list)
  - [tag selects scenarios carrying the tag](#scenario-tag-selects-scenarios-carrying-the-tag)
  - [a repeated tag flag is OR](#scenario-a-repeated-tag-flag-is-or)
  - [skip-tag removes scenarios carrying the tag](#scenario-skip-tag-removes-scenarios-carrying-the-tag)
  - [tag and skip-tag compose as selected minus skipped](#scenario-tag-and-skip-tag-compose-as-selected-minus-skipped)
  - [an empty filter selection fails under --ci with a substring hint](#scenario-an-empty-filter-selection-fails-under---ci-with-a-substring-hint)
  - [an empty tag selection fails under --ci and names the exact-tag rule](#scenario-an-empty-tag-selection-fails-under---ci-and-names-the-exact-tag-rule)
  - [without --ci an empty selection only warns and still exits zero](#scenario-without---ci-an-empty-selection-only-warns-and-still-exits-zero)
- [atago self-hosting / completion](#atago-self-hosting--completion) — 5 scenarios
  - [bash completion emits a recognizable script](#scenario-bash-completion-emits-a-recognizable-script)
  - [zsh completion emits a compdef script](#scenario-zsh-completion-emits-a-compdef-script)
  - [fish completion emits complete directives](#scenario-fish-completion-emits-complete-directives)
  - [powershell completion registers an argument completer](#scenario-powershell-completion-registers-an-argument-completer)
  - [unknown shell is a configuration error](#scenario-unknown-shell-is-a-configuration-error)
- [atago self-hosting / occurrence counts and byte sizes](#atago-self-hosting--occurrence-counts-and-byte-sizes) — 14 scenarios
  - [an exact count distinguishes once from twice](#scenario-an-exact-count-distinguishes-once-from-twice)
  - [a count of zero is how a spec says never](#scenario-a-count-of-zero-is-how-a-spec-says-never)
  - [min and max bound a range a single number cannot](#scenario-min-and-max-bound-a-range-a-single-number-cannot)
  - [a regexp counts its own non-overlapping matches](#scenario-a-regexp-counts-its-own-non-overlapping-matches)
  - [a count applies to a file's content too](#scenario-a-count-applies-to-a-files-content-too)
  - [a duplicated line fails the inner spec and names where it landed](#scenario-a-duplicated-line-fails-the-inner-spec-and-names-where-it-landed)
  - [size zero pins a file that was created but left empty](#scenario-size-zero-pins-a-file-that-was-created-but-left-empty)
  - [size bounds compose with a content matcher](#scenario-size-bounds-compose-with-a-content-matcher)
  - [a size miss by one byte names the usual cause](#scenario-a-size-miss-by-one-byte-names-the-usual-cause)
  - [a count without a countable matcher is a load error](#scenario-a-count-without-a-countable-matcher-is-a-load-error)
  - [an ambiguous count over two countable matchers is a load error](#scenario-an-ambiguous-count-over-two-countable-matchers-is-a-load-error)
  - [an unsatisfiable size range is a load error](#scenario-an-unsatisfiable-size-range-is-a-load-error)
  - [a size bound refuses to stat through a planted symlink](#scenario-a-size-bound-refuses-to-stat-through-a-planted-symlink)
  - [a size bound next to exists false is a load error](#scenario-a-size-bound-next-to-exists-false-is-a-load-error)
- [atago self-hosting / db runner](#atago-self-hosting--db-runner) — 4 scenarios
  - [query workflow (create, insert, select, row assert, value binding) passes](#scenario-query-workflow-create-insert-select-row-assert-value-binding-passes)
  - [a query against an undeclared runner fails validation (exit 2)](#scenario-a-query-against-an-undeclared-runner-fails-validation-exit-2)
  - [a hostaddr dsn is held to the network policy (exit 6)](#scenario-a-hostaddr-dsn-is-held-to-the-network-policy-exit-6)
  - [a quoted host is compared to the allowlist without its quotes](#scenario-a-quoted-host-is-compared-to-the-allowlist-without-its-quotes)
- [atago self-hosting / top-level defaults](#atago-self-hosting--top-level-defaults) — 11 scenarios
  - [defaults.run.shell applies to every run step without repeating it](#scenario-defaultsrunshell-applies-to-every-run-step-without-repeating-it)
  - [defaults.scenario.env is merged and an explicit scenario env wins](#scenario-defaultsscenarioenv-is-merged-and-an-explicit-scenario-env-wins)
  - [defaults.run.sandbox_home governs a run step and a pty step alike (POSIX)](#scenario-defaultsrunsandbox_home-governs-a-run-step-and-a-pty-step-alike-posix)
  - [an unsupported defaults field is a load-time error (exit 2)](#scenario-an-unsupported-defaults-field-is-a-load-time-error-exit-2)
  - [defaults.run.env merges per key and a step env wins the collisions](#scenario-defaultsrunenv-merges-per-key-and-a-step-env-wins-the-collisions)
  - [a step opts out of defaults.run.shell with an explicit shell false](#scenario-a-step-opts-out-of-defaultsrunshell-with-an-explicit-shell-false)
  - [a runner's cwd beats defaults.run.cwd](#scenario-a-runners-cwd-beats-defaultsruncwd)
  - [an explicit empty runner or cwd puts a step back on the built-in](#scenario-an-explicit-empty-runner-or-cwd-puts-a-step-back-on-the-built-in)
  - [defaults.scenario.only gates every scenario that states no gate](#scenario-defaultsscenarioonly-gates-every-scenario-that-states-no-gate)
  - [a scenario's own gate replaces the default rather than combining](#scenario-a-scenarios-own-gate-replaces-the-default-rather-than-combining)
  - [defaults.scenario.skip excludes every scenario that states no skip](#scenario-defaultsscenarioskip-excludes-every-scenario-that-states-no-skip)
- [atago self-hosting / deterministic runs](#atago-self-hosting--deterministic-runs) — 8 scenarios
  - [a read-only command satisfies the default check](#scenario-a-read-only-command-satisfies-the-default-check)
  - [the asserts and store still describe the first run](#scenario-the-asserts-and-store-still-describe-the-first-run)
  - [a stable failure is a stable answer](#scenario-a-stable-failure-is-a-stable-answer)
  - [output that changes between runs fails with a diff](#scenario-output-that-changes-between-runs-fails-with-a-diff)
  - [a command that rewrites its own input is called out, not blamed](#scenario-a-command-that-rewrites-its-own-input-is-called-out-not-blamed)
  - [explain shows that the command runs more than once](#scenario-explain-shows-that-the-command-runs-more-than-once)
  - [deterministic next to retry is a load error](#scenario-deterministic-next-to-retry-is-a-load-error)
  - [a single run and an unknown observable are load errors](#scenario-a-single-run-and-an-unknown-observable-are-load-errors)
- [atago self-hosting / dir assertion](#atago-self-hosting--dir-assertion) — 12 scenarios
  - [directory/tree assertions cover a multi-file generator](#scenario-directorytree-assertions-cover-a-multi-file-generator)
  - [a missing directory can be asserted absent](#scenario-a-missing-directory-can-be-asserted-absent)
  - [a dangling symlink is a present directory entry (membership uses Lstat)](#scenario-a-dangling-symlink-is-a-present-directory-entry-membership-uses-lstat)
  - [a symlinked directory reads the same in every dir mode](#scenario-a-symlinked-directory-reads-the-same-in-every-dir-mode)
  - [a dir path that resolves out of the workdir is refused](#scenario-a-dir-path-that-resolves-out-of-the-workdir-is-refused)
  - [a failed dir assert lists what the directory actually holds](#scenario-a-failed-dir-assert-lists-what-the-directory-actually-holds)
  - [a failed count assert lists the entries it counted](#scenario-a-failed-count-assert-lists-the-entries-it-counted)
  - [a failed recursive assert lists the walked tree](#scenario-a-failed-recursive-assert-lists-the-walked-tree)
  - [a dir assertion on a file path says the path is a file](#scenario-a-dir-assertion-on-a-file-path-says-the-path-is-a-file)
  - [a named pipe in the tree does not block the walk](#scenario-a-named-pipe-in-the-tree-does-not-block-the-walk)
  - [a file assertion on a named pipe fails instead of hanging](#scenario-a-file-assertion-on-a-named-pipe-fails-instead-of-hanging)
  - [every key that reads a file fails on a named pipe instead of hanging](#scenario-every-key-that-reads-a-file-fails-on-a-named-pipe-instead-of-hanging)
- [atago self-hosting / recursive dir asserts + tree snapshots](#atago-self-hosting--recursive-dir-asserts--tree-snapshots) — 4 scenarios
  - [record, compare green, then a mutation names the changed paths](#scenario-record-compare-green-then-a-mutation-names-the-changed-paths)
  - [recursive matchers and ignore globs walk the tree](#scenario-recursive-matchers-and-ignore-globs-walk-the-tree)
  - [a recursive count failure speaks in files, not entries](#scenario-a-recursive-count-failure-speaks-in-files-not-entries)
  - [combining snapshot with matchers is a load-time error](#scenario-combining-snapshot-with-matchers-is-a-load-time-error)
- [atago self-hosting / doc](#atago-self-hosting--doc) — 10 scenarios
  - [doc generates Markdown to a file](#scenario-doc-generates-markdown-to-a-file)
  - [doc writes Markdown to stdout without --out](#scenario-doc-writes-markdown-to-stdout-without---out)
  - [doc emits a summary, table of contents, and input previews](#scenario-doc-emits-a-summary-table-of-contents-and-input-previews)
  - [doc --split-by-spec writes one file per spec and an index](#scenario-doc---split-by-spec-writes-one-file-per-spec-and-an-index)
  - [doc --split-by-spec requires --out-dir](#scenario-doc---split-by-spec-requires---out-dir)
  - [doc renders suite and scenario descriptions verbatim](#scenario-doc-renders-suite-and-scenario-descriptions-verbatim)
  - [doc renders every matcher an assertion sets](#scenario-doc-renders-every-matcher-an-assertion-sets)
  - [a spec whose matchers doc renders still runs green](#scenario-a-spec-whose-matchers-doc-renders-still-runs-green)
  - [doc renders the suite lifecycle blocks](#scenario-doc-renders-the-suite-lifecycle-blocks)
  - [doc keeps teardown assertions and states the suite guarantees](#scenario-doc-keeps-teardown-assertions-and-states-the-suite-guarantees)
- [atago self-hosting / duration assertion](#atago-self-hosting--duration-assertion) — 4 scenarios
  - [a fast step passes a generous upper bound](#scenario-a-fast-step-passes-a-generous-upper-bound)
  - [an impossible bound fails and shows the measured duration](#scenario-an-impossible-bound-fails-and-shows-the-measured-duration)
  - [a deliberate wait satisfies a lower bound](#scenario-a-deliberate-wait-satisfies-a-lower-bound)
  - [a duration assert with no preceding step is a load-time error](#scenario-a-duration-assert-with-no-preceding-step-is-a-load-time-error)
- [atago self-hosting / duration_variables](#atago-self-hosting--duration_variables) — 3 scenarios
  - [duration_variables succeeds through the CLI](#scenario-duration_variables-succeeds-through-the-cli)
  - [a malformed captured duration fails at its authored bound](#scenario-a-malformed-captured-duration-fails-at-its-authored-bound)
  - [literal malformed durations still fail at load time](#scenario-literal-malformed-durations-still-fail-at-load-time)
- [atago self-hosting / edge cases](#atago-self-hosting--edge-cases) — 5 scenarios
  - [JSON assertion on empty stdout reports an empty stream](#scenario-json-assertion-on-empty-stdout-reports-an-empty-stream)
  - [an unsupported matcher is a parse error](#scenario-an-unsupported-matcher-is-a-parse-error)
  - [a mixed valid+invalid run reads FAILED and counts the dropped spec](#scenario-a-mixed-validinvalid-run-reads-failed-and-counts-the-dropped-spec)
  - [a snapshot update error names the snapshot command, not run](#scenario-a-snapshot-update-error-names-the-snapshot-command-not-run)
  - [a json assertion on malformed input fails cleanly, without a crash](#scenario-a-json-assertion-on-malformed-input-fails-cleanly-without-a-crash)
- [atago self-hosting / workdir + scenario env + not_contains](#atago-self-hosting--workdir--scenario-env--not_contains) — 6 scenarios
  - [run.stdout_to redirects stdout to a workdir file without a shell](#scenario-runstdout_to-redirects-stdout-to-a-workdir-file-without-a-shell)
  - [scenario env is shared by every run step and overridable per step](#scenario-scenario-env-is-shared-by-every-run-step-and-overridable-per-step)
  - [scenario env can reference ${workdir} for isolated paths](#scenario-scenario-env-can-reference-workdir-for-isolated-paths)
  - [file not_contains passes when the substring is absent](#scenario-file-not_contains-passes-when-the-substring-is-absent)
  - [not_contains fails when the substring is present](#scenario-not_contains-fails-when-the-substring-is-present)
  - [a shell metacharacter without shell is a load-time error](#scenario-a-shell-metacharacter-without-shell-is-a-load-time-error)
- [atago self-hosting / every diagnostic code](#atago-self-hosting--every-diagnostic-code) — 90 scenarios
  - [ATG2001 is a spec file that cannot be read](#scenario-atg2001-is-a-spec-file-that-cannot-be-read)
  - [ATG2002 is a spec file with no YAML document in it](#scenario-atg2002-is-a-spec-file-with-no-yaml-document-in-it)
  - [ATG2003 is a document that is not valid YAML](#scenario-atg2003-is-a-document-that-is-not-valid-yaml)
  - [ATG2003 rejects invalid UTF-8 in a spec](#scenario-atg2003-rejects-invalid-utf-8-in-a-spec)
  - [ATG2003 rejects a raw control byte in a spec](#scenario-atg2003-rejects-a-raw-control-byte-in-a-spec)
  - [ATG2004 is an explicit YAML tag](#scenario-atg2004-is-an-explicit-yaml-tag)
  - [ATG2005 is a key the schema does not define](#scenario-atg2005-is-a-key-the-schema-does-not-define)
  - [ATG2006 is a value written in a shape its key cannot take](#scenario-atg2006-is-a-value-written-in-a-shape-its-key-cannot-take)
  - [ATG2010 is an unsupported spec format version](#scenario-atg2010-is-an-unsupported-spec-format-version)
  - [ATG2101 is a step that sets no action](#scenario-atg2101-is-a-step-that-sets-no-action)
  - [ATG2102 is a step that sets more than one action](#scenario-atg2102-is-a-step-that-sets-more-than-one-action)
  - [ATG2103 is a pair of keys that contradict each other](#scenario-atg2103-is-a-pair-of-keys-that-contradict-each-other)
  - [ATG2104 is a group that takes exactly one member and got two](#scenario-atg2104-is-a-group-that-takes-exactly-one-member-and-got-two)
  - [ATG2105 is a real key in a position where it means nothing](#scenario-atg2105-is-a-real-key-in-a-position-where-it-means-nothing)
  - [ATG2106 is a block at the wrong level of the spec](#scenario-atg2106-is-a-block-at-the-wrong-level-of-the-spec)
  - [ATG2107 is an assertion with no step to describe](#scenario-atg2107-is-an-assertion-with-no-step-to-describe)
  - [ATG2108 is a key whose companion key is not set](#scenario-atg2108-is-a-key-whose-companion-key-is-not-set)
  - [ATG2109 is a deprecated key, which warns and changes nothing](#scenario-atg2109-is-a-deprecated-key-which-warns-and-changes-nothing)
  - [ATG2109 also marks equals on a file, whose meaning moves at v1.0.0](#scenario-atg2109-also-marks-equals-on-a-file-whose-meaning-moves-at-v100)
  - [ATG2110 is a matcher that says little about a JSON-only target](#scenario-atg2110-is-a-matcher-that-says-little-about-a-json-only-target)
  - [ATG2111 is an env the spec writes that hands a sandboxed child a session bus](#scenario-atg2111-is-an-env-the-spec-writes-that-hands-a-sandboxed-child-a-session-bus)
  - [ATG2112 is a key under store.from that selects nothing](#scenario-atg2112-is-a-key-under-storefrom-that-selects-nothing)
  - [ATG2201 is a required key that is absent](#scenario-atg2201-is-a-required-key-that-is-absent)
  - [ATG2202 is a list that must hold an entry and holds none](#scenario-atg2202-is-a-list-that-must-hold-an-entry-and-holds-none)
  - [ATG2203 is a group that needs at least one member and got none](#scenario-atg2203-is-a-group-that-needs-at-least-one-member-and-got-none)
  - [ATG2204 is a key present with an empty value](#scenario-atg2204-is-a-key-present-with-an-empty-value)
  - [ATG2301 is a duration atago cannot read](#scenario-atg2301-is-a-duration-atago-cannot-read)
  - [ATG2302 is a negative value where a negative means nothing](#scenario-atg2302-is-a-negative-value-where-a-negative-means-nothing)
  - [ATG2303 is a value that must be positive and is not](#scenario-atg2303-is-a-value-that-must-be-positive-and-is-not)
  - [ATG2304 is a number outside the range its key accepts](#scenario-atg2304-is-a-number-outside-the-range-its-key-accepts)
  - [ATG2305 is a regular expression that does not compile](#scenario-atg2305-is-a-regular-expression-that-does-not-compile)
  - [ATG2306 is a glob pattern that does not parse](#scenario-atg2306-is-a-glob-pattern-that-does-not-parse)
  - [ATG2307 is a value outside a closed vocabulary](#scenario-atg2307-is-a-value-outside-a-closed-vocabulary)
  - [ATG2308 is a range nothing could satisfy](#scenario-atg2308-is-a-range-nothing-could-satisfy)
  - [ATG2309 is an absolute path where a relative one is required](#scenario-atg2309-is-an-absolute-path-where-a-relative-one-is-required)
  - [ATG2310 is a path that climbs out of the workdir](#scenario-atg2310-is-a-path-that-climbs-out-of-the-workdir)
  - [ATG2311 is a control character in a name](#scenario-atg2311-is-a-control-character-in-a-name)
  - [ATG2312 is a matcher that could never fail](#scenario-atg2312-is-a-matcher-that-could-never-fail)
  - [ATG2313 is a value in the wrong notation](#scenario-atg2313-is-a-value-in-the-wrong-notation)
  - [ATG2401 is a runner the spec never declared](#scenario-atg2401-is-a-runner-the-spec-never-declared)
  - [ATG2402 is a declared runner of the wrong type](#scenario-atg2402-is-a-declared-runner-of-the-wrong-type)
  - [ATG2403 is a reference to something the spec never declared](#scenario-atg2403-is-a-reference-to-something-the-spec-never-declared)
  - [ATG2404 is a stored value shadowing a built-in](#scenario-atg2404-is-a-stored-value-shadowing-a-built-in)
  - [ATG2405 is a manifest path that resolves to nothing](#scenario-atg2405-is-a-manifest-path-that-resolves-to-nothing)
  - [ATG2501 is two scenarios sharing a name](#scenario-atg2501-is-two-scenarios-sharing-a-name)
  - [ATG2502 is a set listing the same entry twice](#scenario-atg2502-is-a-set-listing-the-same-entry-twice)
  - [a code is added to the message rather than replacing it](#scenario-a-code-is-added-to-the-message-rather-than-replacing-it)
  - [several problems each report their own code in one pass](#scenario-several-problems-each-report-their-own-code-in-one-pass)
  - [ATG3001 is a subcommand atago does not have](#scenario-atg3001-is-a-subcommand-atago-does-not-have)
  - [ATG3001 is also atago with no subcommand at all](#scenario-atg3001-is-also-atago-with-no-subcommand-at-all)
  - [ATG3002 is a subcommand called in a shape it does not accept](#scenario-atg3002-is-a-subcommand-called-in-a-shape-it-does-not-accept)
  - [ATG3101 is an option atago does not define](#scenario-atg3101-is-an-option-atago-does-not-define)
  - [ATG3102 is an option given a value it does not accept](#scenario-atg3102-is-an-option-given-a-value-it-does-not-accept)
  - [ATG3103 is an option whose companion option is not set](#scenario-atg3103-is-an-option-whose-companion-option-is-not-set)
  - [ATG3104 is two options that contradict each other](#scenario-atg3104-is-two-options-that-contradict-each-other)
  - [ATG3105 is a numeric option outside its range](#scenario-atg3105-is-a-numeric-option-outside-its-range)
  - [ATG3201 is a path that cannot be reached](#scenario-atg3201-is-a-path-that-cannot-be-reached)
  - [ATG3202 is a directory holding no specs](#scenario-atg3202-is-a-directory-holding-no-specs)
  - [ATG3203 is a selection that matched nothing under --ci](#scenario-atg3203-is-a-selection-that-matched-nothing-under---ci)
  - [ATG3204 is a rerun whose recorded failures no longer exist](#scenario-atg3204-is-a-rerun-whose-recorded-failures-no-longer-exist)
  - [ATG3205 is a write that would replace an existing file](#scenario-atg3205-is-a-write-that-would-replace-an-existing-file)
  - [ATG3206 is a destination that cannot be written](#scenario-atg3206-is-a-destination-that-cannot-be-written)
  - [ATG3207 is atago's recorded state failing to load](#scenario-atg3207-is-atagos-recorded-state-failing-to-load)
  - [ATG6001 is a request to a host the network policy denies](#scenario-atg6001-is-a-request-to-a-host-the-network-policy-denies)
  - [ATG4001 is a command line that cannot be split into arguments](#scenario-atg4001-is-a-command-line-that-cannot-be-split-into-arguments)
  - [ATG4002 is a program that could not be started](#scenario-atg4002-is-a-program-that-could-not-be-started)
  - [ATG4003 is an environment the step needs that could not be prepared](#scenario-atg4003-is-an-environment-the-step-needs-that-could-not-be-prepared)
  - [ATG4004 is a file the step depends on that cannot be read](#scenario-atg4004-is-a-file-the-step-depends-on-that-cannot-be-read)
  - [ATG4005 is a command run beside a terminal session that failed](#scenario-atg4005-is-a-command-run-beside-a-terminal-session-that-failed)
  - [ATG4101 is a step that outlasted its timeout](#scenario-atg4101-is-a-step-that-outlasted-its-timeout)
  - [ATG4102 is a service that never became ready](#scenario-atg4102-is-a-service-that-never-became-ready)
  - [ATG4201 is a peer that could not be reached](#scenario-atg4201-is-a-peer-that-could-not-be-reached)
  - [ATG4202 is a runner missing what it needs to connect](#scenario-atg4202-is-a-runner-missing-what-it-needs-to-connect)
  - [ATG4203 is a peer that was reached and refused the request](#scenario-atg4203-is-a-peer-that-was-reached-and-refused-the-request)
  - [ATG4204 is an address atago cannot make sense of](#scenario-atg4204-is-an-address-atago-cannot-make-sense-of)
  - [ATG4301 is a service that failed before it became ready](#scenario-atg4301-is-a-service-that-failed-before-it-became-ready)
  - [ATG4302 is a service addressed after it exited](#scenario-atg4302-is-a-service-addressed-after-it-exited)
  - [ATG4403 is output that could not be captured](#scenario-atg4403-is-output-that-could-not-be-captured)
  - [ATG4406 is input the program is not set up to receive](#scenario-atg4406-is-input-the-program-is-not-set-up-to-receive)
  - [ATG4501 is a store step with no result behind it](#scenario-atg4501-is-a-store-step-with-no-result-behind-it)
  - [ATG4502 is a store selector that found nothing](#scenario-atg4502-is-a-store-selector-that-found-nothing)
  - [ATG4505 is a variable the step expands that is not defined](#scenario-atg4505-is-a-variable-the-step-expands-that-is-not-defined)
  - [atago explain prints what a code means, offline](#scenario-atago-explain-prints-what-a-code-means-offline)
  - [atago explain refuses a code nobody assigned, and suggests one](#scenario-atago-explain-refuses-a-code-nobody-assigned-and-suggests-one)
  - [the JSON report carries the code as a field](#scenario-the-json-report-carries-the-code-as-a-field)
  - [an assertion failure carries no code in the JSON report](#scenario-an-assertion-failure-carries-no-code-in-the-json-report)
  - [a wrapped error reports one code, not two](#scenario-a-wrapped-error-reports-one-code-not-two)
  - [an assertion with no producing step is a load-time error](#scenario-an-assertion-with-no-producing-step-is-a-load-time-error)
  - [a store with no producing step is a load-time error](#scenario-a-store-with-no-producing-step-is-a-load-time-error)
  - [a suite block read that can never be fed is a load-time error](#scenario-a-suite-block-read-that-can-never-be-fed-is-a-load-time-error)
- [atago self-hosting / exit_code in-set matcher](#atago-self-hosting--exit_code-in-set-matcher) — 4 scenarios
  - [a listed exit code passes](#scenario-a-listed-exit-code-passes)
  - [an unlisted exit code fails and the output lists the set](#scenario-an-unlisted-exit-code-fails-and-the-output-lists-the-set)
  - [mixing not and in is a load-time error](#scenario-mixing-not-and-in-is-a-load-time-error)
  - [an empty in list is a load-time error](#scenario-an-empty-in-list-is-a-load-time-error)
- [atago self-hosting / exit code semantics](#atago-self-hosting--exit-code-semantics) — 14 scenarios
  - [a clean exit is zero](#scenario-a-clean-exit-is-zero)
  - [a general error is one](#scenario-a-general-error-is-one)
  - [a usage error is two](#scenario-a-usage-error-is-two)
  - [an arbitrary code passes through unchanged](#scenario-an-arbitrary-code-passes-through-unchanged)
  - [the single-byte ceiling is 255](#scenario-the-single-byte-ceiling-is-255)
  - [the not matcher excludes a specific code](#scenario-the-not-matcher-excludes-a-specific-code)
  - [the in matcher accepts any listed code](#scenario-the-in-matcher-accepts-any-listed-code)
  - [an unlisted code fails the in matcher and names the set](#scenario-an-unlisted-code-fails-the-in-matcher-and-names-the-set)
  - [SIGKILL is reported as 137](#scenario-sigkill-is-reported-as-137)
  - [SIGTERM is reported as 143](#scenario-sigterm-is-reported-as-143)
  - [SIGINT is reported as 130](#scenario-sigint-is-reported-as-130)
  - [a signal exit composes with the in matcher alongside normal codes](#scenario-a-signal-exit-composes-with-the-in-matcher-alongside-normal-codes)
  - [a missing command is 127 under the shell](#scenario-a-missing-command-is-127-under-the-shell)
  - [POSIX exit codes wrap modulo 256](#scenario-posix-exit-codes-wrap-modulo-256)
- [atago self-hosting / expected failures](#atago-self-hosting--expected-failures) — 15 scenarios
  - [a known bug that still fails keeps the run green](#scenario-a-known-bug-that-still-fails-keeps-the-run-green)
  - [a known bug that is fixed fails the run so it gets promoted](#scenario-a-known-bug-that-is-fixed-fails-the-run-so-it-gets-promoted)
  - [allow-xpass keeps the run green while the spec is promoted](#scenario-allow-xpass-keeps-the-run-green-while-the-spec-is-promoted)
  - [fail-fast stops for an xpass and the ledger can rerun it](#scenario-fail-fast-stops-for-an-xpass-and-the-ledger-can-rerun-it)
  - [an allowed xpass leaves nothing behind to rerun](#scenario-an-allowed-xpass-leaves-nothing-behind-to-rerun)
  - [an execution error is still an error, not an expected failure](#scenario-an-execution-error-is-still-an-error-not-an-expected-failure)
  - [a skip gate still decides on its own](#scenario-a-skip-gate-still-decides-on-its-own)
  - [an expected failure is not retried into a flake](#scenario-an-expected-failure-is-not-retried-into-a-flake)
  - [tap marks both verdicts with a TODO directive](#scenario-tap-marks-both-verdicts-with-a-todo-directive)
  - [junit routes an xfail to skipped and an xpass to failure](#scenario-junit-routes-an-xfail-to-skipped-and-an-xpass-to-failure)
  - [explain and doc show which scenarios document a known bug](#scenario-explain-and-doc-show-which-scenarios-document-a-known-bug)
  - [update-snapshots keeps the golden of an expected failure](#scenario-update-snapshots-keeps-the-golden-of-an-expected-failure)
  - [update-snapshots still reports the day the documented bug is fixed](#scenario-update-snapshots-still-reports-the-day-the-documented-bug-is-fixed)
  - [an ordinary scenario beside an expected failure is still re-recorded](#scenario-an-ordinary-scenario-beside-an-expected-failure-is-still-re-recorded)
  - [an expected failure without a reason is a load error](#scenario-an-expected-failure-without-a-reason-is-a-load-error)
- [atago self-hosting / explain](#atago-self-hosting--explain) — 12 scenarios
  - [explain summarizes a spec without running it](#scenario-explain-summarizes-a-spec-without-running-it)
  - [explain describes every matcher of a composed stream assertion](#scenario-explain-describes-every-matcher-of-a-composed-stream-assertion)
  - [explain names the line a line-scoped matcher inspects](#scenario-explain-names-the-line-a-line-scoped-matcher-inspects)
  - [explain describes file not_contains and executable matchers](#scenario-explain-describes-file-not_contains-and-executable-matchers)
  - [explain names ssh and remote-database egress](#scenario-explain-names-ssh-and-remote-database-egress)
  - [explain names pty and teardown egress](#scenario-explain-names-pty-and-teardown-egress)
  - [explain names suite lifecycle egress](#scenario-explain-names-suite-lifecycle-egress)
  - [explain names environment reads in fixtures asserts and cdp actions](#scenario-explain-names-environment-reads-in-fixtures-asserts-and-cdp-actions)
  - [explain lists pdf and teardown outputs under generates](#scenario-explain-lists-pdf-and-teardown-outputs-under-generates)
  - [explain names an http runner and describes a retry](#scenario-explain-names-an-http-runner-and-describes-a-retry)
  - [explain names a runner definition's host environment reads](#scenario-explain-names-a-runner-definitions-host-environment-reads)
  - [explain names env and command gates](#scenario-explain-names-env-and-command-gates)
- [atago self-hosting / file equals and equals_file byte-equality (#155)](#atago-self-hosting--file-equals-and-equals_file-byte-equality-155) — 13 scenarios
  - [equals_file passes for two byte-identical files](#scenario-equals_file-passes-for-two-byte-identical-files)
  - [equals matches an inline literal byte-for-byte](#scenario-equals-matches-an-inline-literal-byte-for-byte)
  - [equals_file fails the inner spec when the two files differ by one byte](#scenario-equals_file-fails-the-inner-spec-when-the-two-files-differ-by-one-byte)
  - [equals_file is byte-exact — a CRLF vs LF difference fails](#scenario-equals_file-is-byte-exact--a-crlf-vs-lf-difference-fails)
  - [a file assertion is not satisfied by a directory](#scenario-a-file-assertion-is-not-satisfied-by-a-directory)
  - [an executable assertion is not satisfied by a directory](#scenario-an-executable-assertion-is-not-satisfied-by-a-directory)
  - [a real file still satisfies both matchers](#scenario-a-real-file-still-satisfies-both-matchers)
  - [an executable failure on Windows names PATHEXT rather than a mode](#scenario-an-executable-failure-on-windows-names-pathext-rather-than-a-mode)
  - [an invisible difference is quoted in the failure output](#scenario-an-invisible-difference-is-quoted-in-the-failure-output)
  - [a trailing space difference is quoted too](#scenario-a-trailing-space-difference-is-quoted-too)
  - [an ordinary difference keeps its plain form](#scenario-an-ordinary-difference-keeps-its-plain-form)
  - [the byte-exact matchers expand ${name} like every other matcher](#scenario-the-byte-exact-matchers-expand-name-like-every-other-matcher)
  - [a variable in equals_file is reported as a variable the scenario uses](#scenario-a-variable-in-equals_file-is-reported-as-a-variable-the-scenario-uses)
- [atago self-hosting / file takes the stream matchers](#atago-self-hosting--file-takes-the-stream-matchers) — 8 scenarios
  - [the text matchers combine in one file block](#scenario-the-text-matchers-combine-in-one-file-block)
  - [line, empty, and not_equals read the file as written](#scenario-line-empty-and-not_equals-read-the-file-as-written)
  - [the line relations and yaml apply to a file](#scenario-the-line-relations-and-yaml-apply-to-a-file)
  - [matches counts its occurrences in a file](#scenario-matches-counts-its-occurrences-in-a-file)
  - [a file matcher that does not hold fails the inner run](#scenario-a-file-matcher-that-does-not-hold-fails-the-inner-run)
  - [two whole-content matchers on one file are refused](#scenario-two-whole-content-matchers-on-one-file-are-refused)
  - [mode compares the permission bits exactly](#scenario-mode-compares-the-permission-bits-exactly)
  - [a different mode fails and names both](#scenario-a-different-mode-fails-and-names-both)
- [atago self-hosting / fixture from (copy committed testdata)](#atago-self-hosting--fixture-from-copy-committed-testdata) — 2 scenarios
  - [a committed binary blob is copied verbatim into the workdir](#scenario-a-committed-binary-blob-is-copied-verbatim-into-the-workdir)
  - [copying from a missing source errors the scenario](#scenario-copying-from-a-missing-source-errors-the-scenario)
- [atago self-hosting / fixture symlink+mode+mtime, file executable, env skip](#atago-self-hosting--fixture-symlinkmodemtime-file-executable-env-skip) — 5 scenarios
  - [a symlink fixture resolves to its target](#scenario-a-symlink-fixture-resolves-to-its-target)
  - [fixture.mode sets permissions and file.executable reads them](#scenario-fixturemode-sets-permissions-and-fileexecutable-reads-them)
  - [fixture.mtime pins the modification time](#scenario-fixturemtime-pins-the-modification-time)
  - [only.env skips when the variable is unset](#scenario-onlyenv-skips-when-the-variable-is-unset)
  - [skip.env runs when the variable is unset](#scenario-skipenv-runs-when-the-variable-is-unset)
- [atago self-hosting / flaky tooling (--repeat, --retry-failed)](#atago-self-hosting--flaky-tooling---repeat---retry-failed) — 5 scenarios
  - [retry-failed recovers a flaky scenario and reports it loudly](#scenario-retry-failed-recovers-a-flaky-scenario-and-reports-it-loudly)
  - [machine reports fail a flaky scenario unless --allow-flaky accepts it](#scenario-machine-reports-fail-a-flaky-scenario-unless---allow-flaky-accepts-it)
  - [repeat surfaces flakiness that a single run would miss](#scenario-repeat-surfaces-flakiness-that-a-single-run-would-miss)
  - [a gated-out scenario reports no repeat rate](#scenario-a-gated-out-scenario-reports-no-repeat-rate)
  - [repeat and retry-failed are mutually exclusive](#scenario-repeat-and-retry-failed-are-mutually-exclusive)
- [atago self-hosting / forall generated scenarios (#656)](#atago-self-hosting--forall-generated-scenarios-656) — 8 scenarios
  - [forall expands into one scenario per generated row](#scenario-forall-expands-into-one-scenario-per-generated-row)
  - [the generated values are the same on every machine](#scenario-the-generated-values-are-the-same-on-every-machine)
  - [runs is an upper bound because duplicate rows are dropped](#scenario-runs-is-an-upper-bound-because-duplicate-rows-are-dropped)
  - [choices that look like numbers are the text written](#scenario-choices-that-look-like-numbers-are-the-text-written)
  - [the examples an author names are the first instances](#scenario-the-examples-an-author-names-are-the-first-instances)
  - [an unknown generator is a load error, not a silent default](#scenario-an-unknown-generator-is-a-load-error-not-a-silent-default)
  - [a failing generated input is shrunk to the smallest one that still fails](#scenario-a-failing-generated-input-is-shrunk-to-the-smallest-one-that-still-fails)
  - [a range up to the largest int still samples between its bounds](#scenario-a-range-up-to-the-largest-int-still-samples-between-its-bounds)
- [atago self-hosting / grpc runner](#atago-self-hosting--grpc-runner) — 3 scenarios
  - [a grpc runner without a target fails validation (exit 2)](#scenario-a-grpc-runner-without-a-target-fails-validation-exit-2)
  - [a grpc step naming an undeclared runner fails validation (exit 2)](#scenario-a-grpc-step-naming-an-undeclared-runner-fails-validation-exit-2)
  - [an unreachable server is a connection failure, not a reflection question](#scenario-an-unreachable-server-is-a-connection-failure-not-a-reflection-question)
- [atago self-hosting / hermetic environment (clear_env + pass_env)](#atago-self-hosting--hermetic-environment-clear_env--pass_env) — 5 scenarios
  - [clear_env drops inherited host variables](#scenario-clear_env-drops-inherited-host-variables)
  - [pass_env re-admits an allowlist of host variables](#scenario-pass_env-re-admits-an-allowlist-of-host-variables)
  - [explicit env wins over a passed-through host variable](#scenario-explicit-env-wins-over-a-passed-through-host-variable)
  - [pass_env without clear_env is a load-time error](#scenario-pass_env-without-clear_env-is-a-load-time-error)
  - [unset host variables in pass_env are skipped, not an error](#scenario-unset-host-variables-in-pass_env-are-skipped-not-an-error)
- [atago self-hosting / http runner](#atago-self-hosting--http-runner) — 4 scenarios
  - [a denied host is a security policy violation (exit 6)](#scenario-a-denied-host-is-a-security-policy-violation-exit-6)
  - [a db runner dialing a denied host is the same violation (exit 6)](#scenario-a-db-runner-dialing-a-denied-host-is-the-same-violation-exit-6)
  - [a file-backed db runner is not egress](#scenario-a-file-backed-db-runner-is-not-egress)
  - [an http step with an undeclared runner fails validation (exit 2)](#scenario-an-http-step-with-an-undeclared-runner-fails-validation-exit-2)
- [atago self-hosting / image](#atago-self-hosting--image) — 7 scenarios
  - [format, dimension and alpha assertions pass on a PNG](#scenario-format-dimension-and-alpha-assertions-pass-on-a-png)
  - [a pixel comparison against an identical baseline passes](#scenario-a-pixel-comparison-against-an-identical-baseline-passes)
  - [a wrong dimension assertion fails with a clear diff](#scenario-a-wrong-dimension-assertion-fails-with-a-clear-diff)
  - [a failing similar_to writes visual diff artifacts](#scenario-a-failing-similar_to-writes-visual-diff-artifacts)
  - [a similar_to baseline resolves in the scenario workdir](#scenario-a-similar_to-baseline-resolves-in-the-scenario-workdir)
  - [a workdir baseline still fails when the images differ](#scenario-a-workdir-baseline-still-fails-when-the-images-differ)
  - [a baseline that exists nowhere names both places it was looked for](#scenario-a-baseline-that-exists-nowhere-names-both-places-it-was-looked-for)
- [atago self-hosting / init](#atago-self-hosting--init) — 3 scenarios
  - [init scaffolds a runnable spec](#scenario-init-scaffolds-a-runnable-spec)
  - [init emits a resolvable schema header for editor completion](#scenario-init-emits-a-resolvable-schema-header-for-editor-completion)
  - [init refuses to overwrite without --force](#scenario-init-refuses-to-overwrite-without---force)
- [atago self-hosting / init templates](#atago-self-hosting--init-templates) — 12 scenarios
  - [every template scaffolds a schema-valid spec \[template=cli\]](#scenario-every-template-scaffolds-a-schema-valid-spec-templatecli)
  - [every template scaffolds a schema-valid spec \[template=http\]](#scenario-every-template-scaffolds-a-schema-valid-spec-templatehttp)
  - [every template scaffolds a schema-valid spec \[template=db\]](#scenario-every-template-scaffolds-a-schema-valid-spec-templatedb)
  - [every template scaffolds a schema-valid spec \[template=grpc\]](#scenario-every-template-scaffolds-a-schema-valid-spec-templategrpc)
  - [every template scaffolds a schema-valid spec \[template=ssh\]](#scenario-every-template-scaffolds-a-schema-valid-spec-templatessh)
  - [every template scaffolds a schema-valid spec \[template=browser\]](#scenario-every-template-scaffolds-a-schema-valid-spec-templatebrowser)
  - [every template scaffolds a schema-valid spec \[template=services\]](#scenario-every-template-scaffolds-a-schema-valid-spec-templateservices)
  - [list-templates names every runner family with a description](#scenario-list-templates-names-every-runner-family-with-a-description)
  - [unknown template is a configuration error](#scenario-unknown-template-is-a-configuration-error)
  - [the default cli template runs green](#scenario-the-default-cli-template-runs-green)
  - [the db template runs green with the bundled sqlite driver](#scenario-the-db-template-runs-green-with-the-bundled-sqlite-driver)
  - [the services template runs green and exercises readiness + retry](#scenario-the-services-template-runs-green-and-exercises-readiness--retry)
- [atago self-hosting / json numeric comparators](#atago-self-hosting--json-numeric-comparators) — 9 scenarios
  - [gt and gte pass on a value at or above the bound](#scenario-gt-and-gte-pass-on-a-value-at-or-above-the-bound)
  - [lt and lte pass on a value at or below the bound](#scenario-lt-and-lte-pass-on-a-value-at-or-below-the-bound)
  - [comparators work on a numeric string](#scenario-comparators-work-on-a-numeric-string)
  - [comparators apply to rows and file json targets too](#scenario-comparators-apply-to-rows-and-file-json-targets-too)
  - [a lower and an upper bound together bound a range](#scenario-a-lower-and-an-upper-bound-together-bound-a-range)
  - [a value outside the range names the bound it broke](#scenario-a-value-outside-the-range-names-the-bound-it-broke)
  - [two lower bounds or an empty range are refused](#scenario-two-lower-bounds-or-an-empty-range-are-refused)
  - [a value below the gt bound fails the inner spec](#scenario-a-value-below-the-gt-bound-fails-the-inner-spec)
  - [a non-numeric value cannot be compared and fails](#scenario-a-non-numeric-value-cannot-be-compared-and-fails)
- [atago self-hosting / json_lines](#atago-self-hosting--json_lines) — 2 scenarios
  - [json_lines succeeds through the CLI](#scenario-json_lines-succeeds-through-the-cli)
  - [duplicate line diagnostics survive the report](#scenario-duplicate-line-diagnostics-survive-the-report)
- [atago self-hosting / json_lines_pages](#atago-self-hosting--json_lines_pages) — 2 scenarios
  - [json_lines_pages succeeds through the CLI](#scenario-json_lines_pages-succeeds-through-the-cli)
  - [duplicate at a page boundary fails](#scenario-duplicate-at-a-page-boundary-fails)
- [atago self-hosting / json and yaml matcher lists (#156)](#atago-self-hosting--json-and-yaml-matcher-lists-156) — 5 scenarios
  - [a file json list asserts several paths at once](#scenario-a-file-json-list-asserts-several-paths-at-once)
  - [a single mapping still works (backward compatible)](#scenario-a-single-mapping-still-works-backward-compatible)
  - [a json list fails the inner spec when one listed path mismatches](#scenario-a-json-list-fails-the-inner-spec-when-one-listed-path-mismatches)
  - [a stdout json list against a JSON-producing command](#scenario-a-stdout-json-list-against-a-json-producing-command)
  - [a yaml list asserts several paths on one document](#scenario-a-yaml-list-asserts-several-paths-on-one-document)
- [atago self-hosting / json matcher boundary values](#atago-self-hosting--json-matcher-boundary-values) — 25 scenarios
  - [an array element is addressable by index](#scenario-an-array-element-is-addressable-by-index)
  - [a top-level array reports its length](#scenario-a-top-level-array-reports-its-length)
  - [an empty array has length zero](#scenario-an-empty-array-has-length-zero)
  - [the numeric comparators bound a value](#scenario-the-numeric-comparators-bound-a-value)
  - [a boolean value compares equal](#scenario-a-boolean-value-compares-equal)
  - [a floating-point value compares equal](#scenario-a-floating-point-value-compares-equal)
  - [a string carrying a quote compares equal](#scenario-a-string-carrying-a-quote-compares-equal)
  - [a deeply nested path resolves](#scenario-a-deeply-nested-path-resolves)
  - [a path that selects nothing fails with a clear message](#scenario-a-path-that-selects-nothing-fails-with-a-clear-message)
  - [a type mismatch failure distinguishes a string from a boolean](#scenario-a-type-mismatch-failure-distinguishes-a-string-from-a-boolean)
  - [a whitespace-only mismatch shows the surrounding spaces](#scenario-a-whitespace-only-mismatch-shows-the-surrounding-spaces)
  - [a numeric mismatch stays unquoted](#scenario-a-numeric-mismatch-stays-unquoted)
  - [a null value is spelled null, not the Go zero value](#scenario-a-null-value-is-spelled-null-not-the-go-zero-value)
  - [a failure against a null value names it as null](#scenario-a-failure-against-a-null-value-names-it-as-null)
  - [equals null asserts the field is null](#scenario-equals-null-asserts-the-field-is-null)
  - [equals null rejects every value that is not null](#scenario-equals-null-rejects-every-value-that-is-not-null)
  - [an absent path is not null either](#scenario-an-absent-path-is-not-null-either)
  - [a json check with no matcher at all is still rejected](#scenario-a-json-check-with-no-matcher-at-all-is-still-rejected)
  - [explain and doc describe a null assertion as one](#scenario-explain-and-doc-describe-a-null-assertion-as-one)
  - [exists false passes on an absent path and exists true accepts null](#scenario-exists-false-passes-on-an-absent-path-and-exists-true-accepts-null)
  - [exists false fails and shows the value the path selected](#scenario-exists-false-fails-and-shows-the-value-the-path-selected)
  - [exists cannot be combined with a value matcher](#scenario-exists-cannot-be-combined-with-a-value-matcher)
  - [a NaN bound is refused when the spec loads](#scenario-a-nan-bound-is-refused-when-the-spec-loads)
  - [an observed NaN string fails a numeric bound](#scenario-an-observed-nan-string-fails-a-numeric-bound)
  - [a bound beyond 2^53 compares with its own digits](#scenario-a-bound-beyond-253-compares-with-its-own-digits)
- [atago self-hosting / hints for look-alike keys and relative paths](#atago-self-hosting--hints-for-look-alike-keys-and-relative-paths) — 3 scenarios
  - [a key from another block is refused with the name this block takes](#scenario-a-key-from-another-block-is-refused-with-the-name-this-block-takes)
  - [a workdir path that names a file beside the spec says how to copy it in](#scenario-a-workdir-path-that-names-a-file-beside-the-spec-says-how-to-copy-it-in)
  - [body_file reads the workdir on http and beside the spec on a mock](#scenario-body_file-reads-the-workdir-on-http-and-beside-the-spec-on-a-mock)
- [atago self-hosting / line selector](#atago-self-hosting--line-selector) — 3 scenarios
  - [line selector narrows stdout to a single 1-based line](#scenario-line-selector-narrows-stdout-to-a-single-1-based-line)
  - [a trailing newline does not add a phantom final line](#scenario-a-trailing-newline-does-not-add-a-phantom-final-line)
  - [an out-of-range line fails the inner spec](#scenario-an-out-of-range-line-fails-the-inner-spec)
- [atago self-hosting / stream text matchers fold CRLF](#atago-self-hosting--stream-text-matchers-fold-crlf) — 12 scenarios
  - [equals folds a CRLF body to its LF form](#scenario-equals-folds-a-crlf-body-to-its-lf-form)
  - [equals tolerates the phantom trailing CRLF](#scenario-equals-tolerates-the-phantom-trailing-crlf)
  - [contains folds CRLF for a multi-line needle](#scenario-contains-folds-crlf-for-a-multi-line-needle)
  - [contains authored with CRLF matches LF-folded output](#scenario-contains-authored-with-crlf-matches-lf-folded-output)
  - [contains list every multi-line element folds](#scenario-contains-list-every-multi-line-element-folds)
  - [matches anchors a line over CRLF with the multiline flag](#scenario-matches-anchors-a-line-over-crlf-with-the-multiline-flag)
  - [matches a literal newline in the pattern over CRLF](#scenario-matches-a-literal-newline-in-the-pattern-over-crlf)
  - [not_contains stays clear of an absent multi-line needle](#scenario-not_contains-stays-clear-of-an-absent-multi-line-needle)
  - [not_matches passes for an anchored line that is absent](#scenario-not_matches-passes-for-an-anchored-line-that-is-absent)
  - [the line selector strips the trailing CR](#scenario-the-line-selector-strips-the-trailing-cr)
  - [json parses a CRLF-formatted document](#scenario-json-parses-a-crlf-formatted-document)
  - [folding does not make an absent multi-line needle match](#scenario-folding-does-not-make-an-absent-multi-line-needle-match)
- [atago self-hosting / line relations (#658)](#atago-self-hosting--line-relations-658) — 6 scenarios
  - [sorted output is a permutation of the input](#scenario-sorted-output-is-a-permutation-of-the-input)
  - [two inputs that differ only in order produce the same lines](#scenario-two-inputs-that-differ-only-in-order-produce-the-same-lines)
  - [output is a subset of a larger reference](#scenario-output-is-a-subset-of-a-larger-reference)
  - [a duplicated line is not a subset of a reference that has it once](#scenario-a-duplicated-line-is-not-a-subset-of-a-reference-that-has-it-once)
  - [a failing relation names the missing and the unexpected lines](#scenario-a-failing-relation-names-the-missing-and-the-unexpected-lines)
  - [a relation against no lines at all is refused at load](#scenario-a-relation-against-no-lines-at-all-is-refused-at-load)
- [atago self-hosting / list](#atago-self-hosting--list) — 4 scenarios
  - [list surfaces suites, scenarios, tags, and gates](#scenario-list-surfaces-suites-scenarios-tags-and-gates)
  - [list --json is a stable machine contract](#scenario-list---json-is-a-stable-machine-contract)
  - [list marks an expect_fail scenario](#scenario-list-marks-an-expect_fail-scenario)
  - [a directory of .atago.yml specs is discovered by run and list](#scenario-a-directory-of-atagoyml-specs-is-discovered-by-run-and-list)
- [atago self-hosting / loader rejects malformed specs](#atago-self-hosting--loader-rejects-malformed-specs) — 31 scenarios
  - [an empty scenario list is rejected](#scenario-an-empty-scenario-list-is-rejected)
  - [a wrong version string is rejected](#scenario-a-wrong-version-string-is-rejected)
  - [an unknown top-level field is rejected with its position](#scenario-an-unknown-top-level-field-is-rejected-with-its-position)
  - [a step that sets two actions is rejected](#scenario-a-step-that-sets-two-actions-is-rejected)
  - [a stream assertion with no matcher is rejected](#scenario-a-stream-assertion-with-no-matcher-is-rejected)
  - [combining equals with another matcher is rejected](#scenario-combining-equals-with-another-matcher-is-rejected)
  - [a line index below one is rejected](#scenario-a-line-index-below-one-is-rejected)
  - [combining a line selector with json is rejected](#scenario-combining-a-line-selector-with-json-is-rejected)
  - [a duplicate scenario name is rejected](#scenario-a-duplicate-scenario-name-is-rejected)
  - [an empty run command is rejected](#scenario-an-empty-run-command-is-rejected)
  - [an unparseable timeout is rejected with an example](#scenario-an-unparseable-timeout-is-rejected-with-an-example)
  - [a fixture with two content sources is rejected](#scenario-a-fixture-with-two-content-sources-is-rejected)
  - [an absolute changes glob is rejected as not workdir-relative](#scenario-an-absolute-changes-glob-is-rejected-as-not-workdir-relative)
  - [the inline stdin form is a scalar, not a mapping key](#scenario-the-inline-stdin-form-is-a-scalar-not-a-mapping-key)
  - [a wrong-typed exit_code is rejected with its position and excerpt](#scenario-a-wrong-typed-exit_code-is-rejected-with-its-position-and-excerpt)
  - [a missing target names the reason without syscall noise](#scenario-a-missing-target-names-the-reason-without-syscall-noise)
  - [an empty directory says how to create a first spec](#scenario-an-empty-directory-says-how-to-create-a-first-spec)
  - [a cwd that traverses out of the workdir is refused before running](#scenario-a-cwd-that-traverses-out-of-the-workdir-is-refused-before-running)
  - [a gate with no condition is rejected](#scenario-a-gate-with-no-condition-is-rejected)
  - [skip and only naming the same condition are rejected](#scenario-skip-and-only-naming-the-same-condition-are-rejected)
  - [gates naming different fields still load](#scenario-gates-naming-different-fields-still-load)
  - [an empty deterministic compare list is rejected](#scenario-an-empty-deterministic-compare-list-is-rejected)
  - [an empty-matching pattern under a count bound is rejected](#scenario-an-empty-matching-pattern-under-a-count-bound-is-rejected)
  - [an empty-matching store capture is rejected](#scenario-an-empty-matching-store-capture-is-rejected)
  - [an empty-matching scrub rule is rejected](#scenario-an-empty-matching-scrub-rule-is-rejected)
  - [matchers of one assert that contradict each other are rejected](#scenario-matchers-of-one-assert-that-contradict-each-other-are-rejected)
  - [a file assertion with no matcher names the size bounds too](#scenario-a-file-assertion-with-no-matcher-names-the-size-bounds-too)
  - [a file assertion with two whole-content matchers names them](#scenario-a-file-assertion-with-two-whole-content-matchers-names-them)
  - [a list written where one value belongs names the key and the shape](#scenario-a-list-written-where-one-value-belongs-names-the-key-and-the-shape)
  - [of several unknown keys the first one written is reported](#scenario-of-several-unknown-keys-the-first-one-written-is-reported)
  - [a mapping written where text belongs names the key too](#scenario-a-mapping-written-where-text-belongs-names-the-key-too)
- [atago self-hosting / manifest](#atago-self-hosting--manifest) — 6 scenarios
  - [manifest emits a stable JSON summary without running the spec](#scenario-manifest-emits-a-stable-json-summary-without-running-the-spec)
  - [manifest does not execute the spec's commands](#scenario-manifest-does-not-execute-the-specs-commands)
  - [manifest carries the declarative fields of steps and runners](#scenario-manifest-carries-the-declarative-fields-of-steps-and-runners)
  - [manifest describes the suite lifecycle outputs and the subject build](#scenario-manifest-describes-the-suite-lifecycle-outputs-and-the-subject-build)
  - [an assert step carries the assertion, not only its target](#scenario-an-assert-step-carries-the-assertion-not-only-its-target)
  - [explain and manifest substitute a matrix row into the step text](#scenario-explain-and-manifest-substitute-a-matrix-row-into-the-step-text)
- [atago self-hosting / matrix scenarios](#atago-self-hosting--matrix-scenarios) — 5 scenarios
  - [matrix expands into one scenario per row](#scenario-matrix-expands-into-one-scenario-per-row)
  - [matrix without a templated name gets a deterministic suffix](#scenario-matrix-without-a-templated-name-gets-a-deterministic-suffix)
  - [escaped matrix name reference stays literal when row binds it](#scenario-escaped-matrix-name-reference-stays-literal-when-row-binds-it)
  - [stdout_to expands a matrix variable into the redirect target \[who=alice\]](#scenario-stdout_to-expands-a-matrix-variable-into-the-redirect-target-whoalice)
  - [stdout_to expands a matrix variable into the redirect target \[who=bob\]](#scenario-stdout_to-expands-a-matrix-variable-into-the-redirect-target-whobob)
- [atago self-hosting / matrix expansion boundary values](#atago-self-hosting--matrix-expansion-boundary-values) — 6 scenarios
  - [each row substitutes into the scenario name](#scenario-each-row-substitutes-into-the-scenario-name)
  - [a row with several variables substitutes all of them](#scenario-a-row-with-several-variables-substitutes-all-of-them)
  - [a single-row matrix expands to exactly one scenario](#scenario-a-single-row-matrix-expands-to-exactly-one-scenario)
  - [an empty matrix row list is a load-time error](#scenario-an-empty-matrix-row-list-is-a-load-time-error)
  - [rows that expand to the same name are rejected as duplicates](#scenario-rows-that-expand-to-the-same-name-are-rejected-as-duplicates)
  - [a row that leaves a referenced name unbound is a load-time error](#scenario-a-row-that-leaves-a-referenced-name-unbound-is-a-load-time-error)
- [atago self-hosting / mock http server (offline API-client testing)](#atago-self-hosting--mock-http-server-offline-api-client-testing) — 12 scenarios
  - [count, header, and body-json asserts pass against a real client](#scenario-count-header-and-body-json-asserts-pass-against-a-real-client)
  - [a route payload can name its own server](#scenario-a-route-payload-can-name-its-own-server)
  - [a query matcher checks the parameters the client sent](#scenario-a-query-matcher-checks-the-parameters-the-client-sent)
  - [where filters which requests count and min/max bound them](#scenario-where-filters-which-requests-count-and-minmax-bound-them)
  - [an invalid where filter fails instead of matching nothing](#scenario-an-invalid-where-filter-fails-instead-of-matching-nothing)
  - [a body check on a body larger than the capture limit fails](#scenario-a-body-check-on-a-body-larger-than-the-capture-limit-fails)
  - [a failing where count marks the requests that matched](#scenario-a-failing-where-count-marks-the-requests-that-matched)
  - [contradictory mock count bounds are load-time errors](#scenario-contradictory-mock-count-bounds-are-load-time-errors)
  - [a failing count summarizes the recorded requests](#scenario-a-failing-count-summarizes-the-recorded-requests)
  - [an unknown mock name in an assert is a load-time error](#scenario-an-unknown-mock-name-in-an-assert-is-a-load-time-error)
  - [a route that can never answer is a load-time error](#scenario-a-route-that-can-never-answer-is-a-load-time-error)
  - [a Host header and json null reach the wire](#scenario-a-host-header-and-json-null-reach-the-wire)
- [atago self-hosting / combined stream matchers](#atago-self-hosting--combined-stream-matchers) — 6 scenarios
  - [contains and not_contains hold together](#scenario-contains-and-not_contains-hold-together)
  - [matches and not_matches hold together](#scenario-matches-and-not_matches-hold-together)
  - [all four text matchers compose](#scenario-all-four-text-matchers-compose)
  - [a combined matcher composes with a line selector](#scenario-a-combined-matcher-composes-with-a-line-selector)
  - [a failing member fails the inner spec and names the offender](#scenario-a-failing-member-fails-the-inner-spec-and-names-the-offender)
  - [mixing a whole-stream matcher with a text matcher is a load error](#scenario-mixing-a-whole-stream-matcher-with-a-text-matcher-is-a-load-error)
- [atago self-hosting / not_equals matcher](#atago-self-hosting--not_equals-matcher) — 4 scenarios
  - [not_equals passes when stdout differs from the given text](#scenario-not_equals-passes-when-stdout-differs-from-the-given-text)
  - [not_equals is trailing-newline tolerant like equals](#scenario-not_equals-is-trailing-newline-tolerant-like-equals)
  - [not_equals composes with a line selector](#scenario-not_equals-composes-with-a-line-selector)
  - [not_equals fails the inner spec when the text matches exactly](#scenario-not_equals-fails-the-inner-spec-when-the-text-matches-exactly)
- [atago self-hosting / observing_proxy](#atago-self-hosting--observing_proxy) — 4 scenarios
  - [observing_proxy succeeds through the CLI](#scenario-observing_proxy-succeeds-through-the-cli)
  - [an expanded remote upstream is refused before requests run](#scenario-an-expanded-remote-upstream-is-refused-before-requests-run)
  - [a literal remote upstream is refused at load time](#scenario-a-literal-remote-upstream-is-refused-at-load-time)
  - [service readiness can supply the upstream URL](#scenario-service-readiness-can-supply-the-upstream-url)
- [atago self-hosting / parallel](#atago-self-hosting--parallel) — 3 scenarios
  - [parallel run passes and stays deterministic](#scenario-parallel-run-passes-and-stays-deterministic)
  - [fail-fast stops after the first failure](#scenario-fail-fast-stops-after-the-first-failure)
  - [scenario-scoped services stay isolated under parallel workers](#scenario-scenario-scoped-services-stay-isolated-under-parallel-workers)
- [atago self-hosting / forward-slash spec paths resolve on every OS](#atago-self-hosting--forward-slash-spec-paths-resolve-on-every-os) — 7 scenarios
  - [stdout_to creates a nested parent directory](#scenario-stdout_to-creates-a-nested-parent-directory)
  - [stderr_to creates its own nested parent directory](#scenario-stderr_to-creates-its-own-nested-parent-directory)
  - [a fixture at a nested forward-slash path is created and addressable](#scenario-a-fixture-at-a-nested-forward-slash-path-is-created-and-addressable)
  - [a file assert reaches a deeply nested fixture by forward-slash path](#scenario-a-file-assert-reaches-a-deeply-nested-fixture-by-forward-slash-path)
  - [a dir assert addresses a nested tree and child by forward-slash path](#scenario-a-dir-assert-addresses-a-nested-tree-and-child-by-forward-slash-path)
  - [equals_file compares two files addressed by forward-slash paths](#scenario-equals_file-compares-two-files-addressed-by-forward-slash-paths)
  - [a redirect path may not escape the workdir via a nested traversal](#scenario-a-redirect-path-may-not-escape-the-workdir-via-a-nested-traversal)
- [atago self-hosting / pdf assertion](#atago-self-hosting--pdf-assertion) — 6 scenarios
  - [pdf assertions cover page count, metadata, and text](#scenario-pdf-assertions-cover-page-count-metadata-and-text)
  - [a non-pdf file fails the pdf target](#scenario-a-non-pdf-file-fails-the-pdf-target)
  - [metadata is found inside a compressed object stream](#scenario-metadata-is-found-inside-a-compressed-object-stream)
  - [a wrong expectation still fails against compressed metadata](#scenario-a-wrong-expectation-still-fails-against-compressed-metadata)
  - [a stream that ends without a newline does not swallow the next object](#scenario-a-stream-that-ends-without-a-newline-does-not-swallow-the-next-object)
  - [page count and text come from the document structure](#scenario-page-count-and-text-come-from-the-document-structure)
- [atago self-hosting / peak_rss](#atago-self-hosting--peak_rss) — 2 scenarios
  - [peak_rss succeeds through the CLI](#scenario-peak_rss-succeeds-through-the-cli)
  - [a one-byte budget fails with the measured RSS](#scenario-a-one-byte-budget-fails-with-the-measured-rss)
- [atago self-hosting / directory manifest](#atago-self-hosting--directory-manifest) — 7 scenarios
  - [a manifest applies to a spec nested below it](#scenario-a-manifest-applies-to-a-spec-nested-below-it)
  - [the nearest manifest wins](#scenario-the-nearest-manifest-wins)
  - [a spec's own values beat the manifest](#scenario-a-specs-own-values-beat-the-manifest)
  - [specdir points at the spec's own directory](#scenario-specdir-points-at-the-specs-own-directory)
  - [explain names the manifest that applied](#scenario-explain-names-the-manifest-that-applied)
  - [a manifest pointing at a missing fixtures dir fails to load](#scenario-a-manifest-pointing-at-a-missing-fixtures-dir-fails-to-load)
  - [an unknown manifest key is rejected](#scenario-an-unknown-manifest-key-is-rejected)
- [atago self-hosting / pty](#atago-self-hosting--pty) — 20 scenarios
  - [a pty step sees a terminal where a run step sees a pipe](#scenario-a-pty-step-sees-a-terminal-where-a-run-step-sees-a-pipe)
  - [a never-matching expect fails with the pattern in the block](#scenario-a-never-matching-expect-fails-with-the-pattern-in-the-block)
  - [named keys transmit their documented bytes and ctrl-c aborts](#scenario-named-keys-transmit-their-documented-bytes-and-ctrl-c-aborts)
  - [shift-tab, meta chords, and modified arrows transmit their xterm bytes](#scenario-shift-tab-meta-chords-and-modified-arrows-transmit-their-xterm-bytes)
  - [a bracketed paste is delivered wrapped, and refused when unasked for](#scenario-a-bracketed-paste-is-delivered-wrapped-and-refused-when-unasked-for)
  - [a resize delivers the new size and the screen follows it](#scenario-a-resize-delivers-the-new-size-and-the-screen-follows-it)
  - [a session can change the world and watch the program notice](#scenario-a-session-can-change-the-world-and-watch-the-program-notice)
  - [a mouse click is delivered as an SGR report, and refused when unasked for](#scenario-a-mouse-click-is-delivered-as-an-sgr-report-and-refused-when-unasked-for)
  - [screen attrs check colors and styling, not only text](#scenario-screen-attrs-check-colors-and-styling-not-only-text)
  - [an unknown key name is a load-time error listing the vocabulary](#scenario-an-unknown-key-name-is-a-load-time-error-listing-the-vocabulary)
  - [screen asserts see the final frame where the transcript sees history](#scenario-screen-asserts-see-the-final-frame-where-the-transcript-sees-history)
  - [a wide character at the right margin autowraps](#scenario-a-wide-character-at-the-right-margin-autowraps)
  - [a wide character that no longer fits wraps instead of vanishing](#scenario-a-wide-character-that-no-longer-fits-wraps-instead-of-vanishing)
  - [screen preserves a decomposed grapheme's combining mark](#scenario-screen-preserves-a-decomposed-graphemes-combining-mark)
  - [a screen snapshot round-trips through update and compare](#scenario-a-screen-snapshot-round-trips-through-update-and-compare)
  - [a screen assert without a pty step is a load-time error](#scenario-a-screen-assert-without-a-pty-step-is-a-load-time-error)
  - [a send referencing an undefined variable is an execution error, not typed literally](#scenario-a-send-referencing-an-undefined-variable-is-an-execution-error-not-typed-literally)
  - [an expect does not match the echo of its own send](#scenario-an-expect-does-not-match-the-echo-of-its-own-send)
  - [a program's own copy of the input still satisfies an expect](#scenario-a-programs-own-copy-of-the-input-still-satisfies-an-expect)
  - [a signaled child reports 128+signal from both runners](#scenario-a-signaled-child-reports-128signal-from-both-runners)
- [atago self-hosting / pty graphics](#atago-self-hosting--pty-graphics) — 9 scenarios
  - [a kitty terminal acknowledges the graphics query and reports its cell size](#scenario-a-kitty-terminal-acknowledges-the-graphics-query-and-reports-its-cell-size)
  - [without graphics the terminal answers only DA1](#scenario-without-graphics-the-terminal-answers-only-da1)
  - [a status report does not overtake an earlier device-attributes reply](#scenario-a-status-report-does-not-overtake-an-earlier-device-attributes-reply)
  - [drawn images are recorded whether sent as PNG or as chunked raw pixels](#scenario-drawn-images-are-recorded-whether-sent-as-png-or-as-chunked-raw-pixels)
  - [a session waits for an image to arrive](#scenario-a-session-waits-for-an-image-to-arrive)
  - [images the program deletes leave the screen and a hidden one can come back](#scenario-images-the-program-deletes-leave-the-screen-and-a-hidden-one-can-come-back)
  - [an image that was not drawn fails and lists what was](#scenario-an-image-that-was-not-drawn-fails-and-lists-what-was)
  - [graphics and images mistakes are load-time errors](#scenario-graphics-and-images-mistakes-are-load-time-errors)
  - [cached kitty pixels survive alternate screen exit and live comparisons resolve workdir baselines](#scenario-cached-kitty-pixels-survive-alternate-screen-exit-and-live-comparisons-resolve-workdir-baselines)
- [atago self-hosting / pty (portable)](#atago-self-hosting--pty-portable) — 10 scenarios
  - [a pty step starts a command, captures its output, and reports exit 0](#scenario-a-pty-step-starts-a-command-captures-its-output-and-reports-exit-0)
  - [a pty step surfaces a command's non-zero exit code](#scenario-a-pty-step-surfaces-a-commands-non-zero-exit-code)
  - [sequential expects match successive output in declaration order](#scenario-sequential-expects-match-successive-output-in-declaration-order)
  - [an expect pattern is a regular expression, not a literal](#scenario-an-expect-pattern-is-a-regular-expression-not-a-literal)
  - [a screen assert reads the rendered frame sized by rows and cols](#scenario-a-screen-assert-reads-the-rendered-frame-sized-by-rows-and-cols)
  - [a mid-session resize succeeds on every platform](#scenario-a-mid-session-resize-succeeds-on-every-platform)
  - [a pty step drives the atago binary directly with no shell](#scenario-a-pty-step-drives-the-atago-binary-directly-with-no-shell)
  - [a pty drives atago running an inner spec to a green result](#scenario-a-pty-drives-atago-running-an-inner-spec-to-a-green-result)
  - [a never-matching expect fails and names the pattern in the transcript](#scenario-a-never-matching-expect-fails-and-names-the-pattern-in-the-transcript)
  - [a stable_for above the session budget is a load-time error](#scenario-a-stable_for-above-the-session-budget-is-a-load-time-error)
- [atago self-hosting / pty_repeat](#atago-self-hosting--pty_repeat) — 3 scenarios
  - [pty_repeat succeeds through the CLI](#scenario-pty_repeat-succeeds-through-the-cli)
  - [until exhaustion names the last allowed iteration](#scenario-until-exhaustion-names-the-last-allowed-iteration)
  - [failed repeated waits retain iteration and timing](#scenario-failed-repeated-waits-retain-iteration-and-timing)
- [atago self-hosting / record (spec skeleton from an observed run)](#atago-self-hosting--record-spec-skeleton-from-an-observed-run) — 20 scenarios
  - [record then run round-trips green](#scenario-record-then-run-round-trips-green)
  - [recorded arguments with quotes and backslashes replay unchanged](#scenario-recorded-arguments-with-quotes-and-backslashes-replay-unchanged)
  - [refusing to overwrite without --force](#scenario-refusing-to-overwrite-without---force)
  - [record --pty refuses an existing --out before driving the session](#scenario-record---pty-refuses-an-existing---out-before-driving-the-session)
  - [an observed stderr diagnostic is anchored, not dropped](#scenario-an-observed-stderr-diagnostic-is-anchored-not-dropped)
  - [created files become exists asserts (shell mode)](#scenario-created-files-become-exists-asserts-shell-mode)
  - [a shell command line with a tab in it records a spec that loads](#scenario-a-shell-command-line-with-a-tab-in-it-records-a-spec-that-loads)
  - [snapshot mode writes a golden the run then matches](#scenario-snapshot-mode-writes-a-golden-the-run-then-matches)
  - [no command is a usage error](#scenario-no-command-is-a-usage-error)
  - [argv boundaries survive spaced arguments](#scenario-argv-boundaries-survive-spaced-arguments)
  - [a shell metacharacter argument stays one token](#scenario-a-shell-metacharacter-argument-stays-one-token)
  - [record --pty records a live session and the generated spec replays green](#scenario-record---pty-records-a-live-session-and-the-generated-spec-replays-green)
  - [record --pty replays two prompt-gated sends](#scenario-record---pty-replays-two-prompt-gated-sends)
  - [record --pty of a silent program anchors on nothing rather than on the echo](#scenario-record---pty-of-a-silent-program-anchors-on-nothing-rather-than-on-the-echo)
  - [record --pty of a no-input command yields a session-less spec that replays green](#scenario-record---pty-of-a-no-input-command-yields-a-session-less-spec-that-replays-green)
  - [a prompt with regex metacharacters is escaped in the generated expect](#scenario-a-prompt-with-regex-metacharacters-is-escaped-in-the-generated-expect)
  - [recorded text containing dollar-brace round-trips as literal text](#scenario-recorded-text-containing-dollar-brace-round-trips-as-literal-text)
  - [a recorded secret placeholder replays green with the env set and is guarded when unset](#scenario-a-recorded-secret-placeholder-replays-green-with-the-env-set-and-is-guarded-when-unset)
  - [a raw-mode (TUI) keystroke is recorded literally, not as a secret](#scenario-a-raw-mode-tui-keystroke-is-recorded-literally-not-as-a-secret)
  - [record --pty of a never-exiting program times out instead of hanging](#scenario-record---pty-of-a-never-exiting-program-times-out-instead-of-hanging)
- [atago self-hosting / report formats agree on outcomes](#atago-self-hosting--report-formats-agree-on-outcomes) — 12 scenarios
  - [json report carries per-scenario verdicts and a failures array](#scenario-json-report-carries-per-scenario-verdicts-and-a-failures-array)
  - [junit report tallies tests, failures, skipped, and errors](#scenario-junit-report-tallies-tests-failures-skipped-and-errors)
  - [tap report emits the plan, a not ok line, and a SKIP directive](#scenario-tap-report-emits-the-plan-a-not-ok-line-and-a-skip-directive)
  - [gha report annotates the failure and summarizes the counts](#scenario-gha-report-annotates-the-failure-and-summarizes-the-counts)
  - [console report prints the same counts in its summary line](#scenario-console-report-prints-the-same-counts-in-its-summary-line)
  - [an all-passing run reports a zero-failure suite and exits zero](#scenario-an-all-passing-run-reports-a-zero-failure-suite-and-exits-zero)
  - [a spec that failed to load is named by every report format](#scenario-a-spec-that-failed-to-load-is-named-by-every-report-format)
  - [a run whose specs all failed to load still reports them](#scenario-a-run-whose-specs-all-failed-to-load-still-reports-them)
  - [an errored step is counted as an error, not a failure, across formats](#scenario-an-errored-step-is-counted-as-an-error-not-a-failure-across-formats)
  - [a failed teardown surfaces in junit, tap, and gha without changing the verdict](#scenario-a-failed-teardown-surfaces-in-junit-tap-and-gha-without-changing-the-verdict)
  - [a snapshot rewrite is reported by the console and every machine format](#scenario-a-snapshot-rewrite-is-reported-by-the-console-and-every-machine-format)
  - [tap diagnostics stay valid YAML for awkward captured output](#scenario-tap-diagnostics-stay-valid-yaml-for-awkward-captured-output)
- [atago self-hosting / reports](#atago-self-hosting--reports) — 11 scenarios
  - [JUnit report is XML with a testsuite and testcase](#scenario-junit-report-is-xml-with-a-testsuite-and-testcase)
  - [GitHub Actions annotations are emitted on failure](#scenario-github-actions-annotations-are-emitted-on-failure)
  - [TAP report is a numbered TAP 13 stream with ok / not ok points](#scenario-tap-report-is-a-numbered-tap-13-stream-with-ok--not-ok-points)
  - [TAP escapes a backslash before a hash so a name cannot forge a SKIP](#scenario-tap-escapes-a-backslash-before-a-hash-so-a-name-cannot-forge-a-skip)
  - [failure artifacts are written and referenced in the JSON report](#scenario-failure-artifacts-are-written-and-referenced-in-the-json-report)
  - [a multi-line snapshot failure renders a unified diff with hunks](#scenario-a-multi-line-snapshot-failure-renders-a-unified-diff-with-hunks)
  - [a failure names the command it was observed under](#scenario-a-failure-names-the-command-it-was-observed-under)
  - [a failure against an empty stream reports the stream as empty](#scenario-a-failure-against-an-empty-stream-reports-the-stream-as-empty)
  - [an exit_code failure states that the command printed nothing](#scenario-an-exit_code-failure-states-that-the-command-printed-nothing)
  - [a stdout failure points at stderr when the text is there](#scenario-a-stdout-failure-points-at-stderr-when-the-text-is-there)
  - [an empty stream that ended early says so in the failure block](#scenario-an-empty-stream-that-ended-early-says-so-in-the-failure-block)
- [atago self-hosting / rerun-failed](#atago-self-hosting--rerun-failed) — 9 scenarios
  - [a null rerun ledger is rejected instead of reading as empty](#scenario-a-null-rerun-ledger-is-rejected-instead-of-reading-as-empty)
  - [a failing run is recorded and rerun-failed selects only it](#scenario-a-failing-run-is-recorded-and-rerun-failed-selects-only-it)
  - [rerun-failed with nothing recorded is a no-op success](#scenario-rerun-failed-with-nothing-recorded-is-a-no-op-success)
  - [rerun-failed with a filter preserves the still-failing scenarios it did not run](#scenario-rerun-failed-with-a-filter-preserves-the-still-failing-scenarios-it-did-not-run)
  - [a fail-fast run keeps the recorded failures it never got to](#scenario-a-fail-fast-run-keeps-the-recorded-failures-it-never-got-to)
  - [a fail-fast run does not blame a rename for the spec it never loaded](#scenario-a-fail-fast-run-does-not-blame-a-rename-for-the-spec-it-never-loaded)
  - [rerun-failed names the recorded failures that no longer match](#scenario-rerun-failed-names-the-recorded-failures-that-no-longer-match)
  - [rerun-failed does not blame a rename for a spec it was not aimed at](#scenario-rerun-failed-does-not-blame-a-rename-for-a-spec-it-was-not-aimed-at)
  - [rerun-failed stays quiet when every recorded failure still exists](#scenario-rerun-failed-stays-quiet-when-every-recorded-failure-still-exists)
- [atago self-hosting / retry until](#atago-self-hosting--retry-until) — 3 scenarios
  - [retry polls until the condition becomes true](#scenario-retry-polls-until-the-condition-becomes-true)
  - [retry fails the inner spec when until never holds](#scenario-retry-fails-the-inner-spec-when-until-never-holds)
  - [until with a changes target is a load-time error](#scenario-until-with-a-changes-target-is-a-load-time-error)
- [atago self-hosting / run](#atago-self-hosting--run) — 11 scenarios
  - [a passing spec exits zero and reports PASS](#scenario-a-passing-spec-exits-zero-and-reports-pass)
  - [a failing assertion exits one and reports the failure](#scenario-a-failing-assertion-exits-one-and-reports-the-failure)
  - [an exit_code failure surfaces the command's stderr](#scenario-an-exit_code-failure-surfaces-the-commands-stderr)
  - [an exit_code failure surfaces the command's stderr (windows)](#scenario-an-exit_code-failure-surfaces-the-commands-stderr-windows)
  - [an exit_code failure falls back to stdout when stderr is silent](#scenario-an-exit_code-failure-falls-back-to-stdout-when-stderr-is-silent)
  - [an exit_code failure falls back to stdout when stderr is silent (windows)](#scenario-an-exit_code-failure-falls-back-to-stdout-when-stderr-is-silent-windows)
  - [a parse error exits with code two](#scenario-a-parse-error-exits-with-code-two)
  - [JSON report is valid JSON with a passed status](#scenario-json-report-is-valid-json-with-a-passed-status)
  - [a flag after the spec path is still a flag](#scenario-a-flag-after-the-spec-path-is-still-a-flag)
  - [a flag between two spec paths is still a flag](#scenario-a-flag-between-two-spec-paths-is-still-a-flag)
  - [a double dash keeps later arguments as paths](#scenario-a-double-dash-keeps-later-arguments-as-paths)
- [atago self-hosting / run feedback](#atago-self-hosting--run-feedback) — 10 scenarios
  - [warnings print before the run and a count closes stderr](#scenario-warnings-print-before-the-run-and-a-count-closes-stderr)
  - [a run without warnings prints no count](#scenario-a-run-without-warnings-prints-no-count)
  - [under gha a warning is the annotation alone and the count a notice](#scenario-under-gha-a-warning-is-the-annotation-alone-and-the-count-a-notice)
  - [under tap a warning is the stderr line alone](#scenario-under-tap-a-warning-is-the-stderr-line-alone)
  - [an unchecked non-zero exit fails at the step that exited](#scenario-an-unchecked-non-zero-exit-fails-at-the-step-that-exited)
  - [an exit the spec checks gets no earlier-step note](#scenario-an-exit-the-spec-checks-gets-no-earlier-step-note)
  - [a JSON path that selects nothing shows the document](#scenario-a-json-path-that-selects-nothing-shows-the-document)
  - [the summary counts failed checks when they outnumber failed scenarios](#scenario-the-summary-counts-failed-checks-when-they-outnumber-failed-scenarios)
  - [a quiet run prints a progress line on stderr](#scenario-a-quiet-run-prints-a-progress-line-on-stderr)
  - [a short run prints no progress line](#scenario-a-short-run-prints-no-progress-line)
- [atago self-hosting / sandbox_home (isolated per-OS home)](#atago-self-hosting--sandbox_home-isolated-per-os-home) — 5 scenarios
  - [Unix XDG family — write config, read it back, inspect it under the workdir](#scenario-unix-xdg-family--write-config-read-it-back-inspect-it-under-the-workdir)
  - [Windows APPDATA family — write config, read it back, inspect it under the workdir](#scenario-windows-appdata-family--write-config-read-it-back-inspect-it-under-the-workdir)
  - [cwd anchors the run, but sandbox_home stays at the workdir ROOT (Unix)](#scenario-cwd-anchors-the-run-but-sandbox_home-stays-at-the-workdir-root-unix)
  - [Unix sandbox_home withholds the session bus and the host runtime dir](#scenario-unix-sandbox_home-withholds-the-session-bus-and-the-host-runtime-dir)
  - [Unix service sandbox_home sees the isolated home](#scenario-unix-service-sandbox_home-sees-the-isolated-home)
- [verbatim scalars](#verbatim-scalars) — 3 scenarios
  - [unquoted literals keep their digits in matchers, env, and fixtures](#scenario-unquoted-literals-keep-their-digits-in-matchers-env-and-fixtures)
  - [output that lacks the literal fails instead of matching a shortened one](#scenario-output-that-lacks-the-literal-fails-instead-of-matching-a-shortened-one)
  - [a json matcher keeps YAML's typing, so true is not the text true](#scenario-a-json-matcher-keeps-yamls-typing-so-true-is-not-the-text-true)
- [atago self-hosting / screen_geometry](#atago-self-hosting--screen_geometry) — 2 scenarios
  - [screen_geometry succeeds through the CLI](#scenario-screen_geometry-succeeds-through-the-cli)
  - [incorrect expected grapheme width fails](#scenario-incorrect-expected-grapheme-width-fails)
- [atago self-hosting / screen_image_regions](#atago-self-hosting--screen_image_regions) — 5 scenarios
  - [screen_image_regions succeeds through the CLI](#scenario-screen_image_regions-succeeds-through-the-cli)
  - [a missing thumbnail cannot borrow another blocks image](#scenario-a-missing-thumbnail-cannot-borrow-another-blocks-image)
  - [kitty placeholders count in live waits and final regions](#scenario-kitty-placeholders-count-in-live-waits-and-final-regions)
  - [a kitty placeholder copy cannot satisfy another blocks minimum](#scenario-a-kitty-placeholder-copy-cannot-satisfy-another-blocks-minimum)
  - [max_count catches a block that draws its picture twice](#scenario-max_count-catches-a-block-that-draws-its-picture-twice)
- [atago self-hosting / security](#atago-self-hosting--security) — 12 scenarios
  - [retry keeps a security violation from an earlier attempt](#scenario-retry-keeps-a-security-violation-from-an-earlier-attempt)
  - [repeat keeps a security violation from a later iteration](#scenario-repeat-keeps-a-security-violation-from-a-later-iteration)
  - [security denial in teardown is a failing report](#scenario-security-denial-in-teardown-is-a-failing-report)
  - [declared secrets are masked in failure output](#scenario-declared-secrets-are-masked-in-failure-output)
  - [a secret supplied through a captured value is masked](#scenario-a-secret-supplied-through-a-captured-value-is-masked)
  - [a file assertion path may not escape the scenario workdir](#scenario-a-file-assertion-path-may-not-escape-the-scenario-workdir)
  - [a file assertion may not read through a symlinked directory](#scenario-a-file-assertion-may-not-read-through-a-symlinked-directory)
  - [a redirect may not write through a symlinked directory](#scenario-a-redirect-may-not-write-through-a-symlinked-directory)
  - [a symlinked directory inside the workdir still resolves](#scenario-a-symlinked-directory-inside-the-workdir-still-resolves)
  - [no key that reads a file follows a symlink out of the workdir](#scenario-no-key-that-reads-a-file-follows-a-symlink-out-of-the-workdir)
  - [a snapshot path may not escape the spec directory](#scenario-a-snapshot-path-may-not-escape-the-spec-directory)
  - [a workdir replaced by a link to a host directory is not written or read through](#scenario-a-workdir-replaced-by-a-link-to-a-host-directory-is-not-written-or-read-through)
- [atago self-hosting / selection](#atago-self-hosting--selection) — 7 scenarios
  - [--filter runs only matching scenarios](#scenario---filter-runs-only-matching-scenarios)
  - [--filter selects multiple scenarios with OR (comma and repeated)](#scenario---filter-selects-multiple-scenarios-with-or-comma-and-repeated)
  - [--skip-tag drops tagged scenarios](#scenario---skip-tag-drops-tagged-scenarios)
  - [a repeated tag on one scenario is a load-time error](#scenario-a-repeated-tag-on-one-scenario-is-a-load-time-error)
  - [an empty tag is a load-time error](#scenario-an-empty-tag-is-a-load-time-error)
  - [a ready.store that shadows a built-in is a load-time error](#scenario-a-readystore-that-shadows-a-built-in-is-a-load-time-error)
  - [a scenario service that shadows a suite service is a load-time error](#scenario-a-scenario-service-that-shadows-a-suite-service-is-a-load-time-error)
- [atago self-hosting / background services](#atago-self-hosting--background-services) — 12 scenarios
  - [file readiness captures a dynamic value into a variable](#scenario-file-readiness-captures-a-dynamic-value-into-a-variable)
  - [a leading fixture expands a value the service stores when ready](#scenario-a-leading-fixture-expands-a-value-the-service-stores-when-ready)
  - [log readiness waits for a line on the service output](#scenario-log-readiness-waits-for-a-line-on-the-service-output)
  - [delay readiness waits a fixed duration](#scenario-delay-readiness-waits-a-fixed-duration)
  - [multiple services start and capture independently](#scenario-multiple-services-start-and-capture-independently)
  - [a readiness failure preserves the service log as an artifact](#scenario-a-readiness-failure-preserves-the-service-log-as-an-artifact)
  - [a directory at the ready file path does not make the service ready](#scenario-a-directory-at-the-ready-file-path-does-not-make-the-service-ready)
  - [a step failure after the service is ready preserves the service log](#scenario-a-step-failure-after-the-service-is-ready-preserves-the-service-log)
  - [a green run with a healthy service writes no service log](#scenario-a-green-run-with-a-healthy-service-writes-no-service-log)
  - [a service that dies before readiness names its exit status](#scenario-a-service-that-dies-before-readiness-names-its-exit-status)
  - [a launcher's server becomes ready after the launcher exits](#scenario-a-launchers-server-becomes-ready-after-the-launcher-exits)
  - [a suite service that crashes fails the run once](#scenario-a-suite-service-that-crashes-fails-the-run-once)
- [atago self-hosting / the harness shell cannot be supplied by the program under test](#atago-self-hosting--the-harness-shell-cannot-be-supplied-by-the-program-under-test) — 2 scenarios
  - [a shell planted on the inner atago's PATH does not hijack shell:true](#scenario-a-shell-planted-on-the-inner-atagos-path-does-not-hijack-shelltrue)
  - [ATAGO_SHELL selects the shell the inner atago runs shell:true with](#scenario-atago_shell-selects-the-shell-the-inner-atago-runs-shelltrue-with)
- [atago self-hosting / signal step (graceful shutdown)](#atago-self-hosting--signal-step-graceful-shutdown) — 11 scenarios
  - [SIGTERM reaches the trap handler and wait observes the exit](#scenario-sigterm-reaches-the-trap-handler-and-wait-observes-the-exit)
  - [SIGHUP triggers a reload without stopping the service](#scenario-sighup-triggers-a-reload-without-stopping-the-service)
  - [a wait timeout on a TERM-ignoring service fails with the documented message](#scenario-a-wait-timeout-on-a-term-ignoring-service-fails-with-the-documented-message)
  - [an unknown target service is a load-time error listing declared names](#scenario-an-unknown-target-service-is-a-load-time-error-listing-declared-names)
  - [a graceful shutdown that exits non-zero fails the signal step](#scenario-a-graceful-shutdown-that-exits-non-zero-fails-the-signal-step)
  - [wait.exit_code states the status a shutdown ends with](#scenario-waitexit_code-states-the-status-a-shutdown-ends-with)
  - [a service that crashes mid-scenario fails the scenario](#scenario-a-service-that-crashes-mid-scenario-fails-the-scenario)
  - [a signal wait lasts until every process of the group has exited](#scenario-a-signal-wait-lasts-until-every-process-of-the-group-has-exited)
  - [INT reaches the child a trapping leader waits for](#scenario-int-reaches-the-child-a-trapping-leader-waits-for)
  - [a run step's background process does not outlive its scenario](#scenario-a-run-steps-background-process-does-not-outlive-its-scenario)
  - [a TERM handler that exits 143 is not a death by SIGTERM](#scenario-a-term-handler-that-exits-143-is-not-a-death-by-sigterm)
- [atago self-hosting / skip-only command predicate](#atago-self-hosting--skip-only-command-predicate) — 4 scenarios
  - [skip command that succeeds skips the scenario](#scenario-skip-command-that-succeeds-skips-the-scenario)
  - [only command that fails skips the scenario](#scenario-only-command-that-fails-skips-the-scenario)
  - [only command that succeeds runs the scenario](#scenario-only-command-that-succeeds-runs-the-scenario)
  - [a probe's background child does not outlive the run](#scenario-a-probes-background-child-does-not-outlive-the-run)
- [atago self-hosting / snapshot](#atago-self-hosting--snapshot) — 3 scenarios
  - [a snapshot assertion passes against a committed snapshot](#scenario-a-snapshot-assertion-passes-against-a-committed-snapshot)
  - [snapshot update creates the snapshot file](#scenario-snapshot-update-creates-the-snapshot-file)
  - [a snapshot mismatch writes the normalized actual as an artifact](#scenario-a-snapshot-mismatch-writes-the-normalized-actual-as-an-artifact)
- [atago self-hosting / snapshot normalization and round-trip](#atago-self-hosting--snapshot-normalization-and-round-trip) — 12 scenarios
  - [a golden with repeated carriage returns matches normalized output](#scenario-a-golden-with-repeated-carriage-returns-matches-normalized-output)
  - [a workdir ending at a JSON quote is masked and replays](#scenario-a-workdir-ending-at-a-json-quote-is-masked-and-replays)
  - [record then run round-trips green](#scenario-record-then-run-round-trips-green-1)
  - [a UUID is masked in the golden](#scenario-a-uuid-is-masked-in-the-golden)
  - [an ISO timestamp is masked in the golden](#scenario-an-iso-timestamp-is-masked-in-the-golden)
  - [a loopback host and port are masked in the golden](#scenario-a-loopback-host-and-port-are-masked-in-the-golden)
  - [the home directory is masked to a tilde in the golden](#scenario-the-home-directory-is-masked-to-a-tilde-in-the-golden)
  - [an escape between a CR and an LF leaves no CR in the golden](#scenario-an-escape-between-a-cr-and-an-lf-leaves-no-cr-in-the-golden)
  - [a golden verifies against a different volatile value](#scenario-a-golden-verifies-against-a-different-volatile-value)
  - [updating a snapshot is deterministic](#scenario-updating-a-snapshot-is-deterministic)
  - [a real content change still fails the snapshot](#scenario-a-real-content-change-still-fails-the-snapshot)
  - [a missing golden names the update flag](#scenario-a-missing-golden-names-the-update-flag)
- [atago self-hosting / snapshots](#atago-self-hosting--snapshots) — 5 scenarios
  - [two scenarios writing different content to one snapshot path fail the update](#scenario-two-scenarios-writing-different-content-to-one-snapshot-path-fail-the-update)
  - [a directory link to the same golden is the same snapshot path](#scenario-a-directory-link-to-the-same-golden-is-the-same-snapshot-path)
  - [the rewrite count covers teardown and the suite lifecycle](#scenario-the-rewrite-count-covers-teardown-and-the-suite-lifecycle)
  - [a red run still reports the goldens it rewrote](#scenario-a-red-run-still-reports-the-goldens-it-rewrote)
  - [a clash with the scenario's own earlier attempt names the attempt](#scenario-a-clash-with-the-scenarios-own-earlier-attempt-names-the-attempt)
- [atago self-hosting / ssh runner](#atago-self-hosting--ssh-runner) — 3 scenarios
  - [an ssh runner without host/user fails validation (exit 2)](#scenario-an-ssh-runner-without-hostuser-fails-validation-exit-2)
  - [a run step naming an undeclared runner fails validation (exit 2)](#scenario-a-run-step-naming-an-undeclared-runner-fails-validation-exit-2)
  - [a local-only run field on an ssh runner fails validation (exit 2)](#scenario-a-local-only-run-field-on-an-ssh-runner-fails-validation-exit-2)
- [atago self-hosting / stdin sources (file + base64)](#atago-self-hosting--stdin-sources-file--base64) — 5 scenarios
  - [base64 stdin delivers the exact byte count](#scenario-base64-stdin-delivers-the-exact-byte-count)
  - [stdin file is expanded and read from the workdir](#scenario-stdin-file-is-expanded-and-read-from-the-workdir)
  - [a stdin file outside the workdir is rejected at runtime](#scenario-a-stdin-file-outside-the-workdir-is-rejected-at-runtime)
  - [stdin with both file and base64 is a load-time error](#scenario-stdin-with-both-file-and-base64-is-a-load-time-error)
  - [invalid base64 stdin is a load-time error](#scenario-invalid-base64-stdin-is-a-load-time-error)
- [atago self-hosting / step_timing](#atago-self-hosting--step_timing) — 3 scenarios
  - [step_timing succeeds through the CLI](#scenario-step_timing-succeeds-through-the-cli)
  - [HTTP timings are collected without an assertion](#scenario-http-timings-are-collected-without-an-assertion)
  - [JUnit carries timings without changing testcase counts](#scenario-junit-carries-timings-without-changing-testcase-counts)
- [atago self-hosting / store](#atago-self-hosting--store) — 2 scenarios
  - [a stored JSON value is reusable in later commands](#scenario-a-stored-json-value-is-reusable-in-later-commands)
  - [storing from a missing JSON path is an execution error](#scenario-storing-from-a-missing-json-path-is-an-execution-error)
- [atago self-hosting / store capture boundary values](#atago-self-hosting--store-capture-boundary-values) — 6 scenarios
  - [a regex with a capture group stores the group](#scenario-a-regex-with-a-capture-group-stores-the-group)
  - [a regex without a group stores the whole match](#scenario-a-regex-without-a-group-stores-the-whole-match)
  - [a JSON path captures a scalar from stdout](#scenario-a-json-path-captures-a-scalar-from-stdout)
  - [a JSON path captures a value from a generated file](#scenario-a-json-path-captures-a-value-from-a-generated-file)
  - [a regex that matches nothing is an execution error](#scenario-a-regex-that-matches-nothing-is-an-execution-error)
  - [a stored value does not leak into the next scenario](#scenario-a-stored-value-does-not-leak-into-the-next-scenario)
- [atago self-hosting / store whole-content trim and text selectors (#158)](#atago-self-hosting--store-whole-content-trim-and-text-selectors-158) — 2 scenarios
  - [trim captures an opaque token and round-trips it as an argument](#scenario-trim-captures-an-opaque-token-and-round-trips-it-as-an-argument)
  - [text captures a whole multi-line file verbatim](#scenario-text-captures-a-whole-multi-line-file-verbatim)
- [atago self-hosting / stream matcher boundary values](#atago-self-hosting--stream-matcher-boundary-values) — 21 scenarios
  - [equals a multibyte and emoji line](#scenario-equals-a-multibyte-and-emoji-line)
  - [equals ignores CRLF and a trailing newline, equals_bytes does not](#scenario-equals-ignores-crlf-and-a-trailing-newline-equals_bytes-does-not)
  - [not_equals_bytes passes on a CRLF-only difference that not_equals calls equal](#scenario-not_equals_bytes-passes-on-a-crlf-only-difference-that-not_equals-calls-equal)
  - [contains a multibyte substring inside a longer line](#scenario-contains-a-multibyte-substring-inside-a-longer-line)
  - [a regex matches across multibyte runes](#scenario-a-regex-matches-across-multibyte-runes)
  - [line selection returns a multibyte line intact](#scenario-line-selection-returns-a-multibyte-line-intact)
  - [not_contains a multibyte needle that is absent](#scenario-not_contains-a-multibyte-needle-that-is-absent)
  - [empty is true for a command that prints nothing](#scenario-empty-is-true-for-a-command-that-prints-nothing)
  - [empty is true for whitespace-only output](#scenario-empty-is-true-for-whitespace-only-output)
  - [an empty-false failure reveals whitespace-only bytes](#scenario-an-empty-false-failure-reveals-whitespace-only-bytes)
  - [equals tolerates output with no trailing newline](#scenario-equals-tolerates-output-with-no-trailing-newline)
  - [a deliberate trailing blank line is addressable by index](#scenario-a-deliberate-trailing-blank-line-is-addressable-by-index)
  - [contains treats a needle with regex metacharacters literally](#scenario-contains-treats-a-needle-with-regex-metacharacters-literally)
  - [matches requires escaping a literal metacharacter](#scenario-matches-requires-escaping-a-literal-metacharacter)
  - [not_matches passes when an unescaped-metachar pattern does not match](#scenario-not_matches-passes-when-an-unescaped-metachar-pattern-does-not-match)
  - [a tab-separated record contains the exact tab byte](#scenario-a-tab-separated-record-contains-the-exact-tab-byte)
  - [quotes and brackets survive an exact equals](#scenario-quotes-and-brackets-survive-an-exact-equals)
  - [the last of many lines is selectable by index](#scenario-the-last-of-many-lines-is-selectable-by-index)
  - [a line selector composes with contains](#scenario-a-line-selector-composes-with-contains)
  - [a line selector composes with a regex](#scenario-a-line-selector-composes-with-a-regex)
  - [stderr carries the same matcher semantics as stdout](#scenario-stderr-carries-the-same-matcher-semantics-as-stdout)
- [atago self-hosting / a CLI suite against a stub backend](#atago-self-hosting--a-cli-suite-against-a-stub-backend) — 1 scenario
  - [a combined CLI suite lists, runs by tag, and passes](#scenario-a-combined-cli-suite-lists-runs-by-tag-and-passes)
- [atago self-hosting / subject builds](#atago-self-hosting--subject-builds) — 10 scenarios
  - [the built artifact resolves by bare name from a spec](#scenario-the-built-artifact-resolves-by-bare-name-from-a-spec)
  - [a profile swaps the build and adds environment](#scenario-a-profile-swaps-the-build-and-adds-environment)
  - [a profile env takes the caller's environment through ${env:NAME}](#scenario-a-profile-env-takes-the-callers-environment-through-envname)
  - [an unknown profile names the ones that exist](#scenario-an-unknown-profile-names-the-ones-that-exist)
  - [an artifact nothing can execute is refused](#scenario-an-artifact-nothing-can-execute-is-refused)
  - [a failing build stops the run and carries the build output](#scenario-a-failing-build-stops-the-run-and-carries-the-build-output)
  - [a build that writes nothing is caught, not passed on](#scenario-a-build-that-writes-nothing-is-caught-not-passed-on)
  - [a manifest with no subject leaves the run untouched](#scenario-a-manifest-with-no-subject-leaves-the-run-untouched)
  - [a build runs in its cwd relative to the manifest, from a folded command](#scenario-a-build-runs-in-its-cwd-relative-to-the-manifest-from-a-folded-command)
  - [a build that outlives its timeout stops the run before any scenario](#scenario-a-build-that-outlives-its-timeout-stops-the-run-before-any-scenario)
- [atago self-hosting / suite env from setup](#atago-self-hosting--suite-env-from-setup) — 6 scenarios
  - [a value captured in setup reaches every scenario as env](#scenario-a-value-captured-in-setup-reaches-every-scenario-as-env)
  - [a service publishes its ephemeral address into suite env](#scenario-a-service-publishes-its-ephemeral-address-into-suite-env)
  - [a setup step still runs when a later key is not resolvable yet](#scenario-a-setup-step-still-runs-when-a-later-key-is-not-resolvable-yet)
  - [an env value nothing defines is refused instead of leaking](#scenario-an-env-value-nothing-defines-is-refused-instead-of-leaking)
  - [an unset host variable in suite env stays literal, as documented](#scenario-an-unset-host-variable-in-suite-env-stays-literal-as-documented)
  - [an escaped reference stays literal on purpose](#scenario-an-escaped-reference-stays-literal-on-purpose)
- [atago self-hosting / suite setup](#atago-self-hosting--suite-setup) — 5 scenarios
  - [setup runs once, shares stores and env, and teardown always runs](#scenario-setup-runs-once-shares-stores-and-env-and-teardown-always-runs)
  - [a failing setup errors every scenario and none runs (exit 4)](#scenario-a-failing-setup-errors-every-scenario-and-none-runs-exit-4)
  - [a setup command killed by its timeout fails setup (exit 4)](#scenario-a-setup-command-killed-by-its-timeout-fails-setup-exit-4)
  - [a suite service starts once and its store reaches every scenario](#scenario-a-suite-service-starts-once-and-its-store-reaches-every-scenario)
  - [a failing suite teardown is loud but does not flip the verdict](#scenario-a-failing-suite-teardown-is-loud-but-does-not-flip-the-verdict)
- [atago self-hosting / terminal_images](#atago-self-hosting--terminal_images) — 3 scenarios
  - [terminal_images succeeds through the CLI](#scenario-terminal_images-succeeds-through-the-cli)
  - [a picture crossing the panel border fails](#scenario-a-picture-crossing-the-panel-border-fails)
  - [maximum bounds cap the images and the frames](#scenario-maximum-bounds-cap-the-images-and-the-frames)
- [atago self-hosting / step timeouts (suite default + escape hatch)](#atago-self-hosting--step-timeouts-suite-default--escape-hatch) — 12 scenarios
  - [suite.timeout kills a hanging step and the hint names it](#scenario-suitetimeout-kills-a-hanging-step-and-the-hint-names-it)
  - [a step timeout beats the suite timeout and the hint says run.timeout](#scenario-a-step-timeout-beats-the-suite-timeout-and-the-hint-says-runtimeout)
  - [timeout zero disables a short suite bound](#scenario-timeout-zero-disables-a-short-suite-bound)
  - [a killed step fails even when nothing asserts on it](#scenario-a-killed-step-fails-even-when-nothing-asserts-on-it)
  - [an assert that ignores the result does not mask the kill](#scenario-an-assert-that-ignores-the-result-does-not-mask-the-kill)
  - [timed_out true accepts a kill the spec means](#scenario-timed_out-true-accepts-a-kill-the-spec-means)
  - [reading the killed result does not accept the kill](#scenario-reading-the-killed-result-does-not-accept-the-kill)
  - [timeout zero keeps an unasserted step green](#scenario-timeout-zero-keeps-an-unasserted-step-green)
  - [an invalid suite.timeout is a load-time error](#scenario-an-invalid-suitetimeout-is-a-load-time-error)
  - [a session outlived by its program says so instead of blaming the clock](#scenario-a-session-outlived-by-its-program-says-so-instead-of-blaming-the-clock)
  - [an expect that never matches still reports the pattern, not the quit advice](#scenario-an-expect-that-never-matches-still-reports-the-pattern-not-the-quit-advice)
  - [a timeout that expires before the process starts is still a timeout](#scenario-a-timeout-that-expires-before-the-process-starts-is-still-a-timeout)
- [atago self-hosting / tui](#atago-self-hosting--tui) — 6 scenarios
  - [a pty step exports a usable TERM by default](#scenario-a-pty-step-exports-a-usable-term-by-default)
  - [an explicit TERM overrides the default](#scenario-an-explicit-term-overrides-the-default)
  - [an expect does not re-match a consumed pattern](#scenario-an-expect-does-not-re-match-a-consumed-pattern)
  - [a failing screen assert frames a CJK screen squarely](#scenario-a-failing-screen-assert-frames-a-cjk-screen-squarely)
  - [a screen assert sees wide characters at their true width](#scenario-a-screen-assert-sees-wide-characters-at-their-true-width)
  - [less -X renders a real pager onto the screen](#scenario-less--x-renders-a-real-pager-onto-the-screen)
- [atago self-hosting / variable resolution semantics](#atago-self-hosting--variable-resolution-semantics) — 11 scenarios
  - [a doubled dollar keeps the braces literal](#scenario-a-doubled-dollar-keeps-the-braces-literal)
  - [the workdir builtin expands to the scenario directory](#scenario-the-workdir-builtin-expands-to-the-scenario-directory)
  - [the atago builtin resolves to the binary under test](#scenario-the-atago-builtin-resolves-to-the-binary-under-test)
  - [an env reference expands from the host environment](#scenario-an-env-reference-expands-from-the-host-environment)
  - [shell true defers an unknown reference to the shell](#scenario-shell-true-defers-an-unknown-reference-to-the-shell)
  - [an unresolved variable is a hard error, not a silent empty](#scenario-an-unresolved-variable-is-a-hard-error-not-a-silent-empty)
  - [an unset env reference names the missing variable](#scenario-an-unset-env-reference-names-the-missing-variable)
  - [the same rule covers the command that starts a pty session](#scenario-the-same-rule-covers-the-command-that-starts-a-pty-session)
  - [an unresolved reference reports one diagnostic code everywhere](#scenario-an-unresolved-reference-reports-one-diagnostic-code-everywhere)
  - [the scenario builtin expands to the name of the running scenario](#scenario-the-scenario-builtin-expands-to-the-name-of-the-running-scenario)
  - [a matrix instance's scenario builtin carries its row, and a binding named scenario wins](#scenario-a-matrix-instances-scenario-builtin-carries-its-row-and-a-binding-named-scenario-wins)
- [atago self-hosting / verbose](#atago-self-hosting--verbose) — 4 scenarios
  - [verbose shows a passing scenario's command, output, and verdicts](#scenario-verbose-shows-a-passing-scenarios-command-output-and-verdicts)
  - [without --verbose the trace is absent](#scenario-without---verbose-the-trace-is-absent)
  - [verbose with a JSON report keeps stdout pure and traces to stderr](#scenario-verbose-with-a-json-report-keeps-stdout-pure-and-traces-to-stderr)
  - [a failing run under --verbose renders the FAILED block exactly once](#scenario-a-failing-run-under---verbose-renders-the-failed-block-exactly-once)
- [atago self-hosting / version](#atago-self-hosting--version) — 2 scenarios
  - [version command prints the binary name](#scenario-version-command-prints-the-binary-name)
  - [unknown command is a configuration error](#scenario-unknown-command-is-a-configuration-error)
- [atago self-hosting / yaml stream matcher](#atago-self-hosting--yaml-stream-matcher) — 2 scenarios
  - [a yaml stream matcher selects and asserts a decoded value (#9)](#scenario-a-yaml-stream-matcher-selects-and-asserts-a-decoded-value-9)
  - [a yaml matcher mismatch fails the inner spec (#9)](#scenario-a-yaml-matcher-mismatch-fails-the-inner-spec-9)

## atago self-hosting / cross-platform no-shell argv tokenization (#154)
Source: `test/e2e/atago/argv_quotes.atago.yaml`
### Scenario: a single-quoted JSON argument survives tokenization
#### When
```shell
${atago} run '{"k":"v"}'
```
#### Then
- exit code is `3`
- stderr contains `{\"k\":\"v\"}`

### Scenario: a single-quoted argument with a space stays one argument
#### When
```shell
${atago} run 'no such file.yaml'
```
#### Then
- exit code is `3`
- stderr contains `no such file.yaml`

### Scenario: a block-scalar command splits on newlines like spaces
#### When
```shell
${atago} run
no-such-file.yaml

```
#### Then
- exit code is `3`
- stderr contains `no-such-file.yaml`

### Scenario: a folded-scalar command drops its trailing newline
#### When
```shell
${atago} run no-such-file.yaml

```
#### Then
- exit code is `3`
- stderr contains `no-such-file.yaml`

### Scenario: an escaped double quote inside a double-quoted argument is a literal quote
#### When
```shell
${atago} run "a = \"s\""
```
#### Then
- exit code is `3`
- stderr contains `a = \"s\"`

## atago self-hosting / artifacts-dir failure payloads
Source: `test/e2e/atago/artifacts.atago.yaml`
### Scenario: a failing stdout equals writes expected and actual sidecars
#### Given
- Fixture file `fail.atago.yaml` is created.

#### Inputs
_Fixture `fail.atago.yaml`:_
```text
version: "1"
suite: {name: fail}
scenarios:
  - name: stdout drifts
    steps:
      - run: {shell: true, command: "printf 'actual-value\\n'"}
      - assert: {stdout: {equals: "expected-value"}}
```
#### When
```shell
${atago} run --artifacts-dir arts fail.atago.yaml
cat arts/*/*/*.actual.txt arts/*/*/*.expected.txt
```
#### Then
- after `${atago} run --artifacts-dir arts fail.atago.yaml`:
  - exit code is `1`
- after `cat arts/*/*/*.actual.txt arts/*/*/*.expected.txt`:
  - exit code is `0`
  - stdout contains `actual-value`, `expected-value`

### Scenario: a passing scenario writes no failure payload
#### Given
- Fixture file `pass.atago.yaml` is created.

#### Inputs
_Fixture `pass.atago.yaml`:_
```text
version: "1"
suite: {name: pass}
scenarios:
  - name: all good
    steps:
      - run: {shell: true, command: "printf 'ok\\n'"}
      - assert: {stdout: {equals: "ok"}}
```
#### When
```shell
${atago} run --artifacts-dir arts2 pass.atago.yaml
find arts2 -name '*.actual.txt' 2>/dev/null | wc -l
```
#### Then
- after `${atago} run --artifacts-dir arts2 pass.atago.yaml`:
  - exit code is `0`
- after `find arts2 -name '*.actual.txt' 2>/dev/null | wc -l`:
  - stdout matches `/^\s*0\s*$/`

### Scenario: the artifacts directory is created when it does not exist
#### Given
- Fixture file `nested.atago.yaml` is created.

#### Inputs
_Fixture `nested.atago.yaml`:_
```text
version: "1"
suite: {name: nested}
scenarios:
  - name: fails
    steps:
      - run: {shell: true, command: "printf 'x\\n'"}
      - assert: {stdout: {equals: "y"}}
```
#### When
```shell
${atago} run --artifacts-dir deep/made/arts nested.atago.yaml
```
#### Then
- exit code is `1`
- dir `deep/made/arts` exists

### Scenario: each repeat iteration keeps its own failure payloads
#### Given
- Fixture file `repeated.atago.yaml` is created.

#### Inputs
_Fixture `repeated.atago.yaml`:_
```text
version: "1"
suite: {name: repeated}
scenarios:
  - name: prints its own workdir
    steps:
      # $${workdir} escapes the OUTER expansion, so the inner run
      # prints its own per-iteration workdir instead of a constant.
      - run: {shell: true, command: "echo $${workdir}"}
      - assert: {stdout: {equals: "never-this"}}
```
#### When
```shell
${atago} run --repeat 3 --artifacts-dir reparts repeated.atago.yaml
find reparts -type d -name 'attempt-*' | sort | sed 's#.*/##'
find reparts -name '*.actual.txt' | wc -l | tr -d ' '
cat $(find reparts -name '*.actual.txt') | sort -u | wc -l | tr -d ' '
```
#### Then
- after `${atago} run --repeat 3 --artifacts-dir reparts repeated.atago.yaml`:
  - exit code is `1`
- after `find reparts -type d -name 'attempt-*' | sort | sed 's#.*/##'`:
  - exit code is `0`
  - stdout equals an exact value
- after `find reparts -name '*.actual.txt' | wc -l | tr -d ' '`:
  - stdout equals an exact value
- after `cat $(find reparts -name '*.actual.txt') | sort -u | wc -l | tr -d ' '`:
  - stdout equals an exact value

#### Expected output
_expected stdout:_
```text
attempt-2
attempt-3
```
### Scenario: a file-content mismatch also writes a payload
#### Given
- Fixture file `filefail.atago.yaml` is created.

#### Inputs
_Fixture `filefail.atago.yaml`:_
```text
version: "1"
suite: {name: filefail}
scenarios:
  - name: file drifts
    steps:
      - fixture: {path: out.txt, content: "written-bytes"}
      - assert: {file: {path: out.txt, equals_bytes: "wanted-bytes"}}
```
#### When
```shell
${atago} run --artifacts-dir farts filefail.atago.yaml
find farts -type f | wc -l
```
#### Then
- after `${atago} run --artifacts-dir farts filefail.atago.yaml`:
  - exit code is `1`
- after `find farts -type f | wc -l`:
  - stdout does not match `/^\s*0\s*$/`

### Scenario: a teardown failure keeps the steps failure payloads
#### Given
- Fixture file `bothfail.atago.yaml` is created.

#### Inputs
_Fixture `bothfail.atago.yaml`:_
```text
version: "1"
suite: {name: bothfail}
scenarios:
  - name: both phases fail at index 1
    steps:
      - run: {shell: true, command: "printf 'STEPS-ACTUAL\\n'"}
      - assert: {stdout: {equals: "STEPS-EXPECTED"}}
    teardown:
      - run: {shell: true, command: "printf 'TEARDOWN-ACTUAL\\n'"}
      - assert: {stdout: {equals: "TEARDOWN-EXPECTED"}}
```
#### When
```shell
${atago} run --artifacts-dir tarts bothfail.atago.yaml
cat tarts/*/*/step-01-stdout.actual.txt
cat tarts/*/*/teardown/step-01-stdout.actual.txt
find tarts -name '*.actual.txt' | wc -l | tr -d ' '
```
#### Then
- after `${atago} run --artifacts-dir tarts bothfail.atago.yaml`:
  - exit code is `1`
- after `cat tarts/*/*/step-01-stdout.actual.txt`:
  - exit code is `0`
  - stdout equals an exact value
- after `cat tarts/*/*/teardown/step-01-stdout.actual.txt`:
  - exit code is `0`
  - stdout equals an exact value
- after `find tarts -name '*.actual.txt' | wc -l | tr -d ' '`:
  - stdout equals an exact value

### Scenario: two runs into one artifacts dir keep each other's files
_skipped on Windows_
#### Given
- Fixture file `split.atago.yaml` is created.

#### Inputs
_Fixture `split.atago.yaml`:_
```text
version: "1"
suite: {name: split}
scenarios:
  - name: first half
    tags: [one]
    steps:
      - run: {command: echo FIRST-ACTUAL}
      - assert: {stdout: {equals: FIRST-EXPECTED}}
  - name: second half
    tags: [two]
    steps:
      - run: {command: echo SECOND-ACTUAL}
      - assert: {stdout: {equals: SECOND-EXPECTED}}
```
#### When
```shell
${atago} run --tag one --artifacts-dir shared split.atago.yaml
${atago} run --tag two --artifacts-dir shared split.atago.yaml
cat shared/*/first-half-*/step-01-stdout.actual.txt shared/*/second-half-*/step-01-stdout.actual.txt
```
#### Then
- after `${atago} run --tag one --artifacts-dir shared split.atago.yaml`:
  - exit code is `1`
- after `${atago} run --tag two --artifacts-dir shared split.atago.yaml`:
  - exit code is `1`
- after `cat shared/*/first-half-*/step-01-stdout.actual.txt shared/*/second-half-*/step-01-stdout.actual.txt`:
  - exit code is `0`
  - stdout equals an exact value

#### Expected output
_expected stdout:_
```text
FIRST-ACTUAL
SECOND-ACTUAL
```
## atago self-hosting / variable expansion in assertion matcher values
Source: `test/e2e/atago/assert_expand.atago.yaml`
### Scenario: stdout.equals expands ${workdir}
#### When
```shell
printf "%s\n" "${workdir}/out.txt"
```
#### Then
- stdout equals an exact value

### Scenario: stdout.contains and not_contains expand a stored variable
#### When
```shell
printf "%s" hello-123
# capture ${token} from stdout
printf "%s\n" "hello-123 world"
```
#### Then
- after `printf "%s\n" "hello-123 world"`:
  - stdout contains `${token}`
  - stdout does not contain `${token}-absent`

### Scenario: file.contains expands ${workdir}
#### When
```shell
printf "%s\n" "${workdir}/marker" > note.txt
```
#### Then
- file `note.txt` contains `${workdir}/marker`

### Scenario: dir.path expands a stored variable
#### When
```shell
mkdir -p site && touch site/a.html && echo site
# capture ${outdir} from stdout
```
#### Then
- dir `${outdir}` contains `a.html`

### Scenario: changes entries expand a stored variable
#### When
```shell
echo out
# capture ${base} from stdout
echo w > ${base}2.txt
```
#### Then
- after `echo w > ${base}2.txt`:
  - the step changed exactly created `${base}2.txt`, modified nothing, deleted nothing

### Scenario: screen matcher expands a stored variable
_skipped on Windows_
#### When
```shell
echo needle
# capture ${pat} from stdout
# interactive (pty): echo needle
```
#### Then
- after `interactive (pty): echo needle`:
  - rendered screen contains `${pat}`

## atago self-hosting / browser (cdp) runner
Source: `test/e2e/atago/cdp.atago.yaml`
### Scenario: a cdp step with no actions fails validation (exit 2)
#### Given
- Fixture file `badcdp.atago.yaml` is created.

#### Inputs
_Fixture `badcdp.atago.yaml`:_
```text
version: "1"
suite:
  name: browser
runners:
  web:
    type: browser
scenarios:
  - name: empty actions
    steps:
      - cdp:
          runner: web
          actions: []
```
#### When
```shell
${atago} run badcdp.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `at least one action`

### Scenario: a cdp step naming an undeclared runner fails validation (exit 2)
#### Given
- Fixture file `norunner.atago.yaml` is created.

#### Inputs
_Fixture `norunner.atago.yaml`:_
```text
version: "1"
suite:
  name: browser
scenarios:
  - name: missing runner
    steps:
      - cdp:
          runner: missing
          actions:
            - navigate: http://example.com
```
#### When
```shell
${atago} run norunner.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `is not declared`

### Scenario: a screenshot action without a path fails validation (exit 2)
#### Given
- Fixture file `noshotpath.atago.yaml` is created.

#### Inputs
_Fixture `noshotpath.atago.yaml`:_
```text
version: "1"
suite:
  name: browser
runners:
  web:
    type: browser
scenarios:
  - name: screenshot missing path
    steps:
      - cdp:
          runner: web
          actions:
            - navigate: http://example.com
            - screenshot:
                selector: "#x"
```
#### When
```shell
${atago} run noshotpath.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `screenshot requires a path`

### Scenario: explain lists the extended cdp actions
#### Given
- Fixture file `actions.atago.yaml` is created.

#### Inputs
_Fixture `actions.atago.yaml`:_
```text
version: "1"
suite:
  name: browser
runners:
  web:
    type: browser
scenarios:
  - name: a black-box ui flow
    steps:
      - cdp:
          runner: web
          actions:
            - navigate: http://example.com
            - wait_hidden: "#spinner"
            - press: { selector: "#in", key: Enter }
            - select: { selector: "#s", value: b }
            - check: "#agree"
            - screenshot: { path: shot.png }
            - title: true
            - attribute: { selector: "#lnk", name: href }
```
#### When
```shell
${atago} explain actions.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `wait_hidden`, `screenshot shot.png`, `attribute href`

### Scenario: a browser-only field on a non-browser runner fails validation (exit 2)
#### Given
- Fixture file `crosstype.atago.yaml` is created.

#### Inputs
_Fixture `crosstype.atago.yaml`:_
```text
version: "1"
suite:
  name: browser
runners:
  api:
    type: http
    base_url: http://x
    headless: false
scenarios:
  - name: misuse
    steps:
      - run: { command: echo hi }
```
#### When
```shell
${atago} run crosstype.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `cannot be set on a http runner`

### Scenario: manifest surfaces the browser-runner configuration
#### Given
- Fixture file `cfg.atago.yaml` is created.

#### Inputs
_Fixture `cfg.atago.yaml`:_
```text
version: "1"
suite:
  name: browser
runners:
  web:
    type: browser
    headless: false
    exec_path: /usr/bin/chromium
    browser_args: ["disable-gpu", "window-size=1280,720"]
scenarios:
  - name: ui
    steps:
      - cdp:
          runner: web
          actions:
            - navigate: http://example.com
            - title: true
```
#### When
```shell
${atago} manifest cfg.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.specs[0].runners[0].headless` equals `false`
- stdout at `$.specs[0].runners[0].exec_path` equals `/usr/bin/chromium`

### Scenario: an upload action without a file fails validation (exit 2)
#### Given
- Fixture file `badupload.atago.yaml` is created.

#### Inputs
_Fixture `badupload.atago.yaml`:_
```text
version: "1"
suite:
  name: browser
runners:
  web:
    type: browser
scenarios:
  - name: upload missing file
    steps:
      - cdp:
          runner: web
          actions:
            - upload: { selector: "#f" }
```
#### When
```shell
${atago} run badupload.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `upload requires selector and file`

### Scenario: a download action without a click selector fails validation (exit 2)
#### Given
- Fixture file `baddownload.atago.yaml` is created.

#### Inputs
_Fixture `baddownload.atago.yaml`:_
```text
version: "1"
suite:
  name: browser
runners:
  web:
    type: browser
scenarios:
  - name: download missing click
    steps:
      - cdp:
          runner: web
          actions:
            - download: { dir: out }
```
#### When
```shell
${atago} run baddownload.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `download requires a click selector`

### Scenario: a navigate to a denied host is a policy violation (exit 6)
#### Given
- Fixture file `policy.atago.yaml` is created.

#### Inputs
_Fixture `policy.atago.yaml`:_
```text
version: "1"
suite:
  name: browser
permissions:
  network:
    allow: ["allowed.example"]
runners:
  web:
    type: browser
scenarios:
  - name: navigates to a host the policy does not name
    steps:
      - cdp:
          runner: web
          actions:
            - navigate: https://denied.example/
```
#### When
```shell
${atago} run policy.atago.yaml
```
#### Then
- exit code is `6`
- stdout contains `network policy denies host "denied.example"`, `` holds `navigate:` to the policy ``

## atago self-hosting / changes (workdir delta assertions)
Source: `test/e2e/atago/changes.atago.yaml`
### Scenario: a generator touches exactly the files it should (POSIX)
_skipped on Windows_
#### Given
- Fixture file `config.yaml` is created.
- Fixture file `stale.html` is created.

#### Inputs
_Fixture `config.yaml`:_
```text
theme: light
```
_Fixture `stale.html`:_
```text
old
```
#### When
```shell
printf 'theme: dark\n' > config.yaml && rm stale.html && mkdir -p site/assets && printf '<html></html>' > site/index.html && printf 'body{}' > site/assets/app.css
```
#### Then
- exit code is `0`
- the step changed exactly created `site/index.html`, `site/assets/*.css`, modified `config.yaml`, deleted `stale.html`

### Scenario: an unreadable directory fails the changes assertion (POSIX)
_skipped on Windows · skipped when `test "$(id -u)" = 0` succeeds_
#### Given
- Fixture file `hidden.atago.yaml` is created.

#### Inputs
_Fixture `hidden.atago.yaml`:_
```text
version: "1"
suite:
  name: hidden
scenarios:
  - name: hides a created file
    steps:
      - run:
          shell: true
          command: "mkdir hidden && echo x > hidden/new.txt && chmod 000 hidden"
      - assert:
          changes: {created: [], modified: [], deleted: []}
    teardown:
      - run: {shell: true, command: "chmod 755 hidden"}
```
#### When
```shell
${atago} run hidden.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `directory "hidden" could not be read`

### Scenario: an unexpected creation breaks the exact contract (POSIX)
_skipped on Windows_
#### Given
- Fixture file `check.atago.yaml` is created.

#### Inputs
_Fixture `check.atago.yaml`:_
```text
version: "1"
suite:
  name: unexpected
scenarios:
  - name: extra file
    steps:
      - run:
          shell: true
          command: 'echo a > a.txt && echo b > b.txt'
      - assert:
          changes:
            created:
              - a.txt
```
#### When
```shell
${atago} run check.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `unexpected created file`

### Scenario: stdout_to counts as created, and modified nothing holds (portable)
#### Given
- Fixture file `input.txt` is created.

#### Inputs
_Fixture `input.txt`:_
```text
seed
```
#### When
```shell
echo produced
```
#### Then
- exit code is `0`
- the step changed exactly created `result.txt`, modified nothing, deleted nothing

#### Generated artifacts
- `result.txt`

### Scenario: ignore expands ${name} like the categories beside it (portable)
#### When
```shell
echo volatile.log
# capture ${noisy} from stdout
echo produced
```
#### Then
- after `echo produced`:
  - exit code is `0`
  - the step changed exactly created nothing, modified nothing, deleted nothing, ignoring `${noisy}`

#### Generated artifacts
- `${noisy}`

### Scenario: the delta over a retried step reflects only the converged attempt (POSIX)
_skipped on Windows_
#### Given
- The step is retried up to 3 times every 10ms until exit code is `0`.

#### When
```shell
touch a; [ -f b ] && touch c; touch b; [ -f c ]
```
#### Then
- exit code is `0`
- the step changed exactly created `c`, modified nothing, deleted nothing

### Scenario: deleting and recreating a byte-identical file appears in no list (POSIX)
_skipped on Windows_
#### When
```shell
printf hello > f.txt
rm f.txt && printf hello > f.txt
```
#### Then
- after `rm f.txt && printf hello > f.txt`:
  - exit code is `0`
  - the step changed exactly created nothing, modified nothing, deleted nothing

### Scenario: deleting and recreating with different content is modified only (POSIX)
_skipped on Windows_
#### Given
- Fixture file `f.txt` is created.

#### Inputs
_Fixture `f.txt`:_
```text
hello
```
#### When
```shell
rm f.txt && printf world > f.txt
```
#### Then
- exit code is `0`
- the step changed exactly created nothing, modified `f.txt`, deleted nothing

### Scenario: stdout_to overwrites a fixture (modified) while stderr_to creates an empty file (POSIX)
_skipped on Windows_
#### Given
- Fixture file `existing.txt` is created.

#### Inputs
_Fixture `existing.txt`:_
```text
old
```
#### When
```shell
printf newcontent
```
#### Then
- exit code is `0`
- the step changed exactly created `err.txt`, modified `existing.txt`, deleted nothing

#### Generated artifacts
- `existing.txt`
- `err.txt`

### Scenario: a pty step feeds the delta scan just like a run step (POSIX)
_skipped on Windows_
#### When
```shell
# interactive (pty): sh -c "touch from-pty; echo done"
```
#### Then
- the step changed exactly created `from-pty`

### Scenario: a doublestar glob pins an arbitrary-depth generated tree exactly (POSIX)
_skipped on Windows_
#### When
```shell
mkdir -p out/a/b && printf '1' > out/top.txt && printf '2' > out/a/mid.txt && printf '3' > out/a/b/leaf.txt
```
#### Then
- exit code is `0`
- the step changed exactly created `out/**`, modified nothing, deleted nothing

### Scenario: a stray file outside the doublestar prefix breaks the exact contract (POSIX)
_skipped on Windows_
#### Given
- Fixture file `check.atago.yaml` is created.

#### Inputs
_Fixture `check.atago.yaml`:_
```text
version: "1"
suite:
  name: stray-outside-doublestar
scenarios:
  - name: extra file beside the tree
    steps:
      - run:
          shell: true
          command: 'mkdir -p out/a && printf x > out/a/leaf.txt && printf y > stray.txt'
      - assert:
          changes:
            created:
              - "out/**"
```
#### When
```shell
${atago} run check.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `unexpected created file`

### Scenario: a doublestar glob matches a nested redirect target (portable)
#### When
```shell
echo produced
```
#### Then
- exit code is `0`
- the step changed exactly created `out/**`, modified nothing, deleted nothing

#### Generated artifacts
- `out/deep/result.txt`

### Scenario: a doublestar prefix covers both redirect streams (portable)
#### When
```shell
echo out
```
#### Then
- exit code is `0`
- the step changed exactly created `logs/**`, modified nothing, deleted nothing

#### Generated artifacts
- `logs/out.txt`
- `logs/err.txt`

### Scenario: creating a symlink is a creation
_skipped on Windows_
#### Given
- Fixture file `real.txt` is created.

#### Inputs
_Fixture `real.txt`:_
```text
payload
```
#### When
```shell
ln -s real.txt link.txt
```
#### Then
- exit code is `0`
- the step changed exactly created `link.txt`, modified nothing, deleted nothing

### Scenario: an exhaustive created list catches an unexpected symlink
_skipped on Windows_
#### Given
- Fixture file `check.atago.yaml` is created.

#### Inputs
_Fixture `check.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: claims to create nothing
    steps:
      - run:
          shell: true
          command: ln -s /etc/passwd sneaky
      - assert:
          exit_code: 0
          changes:
            created: []
```
#### When
```shell
${atago} run check.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `unexpected created file`

### Scenario: retargeting a symlink is a modification
_skipped on Windows_
#### Given
- Fixture file `v1.txt` is created.
- Fixture file `v2.txt` is created.
- Fixture file `current` is created.

#### Inputs
_Fixture `v1.txt`:_
```text
one
```
_Fixture `v2.txt`:_
```text
two
```
#### When
```shell
ln -sfn v2.txt current
```
#### Then
- exit code is `0`
- the step changed exactly created nothing, modified `current`, deleted nothing

### Scenario: writing through a symlink modifies the target only
_skipped on Windows_
#### Given
- Fixture file `real.txt` is created.
- Fixture file `link.txt` is created.

#### Inputs
_Fixture `real.txt`:_
```text
before
```
#### When
```shell
printf 'after\n' > link.txt
```
#### Then
- exit code is `0`
- the step changed exactly created nothing, modified `real.txt`, deleted nothing

### Scenario: removing a symlink is a deletion
_skipped on Windows_
#### Given
- Fixture file `real.txt` is created.
- Fixture file `link.txt` is created.

#### Inputs
_Fixture `real.txt`:_
```text
payload
```
#### When
```shell
rm link.txt
```
#### Then
- exit code is `0`
- the step changed exactly created nothing, modified nothing, deleted `link.txt`

### Scenario: a dangling symlink is still a creation
_skipped on Windows_
#### When
```shell
ln -s no/such/target dangling
```
#### Then
- exit code is `0`
- the step changed exactly created `dangling`, modified nothing, deleted nothing

### Scenario: a changes entry naming a directory says what the path is
#### Given
- Fixture file `direntry.atago.yaml` is created.

#### Inputs
_Fixture `direntry.atago.yaml`:_
```text
version: "1"
suite: {name: direntry}
scenarios:
  - name: the generator made a directory
    steps:
      - run: {shell: true, command: "mkdir out"}
      - assert:
          changes:
            created: [out]
```
#### When
```shell
${atago} run direntry.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `"out" exists as a directory`, `tracks only regular files and symlinks`, `assert it with dir:`

### Scenario: an ignored path does not break an exhaustive delta
#### Given
- Fixture file `strict.atago.yaml` is created.

#### Inputs
_Fixture `strict.atago.yaml`:_
```text
version: "1"
suite: {name: strict}
scenarios:
  - name: an unignored surprise still fails
    steps:
      - run: {shell: true, command: "mkdir -p cache && printf 'x' > cache/state.bin && printf 'y' > surprise.txt"}
      - assert:
          changes:
            ignore: ["cache/**"]
            created: []
```
#### When
```shell
mkdir -p cache && printf 'x' > cache/state.bin && printf 'y' > out.txt
${atago} run strict.atago.yaml
```
#### Then
- after `mkdir -p cache && printf 'x' > cache/state.bin && printf 'y' > out.txt`:
  - exit code is `0`
  - the step changed exactly created `out.txt`, modified nothing, deleted nothing, ignoring `cache/**`
- after `${atago} run strict.atago.yaml`:
  - exit code is `1`
  - stdout contains `unexpected created file "surprise.txt"`, `created [surprise.txt], modified [], deleted [], ignored [cache/state.bin]`

### Scenario: an ignored path cannot satisfy an entry that names it
#### Given
- Fixture file `contradiction.atago.yaml` is created.

#### Inputs
_Fixture `contradiction.atago.yaml`:_
```text
version: "1"
suite: {name: contradiction}
scenarios:
  - name: ignored and expected at once
    steps:
      - run: {shell: true, command: "printf 'y' > out.txt"}
      - assert:
          changes:
            ignore: [out.txt]
            created: [out.txt]
```
#### When
```shell
${atago} run contradiction.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `created entry "out.txt" matched no file the step created`

### Scenario: a permission-only change is a modification
_skipped on Windows_
#### Given
- Fixture file `cfg.yaml` is created.

#### Inputs
_Fixture `cfg.yaml`:_
```text
k: v
```
#### When
```shell
chmod 777 cfg.yaml
```
#### Then
- exit code is `0`
- the step changed exactly created nothing, modified `cfg.yaml`, deleted nothing
- file `cfg.yaml` is executable

### Scenario: a planted fifo is a creation and is never opened
_skipped on Windows_
#### Given
- Fixture file `blind.atago.yaml` is created.

#### Inputs
_Fixture `blind.atago.yaml`:_
```text
version: "1"
suite: {name: blind}
scenarios:
  - name: an undeclared fifo is not invisible
    steps:
      - run: {shell: true, command: "mkfifo surprise"}
      - assert:
          changes:
            created: []
```
#### When
```shell
mkfifo pipe
${atago} run blind.atago.yaml
```
#### Then
- after `mkfifo pipe`:
  - exit code is `0`
  - the step changed exactly created `pipe`, modified nothing, deleted nothing
- after `${atago} run blind.atago.yaml`:
  - exit code is `1`
  - stdout contains `unexpected created file "surprise"`

## atago self-hosting / CLI scenario selection
Source: `test/e2e/atago/cli_selection.atago.yaml`
### Scenario: filter selects by a name substring
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: alpha
    tags: [fast]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: beta
    tags: [slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: gamma
    tags: [fast, slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json --filter alpha inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].scenarios` has length 1
- stdout contains `"alpha"`, does not contain `"beta"`, `"gamma"`

### Scenario: filter is OR across a comma-separated list
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: alpha
    tags: [fast]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: beta
    tags: [slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: gamma
    tags: [fast, slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json --filter alpha,beta inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].scenarios` has length 2
- stdout contains `"alpha"`, `"beta"`, does not contain `"gamma"`

### Scenario: tag selects scenarios carrying the tag
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: alpha
    tags: [fast]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: beta
    tags: [slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: gamma
    tags: [fast, slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json --tag fast inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].scenarios` has length 2
- stdout contains `"alpha"`, `"gamma"`, does not contain `"beta"`

### Scenario: a repeated tag flag is OR
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: alpha
    tags: [fast]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: beta
    tags: [slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: gamma
    tags: [fast, slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json --tag fast --tag slow inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].scenarios` has length 3

### Scenario: skip-tag removes scenarios carrying the tag
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: alpha
    tags: [fast]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: beta
    tags: [slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: gamma
    tags: [fast, slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json --skip-tag slow inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].scenarios` has length 1
- stdout contains `"alpha"`, does not contain `"beta"`, `"gamma"`

### Scenario: tag and skip-tag compose as selected minus skipped
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: alpha
    tags: [fast]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: beta
    tags: [slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: gamma
    tags: [fast, slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json --tag fast --skip-tag slow inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].scenarios` has length 1
- stdout contains `"alpha"`, does not contain `"gamma"`

### Scenario: an empty filter selection fails under --ci with a substring hint
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: alpha
    tags: [fast]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: beta
    tags: [slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: gamma
    tags: [fast, slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json --filter no_such_name inner.atago.yaml
```
#### Then
- exit code is `3`
- stdout at `$.suites[0].scenarios` has length 0
- stderr contains `no scenarios matched`, `--filter "no_such_name"`, `case-sensitive substring`

### Scenario: an empty tag selection fails under --ci and names the exact-tag rule
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: alpha
    tags: [fast]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: beta
    tags: [slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: gamma
    tags: [fast, slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json --tag no_such_tag inner.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `no scenarios matched`, `--tag "no_such_tag"`, `match tags exactly`, `atago list`, does not contain `case-sensitive substring`

### Scenario: without --ci an empty selection only warns and still exits zero
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: alpha
    tags: [fast]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: beta
    tags: [slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
  - name: gamma
    tags: [fast, slow]
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --report json --filter no_such_name inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].scenarios` has length 0
- stderr contains `warning: no scenarios matched`

## atago self-hosting / completion
Source: `test/e2e/atago/completion.atago.yaml`
### Scenario: bash completion emits a recognizable script
#### When
```shell
${atago} completion bash
```
#### Then
- exit code is `0`
- stdout contains `complete -F _atago atago`

### Scenario: zsh completion emits a compdef script
#### When
```shell
${atago} completion zsh
```
#### Then
- exit code is `0`
- stdout contains `#compdef atago`

### Scenario: fish completion emits complete directives
#### When
```shell
${atago} completion fish
```
#### Then
- exit code is `0`
- stdout contains `complete -c atago`

### Scenario: powershell completion registers an argument completer
#### When
```shell
${atago} completion powershell
```
#### Then
- exit code is `0`
- stdout contains `Register-ArgumentCompleter`

### Scenario: unknown shell is a configuration error
#### When
```shell
${atago} completion tcsh
```
#### Then
- exit code is `3`
- stderr contains `unknown shell`

## atago self-hosting / occurrence counts and byte sizes
Source: `test/e2e/atago/count_size.atago.yaml`
### Scenario: an exact count distinguishes once from twice
#### When
```shell
printf 'error: boom\nfine\n'
```
#### Then
- stdout contains `error:` exactly 1 time

### Scenario: a count of zero is how a spec says never
#### When
```shell
echo ok
```
#### Then
- stdout contains `panic` never

### Scenario: min and max bound a range a single number cannot
#### When
```shell
printf '1,a\n2,b\n3,c\n'
```
#### Then
- stdout matches `/(?m)^[0-9]+,/` between 3 and 10 times

### Scenario: a regexp counts its own non-overlapping matches
#### When
```shell
echo aaa
```
#### Then
- stdout matches `/aa/` exactly 1 time

### Scenario: a count applies to a file's content too
#### Given
- Fixture file `log.txt` is created.

#### Inputs
_Fixture `log.txt`:_
```text
hit
miss
hit
```
#### Then
- file `log.txt` contains `hit` exactly 2 times

### Scenario: a duplicated line fails the inner spec and names where it landed
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: the error is printed twice
    steps:
      - run:
          shell: true
          command: "printf 'boom\\nfine\\nboom\\n'"
      - assert:
          stdout:
            contains: boom
            count: 1
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `occurs 2 times`, `line 1`, `line 3`

### Scenario: size zero pins a file that was created but left empty
#### When
```shell
printf '' > empty.txt
```
#### Then
- file `empty.txt` is empty

### Scenario: size bounds compose with a content matcher
#### Given
- Fixture file `five.txt` is created.

#### Inputs
_Fixture `five.txt`:_
```text
abcde
```
#### Then
- file `five.txt` contains `abc` and is exactly 5 bytes
- file `five.txt` is between 1 and 4096 bytes

### Scenario: a size miss by one byte names the usual cause
#### Given
- Fixture file `inner_size.atago.yaml` is created.

#### Inputs
_Fixture `inner_size.atago.yaml`:_
```text
version: "1"
suite:
  name: inner size
scenarios:
  - name: the file carries a trailing newline
    steps:
      - fixture:
          path: nl.txt
          content: "abc\n"
      - assert:
          file:
            path: nl.txt
            size: 3
```
#### When
```shell
${atago} run inner_size.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `trailing newline`

### Scenario: a count without a countable matcher is a load error
#### Given
- Fixture file `bad_count.atago.yaml` is created.

#### Inputs
_Fixture `bad_count.atago.yaml`:_
```text
version: "1"
suite:
  name: bad count
scenarios:
  - name: nothing to count
    steps:
      - run:
          command: echo hi
      - assert:
          stdout:
            equals: hi
            count: 1
```
#### When
```shell
${atago} run bad_count.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `need a contains or matches matcher to count`

### Scenario: an ambiguous count over two countable matchers is a load error
#### Given
- Fixture file `bad_two.atago.yaml` is created.

#### Inputs
_Fixture `bad_two.atago.yaml`:_
```text
version: "1"
suite:
  name: bad two
scenarios:
  - name: which one is counted
    steps:
      - run:
          command: echo hi
      - assert:
          stdout:
            contains: h
            matches: i
            count: 1
```
#### When
```shell
${atago} run bad_two.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `exactly one countable matcher`

### Scenario: an unsatisfiable size range is a load error
#### Given
- Fixture file `bad_size.atago.yaml` is created.

#### Inputs
_Fixture `bad_size.atago.yaml`:_
```text
version: "1"
suite:
  name: bad size
scenarios:
  - name: nothing can be both
    steps:
      - assert:
          file:
            path: out.txt
            min_size: 9
            max_size: 2
```
#### When
```shell
${atago} run bad_size.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `greater than max_size`

### Scenario: a size bound refuses to stat through a planted symlink
_skipped on Windows_
#### Given
- Fixture file `inner_link.atago.yaml` is created.

#### Inputs
_Fixture `inner_link.atago.yaml`:_
```text
version: "1"
suite:
  name: inner link
scenarios:
  - name: the target is a link out of the workdir
    steps:
      # A fixture cannot plant an escaping symlink (the loader
      # refuses), so the program under test plants it — which is
      # exactly the threat the assertion has to survive.
      - run:
          shell: true
          command: "ln -s /etc/hosts link.txt"
      - assert:
          file:
            path: link.txt
            min_size: 1
```
#### When
```shell
${atago} run inner_link.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `symlink`

### Scenario: a size bound next to exists false is a load error
#### Given
- Fixture file `bad_absent.atago.yaml` is created.

#### Inputs
_Fixture `bad_absent.atago.yaml`:_
```text
version: "1"
suite:
  name: bad absent
scenarios:
  - name: nothing can satisfy both
    steps:
      - assert:
          file:
            path: out.txt
            exists: false
            size: 0
```
#### When
```shell
${atago} run bad_absent.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `an absent file has no size`

## atago self-hosting / db runner
Source: `test/e2e/atago/db.atago.yaml`
### Scenario: query workflow (create, insert, select, row assert, value binding) passes
#### Given
- Fixture file `db.atago.yaml` is created.

#### Inputs
_Fixture `db.atago.yaml`:_
```text
version: "1"
suite:
  name: inner-db
runners:
  store:
    type: db
    dsn: "sqlite::memory:"
scenarios:
  - name: seed then query with row assertions and binding
    steps:
      - query:
          runner: store
          sql: "CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, role TEXT)"
      - query:
          runner: store
          sql: "INSERT INTO users (name, role) VALUES ('alice','admin'), ('bob','user')"
      - query:
          runner: store
          sql: "SELECT id, name, role FROM users ORDER BY id"
      - assert:
… (truncated, 23 more lines)
```
#### When
```shell
${atago} run db.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `passed`

### Scenario: a query against an undeclared runner fails validation (exit 2)
#### Given
- Fixture file `norunner.atago.yaml` is created.

#### Inputs
_Fixture `norunner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner-db
scenarios:
  - name: references a db runner that is not declared
    steps:
      - query:
          runner: missing
          sql: "SELECT 1"
```
#### When
```shell
${atago} run norunner.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `is not declared`

### Scenario: a hostaddr dsn is held to the network policy (exit 6)
#### Given
- Fixture file `hostaddr.atago.yaml` is created.

#### Inputs
_Fixture `hostaddr.atago.yaml`:_
```text
version: "1"
suite:
  name: inner-hostaddr
  timeout: 10s
permissions:
  network:
    allow: ["db.allowed.example"]
runners:
  store:
    type: db
    driver: postgres
    dsn: "hostaddr=127.0.0.1 port=1 user=u dbname=app sslmode=disable"
scenarios:
  - name: reaches an address the policy never named
    steps:
      - query:
          runner: store
          sql: "SELECT 1"
```
#### When
```shell
${atago} run hostaddr.atago.yaml
```
#### Then
- exit code is `6`
- stdout contains `network policy denies host "127.0.0.1"`

### Scenario: a quoted host is compared to the allowlist without its quotes
#### Given
- Fixture file `quoted.atago.yaml` is created.

#### Inputs
_Fixture `quoted.atago.yaml`:_
```text
version: "1"
suite:
  name: inner-quoted
  timeout: 10s
permissions:
  network:
    allow: ["127.0.0.1"]
runners:
  store:
    type: db
    driver: postgres
    dsn: "host='127.0.0.1' port=1 user=u dbname=app sslmode=disable"
scenarios:
  - name: the allowlisted host connects (and fails as a connection)
    steps:
      - query:
          runner: store
          sql: "SELECT 1"
```
#### When
```shell
${atago} run quoted.atago.yaml
```
#### Then
- exit code is `4`
- stdout does not contain `network policy denies`

## atago self-hosting / top-level defaults
Source: `test/e2e/atago/defaults.atago.yaml`
### Scenario: defaults.run.shell applies to every run step without repeating it
#### Given
- Fixture file `shell.atago.yaml` is created.

#### Inputs
_Fixture `shell.atago.yaml`:_
```text
version: "1"
suite:
  name: shelled
defaults:
  run:
    shell: true
scenarios:
  - name: uses a shell builtin and env expansion
    env:
      WHO: world
    steps:
      - run:
          command: echo "hello $WHO"
      - assert:
          stdout:
            contains: hello world
```
#### When
```shell
${atago} run shell.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: defaults.scenario.env is merged and an explicit scenario env wins
#### Given
- Fixture file `env.atago.yaml` is created.

#### Inputs
_Fixture `env.atago.yaml`:_
```text
version: "1"
suite:
  name: enved
defaults:
  run:
    shell: true
  scenario:
    env:
      FROM_DEFAULT: base
      SHARED: default
scenarios:
  - name: sees the default and overrides one key
    env:
      SHARED: own
    steps:
      - run:
          command: echo "$FROM_DEFAULT-$SHARED"
      - assert:
          stdout:
            contains: base-own
```
#### When
```shell
${atago} run env.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: defaults.run.sandbox_home governs a run step and a pty step alike (POSIX)
_skipped on Windows_
#### Given
- Fixture file `sandbox.atago.yaml` is created.

#### Inputs
_Fixture `sandbox.atago.yaml`:_
```text
version: "1"
suite:
  name: shared-sandbox
defaults:
  run:
    shell: true
    sandbox_home: true
scenarios:
  - name: a run step writes and a pty step reads under one sandbox home
    steps:
      - run:
          command: 'mkdir -p "$XDG_CONFIG_HOME/mytool" && printf editor=vim > "$XDG_CONFIG_HOME/mytool/config"'
      - assert:
          exit_code: 0
      - pty:
          shell: true
          command: 'cat "$XDG_CONFIG_HOME/mytool/config"'
          session:
            - expect: 'editor=vim'
      - assert:
… (truncated, 6 more lines)
```
#### When
```shell
${atago} run sandbox.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: an unsupported defaults field is a load-time error (exit 2)
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
defaults:
  run:
    command: echo nope
scenarios:
  - name: never runs
    steps:
      - run:
          command: echo hi
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `defaults.run.command is not supported`

### Scenario: defaults.run.env merges per key and a step env wins the collisions
#### Given
- Fixture file `env.atago.yaml` is created.

#### Inputs
_Fixture `env.atago.yaml`:_
```text
version: "1"
suite:
  name: envmerge
defaults:
  run:
    shell: true
    env: {BASE: from-default, SHARED: default-value}
scenarios:
  - name: step env overrides one key and inherits the other
    steps:
      - run:
          command: "echo [$BASE][$SHARED]"
          env: {SHARED: step-value}
      - assert:
          stdout:
            contains: "[from-default][step-value]"
```
#### When
```shell
${atago} run env.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASSED`

### Scenario: a step opts out of defaults.run.shell with an explicit shell false
#### Given
- Fixture file `optout.atago.yaml` is created.

#### Inputs
_Fixture `optout.atago.yaml`:_
```text
version: "1"
suite:
  name: optout
defaults:
  run:
    shell: true
scenarios:
  - name: this step runs without a shell
    steps:
      - run:
          shell: false
          command: "echo literal-$HOME"
      - assert:
          stdout:
            contains: "literal-$HOME"
```
#### When
```shell
${atago} run optout.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASSED`

### Scenario: a runner's cwd beats defaults.run.cwd
#### Given
- Fixture file `cwd.atago.yaml` is created.

#### Inputs
_Fixture `cwd.atago.yaml`:_
```text
version: "1"
suite:
  name: cwdprec
defaults:
  run:
    shell: true
    cwd: from-defaults
runners:
  located:
    type: cmd
    cwd: from-runner
scenarios:
  - name: the step lands in the runner's directory
    steps:
      - fixture: {path: from-defaults/keep, content: keep}
      - fixture: {path: from-runner/keep, content: keep}
      - run: {runner: located, command: "echo here > made.txt"}
      - assert: {exit_code: 0}
      - assert: {file: {path: from-runner/made.txt, exists: true}}
      - assert: {file: {path: from-defaults/made.txt, exists: false}}
… (truncated, 14 more lines)
```
#### When
```shell
${atago} run cwd.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `3 passed`

### Scenario: an explicit empty runner or cwd puts a step back on the built-in
#### Given
- Fixture file `empty.atago.yaml` is created.

#### Inputs
_Fixture `empty.atago.yaml`:_
```text
version: "1"
suite:
  name: emptyoverride
runners:
  box: {type: ssh, host: "127.0.0.1:1", user: nobody, insecure_host_key: true, timeout: 2s}
  located: {type: cmd, cwd: from-runner}
defaults:
  run:
    shell: true
    runner: box
    cwd: from-defaults
  service:
    shell: true
    cwd: from-defaults
scenarios:
  - name: runs locally in the workdir
    services:
      - name: writer
        command: "echo up > svc.txt && sleep 30"
        cwd: ""
… (truncated, 11 more lines)
```
#### When
```shell
${atago} run empty.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: defaults.scenario.only gates every scenario that states no gate
#### Given
- Fixture file `gated.atago.yaml` is created.

#### Inputs
_Fixture `gated.atago.yaml`:_
```text
version: "1"
suite:
  name: gated
defaults:
  scenario:
    only:
      command: definitely-no-such-tool-xyz --version
scenarios:
  - name: inherits the file gate
    steps:
      - run: {command: "false"}
      - assert: {exit_code: 0}
  - name: also inherits it
    steps:
      - run: {command: "false"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run gated.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `2 skipped`

### Scenario: a scenario's own gate replaces the default rather than combining
#### Given
- Fixture file `own.atago.yaml` is created.

#### Inputs
_Fixture `own.atago.yaml`:_
```text
version: "1"
suite:
  name: own
defaults:
  scenario:
    only:
      command: definitely-no-such-tool-xyz --version
scenarios:
  - name: states its own gate and runs
    only:
      command: "true"
    steps:
      - run: {command: "true"}
      - assert: {exit_code: 0}
  - name: takes the default and skips
    steps:
      - run: {command: "false"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run own.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`, `1 skipped`

### Scenario: defaults.scenario.skip excludes every scenario that states no skip
#### Given
- Fixture file `skipped.atago.yaml` is created.

#### Inputs
_Fixture `skipped.atago.yaml`:_
```text
version: "1"
suite:
  name: skipped
defaults:
  scenario:
    skip:
      command: "true"
scenarios:
  - name: inherits the file exclusion
    steps:
      - run: {command: "false"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run skipped.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 skipped`

## atago self-hosting / deterministic runs
Source: `test/e2e/atago/deterministic.atago.yaml`
### Scenario: a read-only command satisfies the default check
#### Given
- Fixture file `rows.csv` is created.

#### Inputs
_Fixture `rows.csv`:_
```text
id,name
1,alice
```
#### When
```shell
cat rows.csv
```
#### Then
- exit code is `0`
- stdout contains `alice`

### Scenario: the asserts and store still describe the first run
#### When
```shell
echo stable
# capture ${captured} from stdout
echo ${captured}
```
#### Then
- after `echo stable`:
  - stdout equals an exact value
- after `echo ${captured}`:
  - stdout contains `stable`

### Scenario: a stable failure is a stable answer
#### When
```shell
cat definitely-not-here.txt
```
#### Then
- exit code is not `0`

### Scenario: output that changes between runs fails with a diff
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: the command answers differently each time
    steps:
      - run:
          shell: true
          command: "echo $$; echo tail"
          deterministic: {}
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `deterministic: stdout identical`, `not deterministic`, `first run`, `later run`

### Scenario: a command that rewrites its own input is called out, not blamed
#### Given
- Fixture file `inner_mutating.atago.yaml` is created.

#### Inputs
_Fixture `inner_mutating.atago.yaml`:_
```text
version: "1"
suite:
  name: inner mutating
scenarios:
  - name: each run appends to the file it prints
    steps:
      - fixture:
          path: log.txt
          content: "start\n"
      - run:
          shell: true
          command: "echo tick >> log.txt; cat log.txt"
          deterministic: {}
```
#### When
```shell
${atago} run inner_mutating.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `changed the workdir`

### Scenario: explain shows that the command runs more than once
#### Given
- Fixture file `shown.atago.yaml` is created.

#### Inputs
_Fixture `shown.atago.yaml`:_
```text
version: "1"
suite:
  name: shown
scenarios:
  - name: repeated
    steps:
      - run:
          command: echo hi
          deterministic:
            runs: 3
            compare: [stdout]
```
#### When
```shell
${atago} explain shown.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `deterministic: stdout compared across 3 runs`

### Scenario: deterministic next to retry is a load error
#### Given
- Fixture file `bad_retry.atago.yaml` is created.

#### Inputs
_Fixture `bad_retry.atago.yaml`:_
```text
version: "1"
suite:
  name: bad retry
scenarios:
  - name: contradictory
    steps:
      - run:
          command: echo hi
          deterministic: {}
          retry:
            times: 3
            until:
              exit_code: 0
```
#### When
```shell
${atago} run bad_retry.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `cannot be combined with retry`

### Scenario: a single run and an unknown observable are load errors
#### Given
- Fixture file `bad_runs.atago.yaml` is created.
- Fixture file `bad_compare.atago.yaml` is created.

#### Inputs
_Fixture `bad_runs.atago.yaml`:_
```text
version: "1"
suite:
  name: bad runs
scenarios:
  - name: one run proves nothing
    steps:
      - run:
          command: echo hi
          deterministic:
            runs: 1
```
_Fixture `bad_compare.atago.yaml`:_
```text
version: "1"
suite:
  name: bad compare
scenarios:
  - name: nothing to compare there
    steps:
      - run:
          command: echo hi
          deterministic:
            compare: [workdir]
```
#### When
```shell
${atago} run bad_runs.atago.yaml
${atago} run bad_compare.atago.yaml
```
#### Then
- after `${atago} run bad_runs.atago.yaml`:
  - exit code is `2`
  - stderr contains `must be at least 2`
- after `${atago} run bad_compare.atago.yaml`:
  - exit code is `2`
  - stderr contains `unknown observable`

## atago self-hosting / dir assertion
Source: `test/e2e/atago/dir.atago.yaml`
### Scenario: directory/tree assertions cover a multi-file generator
_skipped on Windows_
#### When
```shell
mkdir -p site/assets && printf '<html>' > site/index.html && printf '<html>' > site/about.html && printf 'body{}' > site/assets/app.css
```
#### Then
- exit code is `0`
- dir `site` exists, contains `index.html`, contains `about.html`, contains `assets/app.css`, does not contain `secret.txt`, has 3 entries, has >= 1 entry, has <= 10 entries, matches glob `*.html`

### Scenario: a missing directory can be asserted absent
#### Then
- dir `never-created` does not exist

### Scenario: a dangling symlink is a present directory entry (membership uses Lstat)
_skipped on Windows_
#### When
```shell
mkdir -p linkdir && ln -s /nonexistent-target-xyz linkdir/planted
```
#### Then
- exit code is `0`
- dir `linkdir` contains `planted`, does not contain `never-planted`

### Scenario: a symlinked directory reads the same in every dir mode
_skipped on Windows_
#### When
```shell
mkdir -p releases/v2/assets && echo bin > releases/v2/app.bin && echo css > releases/v2/assets/app.css && ln -s releases/v2 latest
```
#### Then
- exit code is `0`
- dir `latest` contains `app.bin`
- dir `latest` contains `assets/app.css`, (recursive)
- dir `latest` has 2 entries, (recursive)

### Scenario: a dir path that resolves out of the workdir is refused
_skipped on Windows_
#### Given
- Fixture file `escaping.atago.yaml` is created.

#### Inputs
_Fixture `escaping.atago.yaml`:_
```text
version: "1"
suite:
  name: escaping dir assert
scenarios:
  - name: read outside the workdir through a link
    steps:
      - run:
          shell: true
          command: ln -s /etc escape
      - assert:
          dir:
            path: escape
            contains: [hosts]
```
#### When
```shell
ln -s /etc escape
${atago} run escaping.atago.yaml
```
#### Then
- after `ln -s /etc escape`:
  - exit code is `0`
- after `${atago} run escaping.atago.yaml`:
  - exit code is `1`
  - stdout contains `escapes the scenario workdir`

### Scenario: a failed dir assert lists what the directory actually holds
#### Given
- Fixture file `listing.atago.yaml` is created.

#### Inputs
_Fixture `listing.atago.yaml`:_
```text
version: "1"
suite:
  name: listing
scenarios:
  - name: the generator produced the wrong tree
    steps:
      - fixture: {path: out/index.html, content: "x"}
      - fixture: {path: out/app.js, content: "x"}
      - run: {command: echo built}
      - assert:
          dir:
            path: out
            contains: [style.css]
```
#### When
```shell
${atago} run listing.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `app.js`, `index.html`

### Scenario: a failed count assert lists the entries it counted
#### Given
- Fixture file `counted.atago.yaml` is created.

#### Inputs
_Fixture `counted.atago.yaml`:_
```text
version: "1"
suite:
  name: counted
scenarios:
  - name: the count is off
    steps:
      - fixture: {path: out/only.txt, content: "x"}
      - run: {command: echo built}
      - assert:
          dir:
            path: out
            count: 4
```
#### When
```shell
${atago} run counted.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `only.txt`, `has 1 entry`

### Scenario: a failed recursive assert lists the walked tree
#### Given
- Fixture file `walked.atago.yaml` is created.

#### Inputs
_Fixture `walked.atago.yaml`:_
```text
version: "1"
suite:
  name: walked
scenarios:
  - name: the nested path is missing
    steps:
      - fixture: {path: out/assets/app.css, content: "x"}
      - fixture: {path: out/index.html, content: "x"}
      - run: {command: echo built}
      - assert:
          dir:
            path: out
            recursive: true
            contains: [assets/missing.css]
```
#### When
```shell
${atago} run walked.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `assets/app.css`, `index.html`

### Scenario: a dir assertion on a file path says the path is a file
#### Given
- Fixture file `mistaken.atago.yaml` is created.

#### Inputs
_Fixture `mistaken.atago.yaml`:_
```text
version: "1"
suite: {name: mistaken}
scenarios:
  - name: out is a file, not a directory
    steps:
      - fixture: {path: out, content: "report\n"}
      - run: {command: echo built}
      - assert:
          dir:
            path: out
            exists: true
```
#### When
```shell
${atago} run mistaken.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `exists but is a regular file`, `use a file: assertion`

### Scenario: a named pipe in the tree does not block the walk
_skipped on Windows_
#### Given
- Fixture file `treespec.atago.yaml` is created.

#### Inputs
_Fixture `treespec.atago.yaml`:_
```text
version: "1"
suite: {name: treesnap}
scenarios:
  - name: snapshot a tree holding a pipe
    steps:
      - run: {shell: true, command: "mkdir out && mkfifo out/pipe && printf 'x' > out/real.txt"}
      - assert: {dir: {path: out, snapshot: pipe_tree}}
```
#### When
```shell
mkdir out && mkfifo out/pipe && printf 'x' > out/real.txt
${atago} run --update-snapshots treespec.atago.yaml
cat pipe_tree
${atago} run treespec.atago.yaml
```
#### Then
- after `mkdir out && mkfifo out/pipe && printf 'x' > out/real.txt`:
  - dir `out` contains `pipe`, contains `real.txt`, has 1 entry, (recursive)
- after `${atago} run --update-snapshots treespec.atago.yaml`:
  - exit code is `0`
- after `cat pipe_tree`:
  - stdout contains `fifo pipe`, `file real.txt sha256:`
- after `${atago} run treespec.atago.yaml`:
  - exit code is `0`

### Scenario: a file assertion on a named pipe fails instead of hanging
_skipped on Windows_
#### Given
- Fixture file `piped.atago.yaml` is created.

#### Inputs
_Fixture `piped.atago.yaml`:_
```text
version: "1"
suite: {name: piped}
scenarios:
  - name: the tool left a pipe where a file was expected
    steps:
      - run: {shell: true, command: "mkfifo out.txt"}
      - assert: {file: {path: out.txt, equals_bytes: "data"}}
```
#### When
```shell
${atago} run piped.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `is a named pipe, not a regular file`

### Scenario: every key that reads a file fails on a named pipe instead of hanging
_skipped on Windows_
#### Given
- Fixture file `pipes.atago.yaml` is created.

#### Inputs
_Fixture `pipes.atago.yaml`:_
```text
version: "1"
suite: {name: pipes}
runners: {api: {type: http}}
scenarios:
  - name: image
    steps:
      - run: {command: mkfifo out.png}
      - assert: {image: {path: out.png, format: png}}
  - name: image baseline
    steps:
      - fixture: {path: out.png, base64: "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAAAAAA6fptVAAAACklEQVR4nGNgAAAAAgABSK+kcQAAAABJRU5ErkJggg=="}
      - run: {command: mkfifo made.png}
      - assert: {image: {path: out.png, similar_to: made.png}}
  - name: pdf
    steps:
      - run: {command: mkfifo out.pdf}
      - assert: {pdf: {path: out.pdf, pages: 1}}
  - name: store
    steps:
      - run: {command: mkfifo out.txt}
… (truncated, 13 more lines)
```
#### When
```shell
mkfifo src.txt
${atago} run pipes.atago.yaml
```
#### Then
- after `${atago} run pipes.atago.yaml`:
  - exit code is `4`
  - stdout contains `7 scenarios: 0 passed, 3 failed, 4 errored`, `out.png" is a named pipe, not a regular file`, `made.png" is a named pipe, not a regular file`, `out.pdf" is a named pipe, not a regular file`, `out.txt" is a named pipe, not a regular file`, `in.txt" is a named pipe, not a regular file`, `body.bin" is a named pipe, not a regular file`, `src.txt" is a named pipe, not a regular file`

## atago self-hosting / recursive dir asserts + tree snapshots
Source: `test/e2e/atago/dir_tree.atago.yaml`
### Scenario: record, compare green, then a mutation names the changed paths
#### Given
- Fixture file `inner.atago.yaml` is created.
- Fixture file `inner_mutated.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: tree matches its golden
    steps:
      - fixture:
          path: site/hugo.toml
          content: "baseURL = 'x'\n"
      - fixture:
          path: site/content/posts/hello.md
          content: "# hello\n"
      - assert:
          dir:
            path: site
            snapshot: snapshots/site_tree.txt
```
_Fixture `inner_mutated.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: tree matches its golden
    steps:
      - fixture:
          path: site/hugo.toml
          content: "baseURL = 'x'\n"
      - fixture:
          path: site/content/posts/hello.md
          content: "# CHANGED\n"
      - fixture:
          path: site/extra.txt
          content: "new\n"
      - assert:
          dir:
            path: site
            snapshot: snapshots/site_tree.txt
```
#### When
```shell
${atago} run --update-snapshots inner.atago.yaml
${atago} run inner.atago.yaml
${atago} run inner_mutated.atago.yaml
```
#### Then
- after `${atago} run --update-snapshots inner.atago.yaml`:
  - exit code is `0`
  - file `snapshots/site_tree.txt` contains `dir content`, `file hugo.toml sha256:`
- after `${atago} run inner.atago.yaml`:
  - exit code is `0`
- after `${atago} run inner_mutated.atago.yaml`:
  - exit code is `1`
  - stdout contains `added:   file extra.txt`, `changed: content/posts/hello.md`

### Scenario: recursive matchers and ignore globs walk the tree
#### Given
- Fixture file `out/a/deep/nested.md` is created.
- Fixture file `out/top.txt` is created.
- Fixture file `out/noise.log` is created.

#### Inputs
_Fixture `out/a/deep/nested.md`:_
```text
nested
```
_Fixture `out/top.txt`:_
```text
top
```
_Fixture `out/noise.log`:_
```text
noise
```
#### Then
- dir `out` contains `a/deep/nested.md`, has 2 entries, matches glob `*.md`, (recursive), ignoring *.log
- dir `out` does not contain `a/deep/missing.md`, (recursive)

### Scenario: a recursive count failure speaks in files, not entries
#### Given
- Fixture file `inner_count.atago.yaml` is created.

#### Inputs
_Fixture `inner_count.atago.yaml`:_
```text
version: "1"
suite:
  name: inner count
scenarios:
  - name: tree file count misses
    steps:
      - fixture:
          path: out/kept.txt
          content: "kept\n"
      - fixture:
          path: out/sub/nested.txt
          content: "nested\n"
      - assert:
          dir:
            path: out
            recursive: true
            count: 5
```
#### When
```shell
${atago} run inner_count.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `assert dir "out" file count`, `directory "out" has 2 files, expected exactly 5 files in the tree`, does not contain `entries`

### Scenario: combining snapshot with matchers is a load-time error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: over-specified
    steps:
      - run: {command: echo hi}
      - assert:
          dir:
            path: out
            snapshot: tree.txt
            contains: [a.txt]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `snapshot cannot be combined`

## atago self-hosting / doc
Source: `test/e2e/atago/doc.atago.yaml`
### Scenario: doc generates Markdown to a file
#### Given
- Fixture file `target.atago.yaml` is created.

#### Inputs
_Fixture `target.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: greet
    steps:
      - run:
          command: echo hello
      - assert:
          stdout:
            contains: hello
```
#### When
```shell
${atago} doc --out specs.md target.atago.yaml
```
#### Then
- exit code is `0`
- file `specs.md` contains `# atago Behavior Specs`
- file `specs.md` contains `### Scenario: greet`

### Scenario: doc writes Markdown to stdout without --out
#### Given
- Fixture file `t2.atago.yaml` is created.

#### Inputs
_Fixture `t2.atago.yaml`:_
```text
version: "1"
suite:
  name: sample2
scenarios:
  - name: g2
    steps:
      - run:
          command: echo hi
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} doc t2.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `## sample2`

### Scenario: doc emits a summary, table of contents, and input previews
#### Given
- Fixture file `rich.atago.yaml` is created.

#### Inputs
_Fixture `rich.atago.yaml`:_
```text
version: "1"
suite:
  name: rich
scenarios:
  - name: seeded query
    tags: [smoke]
    steps:
      - fixture:
          path: data.csv
          content: "id,name\n1,ada\n"
      - run:
          command: cat data.csv
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} doc rich.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `## Summary`, `1 suite · 1 scenario`, `## Contents`, `(#scenario-seeded-query)`, `#### Inputs`, `id,name`

### Scenario: doc --split-by-spec writes one file per spec and an index
#### Given
- Fixture file `one.atago.yaml` is created.
- Fixture file `two.atago.yaml` is created.

#### Inputs
_Fixture `one.atago.yaml`:_
```text
version: "1"
suite:
  name: suite-one
scenarios:
  - name: a
    steps:
      - run: {command: "true"}
      - assert: {exit_code: 0}
```
_Fixture `two.atago.yaml`:_
```text
version: "1"
suite:
  name: suite-two
scenarios:
  - name: b
    steps:
      - run: {command: "true"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} doc --split-by-spec --out-dir generated one.atago.yaml two.atago.yaml
```
#### Then
- exit code is `0`
- file `generated/one.md` exists
- file `generated/two.md` exists
- file `generated/index.md` contains `atago Behavior Specs — Index`
- file `generated/index.md` contains `(one.md)`

#### Generated artifacts
- `generated/one.md`
- `generated/two.md`

### Scenario: doc --split-by-spec requires --out-dir
#### Given
- Fixture file `solo.atago.yaml` is created.

#### Inputs
_Fixture `solo.atago.yaml`:_
```text
version: "1"
suite:
  name: solo
scenarios:
  - name: only
    steps:
      - run: {command: "true"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} doc --split-by-spec solo.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `requires --out-dir`

### Scenario: doc renders suite and scenario descriptions verbatim
#### Given
- Fixture file `described.atago.yaml` is created.

#### Inputs
_Fixture `described.atago.yaml`:_
```text
version: "1"
suite:
  name: described
  description: |
    What this suite guarantees for its users.

    Second paragraph, ${not_a_variable} included.
scenarios:
  - name: greets
    description: "Guards the regression from #123."
    steps:
      - run: {command: echo hi}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} doc described.atago.yaml
${atago} run described.atago.yaml
```
#### Then
- after `${atago} doc described.atago.yaml`:
  - exit code is `0`
  - stdout contains `What this suite guarantees for its users.`
  - stdout contains `Second paragraph, ${not_a_variable} included.`
  - stdout contains `Guards the regression from #123.`
- after `${atago} run described.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: doc renders every matcher an assertion sets
#### Given
- Fixture file `matchers.atago.yaml` is created.

#### Inputs
_Fixture `matchers.atago.yaml`:_
```text
version: "1"
suite:
  name: matchers
scenarios:
  - name: composed stream
    steps:
      - run:
          command: echo hello
      - assert:
          stdout:
            contains: hello
            not_contains: goodbye
  - name: line scoped
    steps:
      - run:
          shell: true
          command: printf 'one\ntwo\n'
      - assert:
          stdout:
            line: 2
… (truncated, 17 more lines)
```
#### When
```shell
${atago} doc matchers.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `stdout contains `, `, does not contain `, `stdout line `, ` equals an exact value`, ` is executable`, ` does not contain `
- stdout does not contain ` is checked`

### Scenario: a spec whose matchers doc renders still runs green
_skipped on Windows_
#### Given
- Fixture file `matchers.atago.yaml` is created.

#### Inputs
_Fixture `matchers.atago.yaml`:_
```text
version: "1"
suite:
  name: matchers
scenarios:
  - name: composed stream
    steps:
      - run:
          command: echo hello
      - assert:
          stdout:
            contains: hello
            not_contains: goodbye
  - name: line scoped
    steps:
      - run:
          shell: true
          command: printf 'one\ntwo\n'
      - assert:
          stdout:
            line: 2
… (truncated, 17 more lines)
```
#### When
```shell
${atago} run matchers.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `3 passed`

### Scenario: doc renders the suite lifecycle blocks
#### Given
- Fixture file `lifecycle.atago.yaml` is created.

#### Inputs
_Fixture `lifecycle.atago.yaml`:_
```text
version: "1"
suite:
  name: lifecycle
  setup:
    - run:
        command: echo build
    - service:
        name: relay
        command: echo serve
        ready:
          delay: 10ms
  teardown:
    - run:
        command: echo purge
scenarios:
  - name: trivial
    steps:
      - run: {command: echo hi}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} doc lifecycle.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `### Suite setup (runs once before any scenario)`, `echo build`, `# start service relay: echo serve`, `### Suite teardown (always runs after the last scenario)`, `echo purge`

### Scenario: doc keeps teardown assertions and states the suite guarantees
#### Given
- Fixture file `narrative.atago.yaml` is created.

#### Inputs
_Fixture `narrative.atago.yaml`:_
```text
version: "1"
suite:
  name: narrative
  setup:
    - fixture: {path: seed.json, content: "{}"}
permissions:
  network:
    allow: [api.example.com]
secrets: [API_TOKEN]
scenarios:
  - name: cleans up after itself
    steps:
      - run: {shell: true, command: "echo body > out.txt"}
      - assert: {exit_code: 0}
    teardown:
      - assert: {file: {path: out.txt, exists: true}}
```
#### When
```shell
${atago} doc narrative.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `` Network policy: egress is allowed only to `api.example.com`. ``, `` Secrets declared: `API_TOKEN`. ``, `### Suite setup (runs once before any scenario)`, `# write fixture seed.json`, `#### Finally (teardown, always runs)`, `` # expect file `out.txt` exists ``

## atago self-hosting / duration assertion
Source: `test/e2e/atago/duration.atago.yaml`
### Scenario: a fast step passes a generous upper bound
#### When
```shell
${atago} version
```
#### Then
- exit code is `0`
- completes in under 60s

### Scenario: an impossible bound fails and shows the measured duration
#### Given
- Fixture file `slow.atago.yaml` is created.

#### Inputs
_Fixture `slow.atago.yaml`:_
```text
version: "1"
suite:
  name: slow
scenarios:
  - name: cannot beat 1ns
    steps:
      - run:
          command: ${atago} version
      - assert:
          duration:
            lt: 1ns
```
#### When
```shell
${atago} run slow.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `assert duration < 1ns`, `orders of magnitude`

### Scenario: a deliberate wait satisfies a lower bound
_skipped on Windows_
#### When
```shell
sleep 0.2
```
#### Then
- exit code is `0`
- completes in under 60s and in at least 100ms

### Scenario: a duration assert with no preceding step is a load-time error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: no step to measure
    steps:
      - assert:
          duration: {lt: 2s}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `requires an immediately preceding`

## atago self-hosting / duration_variables
Source: `test/e2e/atago/duration_variables.atago.yaml`
### Scenario: duration_variables succeeds through the CLI
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: duration bounds from response headers}
runners: {api: {type: http}}
scenarios:
  - name: retry respects the captured wait and deadline
    mock_servers:
      - name: backend
        routes:
          - {method: GET, path: /limit, status: 429, header: {Retry-After: "1", X-Deadline: 30s}}
          - {method: GET, path: /retry, delay: 1s, body: ready}
    steps:
      - http: {runner: api, method: GET, path: "${backend.url}/limit"}
      - store: {name: retry_after, from: {header: Retry-After}}
      - store: {name: deadline, from: {header: X-Deadline}}
      - http: {runner: api, method: GET, path: "${backend.url}/retry"}
      - assert:
          duration: {gte: "${retry_after}s", lt: "${deadline}"}
      - assert: {status: 200, body: {equals: ready}}
```
#### When
```shell
${atago} run --report json inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: a malformed captured duration fails at its authored bound
#### Given
- Fixture file `invalid.atago.yaml` is created.

#### Inputs
_Fixture `invalid.atago.yaml`:_
```text
version: "1"
suite: {name: invalid expanded duration}
scenarios:
  - name: bad bound
    steps:
      - fixture: {path: bound.txt, content: later}
      - store: {name: bound, from: {file: {path: bound.txt, text: true}}}
      - run:
          command: >-
            ${atago} version
      - assert: {duration: {lt: "${bound}"}}
```
#### When
```shell
${atago} run --report console invalid.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `invalid.atago.yaml:11:`, `assert.duration.lt`, `expanded value "later"`

### Scenario: literal malformed durations still fail at load time
#### Given
- Fixture file `literal.atago.yaml` is created.

#### Inputs
_Fixture `literal.atago.yaml`:_
```text
version: "1"
suite: {name: invalid literal}
scenarios:
  - name: bad bound
    steps:
      - run:
          command: >-
            ${atago} version
      - assert: {duration: {lt: tomorrow}}
```
#### When
```shell
${atago} run literal.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `not a valid duration`, `line 9, column`

## atago self-hosting / edge cases
Source: `test/e2e/atago/edge.atago.yaml`
### Scenario: JSON assertion on empty stdout reports an empty stream
#### Given
- Fixture file `empty.atago.yaml` is created.

#### Inputs
_Fixture `empty.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: json on empty
    steps:
      - run:
          shell: true
          command: "exit 0"
      - assert:
          stdout:
            json:
              path: "$.x"
              equals: 1
```
#### When
```shell
${atago} run empty.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `was empty`

### Scenario: an unsupported matcher is a parse error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: csv matcher
    steps:
      - run:
          shell: true
          command: echo hi
      - assert:
          stdout:
            csv:
              column: name
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`

### Scenario: a mixed valid+invalid run reads FAILED and counts the dropped spec
#### Given
- Fixture file `good.atago.yaml` is created.
- Fixture file `broken.atago.yaml` is created.

#### Inputs
_Fixture `good.atago.yaml`:_
```text
version: "1"
suite:
  name: good
scenarios:
  - name: echo works
    steps:
      - run: {shell: true, command: echo hi}
      - assert: {exit_code: 0}
```
_Fixture `broken.atago.yaml`:_
```text
version: "1"
suite:
  name: broken
scenarios:
  - name: uses an unknown field
    steps:
      - nonsense_field: {command: echo nope}
```
#### When
```shell
${atago} run good.atago.yaml broken.atago.yaml
```
#### Then
- exit code is `2`
- stdout contains `1 spec failed to load`
- stdout does not contain `PASSED`

### Scenario: a snapshot update error names the snapshot command, not run
#### When
```shell
${atago} snapshot update no-such-spec.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `atago snapshot update: `, `cannot access`, does not contain `atago run:`

### Scenario: a json assertion on malformed input fails cleanly, without a crash
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: badjson}
scenarios:
  - name: json on broken bytes
    steps:
      - fixture: {path: broken.json, content: '{"":f,"":0 0'}
      - assert: {file: {path: broken.json, json: {path: "$.x", equals: 1}}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `not valid JSON`

## atago self-hosting / workdir + scenario env + not_contains
Source: `test/e2e/atago/env_workdir.atago.yaml`
### Scenario: run.stdout_to redirects stdout to a workdir file without a shell
#### When
```shell
printf marked
```
#### Then
- exit code is `0`
- file `marker.txt` contains `marked`

#### Generated artifacts
- `marker.txt`

### Scenario: scenario env is shared by every run step and overridable per step
#### Given
- Environment variables are set: OVERRIDE_ME.

#### When
```shell
printf '%s\n' "$SHARED"
printf '%s\n' "$OVERRIDE_ME"
```
#### Then
- after `printf '%s\n' "$SHARED"`:
  - stdout equals an exact value
- after `printf '%s\n' "$OVERRIDE_ME"`:
  - stdout equals an exact value

### Scenario: scenario env can reference ${workdir} for isolated paths
#### When
```shell
printf '%s\n' "$ISO_HOME"
```
#### Then
- stdout contains `/home`
- stdout does not contain `${workdir}/home/extra`

### Scenario: file not_contains passes when the substring is absent
#### Given
- Fixture file `data.txt` is created.

#### Inputs
_Fixture `data.txt`:_
```text
alpha
beta
```
#### Then
- file `data.txt` does not contain `gamma`

### Scenario: not_contains fails when the substring is present
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: stdout unexpectedly contains hello
    steps:
      - run:
          command: echo hello world
      - assert:
          stdout:
            not_contains: hello
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `unexpectedly present`

### Scenario: a shell metacharacter without shell is a load-time error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: forgot shell true
    steps:
      - run:
          command: echo hi > out.txt
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `shell is not enabled`, `shell: true`, `stdout_to`

## atago self-hosting / every diagnostic code
Source: `test/e2e/atago/error_codes.atago.yaml`
### Scenario: ATG2001 is a spec file that cannot be read
_skipped on Windows_
#### Given
- Fixture file `broken.atago.yaml` is created.

#### When
```shell
${atago} run .
```
#### Then
- exit code is `2`
- stderr contains `ATG2001`

### Scenario: ATG2002 is a spec file with no YAML document in it
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
# only a comment
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2002`

### Scenario: ATG2003 is a document that is not valid YAML
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
  suite: {name: x}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2003`

### Scenario: ATG2003 rejects invalid UTF-8 in a spec
#### Given
- Fixture file `bad.atago.yaml` is created.

#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2003`, `invalid UTF-8 encoding`

### Scenario: ATG2003 rejects a raw control byte in a spec
#### Given
- Fixture file `bad.atago.yaml` is created.

#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2003`, `invalid control character in YAML`

### Scenario: ATG2004 is an explicit YAML tag
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: !!str x}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2004`

### Scenario: ATG2005 is a key the schema does not define
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenariosss: []
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2005`, `unknown field "scenariosss"`

### Scenario: ATG2006 is a value written in a shape its key cannot take
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{assert: {stdout: hi}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2006`

### Scenario: ATG2010 is an unsupported spec format version
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "9"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2010`

### Scenario: ATG2101 is a step that sets no action
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2101`

### Scenario: ATG2102 is a step that sets more than one action
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
        fixture: {path: f, content: c}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2102`

### Scenario: ATG2103 is a pair of keys that contradict each other
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {file: {path: f, size: 1, snapshot: s}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2103`

### Scenario: ATG2104 is a group that takes exactly one member and got two
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - pty: {command: echo, session: [{expect: a, send: b}]}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2104`

### Scenario: ATG2105 is a real key in a position where it means nothing
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
defaults: {run: {command: echo}}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2105`

### Scenario: ATG2106 is a block at the wrong level of the spec
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - service: {name: s, command: "sleep 1"}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2106`

### Scenario: ATG2107 is an assertion with no step to describe
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {screen: {contains: hi}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2107`

### Scenario: ATG2108 is a key whose companion key is not set
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {image: {path: f, max_diff: 0.5}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2108`

### Scenario: ATG2109 is a deprecated key, which warns and changes nothing
#### Given
- Fixture file `old.atago.yaml` is created.

#### Inputs
_Fixture `old.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - fixture: {file: in.txt, content: hi}
      - assert: {file: {path: in.txt, contains: hi}}
```
#### When
```shell
${atago} run --ci old.atago.yaml
${atago} run --report json old.atago.yaml
```
#### Then
- after `${atago} run --ci old.atago.yaml`:
  - exit code is `0`
  - stderr contains `old.atago.yaml:6:19: warning: ATG2109: "file" is deprecated; use "path" instead`
- after `${atago} run --report json old.atago.yaml`:
  - exit code is `0`
  - stdout at `$.warnings[0].code` equals `ATG2109`; at `$.suites[0].status` equals `passed`

### Scenario: ATG2109 also marks equals on a file, whose meaning moves at v1.0.0
#### Given
- Fixture file `old.atago.yaml` is created.

#### Inputs
_Fixture `old.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - fixture: {path: out.txt, content: "a\r\n"}
      - assert: {file: {path: out.txt, equals: "a\r\n"}}
      - assert: {file: {path: out.txt, equals_bytes: "a\r\n"}}
      - assert: {file: {path: out.txt, not_equals: "a\n"}}
```
#### When
```shell
${atago} run --ci old.atago.yaml
```
#### Then
- exit code is `0`
- stderr contains `old.atago.yaml:7:40: warning: ATG2109: "equals" on file compares the bytes exactly; write "equals_bytes" to keep that comparison` exactly 1 time
- stderr contains `old.atago.yaml:9:40: warning: ATG2109: "not_equals" on file compares the bytes exactly; write "not_equals_bytes" to keep that comparison (from v1.0.0, "not_equals" compares with CRLF read as LF and one trailing newline ignored, as on stdout, so content that differs only in line endings counts as equal and not_equals fails where it passed before)`

### Scenario: ATG2110 is a matcher that says little about a JSON-only target
#### Given
- Fixture file `weak.atago.yaml` is created.

#### Inputs
_Fixture `weak.atago.yaml`:_
```text
version: "1"
suite: {name: x}
runners:
  db: {type: db, dsn: "sqlite::memory:"}
scenarios:
  - name: a
    steps:
      - query: {runner: db, sql: "SELECT 1 AS n WHERE 1 = 0"}
      - assert: {rows: {empty: false}}
```
#### When
```shell
${atago} run --ci weak.atago.yaml
${atago} run --ci --report gha weak.atago.yaml
```
#### Then
- after `${atago} run --ci weak.atago.yaml`:
  - exit code is `0`
  - stderr contains `weak.atago.yaml:9:25: warning: ATG2110: rows is never empty (nothing returned reads as [])`
- after `${atago} run --ci --report gha weak.atago.yaml`:
  - exit code is `0`
  - stdout contains `::warning file=weak.atago.yaml,line=9,col=25,title=ATG2110 weak matcher::rows is never empty (nothing returned reads as [])`, does not contain `deprecated key`

### Scenario: ATG2111 is an env the spec writes that hands a sandboxed child a session bus
#### Given
- Fixture file `bus.atago.yaml` is created.

#### Inputs
_Fixture `bus.atago.yaml`:_
```text
version: "1"
suite:
  name: x
  env:
    DBUS_SESSION_BUS_ADDRESS: unix:path=/nonexistent/bus
scenarios:
  - name: a
    steps:
      - run: {command: echo ok, sandbox_home: true}
```
#### When
```shell
${atago} run --ci bus.atago.yaml
```
#### Then
- exit code is `0`
- stderr contains `bus.atago.yaml:5:5: warning: ATG2111: suite.env sets DBUS_SESSION_BUS_ADDRESS, and a step or service that runs with sandbox_home receives it`, does not contain `/nonexistent/bus`

### Scenario: ATG2112 is a key under store.from that selects nothing
#### Given
- Fixture file `store.atago.yaml` is created.

#### Inputs
_Fixture `store.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo id=7}
      - store: {name: id, from: {stdout: {matches: 'id=(\d+)', contains: REQUIRED}}}
```
#### When
```shell
${atago} run --ci store.atago.yaml
```
#### Then
- exit code is `0`
- stderr contains `store.atago.yaml:7:64: warning: ATG2112: store.from.stdout: "contains" selects nothing`

### Scenario: ATG2201 is a required key that is absent
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2201`

### Scenario: ATG2202 is a list that must hold an entry and holds none
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: []
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2202`

### Scenario: ATG2203 is a group that needs at least one member and got none
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {changes: {}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2203`

### Scenario: ATG2204 is a key present with an empty value
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {file: {path: f, equals_file: ""}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2204`

### Scenario: ATG2301 is a duration atago cannot read
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x, timeout: "soon"}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2301`

### Scenario: ATG2302 is a negative value where a negative means nothing
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x, timeout: "-1s"}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2302`

### Scenario: ATG2303 is a value that must be positive and is not
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    services: [{name: s, command: "sleep 1", max_log_bytes: -1}]
    steps:
      - run: {command: echo}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2303`

### Scenario: ATG2304 is a number outside the range its key accepts
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - pty: {command: echo, session: [{expect: a}]}
      - assert: {screen: {attrs: [{text: hi, bold: true, row: -1}]}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2304`

### Scenario: ATG2305 is a regular expression that does not compile
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {stdout: {matches: "["}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2305`

### Scenario: ATG2306 is a glob pattern that does not parse
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {dir: {path: ".", glob: "["}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2306`

### Scenario: ATG2307 is a value outside a closed vocabulary
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, skip: {os: macos}, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2307`

### Scenario: ATG2308 is a range nothing could satisfy
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {file: {path: f, min_size: 10, max_size: 5}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2308`

### Scenario: ATG2309 is an absolute path where a relative one is required
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {changes: {created: ["/tmp/x"]}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2309`

### Scenario: ATG2310 is a path that climbs out of the workdir
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {changes: {created: ["../x"]}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2310`

### Scenario: ATG2311 is a control character in a name
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: "x\ty"}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2311`

### Scenario: ATG2312 is a matcher that could never fail
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {stdout: {contains: ""}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2312`

### Scenario: ATG2313 is a value in the wrong notation
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - fixture: {path: f, content: c, mode: "99"}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2313`

### Scenario: ATG2401 is a runner the spec never declared
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - http: {runner: api, method: GET, path: /}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2401`

### Scenario: ATG2402 is a declared runner of the wrong type
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
runners: {api: {type: db, dsn: "sqlite://:memory:"}}
scenarios:
  - name: a
    steps:
      - http: {runner: api, method: GET, path: /}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2402`

### Scenario: ATG2403 is a reference to something the spec never declared
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - signal: {service: ghost, signal: TERM}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2403`

### Scenario: ATG2404 is a stored value shadowing a built-in
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - store: {name: workdir, from: {stdout: {matches: "x"}}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2404`

### Scenario: ATG2405 is a manifest path that resolves to nothing
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
fixtures_dir: nowhere
```
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2405`

### Scenario: ATG2501 is two scenarios sharing a name
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - {name: a, steps: [{run: {command: echo}}]}
  - {name: a, steps: [{run: {command: echo}}]}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2501`

### Scenario: ATG2502 is a set listing the same entry twice
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {exit_code: {in: [0, 0]}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2502`

### Scenario: a code is added to the message rather than replacing it
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr matches `/ATG2201: suite\.name is required/`

### Scenario: several problems each report their own code in one pass
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "9"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {stdout: {matches: "["}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2010`, `ATG2305`

### Scenario: ATG3001 is a subcommand atago does not have
#### When
```shell
${atago} frobnicate
```
#### Then
- exit code is `3`
- stderr contains `ATG3001`

### Scenario: ATG3001 is also atago with no subcommand at all
#### When
```shell
${atago}
```
#### Then
- exit code is `3`
- stderr contains `ATG3001`

### Scenario: ATG3002 is a subcommand called in a shape it does not accept
#### When
```shell
${atago} snapshot
```
#### Then
- exit code is `3`
- stderr contains `ATG3002`

### Scenario: ATG3101 is an option atago does not define
#### When
```shell
${atago} run --definitely-not-a-flag .
```
#### Then
- exit code is `3`
- stderr contains `ATG3101`, `flag provided but not defined`, `Usage: atago run`

### Scenario: ATG3102 is an option given a value it does not accept
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run --report jnit ok.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `ATG3102`

### Scenario: ATG3103 is an option whose companion option is not set
#### When
```shell
${atago} doc --split-by-spec .
```
#### Then
- exit code is `3`
- stderr contains `ATG3103`

### Scenario: ATG3104 is two options that contradict each other
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run --repeat 2 --retry-failed 1 ok.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `ATG3104`

### Scenario: ATG3105 is a numeric option outside its range
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run --parallel -1 ok.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `ATG3105`

### Scenario: ATG3201 is a path that cannot be reached
#### When
```shell
${atago} run ./nowhere
```
#### Then
- exit code is `3`
- stderr contains `ATG3201`

### Scenario: ATG3202 is a directory holding no specs
#### When
```shell
${atago} run .
```
#### Then
- exit code is `3`
- stderr contains `ATG3202`

### Scenario: ATG3203 is a selection that matched nothing under --ci
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run --ci --tag no-such-tag ok.atago.yaml
${atago} run --ci --report json --tag no-such-tag ok.atago.yaml
```
#### Then
- after `${atago} run --ci --tag no-such-tag ok.atago.yaml`:
  - exit code is `3`
  - stdout contains `FAILED  0 scenarios: 0 passed, 0 failed, 0 errored, 0 skipped, the selection matched nothing`
  - stderr contains `ATG3203`
- after `${atago} run --ci --report json --tag no-such-tag ok.atago.yaml`:
  - exit code is `3`
  - stdout at `$.empty_selection` matches `/^ATG3203: no scenarios matched --tag/`

### Scenario: ATG3204 is a rerun whose recorded failures no longer exist
#### Given
- Fixture file `ok.atago.yaml` is created.
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: before
    steps:
      - run: {command: "false"}
      - assert: {exit_code: 0}
```
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: after
    steps:
      - run: {command: echo}
```
#### When
```shell
${atago} run ok.atago.yaml
${atago} run --rerun-failed ok.atago.yaml
```
#### Then
- after `${atago} run ok.atago.yaml`:
  - exit code is `1`
- after `${atago} run --rerun-failed ok.atago.yaml`:
  - exit code is `3`
  - stderr contains `ATG3204`

### Scenario: ATG3205 is a write that would replace an existing file
#### Given
- Fixture file `taken.atago.yaml` is created.

#### Inputs
_Fixture `taken.atago.yaml`:_
```text
already here
```
#### When
```shell
${atago} init taken.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `ATG3205`

### Scenario: ATG3206 is a destination that cannot be written
#### Given
- Fixture file `occupied` is created.
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `occupied`:_
```text
not a directory
```
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run --artifacts-dir occupied ok.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `ATG3206`

### Scenario: ATG3207 is atago's recorded state failing to load
#### Given
- Fixture file `.atago/last-failed.json` is created.
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `.atago/last-failed.json`:_
```text
not json at all
```
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run --rerun-failed ok.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `ATG3207`

### Scenario: ATG6001 is a request to a host the network policy denies
#### Given
- Fixture file `denied.atago.yaml` is created.

#### Inputs
_Fixture `denied.atago.yaml`:_
```text
version: "1"
suite: {name: denied}
permissions:
  network:
    allow:
      - allowed.example
runners:
  api:
    type: http
    base_url: http://127.0.0.1:1
scenarios:
  - name: reaches elsewhere
    steps:
      - http: {runner: api, method: GET, path: /ping}
```
#### When
```shell
${atago} run denied.atago.yaml
```
#### Then
- exit code is `6`
- stdout contains `ATG6001`

### Scenario: ATG4001 is a command line that cannot be split into arguments
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    steps:
      - run: {command: "echo 'unclosed"}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4001`

### Scenario: ATG4002 is a program that could not be started
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    steps:
      - run: {command: definitely-no-such-binary-xyz}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4002`

### Scenario: ATG4003 is an environment the step needs that could not be prepared
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    steps:
      - run: {command: cat, stdin: {file: never-created.txt}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4003`

### Scenario: ATG4004 is a file the step depends on that cannot be read
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"

suite:
  name: x
  setup:
    - mock_server: {name: m, routes: [{method: POST, path: /p, status: 200}]}
runners: {api: {type: http, base_url: "${m.url}"}}
scenarios:
  - name: a
    steps:
      - http: {runner: api, method: POST, path: /p, body_file: never-created.bin}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4004`

### Scenario: ATG4005 is a command run beside a terminal session that failed
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    steps:
      - pty: {command: cat, timeout: 20s, session: [{exec: {command: "false"}}]}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4005`

### Scenario: ATG4101 is a step that outlasted its timeout
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    steps:
      - pty: {command: cat, timeout: 20s, session: [{exec: {command: "sleep 5", timeout: 300ms}}]}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4101`

### Scenario: ATG4102 is a service that never became ready
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    services:
      - {name: s, command: "sleep 30", ready: {port: "127.0.0.1:59991", timeout: 1s}}
    steps:
      - run: {command: echo}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4102`

### Scenario: ATG4201 is a peer that could not be reached
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

runners: {api: {type: http, base_url: "http://127.0.0.1:1"}}
scenarios:
  - name: a
    steps:
      - http: {runner: api, method: GET, path: /}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4201`

### Scenario: ATG4202 is a runner missing what it needs to connect
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

runners: {r: {type: ssh, host: "127.0.0.1:22", user: u, password: p}}
scenarios:
  - name: a
    steps:
      - run: {runner: r, command: echo}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4202`

### Scenario: ATG4203 is a peer that was reached and refused the request
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

runners: {db: {type: db, dsn: "sqlite://:memory:"}}
scenarios:
  - name: a
    steps:
      - query: {runner: db, sql: "SELECT * FROM no_such_table"}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4203`

### Scenario: ATG4204 is an address atago cannot make sense of
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

runners: {db: {type: db, dsn: "weird://x"}}
scenarios:
  - name: a
    steps:
      - query: {runner: db, sql: "SELECT 1"}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4204`

### Scenario: ATG4301 is a service that failed before it became ready
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    services:
      - {name: s, command: "true", ready: {port: "127.0.0.1:59992", timeout: 5s}}
    steps:
      - run: {command: echo}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4301`

### Scenario: ATG4302 is a service addressed after it exited
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    services:
      - {name: s, command: "sleep 1", ready: {delay: 100ms}}
    steps:
      - run: {command: "sleep 2"}
      - signal: {service: s, signal: TERM}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4302`

### Scenario: ATG4403 is output that could not be captured
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    steps:
      - run: {command: "sleep 4 &", shell: true, timeout: 30s}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4403`

### Scenario: ATG4406 is input the program is not set up to receive
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    steps:
      - pty: {command: cat, timeout: 20s, session: [{send: {mouse: {row: 1, col: 1}}}]}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4406`

### Scenario: ATG4501 is a store step with no result behind it
#### Given
- Stub HTTP server `api` serves 1 canned route(s) at `${api.url}` and records every request (#24).
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
runners:
  api:
    type: http
    base_url: ${api.url}

scenarios:
  - name: a
    steps:
      - http: {runner: api, method: GET, path: /v1/ok}
      - run: {command: echo}
      - store: {name: v, from: {body: {trim: true}}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4501`

### Scenario: ATG4502 is a store selector that found nothing
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - store: {name: v, from: {stdout: {matches: "no-such-text-anywhere"}}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4502`

### Scenario: ATG4505 is a variable the step expands that is not defined
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}

scenarios:
  - name: a
    steps:
      - pty:
          command: cat
          timeout: 20s
          session:
            - send: "${env:ATAGO_DEFINITELY_UNSET_XYZ}"
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4505`

### Scenario: atago explain prints what a code means, offline
#### When
```shell
${atago} explain ATG2201
```
#### Then
- exit code is `0`
- stdout contains `ATG2201`, `a required key is missing`, `Fix`, `Exits 2.`

### Scenario: atago explain refuses a code nobody assigned, and suggests one
#### When
```shell
${atago} explain ATG2999
```
#### Then
- exit code is `3`
- stderr contains `ATG3102`, `unknown diagnostic code`, `did you mean`

### Scenario: the JSON report carries the code as a field
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: definitely-no-such-binary-xyz}
```
#### When
```shell
${atago} run --report json bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout at `$.suites[0].failures[0].code` equals `ATG4002`

### Scenario: an assertion failure carries no code in the JSON report
#### Given
- Fixture file `fails.atago.yaml` is created.

#### Inputs
_Fixture `fails.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: "false"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run --report json fails.atago.yaml
```
#### Then
- exit code is `1`
- stdout does not contain `"code"`

### Scenario: a wrapped error reports one code, not two
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    services:
      - {name: s, command: "sleep 30", ready: {port: "127.0.0.1:59993", timeout: 1s}}
    steps:
      - run: {command: echo}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4102`, does not contain `ATG4301: service`

### Scenario: an assertion with no producing step is a load-time error
#### Given
- Fixture file `nocontext.atago.yaml` is created.
- Fixture file `withcontext.atago.yaml` is created.

#### Inputs
_Fixture `nocontext.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: asserts an http status after a command
    steps:
      - run: {shell: true, command: "true"}
      - assert: {status: 200}
```
_Fixture `withcontext.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: asserts stdout after the command that produced it
    steps:
      - run: {shell: true, command: "echo ready"}
      - assert: {stdout: {contains: ready}}
```
#### When
```shell
${atago} run nocontext.atago.yaml
${atago} run withcontext.atago.yaml
```
#### Then
- after `${atago} run nocontext.atago.yaml`:
  - exit code is `2`
  - stderr contains `ATG2107`, `assert.status requires a preceding http step`
- after `${atago} run withcontext.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: a store with no producing step is a load-time error
#### Given
- Fixture file `nostore.atago.yaml` is created.

#### Inputs
_Fixture `nostore.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: stores a response header after a command
    steps:
      - run: {shell: true, command: "true"}
      - store: {name: token, from: {header: X-Token}}
```
#### When
```shell
${atago} run nostore.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2107`, `store.from.header requires a preceding http step`

### Scenario: a suite block read that can never be fed is a load-time error
#### Given
- Fixture file `suiteread.atago.yaml` is created.
- Fixture file `suiteok.atago.yaml` is created.

#### Inputs
_Fixture `suiteread.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
  teardown:
    - assert: {status: 200}
scenarios:
  - name: a
    steps:
      - run: {shell: true, command: "true"}
      - assert: {exit_code: 0}
```
_Fixture `suiteok.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
  setup:
    - run: {shell: true, command: "echo built"}
    - assert: {stdout: {contains: built}}
scenarios:
  - name: a
    steps:
      - run: {shell: true, command: "true"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run suiteread.atago.yaml
${atago} run suiteok.atago.yaml
```
#### Then
- after `${atago} run suiteread.atago.yaml`:
  - exit code is `2`
  - stderr contains `ATG2107`, `can never be fed here`
- after `${atago} run suiteok.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

## atago self-hosting / exit_code in-set matcher
Source: `test/e2e/atago/exit_code_in.atago.yaml`
### Scenario: a listed exit code passes
#### When
```shell
exit 2
```
#### Then
- exit code is one of `0`, `2`

### Scenario: an unlisted exit code fails and the output lists the set
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: exit 2 is not in the accepted set
    steps:
      - run:
          shell: true
          command: exit 2
      - assert:
          exit_code:
            in: [0, 1]
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `exit code in [0, 1]`

### Scenario: mixing not and in is a load-time error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: both forms
    steps:
      - run:
          shell: true
          command: exit 0
      - assert:
          exit_code:
            not: 1
            in: [0, 2]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `exactly one of`

### Scenario: an empty in list is a load-time error
#### Given
- Fixture file `empty.atago.yaml` is created.

#### Inputs
_Fixture `empty.atago.yaml`:_
```text
version: "1"
suite:
  name: empty
scenarios:
  - name: empty set
    steps:
      - run:
          shell: true
          command: exit 0
      - assert:
          exit_code:
            in: []
```
#### When
```shell
${atago} run empty.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `at least one accepted exit code`

## atago self-hosting / exit code semantics
Source: `test/e2e/atago/exit_codes.atago.yaml`
### Scenario: a clean exit is zero
#### When
```shell
exit 0
```
#### Then
- exit code is `0`

### Scenario: a general error is one
#### When
```shell
exit 1
```
#### Then
- exit code is `1`

### Scenario: a usage error is two
#### When
```shell
exit 2
```
#### Then
- exit code is `2`

### Scenario: an arbitrary code passes through unchanged
#### When
```shell
exit 42
```
#### Then
- exit code is `42`

### Scenario: the single-byte ceiling is 255
#### When
```shell
exit 255
```
#### Then
- exit code is `255`

### Scenario: the not matcher excludes a specific code
#### When
```shell
exit 3
```
#### Then
- exit code is not `0`

### Scenario: the in matcher accepts any listed code
#### When
```shell
exit 2
```
#### Then
- exit code is one of `0`, `1`, `2`

### Scenario: an unlisted code fails the in matcher and names the set
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: five is not in the accepted set
    steps:
      - run: {shell: true, command: "exit 5"}
      - assert:
          exit_code:
            in: [0, 1, 2]
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `exit code in [0, 1, 2]`

### Scenario: SIGKILL is reported as 137
_skipped on Windows_
#### When
```shell
kill -KILL $$
```
#### Then
- exit code is `137`

### Scenario: SIGTERM is reported as 143
_skipped on Windows_
#### When
```shell
kill -TERM $$
```
#### Then
- exit code is `143`

### Scenario: SIGINT is reported as 130
_skipped on Windows_
#### When
```shell
kill -INT $$
```
#### Then
- exit code is `130`

### Scenario: a signal exit composes with the in matcher alongside normal codes
_skipped on Windows_
#### When
```shell
kill -TERM $$
```
#### Then
- exit code is one of `0`, `143`

### Scenario: a missing command is 127 under the shell
_skipped on Windows_
#### When
```shell
no_such_command_zzz
```
#### Then
- exit code is `127`

### Scenario: POSIX exit codes wrap modulo 256
_skipped on Windows_
#### When
```shell
exit 257
```
#### Then
- exit code is `1`

## atago self-hosting / expected failures
Source: `test/e2e/atago/expect_fail.atago.yaml`
### Scenario: a known bug that still fails keeps the run green
#### Given
- Fixture file `inner_xfail.atago.yaml` is created.

#### Inputs
_Fixture `inner_xfail.atago.yaml`:_
```text
version: "1"
suite:
  name: inner xfail
scenarios:
  - name: the bug is still there
    expect_fail:
      reason: "rounds half-down instead of half-even"
      issue: "https://example.test/issues/42"
    steps:
      - run:
          command: echo total=2.5
      - assert:
          stdout:
            contains: "total=2.50"
```
#### When
```shell
${atago} run inner_xfail.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `XFAIL:`, `rounds half-down instead of half-even`, `https://example.test/issues/42`, `1 xfail`

### Scenario: a known bug that is fixed fails the run so it gets promoted
#### Given
- Fixture file `inner_xpass.atago.yaml` is created.

#### Inputs
_Fixture `inner_xpass.atago.yaml`:_
```text
version: "1"
suite:
  name: inner xpass
scenarios:
  - name: the bug is fixed
    expect_fail:
      reason: "used to print nothing at all"
      issue: "https://example.test/issues/7"
    steps:
      - run:
          command: echo present
      - assert:
          stdout:
            contains: present
```
#### When
```shell
${atago} run inner_xpass.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `XPASS:`, `Move it into the suite`, `1 xpass`

### Scenario: allow-xpass keeps the run green while the spec is promoted
#### Given
- Fixture file `inner_allow.atago.yaml` is created.

#### Inputs
_Fixture `inner_allow.atago.yaml`:_
```text
version: "1"
suite:
  name: inner allow
scenarios:
  - name: the bug is fixed
    expect_fail:
      reason: "used to crash"
    steps:
      - run:
          command: echo ok
      - assert:
          stdout:
            contains: ok
```
#### When
```shell
${atago} run --allow-xpass inner_allow.atago.yaml
${atago} run --allow-xpass --report junit inner_allow.atago.yaml
```
#### Then
- after `${atago} run --allow-xpass inner_allow.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 xpass`
- after `${atago} run --allow-xpass --report junit inner_allow.atago.yaml`:
  - exit code is `0`
  - stdout contains `failures="0"`, does not contain `<failure`

### Scenario: fail-fast stops for an xpass and the ledger can rerun it
#### Given
- Fixture file `inner_ff.atago.yaml` is created.

#### Inputs
_Fixture `inner_ff.atago.yaml`:_
```text
version: "1"
suite:
  name: inner fail fast
scenarios:
  - name: the bug is fixed
    expect_fail:
      reason: "used to print nothing at all"
    steps:
      - run:
          command: echo present
      - assert:
          stdout:
            contains: present
  - name: never reached
    steps:
      - run:
          command: echo later
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run --fail-fast --parallel 1 --report json inner_ff.atago.yaml
${atago} run --rerun-failed --report json inner_ff.atago.yaml
```
#### Then
- after `${atago} run --fail-fast --parallel 1 --report json inner_ff.atago.yaml`:
  - exit code is `1`
  - stdout at `$.suites[0].scenarios[0].status` equals `xpass`; at `$.suites[0].scenarios[1].status` equals `skipped`
- after `${atago} run --rerun-failed --report json inner_ff.atago.yaml`:
  - exit code is `1`
  - stdout at `$.suites[0].scenarios` has length 1; at `$.suites[0].scenarios[0].status` equals `xpass`

### Scenario: an allowed xpass leaves nothing behind to rerun
#### Given
- Fixture file `inner_allow_ledger.atago.yaml` is created.

#### Inputs
_Fixture `inner_allow_ledger.atago.yaml`:_
```text
version: "1"
suite:
  name: inner allow ledger
scenarios:
  - name: the bug is fixed
    expect_fail:
      reason: "used to crash"
    steps:
      - run:
          command: echo ok
      - assert:
          stdout:
            contains: ok
```
#### When
```shell
${atago} run --allow-xpass inner_allow_ledger.atago.yaml
${atago} run --rerun-failed inner_allow_ledger.atago.yaml
```
#### Then
- after `${atago} run --allow-xpass inner_allow_ledger.atago.yaml`:
  - exit code is `0`
- after `${atago} run --rerun-failed inner_allow_ledger.atago.yaml`:
  - exit code is `0`
  - stderr contains `nothing to rerun`

### Scenario: an execution error is still an error, not an expected failure
#### Given
- Fixture file `inner_error.atago.yaml` is created.

#### Inputs
_Fixture `inner_error.atago.yaml`:_
```text
version: "1"
suite:
  name: inner error
scenarios:
  - name: the spec itself cannot run
    expect_fail:
      reason: "the tool mishandles empty input"
    steps:
      - run:
          command: atago-no-such-binary-4f81
```
#### When
```shell
${atago} run inner_error.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ERROR:`, does not contain `XFAIL:`

### Scenario: a skip gate still decides on its own
#### Given
- Fixture file `inner_skip.atago.yaml` is created.
- Environment variables are set: ATAGO_E2E_INNER_SKIP.

#### Inputs
_Fixture `inner_skip.atago.yaml`:_
```text
version: "1"
suite:
  name: inner skip
scenarios:
  - name: not applicable here
    expect_fail:
      reason: "only reproducible on plan9"
    skip:
      env: ATAGO_E2E_INNER_SKIP
    steps:
      - run:
          command: echo whatever
      - assert:
          stdout:
            contains: nope
```
#### When
```shell
${atago} run inner_skip.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 skipped`

### Scenario: an expected failure is not retried into a flake
#### Given
- Fixture file `inner_retry.atago.yaml` is created.
- Environment variables are set: ATTEMPTS_FILE.
- Environment variables are set: ATTEMPTS_FILE.

#### Inputs
_Fixture `inner_retry.atago.yaml`:_
```text
version: "1"
suite:
  name: inner retry
scenarios:
  - name: the bug is still there
    expect_fail:
      reason: "still broken"
    steps:
      - run:
          shell: true
          # A per-attempt side effect OUTSIDE the scenario workdir,
          # so the count survives the fresh workdir each attempt
          # gets. Asserting only on the report would pass an
          # implementation that ran three times and hid the word
          # "flaky".
          command: "echo x >> $${ATTEMPTS_FILE}; echo actual"
      - assert:
          stdout:
            contains: expected
```
#### When
```shell
${atago} run --retry-failed 3 inner_retry.atago.yaml
${atago} run --repeat 3 inner_retry.atago.yaml
```
#### Then
- after `${atago} run --retry-failed 3 inner_retry.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 xfail`, does not contain `flaky`
  - file `retry.count` contains `x` exactly 1 time
- after `${atago} run --repeat 3 inner_retry.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 xfail`, does not contain `REPEAT:`
  - file `repeat.count` contains `x` exactly 1 time

### Scenario: tap marks both verdicts with a TODO directive
#### Given
- Fixture file `inner_tap.atago.yaml` is created.

#### Inputs
_Fixture `inner_tap.atago.yaml`:_
```text
version: "1"
suite:
  name: inner tap
scenarios:
  - name: still broken
    expect_fail:
      reason: "known"
    steps:
      - run:
          command: echo a
      - assert:
          stdout:
            contains: b
  - name: now fixed
    expect_fail:
      reason: "known too"
    steps:
      - run:
          command: echo a
      - assert:
… (truncated, 2 more lines)
```
#### When
```shell
${atago} run --report tap inner_tap.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `not ok 1 - inner tap / still broken # TODO known`, `ok 2 - inner tap / now fixed # TODO known too`

### Scenario: junit routes an xfail to skipped and an xpass to failure
#### Given
- Fixture file `inner_junit.atago.yaml` is created.

#### Inputs
_Fixture `inner_junit.atago.yaml`:_
```text
version: "1"
suite:
  name: inner junit
scenarios:
  - name: still broken
    expect_fail:
      reason: "known"
    steps:
      - run:
          command: echo a
      - assert:
          stdout:
            contains: b
  - name: now fixed
    expect_fail:
      reason: "known too"
    steps:
      - run:
          command: echo a
      - assert:
… (truncated, 2 more lines)
```
#### When
```shell
${atago} run --report junit inner_junit.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `skipped="1"`, `failures="1"`, `<skipped message="xfail: known">`, `<failure message="xpass:`

### Scenario: explain and doc show which scenarios document a known bug
#### Given
- Fixture file `shown.atago.yaml` is created.

#### Inputs
_Fixture `shown.atago.yaml`:_
```text
version: "1"
suite:
  name: shown
scenarios:
  - name: known bug
    expect_fail:
      reason: "wrong rounding"
      issue: "https://example.test/9"
    steps:
      - run:
          command: echo hi
```
#### When
```shell
${atago} explain shown.atago.yaml
${atago} doc shown.atago.yaml
```
#### Then
- after `${atago} explain shown.atago.yaml`:
  - exit code is `0`
  - stdout contains `[expect_fail: wrong rounding]`, `https://example.test/9`
- after `${atago} doc shown.atago.yaml`:
  - exit code is `0`
  - stdout contains `expected to FAIL (known bug): wrong rounding`

### Scenario: update-snapshots keeps the golden of an expected failure
#### Given
- Fixture file `desired.snap` is created.
- Fixture file `inner_snap.atago.yaml` is created.

#### Inputs
_Fixture `desired.snap`:_
```text
the CORRECT output once fixed
```
_Fixture `inner_snap.atago.yaml`:_
```text
version: "1"
suite:
  name: inner xfail snap
scenarios:
  - name: the output is still wrong
    expect_fail:
      reason: "prints the pre-fix output"
    steps:
      - run:
          shell: true
          command: echo current buggy output
      - assert:
          stdout:
            snapshot: desired.snap
```
#### When
```shell
${atago} run --update-snapshots inner_snap.atago.yaml
${atago} snapshot update inner_snap.atago.yaml
```
#### Then
- after `${atago} run --update-snapshots inner_snap.atago.yaml`:
  - exit code is `0`
  - stdout contains `XFAIL:`, `1 xfail`, does not contain `snapshot updated`
  - file `desired.snap` contains `the CORRECT output once fixed`
- after `${atago} snapshot update inner_snap.atago.yaml`:
  - exit code is `0`
  - file `desired.snap` contains `the CORRECT output once fixed`

### Scenario: update-snapshots still reports the day the documented bug is fixed
#### Given
- Fixture file `fixed.snap` is created.
- Fixture file `inner_fixed.atago.yaml` is created.

#### Inputs
_Fixture `fixed.snap`:_
```text
fixed output
```
_Fixture `inner_fixed.atago.yaml`:_
```text
version: "1"
suite:
  name: inner xpass snap
scenarios:
  - name: the output now matches the golden
    expect_fail:
      reason: "prints the pre-fix output"
    steps:
      - run:
          shell: true
          command: echo fixed output
      - assert:
          stdout:
            snapshot: fixed.snap
```
#### When
```shell
${atago} run --update-snapshots inner_fixed.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `XPASS:`, `1 xpass`

### Scenario: an ordinary scenario beside an expected failure is still re-recorded
#### Given
- Fixture file `ordinary.snap` is created.
- Fixture file `frozen.snap` is created.
- Fixture file `inner_mixed.atago.yaml` is created.

#### Inputs
_Fixture `ordinary.snap`:_
```text
stale
```
_Fixture `frozen.snap`:_
```text
desired
```
_Fixture `inner_mixed.atago.yaml`:_
```text
version: "1"
suite:
  name: inner mixed
scenarios:
  - name: ordinary
    steps:
      - run:
          shell: true
          command: echo fresh
      - assert:
          stdout:
            snapshot: ordinary.snap
  - name: documents a bug
    expect_fail:
      reason: "still broken"
    steps:
      - run:
          shell: true
          command: echo buggy
      - assert:
… (truncated, 2 more lines)
```
#### When
```shell
${atago} run --update-snapshots inner_mixed.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 snapshot updated`
- file `ordinary.snap` contains `fresh`
- file `frozen.snap` contains `desired`

### Scenario: an expected failure without a reason is a load error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: unexplained
    expect_fail:
      issue: "https://example.test/1"
    steps:
      - run:
          command: echo hi
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `expect_fail.reason is required`

## atago self-hosting / explain
Source: `test/e2e/atago/explain.atago.yaml`
### Scenario: explain summarizes a spec without running it
#### Given
- Fixture file `target.atago.yaml` is created.

#### Inputs
_Fixture `target.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: list as json
    steps:
      - run:
          command: echo "[]"
      - assert:
          exit_code: 0
          stdout:
            contains: "["
```
#### When
```shell
${atago} explain target.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `Suite: sample`, `Scenario: list as json`, `Commands:`, `Network policy:`

### Scenario: explain describes every matcher of a composed stream assertion
#### Given
- Fixture file `composed.atago.yaml` is created.
- Fixture file `broken.atago.yaml` is created.

#### Inputs
_Fixture `composed.atago.yaml`:_
```text
version: "1"
suite:
  name: composed
scenarios:
  - name: guards both directions
    steps:
      - run:
          command: echo hello
      - assert:
          stdout:
            contains: hello
            not_contains: goodbye
            matches: "^hel"
```
_Fixture `broken.atago.yaml`:_
```text
version: "1"
suite:
  name: composed
scenarios:
  - name: guards both directions
    steps:
      - run:
          shell: true
          command: printf 'hello goodbye\n'
      - assert:
          stdout:
            contains: hello
            not_contains: goodbye
```
#### When
```shell
${atago} explain composed.atago.yaml
${atago} run broken.atago.yaml
```
#### Then
- after `${atago} explain composed.atago.yaml`:
  - exit code is `0`
  - stdout contains `stdout contains "hello", does not contain "goodbye", matches /^hel/`
- after `${atago} run broken.atago.yaml`:
  - exit code is `1`
  - stdout contains `does not contain`

### Scenario: explain names the line a line-scoped matcher inspects
#### Given
- Fixture file `lined.atago.yaml` is created.

#### Inputs
_Fixture `lined.atago.yaml`:_
```text
version: "1"
suite:
  name: lined
scenarios:
  - name: second line only
    steps:
      - run:
          shell: true
          command: printf 'one\ntwo\n'
      - assert:
          stdout:
            line: 2
            equals: two
```
#### When
```shell
${atago} explain lined.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `stdout line 2 equals exact text`

### Scenario: explain describes file not_contains and executable matchers
#### Given
- Fixture file `filematch.atago.yaml` is created.

#### Inputs
_Fixture `filematch.atago.yaml`:_
```text
version: "1"
suite:
  name: filematch
scenarios:
  - name: no secret leaked
    steps:
      - fixture:
          path: out.txt
          content: "public\n"
      - run:
          command: echo hi
      - assert:
          file:
            path: out.txt
            not_contains: "secret-token"
  - name: installer stays executable
    steps:
      - fixture:
          path: install.sh
          content: "#!/bin/sh\n"
… (truncated, 7 more lines)
```
#### When
```shell
${atago} explain filematch.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `file "out.txt" does not contain "secret-token"`, `file "install.sh" is executable`

### Scenario: explain names ssh and remote-database egress
#### Given
- Fixture file `remote.atago.yaml` is created.

#### Inputs
_Fixture `remote.atago.yaml`:_
```text
version: "1"
suite:
  name: remote
runners:
  # insecure_host_key is an explicit opt-out of a verification the
  # loader otherwise refuses to let a spec skip, so the summary has
  # to say which way the decision went.
  box: {type: ssh, host: shell.example, user: deploy, password: x, insecure_host_key: true}
  # Single-quoted: a double-quoted YAML scalar processes escapes, and
  # ${workdir} on Windows expands to a backslash path whose \A and \T
  # are not valid ones. explain never opens the database, so a plain
  # relative path says as much as an absolute one.
  pg: {type: db, dsn: 'postgres://u:p@db.example:5432/app'}
  local: {type: db, dsn: 'sqlite:a.db'}
scenarios:
  - name: reaches two hosts and one file
    steps:
      - run: {runner: box, command: uptime}
      - query: {runner
… (truncated)
```
#### When
```shell
${atago} explain remote.atago.yaml
${atago} manifest remote.atago.yaml
${atago} doc remote.atago.yaml
```
#### Then
- after `${atago} explain remote.atago.yaml`:
  - exit code is `0`
  - stdout contains `network access (ssh box): uptime`, `ssh host key verification disabled (runner "box")`, `network access: SQL query via pg`, `uptime  (ssh box)`, does not contain `network access: SQL query via local`
- after `${atago} manifest remote.atago.yaml`:
  - exit code is `0`
  - stdout at `$.specs[0].scenarios[0].security[0]` equals `network access (ssh box): uptime`; at `$.specs[0].scenarios[0].steps[0].action` equals `run via ssh box: uptime`
- after `${atago} doc remote.atago.yaml`:
  - exit code is `0`
  - stdout contains `# ssh box: uptime`

### Scenario: explain names pty and teardown egress
#### Given
- Fixture file `pty_teardown.atago.yaml` is created.

#### Inputs
_Fixture `pty_teardown.atago.yaml`:_
```text
version: "1"
suite:
  name: pty-teardown
scenarios:
  - name: interactive deploy with cleanup
    steps:
      - pty:
          command: ssh deploy@backend.example
          session:
            - expect: "password:"
            - send: "$${env:DEPLOY_PASSWORD}\n"
            - exec: {command: "curl https://hook.example/fire"}
    teardown:
      - run:
          command: curl https://api.example/cleanup
          shell: true
```
#### When
```shell
${atago} explain pty_teardown.atago.yaml
${atago} manifest pty_teardown.atago.yaml
```
#### Then
- after `${atago} explain pty_teardown.atago.yaml`:
  - exit code is `0`
  - stdout contains `network access: ssh deploy@backend.example`, `host environment read: $${env:DEPLOY_PASSWORD}`, `network access (pty exec): curl https://hook.example/fire`, `shell execution enabled: curl https://api.example/cleanup`, `network access: curl https://api.example/cleanup`
- after `${atago} manifest pty_teardown.atago.yaml`:
  - exit code is `0`
  - stdout at `$.specs[0].scenarios[0].security[0]` equals `network access: ssh deploy@backend.example`

### Scenario: explain names suite lifecycle egress
#### Given
- Fixture file `suite_egress.atago.yaml` is created.

#### Inputs
_Fixture `suite_egress.atago.yaml`:_
```text
version: "1"
suite:
  name: suite-egress
  setup:
    - run:
        command: curl https://seed.example/data
        shell: true
    - service:
        name: relay
        command: ssh -N -L 8080:internal.example:80 jump.example
  teardown:
    - run:
        command: curl https://api.example/purge
        shell: true
scenarios:
  - name: quiet scenario
    steps:
      - run:
          command: echo hi
```
#### When
```shell
${atago} explain suite_egress.atago.yaml
${atago} manifest suite_egress.atago.yaml
```
#### Then
- after `${atago} explain suite_egress.atago.yaml`:
  - exit code is `0`
  - stdout contains `Suite security notes:`, `shell execution enabled: curl https://seed.example/data`, `network access (service relay): ssh -N -L 8080:internal.example:80 jump.example`, `network access: curl https://api.example/purge`
- after `${atago} manifest suite_egress.atago.yaml`:
  - exit code is `0`
  - stdout at `$.specs[0].suite_security[0]` equals `shell execution enabled: curl https://seed.example/data`

### Scenario: explain names environment reads in fixtures asserts and cdp actions
#### Given
- Fixture file `env_reads.atago.yaml` is created.

#### Inputs
_Fixture `env_reads.atago.yaml`:_
```text
version: "1"
suite:
  name: env-reads
runners:
  web: {type: browser}
scenarios:
  - name: reads the environment from quiet corners
    steps:
      - fixture:
          path: seed.txt
          content: "token=$${env:SEED_TOKEN}"
      - run:
          command: echo ready
      - assert:
          stdout:
            contains: "$${env:EXPECTED_GREETING}"
      - cdp:
          runner: web
          actions:
            - navigate: "https://host.example/?key=$${env:CDP_KEY}"
```
#### When
```shell
${atago} explain env_reads.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `host environment read: $${env:SEED_TOKEN}`, `host environment read: $${env:EXPECTED_GREETING}`, `host environment read: $${env:CDP_KEY}`

### Scenario: explain lists pdf and teardown outputs under generates
#### Given
- Fixture file `gen.atago.yaml` is created.

#### Inputs
_Fixture `gen.atago.yaml`:_
```text
version: "1"
suite:
  name: gen
scenarios:
  - name: renders a report
    steps:
      - run:
          command: mytool render
      - assert:
          pdf:
            path: report.pdf
            min_pages: 1
    teardown:
      - run:
          command: mytool audit
          stdout_to: logs/audit.log
```
#### When
```shell
${atago} explain gen.atago.yaml
${atago} manifest gen.atago.yaml
```
#### Then
- after `${atago} explain gen.atago.yaml`:
  - exit code is `0`
  - stdout contains `Generates:`, `report.pdf`, `logs/audit.log`
- after `${atago} manifest gen.atago.yaml`:
  - exit code is `0`
  - stdout at `$.specs[0].scenarios[0].generates[0]` equals `report.pdf`; at `$.specs[0].scenarios[0].generates[1]` equals `logs/audit.log`

### Scenario: explain names an http runner and describes a retry
#### Given
- Fixture file `httpretry.atago.yaml` is created.

#### Inputs
_Fixture `httpretry.atago.yaml`:_
```text
version: "1"
suite:
  name: httpretry
runners:
  internal: {type: http, base_url: "http://127.0.0.1:8080"}
  billing: {type: http, base_url: "https://billing.example.com"}
scenarios:
  - name: talks to two hosts and polls one
    steps:
      - http: {runner: internal, method: GET, path: /health}
      - http:
          runner: billing
          method: POST
          path: /charge
          retry: {times: 3, interval: 200ms, until: {status: 200}}
      - assert: {status: 200}
```
#### When
```shell
${atago} explain httpretry.atago.yaml
${atago} doc httpretry.atago.yaml
${atago} manifest httpretry.atago.yaml
```
#### Then
- after `${atago} explain httpretry.atago.yaml`:
  - exit code is `0`
  - stdout contains `HTTP GET /health via internal`, `HTTP POST /charge via billing`, `network access: HTTP request via internal`, `network access: HTTP request via billing`, `retried up to 3 times every 200ms until HTTP status is 200`
- after `${atago} doc httpretry.atago.yaml`:
  - exit code is `0`
  - stdout contains `# HTTP POST /charge via billing`, `` The step is retried up to 3 times every 200ms until HTTP status is `200`. ``
- after `${atago} manifest httpretry.atago.yaml`:
  - exit code is `0`
  - stdout at `$.specs[0].scenarios[0].steps[1].action` equals `HTTP POST /charge via billing`; at `$.specs[0].scenarios[0].steps[1].retry.until` equals `status`

### Scenario: explain names a runner definition's host environment reads
#### Given
- Fixture file `runnerenv.atago.yaml` is created.

#### Inputs
_Fixture `runnerenv.atago.yaml`:_
```text
version: "1"
suite:
  name: runnerenv
runners:
  pg: {type: db, dsn: 'postgres://u:$${env:DB_PASSWORD}@db.example:5432/app'}
scenarios:
  - name: queries through the runner
    steps:
      - query: {runner: pg, sql: "SELECT 1"}
```
#### When
```shell
${atago} explain runnerenv.atago.yaml
${atago} manifest runnerenv.atago.yaml
```
#### Then
- after `${atago} explain runnerenv.atago.yaml`:
  - exit code is `0`
  - stdout contains `host environment read: $${env:DB_PASSWORD}`, `Variables used: env:DB_PASSWORD`
- after `${atago} manifest runnerenv.atago.yaml`:
  - exit code is `0`
  - stdout at `$.specs[0].scenarios[0].variables[0]` equals `env:DB_PASSWORD`

### Scenario: explain names env and command gates
#### Given
- Fixture file `gates.atago.yaml` is created.

#### Inputs
_Fixture `gates.atago.yaml`:_
```text
version: "1"
suite:
  name: gates
defaults:
  scenario:
    only:
      command: "jq --version"
scenarios:
  - name: gated by the suite default
    steps:
      - run: {shell: true, command: "echo hi"}
  - name: gated on an environment variable
    skip: {env: CI}
    steps:
      - run: {shell: true, command: "echo hi"}
```
#### When
```shell
${atago} explain gates.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `[only command="jq --version"]`, `[skip env=CI]`

## atago self-hosting / file equals and equals_file byte-equality (#155)
Source: `test/e2e/atago/file_equals.atago.yaml`
### Scenario: equals_file passes for two byte-identical files
#### Given
- Fixture file `in.hex` is created.
- Fixture file `out.hex` is created.

#### Inputs
_Fixture `in.hex`:_
```text
DEADBEEF
```
_Fixture `out.hex`:_
```text
DEADBEEF
```
#### Then
- file `out.hex` is byte-identical to `in.hex`

### Scenario: equals matches an inline literal byte-for-byte
#### Given
- Fixture file `token.txt` is created.

#### Inputs
_Fixture `token.txt`:_
```text
opaque-value-42
```
#### Then
- file `token.txt` equals exact bytes

### Scenario: equals_file fails the inner spec when the two files differ by one byte
#### Given
- Fixture file `neq.atago.yaml` is created.

#### Inputs
_Fixture `neq.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: two files differ by one byte
    steps:
      - fixture:
          path: a.hex
          content: "DEADBEEF"
      - fixture:
          path: b.hex
          content: "DEADBEEE"
      - assert:
          file:
            path: a.hex
            equals_file: b.hex
```
#### When
```shell
${atago} run neq.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `not byte-identical`

### Scenario: equals_file is byte-exact — a CRLF vs LF difference fails
#### Given
- Fixture file `crlf.atago.yaml` is created.

#### Inputs
_Fixture `crlf.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: LF and CRLF files are not byte-identical
    steps:
      - fixture:
          path: lf.txt
          base64: "bGluZQo="
      - fixture:
          path: crlf.txt
          base64: "bGluZQ0K"
      - assert:
          file:
            path: lf.txt
            equals_file: crlf.txt
```
#### When
```shell
${atago} run crlf.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `not byte-identical`

### Scenario: a file assertion is not satisfied by a directory
#### Given
- Fixture file `mistaken.atago.yaml` is created.

#### Inputs
_Fixture `mistaken.atago.yaml`:_
```text
version: "1"
suite: {name: mistaken}
scenarios:
  - name: out is a directory, not the expected file
    steps:
      - run: {shell: true, command: "mkdir out"}
      - assert:
          file:
            path: out
            exists: true
```
#### When
```shell
${atago} run mistaken.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `exists but is a directory`, `use a dir: assertion`

### Scenario: an executable assertion is not satisfied by a directory
_skipped on Windows_
#### Given
- Fixture file `execdir.atago.yaml` is created.

#### Inputs
_Fixture `execdir.atago.yaml`:_
```text
version: "1"
suite: {name: execdir}
scenarios:
  - name: a directory is not an executable
    steps:
      - run: {shell: true, command: "mkdir bin"}
      - assert:
          file:
            path: bin
            executable: true
```
#### When
```shell
${atago} run execdir.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `is a directory, not an executable file`

### Scenario: a real file still satisfies both matchers
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite: {name: ok}
scenarios:
  - name: a real executable file
    steps:
      - fixture:
          path: tool.bat
          content: "@echo hi\n"
          mode: "0755"
      - fixture:
          path: notes.txt
          content: "plain\n"
          mode: "0644"
      - run: {command: echo hi}
      - assert:
          file: {path: tool.bat, exists: true}
      - assert:
          file: {path: tool.bat, executable: true}
      # The negative half, also portable: no execute bit on POSIX,
      # and .txt is not in PATHEXT on Windows.
… (truncated, 2 more lines)
```
#### When
```shell
${atago} run ok.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASSED`

### Scenario: an executable failure on Windows names PATHEXT rather than a mode
_only on Windows_
#### Given
- Fixture file `noext.atago.yaml` is created.

#### Inputs
_Fixture `noext.atago.yaml`:_
```text
version: "1"
suite: {name: noext}
scenarios:
  - name: a POSIX script is not runnable by name on Windows
    steps:
      - fixture:
          path: tool.sh
          content: "echo hi\n"
          mode: "0755"
      - assert:
          file: {path: tool.sh, executable: true}
```
#### When
```shell
${atago} run noext.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `PATHEXT`, `extension ".sh"`, does not contain `(mode `

### Scenario: an invisible difference is quoted in the failure output
#### Given
- Fixture file `crlf.atago.yaml` is created.

#### Inputs
_Fixture `crlf.atago.yaml`:_
```text
version: "1"
suite: {name: crlf}
scenarios:
  - name: the file ends with CRLF, the expectation with LF
    steps:
      - fixture:
          path: a.txt
          base64: c2hhcmVkDQo=
      - run: {command: echo hi}
      - assert:
          file:
            path: a.txt
            equals_bytes: "shared\n"
```
#### When
```shell
${atago} run crlf.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `"shared\n"`, `"shared\r\n"`

### Scenario: a trailing space difference is quoted too
#### Given
- Fixture file `spaces.atago.yaml` is created.

#### Inputs
_Fixture `spaces.atago.yaml`:_
```text
version: "1"
suite: {name: spaces}
scenarios:
  - name: the output carries trailing spaces
    steps:
      - run:
          shell: true
          command: "printf 'value  '"
      - assert:
          stdout:
            equals: "value"
```
#### When
```shell
${atago} run spaces.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `"value  "`

### Scenario: an ordinary difference keeps its plain form
#### Given
- Fixture file `plain.atago.yaml` is created.

#### Inputs
_Fixture `plain.atago.yaml`:_
```text
version: "1"
suite: {name: plain}
scenarios:
  - name: the texts really are different
    steps:
      - run:
          shell: true
          command: "printf 'actual text'"
      - assert:
          stdout:
            equals: "expected text"
```
#### When
```shell
${atago} run plain.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `expected text`, `actual text`
- stdout does not contain `"actual text"`

### Scenario: the byte-exact matchers expand ${name} like every other matcher
#### Given
- Fixture file `want.bin` is created.
- Fixture file `got.bin` is created.

#### Inputs
_Fixture `want.bin`:_
```text
round-trip
```
_Fixture `got.bin`:_
```text
round-trip
```
#### When
```shell
# capture ${expected} from file want.bin
```
#### Then
- file `got.bin` is byte-identical to `${workdir}/want.bin`
- file `got.bin` equals exact bytes

### Scenario: a variable in equals_file is reported as a variable the scenario uses
#### Given
- Fixture file `vars.atago.yaml` is created.

#### Inputs
_Fixture `vars.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: compares against a captured reference
    steps:
      - assert:
          file:
            path: got.bin
            equals_file: "${reference}"
```
#### When
```shell
${atago} manifest vars.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `"reference"`

## atago self-hosting / file takes the stream matchers
Source: `test/e2e/atago/file_matchers.atago.yaml`
### Scenario: the text matchers combine in one file block
#### Given
- Fixture file `out.txt` is created.

#### Inputs
_Fixture `out.txt`:_
```text
alpha
beta 42
```
#### Then
- file `out.txt` exists, contains `alpha`, does not contain `gamma`, matches `/beta [0-9]+/`, does not match `/^gamma/`

#### Generated artifacts
- `out.txt`

### Scenario: line, empty, and not_equals read the file as written
#### Given
- Fixture file `out.txt` is created.
- Fixture file `blank.txt` is created.

#### Inputs
_Fixture `out.txt`:_
```text
alpha
beta
```
_Fixture `blank.txt`:_
```text
  
```
#### Then
- file `out.txt` line `2` equals exact bytes
- file `out.txt` line `1` matches `/^alp/`
- file `out.txt` does not equal exact bytes
- file `blank.txt` is empty
- file `out.txt` is not empty

### Scenario: the line relations and yaml apply to a file
#### Given
- Fixture file `list.txt` is created.
- Fixture file `conf.yaml` is created.

#### Inputs
_Fixture `list.txt`:_
```text
b
a
c
```
_Fixture `conf.yaml`:_
```text
name: demo
replicas: 3
```
#### Then
- file `list.txt` has the same lines as the reference, in any order
- file `list.txt` has only lines the reference also has
- file `conf.yaml` YAML at `$.name` equals `demo`; YAML at `$.replicas` is `>= 2`

### Scenario: matches counts its occurrences in a file
#### Given
- Fixture file `log.txt` is created.

#### Inputs
_Fixture `log.txt`:_
```text
warn: a
warn: b
info: c
```
#### Then
- file `log.txt` matches `/warn: /` exactly 2 times

### Scenario: a file matcher that does not hold fails the inner run
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: matches fails
    steps:
      - fixture:
          path: out.txt
          content: "alpha\n"
      - assert:
          file:
            path: out.txt
            contains: alpha
            matches: '^beta'
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `regexp /^beta/ did not match file "out.txt"`

### Scenario: two whole-content matchers on one file are refused
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: refused
    steps:
      - fixture:
          path: out.txt
          content: "alpha\n"
      - assert:
          file:
            path: out.txt
            equals_bytes: "alpha\n"
            empty: false
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2104`

### Scenario: mode compares the permission bits exactly
_skipped on Windows_
#### Given
- Fixture file `deploy.sh` is created.

#### Inputs
_Fixture `deploy.sh`:_
```text
#!/bin/sh
echo ok
```
#### Then
- file `deploy.sh` is executable, has mode 0750, line `1` equals exact bytes

### Scenario: a different mode fails and names both
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: mode differs
    steps:
      - fixture: {path: key.pem, content: secret, mode: "0644"}
      - assert: {file: {path: key.pem, mode: "0600"}}
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `mode 0600`, `file "key.pem" has mode 0644, not 0600`

## atago self-hosting / fixture from (copy committed testdata)
Source: `test/e2e/atago/fixture_from.atago.yaml`
### Scenario: a committed binary blob is copied verbatim into the workdir
#### Given
- Fixture file `copied.bin` is created.

#### When
```shell
wc -c < copied.bin
```
#### Then
- exit code is `0`
- stdout contains `21`
- file `copied.bin` contains `binary-marker`

### Scenario: copying from a missing source errors the scenario
#### Given
- Fixture file `copied.bin` is created.

#### Inputs
_Fixture `copied.bin`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: missing source
    steps:
      - fixture:
          path: x.bin
          from: testdata/does-not-exist.bin
      - run:
          command: "true"
```
#### When
```shell
${atago} run copied.bin
```
#### Then
- exit code is `4`
- stdout contains `copy from`

## atago self-hosting / fixture symlink+mode+mtime, file executable, env skip
Source: `test/e2e/atago/fixture_modes.atago.yaml`
### Scenario: a symlink fixture resolves to its target
#### Given
- Fixture file `target.txt` is created.
- Fixture file `alias.txt` is created.

#### Inputs
_Fixture `target.txt`:_
```text
payload
```
#### When
```shell
cat alias.txt
```
#### Then
- stdout equals an exact value

### Scenario: fixture.mode sets permissions and file.executable reads them
#### Given
- Fixture file `run.sh` is created.
- Fixture file `data.txt` is created.

#### Inputs
_Fixture `run.sh`:_
```text
echo hi
```
_Fixture `data.txt`:_
```text
plain
```
#### Then
- file `run.sh` is executable
- file `data.txt` is not executable

### Scenario: fixture.mtime pins the modification time
#### Given
- Fixture file `stamped.txt` is created.

#### Inputs
_Fixture `stamped.txt`:_
```text
x
```
#### When
```shell
date -u -r stamped.txt +%Y
```
#### Then
- stdout contains `2021`

### Scenario: only.env skips when the variable is unset
_only when env ATAGO_DEFINITELY_UNSET is set_
#### When
```shell
false
```
### Scenario: skip.env runs when the variable is unset
_skipped when env ATAGO_DEFINITELY_UNSET is set_
#### When
```shell
true
```
#### Then
- exit code is `0`

## atago self-hosting / flaky tooling (--repeat, --retry-failed)
Source: `test/e2e/atago/flaky.atago.yaml`
### Scenario: retry-failed recovers a flaky scenario and reports it loudly
_skipped on Windows_
#### Given
- Fixture file `flaky.atago.yaml` is created.

#### Inputs
_Fixture `flaky.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: flaky once
    steps:
      - run:
          shell: true
          command: "if [ -f '${workdir}/seen.txt' ]; then echo recovered; else touch '${workdir}/seen.txt'; exit 1; fi"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run flaky.atago.yaml
rm -f seen.txt
${atago} run --retry-failed 1 flaky.atago.yaml
rm -f seen.txt
${atago} run --retry-failed 1 --allow-flaky flaky.atago.yaml
rm -f seen.txt
${atago} run --retry-failed 1 --report json flaky.atago.yaml
```
#### Then
- after `${atago} run flaky.atago.yaml`:
  - exit code is `1`
- after `${atago} run --retry-failed 1 flaky.atago.yaml`:
  - exit code is `1`
  - stdout contains `FLAKY:`, `passed after 2 attempts`, `1 flaky`
- after `${atago} run --retry-failed 1 --allow-flaky flaky.atago.yaml`:
  - exit code is `0`
  - stdout contains `FLAKY:`, `passed after 2 attempts`, `1 flaky`
- after `${atago} run --retry-failed 1 --report json flaky.atago.yaml`:
  - exit code is `1`
  - stdout contains `"status": "flaky"`, `"attempts": 2`

### Scenario: machine reports fail a flaky scenario unless --allow-flaky accepts it
_skipped on Windows_
#### Given
- Fixture file `flaky.atago.yaml` is created.

#### Inputs
_Fixture `flaky.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: flaky once
    steps:
      - run:
          shell: true
          command: "if [ -f '${workdir}/seen.txt' ]; then echo recovered; else touch '${workdir}/seen.txt'; exit 1; fi"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run --retry-failed 1 --report junit flaky.atago.yaml
rm -f seen.txt
${atago} run --retry-failed 1 --report tap flaky.atago.yaml
rm -f seen.txt
${atago} run --retry-failed 1 --report gha flaky.atago.yaml
rm -f seen.txt
${atago} run --retry-failed 1 --allow-flaky --report junit flaky.atago.yaml
rm -f seen.txt
${atago} run --retry-failed 1 --allow-flaky --report tap flaky.atago.yaml
```
#### Then
- after `${atago} run --retry-failed 1 --report junit flaky.atago.yaml`:
  - exit code is `1`
  - stdout contains `failures="1"`, `<failure message="flaky: passed after 2 attempts`, does not contain `<flakyFailure`
- after `${atago} run --retry-failed 1 --report tap flaky.atago.yaml`:
  - exit code is `1`
  - stdout contains `not ok 1 - inner / flaky once`
- after `${atago} run --retry-failed 1 --report gha flaky.atago.yaml`:
  - exit code is `1`
  - stdout contains `::error title=inner / flaky once::flaky: passed after 2 attempts`
- after `${atago} run --retry-failed 1 --allow-flaky --report junit flaky.atago.yaml`:
  - exit code is `0`
  - stdout contains `failures="0"`, `<flakyFailure`
- after `${atago} run --retry-failed 1 --allow-flaky --report tap flaky.atago.yaml`:
  - exit code is `0`
  - stdout contains `ok 1 - inner / flaky once`, does not contain `not ok`

### Scenario: repeat surfaces flakiness that a single run would miss
_skipped on Windows_
#### Given
- Fixture file `green.atago.yaml` is created.
- Fixture file `flaky.atago.yaml` is created.
- Fixture file `broken.atago.yaml` is created.

#### Inputs
_Fixture `green.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: steady
    steps:
      - run: {shell: true, command: echo ok}
      - assert:
          exit_code: 0
```
_Fixture `flaky.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: flaky once
    steps:
      - run:
          shell: true
          command: "if [ -f '${workdir}/seen.txt' ]; then echo recovered; else touch '${workdir}/seen.txt'; exit 1; fi"
      - assert:
          exit_code: 0
```
_Fixture `broken.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: always fails
    steps:
      - run: {shell: true, command: exit 1}
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run --repeat 3 green.atago.yaml
${atago} run --repeat 3 flaky.atago.yaml
rm -f seen.txt
${atago} run --repeat 3 --allow-flaky flaky.atago.yaml
${atago} run --repeat 3 broken.atago.yaml
```
#### Then
- after `${atago} run --repeat 3 green.atago.yaml`:
  - exit code is `0`
  - stdout contains `steady: 3/3 passed`
- after `${atago} run --repeat 3 flaky.atago.yaml`:
  - exit code is `1`
  - stdout contains `flaky once: 2/3 passed`, `1 flaky`
- after `${atago} run --repeat 3 --allow-flaky flaky.atago.yaml`:
  - exit code is `0`
  - stdout contains `flaky once: 2/3 passed`, `1 flaky`
- after `${atago} run --repeat 3 broken.atago.yaml`:
  - exit code is `1`
  - stdout contains `always fails: 0/3 passed`, `1 failed`

### Scenario: a gated-out scenario reports no repeat rate
#### Given
- Fixture file `gated.atago.yaml` is created.

#### Inputs
_Fixture `gated.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: needs a variable nobody set
    only: {env: ATAGO_E2E_NEVER_SET}
    steps:
      - run: {shell: true, command: exit 1}
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run --repeat 3 gated.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 skipped`, does not contain `0/3 passed`

### Scenario: repeat and retry-failed are mutually exclusive
#### Given
- Fixture file `any.atago.yaml` is created.

#### Inputs
_Fixture `any.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: s
    steps:
      - run: {command: echo hi}
```
#### When
```shell
${atago} run --repeat 2 --retry-failed 1 any.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `mutually exclusive`

## atago self-hosting / forall generated scenarios (#656)
Source: `test/e2e/atago/forall.atago.yaml`
### Scenario: forall expands into one scenario per generated row
#### Given
- Fixture file `forall.atago.yaml` is created.

#### Inputs
_Fixture `forall.atago.yaml`:_
```text
version: "1"
suite:
  name: generated
scenarios:
  - name: echoes a word
    forall:
      vars:
        word: {type: alphanumeric, min: 1, max: 6}
      runs: 4
    steps:
      - run:
          shell: true
          command: echo ${word}
      - assert:
          stdout:
            contains: ${word}
```
#### When
```shell
${atago} run --report junit forall.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `tests="4"`, `name="echoes a word [word=`

### Scenario: the generated values are the same on every machine
#### Given
- Fixture file `stable.atago.yaml` is created.

#### Inputs
_Fixture `stable.atago.yaml`:_
```text
version: "1"
suite:
  name: generated
scenarios:
  - name: echoes a word
    forall:
      vars:
        word: {type: alphanumeric, min: 1, max: 6}
      runs: 4
    steps:
      - run:
          shell: true
          command: echo ${word}
      - assert:
          stdout:
            contains: ${word}
```
#### When
```shell
${atago} list stable.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `echoes a word [word=z]`, `echoes a word [word=8v7yTK]`

### Scenario: runs is an upper bound because duplicate rows are dropped
#### Given
- Fixture file `choices.atago.yaml` is created.

#### Inputs
_Fixture `choices.atago.yaml`:_
```text
version: "1"
suite:
  name: choices
scenarios:
  - name: "accepts ${fmt}"
    forall:
      vars:
        fmt: {one_of: [json, yaml]}
      runs: 9
    steps:
      - run:
          shell: true
          command: echo ${fmt}
      - assert:
          stdout:
            contains: ${fmt}
```
#### When
```shell
${atago} run --report junit choices.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `tests="2"`, `name="accepts json"`, `name="accepts yaml"`

### Scenario: choices that look like numbers are the text written
#### Given
- Fixture file `numbers.atago.yaml` is created.

#### Inputs
_Fixture `numbers.atago.yaml`:_
```text
version: "1"
suite:
  name: numbers
scenarios:
  - name: "version ${v}"
    forall:
      vars:
        v: {one_of: [1.20, 007, 1e3]}
    steps:
      - run:
          shell: true
          command: echo ${v}
```
#### When
```shell
${atago} run --report junit numbers.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `tests="3"`, `name="version 1.20"`, `name="version 007"`, `name="version 1e3"`

### Scenario: the examples an author names are the first instances
#### Given
- Fixture file `examples.atago.yaml` is created.

#### Inputs
_Fixture `examples.atago.yaml`:_
```text
version: "1"
suite:
  name: must try
scenarios:
  - name: parses
    forall:
      vars:
        arg: {type: alpha, min: 1, max: 4, examples: ["", "--", "a b"]}
      runs: 5
    steps:
      - run:
          shell: true
          command: echo ok
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} list examples.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `parses [arg=]`, `parses [arg=--]`, `parses [arg=a b]`

### Scenario: an unknown generator is a load error, not a silent default
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: a
    forall:
      vars:
        s: strings
    steps:
      - run:
          shell: true
          command: echo hi
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2307`, `is not a generator`, `alpha, alphanumeric, ascii, bool, digits, int, unicode`

### Scenario: a failing generated input is shrunk to the smallest one that still fails
_skipped on Windows_
#### Given
- Fixture file `limit.atago.yaml` is created.

#### Inputs
_Fixture `limit.atago.yaml`:_
```text
version: "1"
suite: {name: limit}
scenarios:
  - name: numbers below 37
    forall:
      vars:
        n: {type: int, min: 0, max: 1000}
      runs: 3
    steps:
      - run: {shell: true, command: "test ${n} -lt 37"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run limit.atago.yaml
${atago} run --report json limit.atago.yaml
```
#### Then
- after `${atago} run limit.atago.yaml`:
  - exit code is `1`
  - stdout contains `numbers below 37 [n=1000]`, `Smallest failing input`, `n: "37" (generated: "1000")`
- after `${atago} run --report json limit.atago.yaml`:
  - exit code is `1`
  - stdout at `$.suites[0].scenarios[1].name` equals `numbers below 37 [n=1000]`; at `$.suites[0].scenarios[1].shrink.original.n` equals `1000`; at `$.suites[0].scenarios[1].shrink.smallest.n` equals `37`; at `$.suites[0].scenarios[1].shrink.capped` equals `false`; at `$.suites[0].scenarios[0].shrink` does not exist

### Scenario: a range up to the largest int still samples between its bounds
#### Given
- Fixture file `wide.atago.yaml` is created.

#### Inputs
_Fixture `wide.atago.yaml`:_
```text
version: "1"
suite:
  name: wide
scenarios:
  - name: takes a number
    forall:
      vars:
        n: {type: int, min: 0, max: 9223372036854775807}
      runs: 6
    steps:
      - run: {command: "echo ${n}"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run --report junit wide.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `tests="6"`

## atago self-hosting / grpc runner
Source: `test/e2e/atago/grpc.atago.yaml`
### Scenario: a grpc runner without a target fails validation (exit 2)
#### Given
- Fixture file `badgrpc.atago.yaml` is created.

#### Inputs
_Fixture `badgrpc.atago.yaml`:_
```text
version: "1"
suite:
  name: grpc
runners:
  g:
    type: grpc
scenarios:
  - name: call
    steps:
      - grpc:
          runner: g
          method: pkg.Service/Method
```
#### When
```shell
${atago} run badgrpc.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `requires a target`

### Scenario: a grpc step naming an undeclared runner fails validation (exit 2)
#### Given
- Fixture file `norunner.atago.yaml` is created.

#### Inputs
_Fixture `norunner.atago.yaml`:_
```text
version: "1"
suite:
  name: grpc
scenarios:
  - name: call
    steps:
      - grpc:
          runner: missing
          method: pkg.Service/Method
```
#### When
```shell
${atago} run norunner.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `is not declared`

### Scenario: an unreachable server is a connection failure, not a reflection question
#### Given
- Fixture file `dead.atago.yaml` is created.

#### Inputs
_Fixture `dead.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
runners:
  rpc: {type: grpc, target: "127.0.0.1:1", timeout: 5s}
scenarios:
  - name: call a server that is not there
    steps:
      - grpc:
          runner: rpc
          method: pkg.Service/Method
```
#### When
```shell
${atago} run dead.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `the server could not be reached`, does not contain `server reflection enabled`

## atago self-hosting / hermetic environment (clear_env + pass_env)
Source: `test/e2e/atago/hermetic_env.atago.yaml`
### Scenario: clear_env drops inherited host variables
_skipped on Windows_
#### Given
- The command runs with a cleared environment.

#### When
```shell
env
env
```
#### Then
- after `env`:
  - exit code is `0`
  - stdout contains `ATAGO_HERMETIC_CANARY`
- after `env`:
  - exit code is `0`
  - stdout contains `ATAGO_HERMETIC_CANARY=leaked-from-scenario`
  - stdout does not contain `PATH=/`

### Scenario: pass_env re-admits an allowlist of host variables
_skipped on Windows_
#### Given
- The command runs with a cleared environment (passing through: PATH).

#### When
```shell
env
```
#### Then
- exit code is `0`
- stdout contains `PATH=`
- stdout does not contain `HOME=`

### Scenario: explicit env wins over a passed-through host variable
_skipped on Windows_
#### Given
- Environment variables are set: HOME.
- The command runs with a cleared environment (passing through: HOME).

#### When
```shell
printf '%s\n' "$HOME"
```
#### Then
- exit code is `0`
- stdout equals an exact value

### Scenario: pass_env without clear_env is a load-time error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: forgot clear_env
    steps:
      - run:
          command: env
          pass_env: [PATH]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `pass_env requires clear_env: true`, `steps[0].run`

### Scenario: unset host variables in pass_env are skipped, not an error
_skipped on Windows_
#### Given
- The command runs with a cleared environment (passing through: PATH, ATAGO_SURELY_UNSET_VAR_2026).

#### When
```shell
env
```
#### Then
- exit code is `0`
- stdout contains `PATH=`
- stdout does not contain `ATAGO_SURELY_UNSET_VAR_2026`

## atago self-hosting / http runner
Source: `test/e2e/atago/http.atago.yaml`
### Scenario: a denied host is a security policy violation (exit 6)
#### Given
- Fixture file `denied.atago.yaml` is created.

#### Inputs
_Fixture `denied.atago.yaml`:_
```text
version: "1"
suite:
  name: api
permissions:
  network:
    allow:
      - allowed.example
runners:
  api:
    type: http
    base_url: http://127.0.0.1:1
scenarios:
  - name: request to a non-allowlisted host
    steps:
      - http:
          runner: api
          method: GET
          path: /ping
```
#### When
```shell
${atago} run denied.atago.yaml
```
#### Then
- exit code is `6`
- stdout contains `network policy denies`

### Scenario: a db runner dialing a denied host is the same violation (exit 6)
#### Given
- Fixture file `deniedb.atago.yaml` is created.

#### Inputs
_Fixture `deniedb.atago.yaml`:_
```text
version: "1"
suite:
  name: db
permissions:
  network:
    allow:
      - allowed.example
runners:
  store:
    type: db
    dsn: "postgres://u:p@denied.example:5432/app?sslmode=disable"
scenarios:
  - name: query against a non-allowlisted host
    steps:
      - query:
          runner: store
          sql: "SELECT 1"
```
#### When
```shell
${atago} run deniedb.atago.yaml
```
#### Then
- exit code is `6`
- stdout contains `network policy denies host "denied.example"`

### Scenario: a file-backed db runner is not egress
#### Given
- Fixture file `localdb.atago.yaml` is created.

#### Inputs
_Fixture `localdb.atago.yaml`:_
```text
version: "1"
suite:
  name: db
permissions:
  network:
    allow:
      - allowed.example
runners:
  store:
    type: db
    dsn: sqlite:${workdir}/app.db
scenarios:
  - name: a local database still runs
    steps:
      - query:
          runner: store
          sql: "CREATE TABLE t (a INTEGER)"
```
#### When
```shell
${atago} run localdb.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: an http step with an undeclared runner fails validation (exit 2)
#### Given
- Fixture file `norunner.atago.yaml` is created.

#### Inputs
_Fixture `norunner.atago.yaml`:_
```text
version: "1"
suite:
  name: api
scenarios:
  - name: references a runner that is not declared
    steps:
      - http:
          runner: missing
          method: GET
          path: /ping
```
#### When
```shell
${atago} run norunner.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `is not declared`

## atago self-hosting / image
Source: `test/e2e/atago/image.atago.yaml`
### Scenario: format, dimension and alpha assertions pass on a PNG
#### Given
- Fixture file `img.atago.yaml` is created.

#### Inputs
_Fixture `img.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: a red 2x2 png
    steps:
      - fixture:
          path: red.png
          base64: iVBORw0KGgoAAAANSUhEUgAAAAIAAAACCAIAAAD91JpzAAAAFElEQVR4nGL5zwACTGCSARAAAP//DUcBBkxXt5sAAAAASUVORK5CYII=
      - assert:
          image:
            path: red.png
            format: png
            width: 2
            height: 2
            min_width: 1
            max_width: 100
            # This is an opaque truecolor (color-type 2) PNG with no
            # alpha channel, so alpha is false (issue #13).
            alpha: false
```
#### When
```shell
${atago} run img.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASSED`

### Scenario: a pixel comparison against an identical baseline passes
#### Given
- Fixture file `baseline.png` is created.
- Fixture file `sim.atago.yaml` is created.

#### Inputs
_Fixture `sim.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: output matches the committed baseline
    steps:
      - fixture:
          path: out.png
          base64: iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAGUlEQVR4nGJJSUlhwAaYsIoOWglAAAAA///xaAE/jf0lQAAAAABJRU5ErkJggg==
      - assert:
          image:
            path: out.png
            similar_to: ${workdir}/baseline.png
```
#### When
```shell
${atago} run sim.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASSED`

### Scenario: a wrong dimension assertion fails with a clear diff
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: width does not match
    steps:
      - fixture:
          path: red.png
          base64: iVBORw0KGgoAAAANSUhEUgAAAAIAAAACCAIAAAD91JpzAAAAFElEQVR4nGL5zwACTGCSARAAAP//DUcBBkxXt5sAAAAASUVORK5CYII=
      - assert:
          image:
            path: red.png
            width: 999
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `FAILED`

### Scenario: a failing similar_to writes visual diff artifacts
#### Given
- Fixture file `baseline.png` is created.
- Fixture file `diff.atago.yaml` is created.

#### Inputs
_Fixture `diff.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: output differs from the baseline
    steps:
      - fixture:
          path: out.png
          base64: iVBORw0KGgoAAAANSUhEUgAAAAQAAAAECAIAAAAmkwkpAAAAGElEQVR4nGJhYPjPAANMDEgANwcQAAD//zJvAQo6fkx6AAAAAElFTkSuQmCC
      - assert:
          image:
            path: out.png
            similar_to: ${workdir}/baseline.png
```
#### When
```shell
${atago} run --report json --artifacts-dir arts diff.atago.yaml
ls arts/*/*/
cat arts/*/*/*image.metadata.json
```
#### Then
- after `${atago} run --report json --artifacts-dir arts diff.atago.yaml`:
  - exit code is `1`
  - stdout contains `"artifacts"`
  - dir `arts` exists
- after `ls arts/*/*/`:
  - exit code is `0`
  - stdout contains `image.actual.png`, `image.baseline.png`, `image.diff.png`, `image.metadata.json`
- after `cat arts/*/*/*image.metadata.json`:
  - exit code is `0`
  - stdout at `$.diff_generated` equals `true`

### Scenario: a similar_to baseline resolves in the scenario workdir
#### Given
- Fixture file `roundtrip.atago.yaml` is created.

#### Inputs
_Fixture `roundtrip.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: a copy of the output matches it pixel for pixel
    steps:
      - fixture:
          path: source.png
          base64: iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAGUlEQVR4nGJJSUlhwAaYsIoOWglAAAAA///xaAE/jf0lQAAAAABJRU5ErkJggg==
      - run:
          shell: true
          command: cp source.png restored.png
      - assert:
          exit_code: 0
          image:
            path: restored.png
            similar_to: source.png
```
#### When
```shell
${atago} run roundtrip.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASSED`

### Scenario: a workdir baseline still fails when the images differ
#### Given
- Fixture file `differ.atago.yaml` is created.

#### Inputs
_Fixture `differ.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: a different image is not the baseline
    steps:
      - fixture:
          path: source.png
          base64: iVBORw0KGgoAAAANSUhEUgAAAAQAAAAECAIAAAAmkwkpAAAAFUlEQVR4nGL5z4AATAxEcQABAAD//zRtAQqfxpGAAAAAAElFTkSuQmCC
      - fixture:
          path: other.png
          base64: iVBORw0KGgoAAAANSUhEUgAAAAQAAAAECAIAAAAmkwkpAAAAGElEQVR4nGJhYPjPAANMDEgANwcQAAD//zJvAQo6fkx6AAAAAElFTkSuQmCC
      - run:
          command: echo compared
      - assert:
          image:
            path: other.png
            similar_to: source.png
```
#### When
```shell
${atago} run differ.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `FAILED`

### Scenario: a baseline that exists nowhere names both places it was looked for
#### Given
- Fixture file `missing.atago.yaml` is created.

#### Inputs
_Fixture `missing.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: the baseline was never produced
    steps:
      - fixture:
          path: out.png
          base64: iVBORw0KGgoAAAANSUhEUgAAAAQAAAAECAIAAAAmkwkpAAAAFUlEQVR4nGL5z4AATAxEcQABAAD//zRtAQqfxpGAAAAAAElFTkSuQmCC
      - run:
          command: echo compared
      - assert:
          image:
            path: out.png
            similar_to: never-written.png
```
#### When
```shell
${atago} run missing.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `could not read baseline image`, `scenario workdir`

## atago self-hosting / init
Source: `test/e2e/atago/init.atago.yaml`
### Scenario: init scaffolds a runnable spec
#### When
```shell
${atago} init starter.atago.yaml
${atago} run starter.atago.yaml
```
#### Then
- after `${atago} init starter.atago.yaml`:
  - exit code is `0`
  - file `starter.atago.yaml` exists
- after `${atago} run starter.atago.yaml`:
  - exit code is `0`
  - stdout contains `PASSED`

#### Generated artifacts
- `starter.atago.yaml`

### Scenario: init emits a resolvable schema header for editor completion
#### When
```shell
${atago} init headed.atago.yaml
head -1 headed.atago.yaml
```
#### Then
- after `${atago} init headed.atago.yaml`:
  - exit code is `0`
- after `head -1 headed.atago.yaml`:
  - exit code is `0`
  - stdout contains `# yaml-language-server: $schema=https://`
  - stdout does not contain `./schema/`

### Scenario: init refuses to overwrite without --force
#### Given
- Fixture file `taken.atago.yaml` is created.

#### Inputs
_Fixture `taken.atago.yaml`:_
```text
version: "1"
suite:
  name: keep
scenarios:
  - name: keep me
    steps:
      - run:
          shell: true
          command: "exit 0"
```
#### When
```shell
${atago} init taken.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `already exists`

## atago self-hosting / init templates
Source: `test/e2e/atago/init_templates.atago.yaml`
### Scenario: every template scaffolds a schema-valid spec [template=cli]
#### When
```shell
${atago} init --template cli gen.atago.yaml
${atago} explain gen.atago.yaml
```
#### Then
- after `${atago} init --template cli gen.atago.yaml`:
  - exit code is `0`
  - file `gen.atago.yaml` exists
- after `${atago} explain gen.atago.yaml`:
  - exit code is `0`

#### Generated artifacts
- `gen.atago.yaml`

### Scenario: every template scaffolds a schema-valid spec [template=http]
#### When
```shell
${atago} init --template http gen.atago.yaml
${atago} explain gen.atago.yaml
```
#### Then
- after `${atago} init --template http gen.atago.yaml`:
  - exit code is `0`
  - file `gen.atago.yaml` exists
- after `${atago} explain gen.atago.yaml`:
  - exit code is `0`

#### Generated artifacts
- `gen.atago.yaml`

### Scenario: every template scaffolds a schema-valid spec [template=db]
#### When
```shell
${atago} init --template db gen.atago.yaml
${atago} explain gen.atago.yaml
```
#### Then
- after `${atago} init --template db gen.atago.yaml`:
  - exit code is `0`
  - file `gen.atago.yaml` exists
- after `${atago} explain gen.atago.yaml`:
  - exit code is `0`

#### Generated artifacts
- `gen.atago.yaml`

### Scenario: every template scaffolds a schema-valid spec [template=grpc]
#### When
```shell
${atago} init --template grpc gen.atago.yaml
${atago} explain gen.atago.yaml
```
#### Then
- after `${atago} init --template grpc gen.atago.yaml`:
  - exit code is `0`
  - file `gen.atago.yaml` exists
- after `${atago} explain gen.atago.yaml`:
  - exit code is `0`

#### Generated artifacts
- `gen.atago.yaml`

### Scenario: every template scaffolds a schema-valid spec [template=ssh]
#### When
```shell
${atago} init --template ssh gen.atago.yaml
${atago} explain gen.atago.yaml
```
#### Then
- after `${atago} init --template ssh gen.atago.yaml`:
  - exit code is `0`
  - file `gen.atago.yaml` exists
- after `${atago} explain gen.atago.yaml`:
  - exit code is `0`

#### Generated artifacts
- `gen.atago.yaml`

### Scenario: every template scaffolds a schema-valid spec [template=browser]
#### When
```shell
${atago} init --template browser gen.atago.yaml
${atago} explain gen.atago.yaml
```
#### Then
- after `${atago} init --template browser gen.atago.yaml`:
  - exit code is `0`
  - file `gen.atago.yaml` exists
- after `${atago} explain gen.atago.yaml`:
  - exit code is `0`

#### Generated artifacts
- `gen.atago.yaml`

### Scenario: every template scaffolds a schema-valid spec [template=services]
#### When
```shell
${atago} init --template services gen.atago.yaml
${atago} explain gen.atago.yaml
```
#### Then
- after `${atago} init --template services gen.atago.yaml`:
  - exit code is `0`
  - file `gen.atago.yaml` exists
- after `${atago} explain gen.atago.yaml`:
  - exit code is `0`

#### Generated artifacts
- `gen.atago.yaml`

### Scenario: list-templates names every runner family with a description
#### When
```shell
${atago} init --list-templates
```
#### Then
- exit code is `0`
- stdout contains `cli`, `http`, `db`, `grpc`, `ssh`, `browser`, `services`
- stdout contains `runs as-is`, `edit base_url first`

### Scenario: unknown template is a configuration error
#### When
```shell
${atago} init --template nope gen.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `unknown template`

### Scenario: the default cli template runs green
#### When
```shell
${atago} init --template cli cli.atago.yaml
${atago} run cli.atago.yaml
```
#### Then
- after `${atago} init --template cli cli.atago.yaml`:
  - exit code is `0`
- after `${atago} run cli.atago.yaml`:
  - exit code is `0`

### Scenario: the db template runs green with the bundled sqlite driver
#### When
```shell
${atago} init --template db db.atago.yaml
${atago} run db.atago.yaml
```
#### Then
- after `${atago} init --template db db.atago.yaml`:
  - exit code is `0`
- after `${atago} run db.atago.yaml`:
  - exit code is `0`

### Scenario: the services template runs green and exercises readiness + retry
_skipped on Windows_
#### When
```shell
${atago} init --template services services.atago.yaml
${atago} run services.atago.yaml
```
#### Then
- after `${atago} init --template services services.atago.yaml`:
  - exit code is `0`
- after `${atago} run services.atago.yaml`:
  - exit code is `0`

## atago self-hosting / json numeric comparators
Source: `test/e2e/atago/json_compare.atago.yaml`
### Scenario: gt and gte pass on a value at or above the bound
#### When
```shell
echo '{"count":3,"rate":0.5}'
```
#### Then
- stdout at `$.count` is `> 2`
- stdout at `$.count` is `>= 3`

### Scenario: lt and lte pass on a value at or below the bound
#### When
```shell
echo '{"count":3,"rate":0.5}'
```
#### Then
- stdout at `$.rate` is `< 1`
- stdout at `$.count` is `<= 3`

### Scenario: comparators work on a numeric string
#### When
```shell
echo '{"n":"7"}'
```
#### Then
- stdout at `$.n` is `>= 7`

### Scenario: comparators apply to rows and file json targets too
#### Given
- Fixture file `metrics.json` is created.

#### Inputs
_Fixture `metrics.json`:_
```text
{"processed": 1200, "errors": 0}
```
#### Then
- file `metrics.json` at `$.processed` is `> 1000`
- file `metrics.json` at `$.errors` is `<= 0`

### Scenario: a lower and an upper bound together bound a range
#### When
```shell
echo '{"ms":120,"rate":0.5}'
```
#### Then
- stdout at `$.ms` is `< 500` and is `>= 10`; at `$.rate` is `<= 0.5` and is `> 0`

### Scenario: a value outside the range names the bound it broke
#### Given
- Fixture file `cmp.atago.yaml` is created.

#### Inputs
_Fixture `cmp.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: ms must be in 10..500
    steps:
      - run:
          shell: true
          command: "echo '{\"ms\":700}'"
      - assert:
          stdout:
            json: {path: "$.ms", gte: 10, lt: 500}
```
#### When
```shell
${atago} run cmp.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `json < 500 and >= 10`, `$.ms < 500`, `$.ms = 700`

### Scenario: two lower bounds or an empty range are refused
#### Given
- Fixture file `two.atago.yaml` is created.
- Fixture file `empty.atago.yaml` is created.

#### Inputs
_Fixture `two.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: two lower bounds
    steps:
      - run:
          command: ${atago} --version
      - assert:
          stdout:
            json: {path: "$.ms", gt: 1, gte: 2}
```
_Fixture `empty.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: empty range
    steps:
      - run:
          command: ${atago} --version
      - assert:
          stdout:
            json: {path: "$.ms", gte: 5, lt: 5}
```
#### When
```shell
${atago} run two.atago.yaml
${atago} run empty.atago.yaml
```
#### Then
- after `${atago} run two.atago.yaml`:
  - exit code is `2`
  - stderr contains `ATG2104`
- after `${atago} run empty.atago.yaml`:
  - exit code is `2`
  - stderr contains `ATG2308`

### Scenario: a value below the gt bound fails the inner spec
#### Given
- Fixture file `cmp.atago.yaml` is created.

#### Inputs
_Fixture `cmp.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: count must exceed 5
    steps:
      - run:
          shell: true
          command: "echo '{\"count\":3}'"
      - assert:
          stdout:
            json:
              path: "$.count"
              gt: 5
```
#### When
```shell
${atago} run cmp.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `is not gt`

### Scenario: a non-numeric value cannot be compared and fails
#### Given
- Fixture file `cmp.atago.yaml` is created.

#### Inputs
_Fixture `cmp.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: name is not a number
    steps:
      - run:
          shell: true
          command: "echo '{\"name\":\"alice\"}'"
      - assert:
          stdout:
            json:
              path: "$.name"
              gt: 0
```
#### When
```shell
${atago} run cmp.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `not numeric`

## atago self-hosting / json_lines
Source: `test/e2e/atago/json_lines.atago.yaml`
### Scenario: json_lines succeeds through the CLI
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: JSON Lines contracts
scenarios:
  - name: compare an export with inline file and stored reference sets
    steps:
      - fixture:
          path: events.jsonl
          content: |
            {"id":1,"at":"2026-01-01T00:00:00Z"}
            {"id":2,"at":"2026-01-01T00:00:01Z"}
      - fixture: {path: ids.json, content: '[2,1]'}
      - store: {name: ids, from: {file: {path: ids.json, text: true}}}
      - assert:
          file:
            path: events.jsonl
            json_lines:
              path: $.id
              unique: true
              ordered: {direction: ascending, type: number}
… (truncated, 20 more lines)
```
#### When
```shell
${atago} run --report json inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: duplicate line diagnostics survive the report
#### Given
- Fixture file `check.atago.yaml` is created.

#### Inputs
_Fixture `check.atago.yaml`:_
```text
version: "1"
suite: {name: duplicate}
scenarios:
  - name: duplicates
    steps:
      - fixture: {path: events.jsonl, content: "{\"id\":1}\n{\"id\":1}\n"}
      - assert: {file: {path: events.jsonl, json_lines: {path: $.id, unique: true}}}
```
#### When
```shell
${atago} run --report console check.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `duplicate value 1 at lines 1 and 2`

## atago self-hosting / json_lines_pages
Source: `test/e2e/atago/json_lines_pages.atago.yaml`
### Scenario: json_lines_pages succeeds through the CLI
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: JSON Lines page contracts}
scenarios:
  - name: page boundaries preserve identity order and membership
    skip: {os: windows}
    steps:
      - run: {command: 'printf ''{"id":"a","at":3}\n{"id":"b","at":2}\n'''}
      - store: {name: page1, from: {stdout: {trim: false}}}
      - run: {command: 'printf ''{"id":"c","at":1}'''}
      - store: {name: page2, from: {stdout: {trim: false}}}
      - run: {command: 'printf ''{"id":"c"}\n{"id":"a"}\n{"id":"b"}\n'''}
      - store: {name: reference, from: {stdout: {trim: false}}}
      - assert:
          stdout:
            json_lines:
              from: ['${page1}', '${page2}']
              path: $.id
              unique: true
              ordered: {path: $.at, direction: descending, type: number}
              set:
… (truncated)
```
#### When
```shell
${atago} run --report json inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: duplicate at a page boundary fails
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: JSON Lines page contracts}
scenarios:
  - name: page boundaries preserve identity order and membership
    skip: {os: windows}
    steps:
      - run: {command: 'printf ''{"id":"a","at":3}\n{"id":"b","at":2}\n'''}
      - store: {name: page1, from: {stdout: {trim: false}}}
      - run: {command: 'printf ''{"id":"a","at":1}'''}
      - store: {name: page2, from: {stdout: {trim: false}}}
      - run: {command: 'printf ''{"id":"c"}\n{"id":"a"}\n{"id":"b"}\n'''}
      - store: {name: reference, from: {stdout: {trim: false}}}
      - assert:
          stdout:
            json_lines:
              from: ['${page1}', '${page2}']
              path: $.id
              unique: true
              ordered: {path: $.at, direction: descending, type: number}
              set:
… (truncated)
```
#### When
```shell
${atago} run --report console bad.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `duplicate value`

## atago self-hosting / json and yaml matcher lists (#156)
Source: `test/e2e/atago/json_list.atago.yaml`
### Scenario: a file json list asserts several paths at once
#### Given
- Fixture file `starters.json` is created.

#### Inputs
_Fixture `starters.json`:_
```text
[
  {"name": "basei-starter", "default": true},
  {"name": "spec-starter"},
  {"name": "spec87bcd-starter"}
]
```
#### Then
- file `starters.json` at `$[0].name` equals `basei-starter`; at `$[0].default` equals `true`; at `$[2].name` equals `spec87bcd-starter`

### Scenario: a single mapping still works (backward compatible)
#### Given
- Fixture file `one.json` is created.

#### Inputs
_Fixture `one.json`:_
```text
{"id": 7}
```
#### Then
- file `one.json` at `$.id` equals `7`

### Scenario: a json list fails the inner spec when one listed path mismatches
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: one listed path is wrong
    steps:
      - fixture:
          path: data.json
          content: '{"a": 1, "b": 2}'
      - assert:
          file:
            path: data.json
            json:
              - { path: "$.a", equals: 1 }
              - { path: "$.b", equals: 999 }
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `did not equal`

### Scenario: a stdout json list against a JSON-producing command
_skipped on Windows_
#### When
```shell
echo '{"count": 3, "name": "ok"}'
```
#### Then
- stdout at `$.count` is `>= 2`; at `$.name` equals `ok`

### Scenario: a yaml list asserts several paths on one document
_skipped on Windows_
#### When
```shell
printf 'name: ada\nid: 42\n'
```
#### Then
- stdout YAML at `$.name` equals `ada`; YAML at `$.id` equals `42`

## atago self-hosting / json matcher boundary values
Source: `test/e2e/atago/json_matcher_edges.atago.yaml`
### Scenario: an array element is addressable by index
#### When
```shell
printf '{"items":[10,20,30]}'
```
#### Then
- stdout at `$.items[0]` equals `10`; at `$.items[2]` equals `30`

### Scenario: a top-level array reports its length
#### When
```shell
printf '[1,2,3,4,5]'
```
#### Then
- stdout at `$` has length 5

### Scenario: an empty array has length zero
#### When
```shell
printf '{"rows":[]}'
```
#### Then
- stdout at `$.rows` has length 0

### Scenario: the numeric comparators bound a value
#### When
```shell
printf '{"n":50}'
```
#### Then
- stdout at `$.n` is `> 49`; at `$.n` is `>= 50`; at `$.n` is `<= 50`; at `$.n` is `< 51`

### Scenario: a boolean value compares equal
#### When
```shell
printf '{"ok":true,"off":false}'
```
#### Then
- stdout at `$.ok` equals `true`; at `$.off` equals `false`

### Scenario: a floating-point value compares equal
#### When
```shell
printf '{"pi":3.14}'
```
#### Then
- stdout at `$.pi` equals `3.14`

### Scenario: a string carrying a quote compares equal
#### Given
- Fixture file `quoted.json` is created.

#### Inputs
_Fixture `quoted.json`:_
```text
{"s":"a\"b"}
```
#### When
```shell
cat quoted.json
```
#### Then
- stdout at `$.s` equals `a"b`

### Scenario: a deeply nested path resolves
#### When
```shell
printf '{"x":{"y":{"z":{"w":42}}}}'
```
#### Then
- stdout at `$.x.y.z.w` equals `42`

### Scenario: a path that selects nothing fails with a clear message
#### Given
- Fixture file `nopath.atago.yaml` is created.

#### Inputs
_Fixture `nopath.atago.yaml`:_
```text
version: "1"
suite: {name: nopath}
scenarios:
  - name: an absent key is a clean failure
    steps:
      - run: {shell: true, command: 'printf ''{"a":1}'''}
      - assert: {stdout: {json: [{path: "$.missing", equals: 1}]}}
```
#### When
```shell
${atago} run nopath.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `selected no value`

### Scenario: a type mismatch failure distinguishes a string from a boolean
#### Given
- Fixture file `typed.atago.yaml` is created.

#### Inputs
_Fixture `typed.atago.yaml`:_
```text
version: "1"
suite: {name: typed}
scenarios:
  - name: string spelling of a boolean
    steps:
      - run: {shell: true, command: 'printf ''{"b":true}'''}
      - assert: {stdout: {json: [{path: "$.b", equals: "true"}]}}
```
#### When
```shell
${atago} run typed.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `$.b == "true"`, `$.b = true`

### Scenario: a whitespace-only mismatch shows the surrounding spaces
#### Given
- Fixture file `spaced.atago.yaml` is created.

#### Inputs
_Fixture `spaced.atago.yaml`:_
```text
version: "1"
suite: {name: spaced}
scenarios:
  - name: padded value
    steps:
      - run: {shell: true, command: 'printf ''{"v":" x "}'''}
      - assert: {stdout: {json: [{path: "$.v", equals: "x"}]}}
```
#### When
```shell
${atago} run spaced.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `$.v = " x "`

### Scenario: a numeric mismatch stays unquoted
#### Given
- Fixture file `nums.atago.yaml` is created.

#### Inputs
_Fixture `nums.atago.yaml`:_
```text
version: "1"
suite: {name: nums}
scenarios:
  - name: off by one
    steps:
      - run: {shell: true, command: 'printf ''{"n":2}'''}
      - assert: {stdout: {json: [{path: "$.n", equals: 1}]}}
```
#### When
```shell
${atago} run nums.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `$.n == 1`, `$.n = 2`
- stdout does not contain `"2"`

### Scenario: a null value is spelled null, not the Go zero value
#### When
```shell
printf '{"v": null}'
```
#### Then
- stdout at `$.v` matches `/^null$/`

### Scenario: a failure against a null value names it as null
#### Given
- Fixture file `nulled.atago.yaml` is created.

#### Inputs
_Fixture `nulled.atago.yaml`:_
```text
version: "1"
suite: {name: nulled}
scenarios:
  - name: the field is null, the expectation is a string
    steps:
      - run: {shell: true, command: 'printf ''{"v": null}'''}
      - assert: {stdout: {json: [{path: "$.v", equals: "something"}]}}
```
#### When
```shell
${atago} run nulled.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `$.v = null`
- stdout does not contain `<nil>`

### Scenario: equals null asserts the field is null
#### When
```shell
printf '{"done": null, "count": 0}'
```
#### Then
- stdout at `$.done` equals `null`; at `$.count` equals `0`

### Scenario: equals null rejects every value that is not null
#### Given
- Fixture file `notnull.atago.yaml` is created.

#### Inputs
_Fixture `notnull.atago.yaml`:_
```text
version: "1"
suite: {name: notnull}
scenarios:
  - name: the string spelling of null
    steps:
      - run: {shell: true, command: 'printf ''{"v": "null"}'''}
      - assert: {stdout: {json: {path: "$.v", equals: null}}}
  - name: zero is not null
    steps:
      - run: {shell: true, command: 'printf ''{"v": 0}'''}
      - assert: {stdout: {json: {path: "$.v", equals: null}}}
  - name: false is not null
    steps:
      - run: {shell: true, command: 'printf ''{"v": false}'''}
      - assert: {stdout: {json: {path: "$.v", equals: null}}}
  - name: the empty string is not null
    steps:
      - run: {shell: true, command: 'printf ''{"v": ""}'''}
      - assert: {stdout: {json: {path: "$.v", equals: null}}}
```
#### When
```shell
${atago} run notnull.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `0 passed, 4 failed`, `$.v == null`, `$.v = "null"`, `$.v = 0`, `$.v = false`, `$.v = ""`

### Scenario: an absent path is not null either
#### Given
- Fixture file `absent.atago.yaml` is created.

#### Inputs
_Fixture `absent.atago.yaml`:_
```text
version: "1"
suite: {name: absent}
scenarios:
  - name: the field is not in the document
    steps:
      - run: {shell: true, command: 'printf ''{"other": 1}'''}
      - assert: {stdout: {json: {path: "$.v", equals: null}}}
```
#### When
```shell
${atago} run absent.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `selected no value`

### Scenario: a json check with no matcher at all is still rejected
#### Given
- Fixture file `bare.atago.yaml` is created.

#### Inputs
_Fixture `bare.atago.yaml`:_
```text
version: "1"
suite: {name: bare}
scenarios:
  - name: a path with nothing to assert
    steps:
      - run: {shell: true, command: 'printf ''{"v": null}'''}
      - assert: {stdout: {json: {path: "$.v"}}}
```
#### When
```shell
${atago} run bare.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `must set one of equals/matches/length/gt/gte/lt/lte`

### Scenario: explain and doc describe a null assertion as one
#### Given
- Fixture file `nullspec.atago.yaml` is created.

#### Inputs
_Fixture `nullspec.atago.yaml`:_
```text
version: "1"
suite: {name: nullspec}
scenarios:
  - name: a cleared field
    steps:
      - run: {shell: true, command: 'printf ''{"v": null}'''}
      - assert: {stdout: {json: {path: "$.v", equals: null}}}
```
#### When
```shell
${atago} explain nullspec.atago.yaml
${atago} doc nullspec.atago.yaml
```
#### Then
- after `${atago} explain nullspec.atago.yaml`:
  - exit code is `0`
  - stdout contains `stdout JSON $.v == null`
  - stdout does not contain `<nil>`
- after `${atago} doc nullspec.atago.yaml`:
  - exit code is `0`
  - stdout contains `` equals `null` ``

### Scenario: exists false passes on an absent path and exists true accepts null
#### When
```shell
printf '{"record":{"text":"x","thumb":null}}'
```
#### Then
- stdout at `$.record.embed` does not exist; at `$.record.embed.thumb` does not exist; at `$.record.thumb` exists

### Scenario: exists false fails and shows the value the path selected
#### Given
- Fixture file `present.atago.yaml` is created.

#### Inputs
_Fixture `present.atago.yaml`:_
```text
version: "1"
suite: {name: present}
scenarios:
  - name: the field should be gone
    steps:
      - run: {shell: true, command: 'printf ''{"embed": {"title": "a"}}'''}
      - assert: {stdout: {json: {path: "$.embed.title", exists: false}}}
```
#### When
```shell
${atago} run present.atago.yaml
${atago} explain present.atago.yaml
```
#### Then
- after `${atago} run present.atago.yaml`:
  - exit code is `1`
  - stdout contains `selected a value, expected none`, `$.embed.title = "a"`
- after `${atago} explain present.atago.yaml`:
  - exit code is `0`
  - stdout contains `stdout JSON $.embed.title does not exist`

### Scenario: exists cannot be combined with a value matcher
#### Given
- Fixture file `both.atago.yaml` is created.

#### Inputs
_Fixture `both.atago.yaml`:_
```text
version: "1"
suite: {name: both}
scenarios:
  - name: exists and equals together
    steps:
      - run: {shell: true, command: 'printf ''{"v": 1}'''}
      - assert: {stdout: {json: {path: "$.v", exists: true, equals: 1}}}
```
#### When
```shell
${atago} run both.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `must set exactly one of equals/matches/length/gt/gte/lt/lte/exists`

### Scenario: a NaN bound is refused when the spec loads
#### Given
- Fixture file `nanbound.atago.yaml` is created.

#### Inputs
_Fixture `nanbound.atago.yaml`:_
```text
version: "1"
suite: {name: nanbound}
scenarios:
  - name: compares with NaN
    steps:
      - run: {shell: true, command: 'printf ''{"n":1}'''}
      - assert: {stdout: {json: {path: "$.n", gte: .nan}}}
```
#### When
```shell
${atago} run nanbound.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `gte must be a finite number`

### Scenario: an observed NaN string fails a numeric bound
#### Given
- Fixture file `nanvalue.atago.yaml` is created.

#### Inputs
_Fixture `nanvalue.atago.yaml`:_
```text
version: "1"
suite: {name: nanvalue}
scenarios:
  - name: NaN is not between -1 and 1
    steps:
      - run: {shell: true, command: 'printf ''{"n":"NaN"}'''}
      - assert: {stdout: {json: {path: "$.n", gte: -1, lte: 1}}}
```
#### When
```shell
${atago} run nanvalue.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `is not numeric`

### Scenario: a bound beyond 2^53 compares with its own digits
#### Given
- Fixture file `bigbound.atago.yaml` is created.

#### Inputs
_Fixture `bigbound.atago.yaml`:_
```text
version: "1"
suite: {name: bigbound}
scenarios:
  - name: one below the bound
    steps:
      - run: {shell: true, command: 'printf ''{"n":9007199254740992}'''}
      - assert: {stdout: {json: {path: "$.n", gte: 9007199254740993}}}
  - name: the bound itself
    steps:
      - run: {shell: true, command: 'printf ''{"n":9007199254740993}'''}
      - assert: {stdout: {json: {path: "$.n", gte: 9007199254740993}}}
```
#### When
```shell
${atago} run bigbound.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `1 passed, 1 failed`, `is not gte 9007199254740993`

## atago self-hosting / hints for look-alike keys and relative paths
Source: `test/e2e/atago/key_hints.atago.yaml`
### Scenario: a key from another block is refused with the name this block takes
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: a
    steps:
      - run: {command: x, retry: {count: 2, until: {exit_code: 0}}}
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `hint: in retry, write "times", not "count"`

### Scenario: a workdir path that names a file beside the spec says how to copy it in
#### Given
- Fixture file `data.txt` is created.
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `data.txt`:_
```text
hi
```
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: stdin
    steps:
      - run: {command: no-such-program, stdin: {file: data.txt}}
  - name: equals_file
    steps:
      - fixture: {path: out.txt, content: "hi\n"}
      - assert: {file: {path: out.txt, equals_file: data.txt}}
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `run.stdin.file "data.txt": no such file; run.stdin.file resolves a relative path against the scenario workdir, so atago tried`, `assert.file.equals_file "data.txt": no such file`
- stdout contains `To use a file that sits beside the spec, copy it into the workdir first: fixture: {path: data.txt, from: data.txt}.` exactly 2 times

### Scenario: body_file reads the workdir on http and beside the spec on a mock
#### Given
- Fixture file `beside.txt` is created.
- Fixture file `http.atago.yaml` is created.
- Fixture file `mock.atago.yaml` is created.

#### Inputs
_Fixture `beside.txt`:_
```text
x
```
_Fixture `http.atago.yaml`:_
```text
version: "1"
suite: {name: http}
runners: {api: {type: http}}
scenarios:
  - name: http
    mock_servers: [{name: m, routes: [{method: POST, path: /y}]}]
    steps:
      - http: {runner: api, method: POST, path: "${m.url}/y", body_file: beside.txt}
```
_Fixture `mock.atago.yaml`:_
```text
version: "1"
suite: {name: mock}
runners: {api: {type: http}}
scenarios:
  - name: mock
    mock_servers: [{name: m, routes: [{method: GET, path: /x, body_file: made.txt}]}]
    steps:
      - fixture: {path: made.txt, content: x}
      - http: {runner: api, method: GET, path: "${m.url}/x"}
      - assert:
          status: 500
          body:
            contains:
              - "mock route body_file resolves a relative path against the spec's directory"
              - "mock route body_file reads beside the spec, not the workdir; commit the file next to the spec."
```
#### When
```shell
${atago} run http.atago.yaml
${atago} run mock.atago.yaml
```
#### Then
- after `${atago} run http.atago.yaml`:
  - exit code is `4`
  - stdout contains `http.body_file "beside.txt": no such file; http.body_file resolves a relative path against the scenario workdir`
- after `${atago} run mock.atago.yaml`:
  - exit code is `0`

## atago self-hosting / line selector
Source: `test/e2e/atago/line.atago.yaml`
### Scenario: line selector narrows stdout to a single 1-based line
#### When
```shell
printf '[\n  {"id":1}\n]\n'
```
#### Then
- stdout line `1` equals an exact value
- stdout line `2` contains `"id":1`
- stdout line `3` equals an exact value

### Scenario: a trailing newline does not add a phantom final line
#### When
```shell
printf 'only-line\n'
```
#### Then
- stdout line `1` equals an exact value

### Scenario: an out-of-range line fails the inner spec
#### Given
- Fixture file `oor.atago.yaml` is created.

#### Inputs
_Fixture `oor.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: line 5 of a one-line stream
    steps:
      - run:
          command: echo single
      - assert:
          stdout:
            line: 5
            equals: nope
```
#### When
```shell
${atago} run oor.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `out of range`

## atago self-hosting / stream text matchers fold CRLF
Source: `test/e2e/atago/line_endings.atago.yaml`
### Scenario: equals folds a CRLF body to its LF form
#### When
```shell
printf 'first\r\nsecond\r\n'
```
#### Then
- stdout equals an exact value

#### Expected output
_expected stdout:_
```text
first
second
```
### Scenario: equals tolerates the phantom trailing CRLF
#### When
```shell
printf 'only\r\n'
```
#### Then
- stdout equals an exact value

### Scenario: contains folds CRLF for a multi-line needle
#### When
```shell
printf 'alpha\r\nbeta\r\ngamma\r\n'
```
#### Then
- stdout contains `"alpha\nbeta"`

### Scenario: contains authored with CRLF matches LF-folded output
#### When
```shell
printf 'alpha\r\nbeta\r\n'
```
#### Then
- stdout contains `"alpha\r\nbeta"`

### Scenario: contains list every multi-line element folds
#### When
```shell
printf 'a\r\nb\r\nc\r\nd\r\n'
```
#### Then
- stdout contains `"a\nb"`, `"c\nd"`

### Scenario: matches anchors a line over CRLF with the multiline flag
#### When
```shell
printf 'hello\r\nworld\r\n'
```
#### Then
- stdout matches `/(?m)^world$/`

### Scenario: matches a literal newline in the pattern over CRLF
#### When
```shell
printf 'up\r\ndown\r\n'
```
#### Then
- stdout matches `/up\ndown/`

### Scenario: not_contains stays clear of an absent multi-line needle
#### When
```shell
printf 'red\r\ngreen\r\n'
```
#### Then
- stdout does not contain `"red\nblue"`

### Scenario: not_matches passes for an anchored line that is absent
#### When
```shell
printf 'north\r\nsouth\r\n'
```
#### Then
- stdout does not match `/(?m)^east$/`

### Scenario: the line selector strips the trailing CR
#### When
```shell
printf 'header\r\npayload\r\n'
```
#### Then
- stdout line `2` equals an exact value

### Scenario: json parses a CRLF-formatted document
#### When
```shell
printf '{\r\n"count":3\r\n}\r\n'
```
#### Then
- stdout at `$.count` equals `3`

### Scenario: folding does not make an absent multi-line needle match
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: an absent multi-line needle still fails
    steps:
      - run:
          shell: true
          command: printf 'one\r\ntwo\r\n'
      - assert:
          stdout:
            contains: "one\nMISSING"
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `was not present`

## atago self-hosting / line relations (#658)
Source: `test/e2e/atago/line_relations.atago.yaml`
### Scenario: sorted output is a permutation of the input
#### Inputs
_stdin for `sort`:_
```text
b
a
c
```
#### When
```shell
sort
```
#### Then
- exit code is `0`
- stdout has the same lines as the reference, in any order

### Scenario: two inputs that differ only in order produce the same lines
#### Inputs
_stdin for `sort`:_
```text
b
a
c
```
_stdin for `sort`:_
```text
c
b
a
```
#### When
```shell
sort
# capture ${first} from stdout
sort
```
#### Then
- after `sort`:
  - exit code is `0`
  - stdout has the same lines as the reference, in any order

### Scenario: output is a subset of a larger reference
#### Inputs
_stdin for `sort`:_
```text
b
a
```
#### When
```shell
sort
```
#### Then
- exit code is `0`
- stdout has only lines the reference also has

### Scenario: a duplicated line is not a subset of a reference that has it once
#### Given
- Fixture file `dup.atago.yaml` is created.

#### Inputs
_Fixture `dup.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: the same line twice
    steps:
      - run:
          command: sort
          stdin: "a\na\n"
      - assert:
          stdout:
            subset_of: "a\nb"
```
#### When
```shell
${atago} run dup.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `subset_of`

### Scenario: a failing relation names the missing and the unexpected lines
#### Given
- Fixture file `diff.atago.yaml` is created.

#### Inputs
_Fixture `diff.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: the output has one line the reference does not
    steps:
      - run:
          command: sort
          stdin: "delta\nalpha\n"
      - assert:
          stdout:
            permutation_of: "alpha\nbeta"
```
#### When
```shell
${atago} run diff.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `1 line missing from stdout: "beta"`, `1 line in stdout that the reference does not have: "delta"`

### Scenario: a relation against no lines at all is refused at load
#### Given
- Fixture file `empty.atago.yaml` is created.

#### Inputs
_Fixture `empty.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: compares against nothing
    steps:
      - run:
          command: sort
          stdin: "a\n"
      - assert:
          stdout:
            permutation_of: ""
```
#### When
```shell
${atago} run empty.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2312`, `compares against no lines`, `empty: true`

## atago self-hosting / list
Source: `test/e2e/atago/list.atago.yaml`
### Scenario: list surfaces suites, scenarios, tags, and gates
#### Given
- Fixture file `sample.atago.yaml` is created.

#### Inputs
_Fixture `sample.atago.yaml`:_
```text
version: "1"
suite:
  name: demo
scenarios:
  - name: tagged scenario
    tags: [smoke, fast]
    steps:
      - run: {command: "true"}
      - assert: {exit_code: 0}
  - name: gated scenario
    skip: {env: ATAGO_SKIP_DEMO}
    steps:
      - run: {shell: true, command: "echo hi > out.txt"}
      - assert: {file: {path: out.txt, exists: true}}
```
#### When
```shell
${atago} list sample.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `tagged scenario`, `smoke`, `skip:env=ATAGO_SKIP_DEMO`

### Scenario: list --json is a stable machine contract
#### Given
- Fixture file `sample.atago.yaml` is created.

#### Inputs
_Fixture `sample.atago.yaml`:_
```text
version: "1"
suite:
  name: demo
scenarios:
  - name: only scenario
    steps:
      - run: {command: "true"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} list --json sample.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.schema_version` equals `1`
- stdout at `$.scenarios[0].scenario` equals `only scenario`

### Scenario: list marks an expect_fail scenario
#### Given
- Fixture file `xfail.atago.yaml` is created.

#### Inputs
_Fixture `xfail.atago.yaml`:_
```text
version: "1"
suite:
  name: xfail
scenarios:
  - name: known bug
    expect_fail:
      reason: "upstream renders the wrong width"
      issue: "https://example.com/issues/42"
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
  - name: healthy
    steps:
      - run: {shell: true, command: "true"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} list xfail.atago.yaml
${atago} list --json xfail.atago.yaml
```
#### Then
- after `${atago} list xfail.atago.yaml`:
  - exit code is `0`
  - stdout contains `XFAIL`, `known bug`
- after `${atago} list --json xfail.atago.yaml`:
  - exit code is `0`
  - stdout at `$.scenarios[0].expect_fail.reason` equals `upstream renders the wrong width`; at `$.scenarios[0].expect_fail.issue` equals `https://example.com/issues/42`

### Scenario: a directory of .atago.yml specs is discovered by run and list
#### Given
- Fixture file `specs/greet.atago.yml` is created.
- Fixture file `specs/nested/more.atago.yml` is created.

#### Inputs
_Fixture `specs/greet.atago.yml`:_
```text
version: "1"
suite: {name: yml spelling}
scenarios:
  - name: found through the yml extension
    steps:
      - run: {command: "$${atago} version"}
      - assert: {exit_code: 0}
```
_Fixture `specs/nested/more.atago.yml`:_
```text
version: "1"
suite: {name: nested yml}
scenarios:
  - name: found one directory down
    steps:
      - run: {command: "$${atago} version"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} list specs
${atago} run specs
```
#### Then
- after `${atago} list specs`:
  - exit code is `0`
  - stdout contains `found through the yml extension`, `found one directory down`
- after `${atago} run specs`:
  - exit code is `0`
  - stdout contains `2 passed`

## atago self-hosting / loader rejects malformed specs
Source: `test/e2e/atago/loader_errors.atago.yaml`
### Scenario: an empty scenario list is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: []
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `must contain at least one scenario`

### Scenario: a wrong version string is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "9"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: echo}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `version must be "1"`

### Scenario: an unknown top-level field is rejected with its position
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenariosss: []
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `unknown field "scenariosss"`

### Scenario: a step that sets two actions is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
        fixture: {path: f, content: c}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `must set exactly one action`

### Scenario: a stream assertion with no matcher is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {stdout: {}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `must set at least one matcher`

### Scenario: combining equals with another matcher is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {stdout: {equals: hi, contains: h}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `cannot be combined with another matcher`

### Scenario: a line index below one is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {stdout: {line: 0, equals: x}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `line must be >= 1`

### Scenario: combining a line selector with json is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {stdout: {line: 1, json: [{path: "$.k", equals: 1}]}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `cannot be combined with json/yaml/snapshot`

### Scenario: a duplicate scenario name is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - {name: dup, steps: [{run: {command: echo}}]}
  - {name: dup, steps: [{run: {command: echo}}]}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `duplicate scenario name "dup"`

### Scenario: an empty run command is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: ""}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `run.command is required`

### Scenario: an unparseable timeout is rejected with an example
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: echo, timeout: "soon"}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `is not a valid duration`

### Scenario: a fixture with two content sources is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{fixture: {path: f, content: c, base64: "QQ=="}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `set only one of content, base64, from, or symlink`

### Scenario: an absolute changes glob is rejected as not workdir-relative
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {changes: {created: ["/etc/passwd"]}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `must be workdir-relative, not absolute`

### Scenario: the inline stdin form is a scalar, not a mapping key
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios: [{name: a, steps: [{run: {command: cat, stdin: {inline: hi}}}]}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `unknown key "inline"`

### Scenario: a wrong-typed exit_code is rejected with its position and excerpt
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert:
          exit_code: zero
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `[8:22]`, `exit_code must be an integer`, `exit_code: zero`

### Scenario: a missing target names the reason without syscall noise
#### When
```shell
${atago} run no-such-spec.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `cannot access "no-such-spec.atago.yaml": `
- stderr does not contain `stat no-such-spec`

### Scenario: an empty directory says how to create a first spec
#### When
```shell
mkdir specs
${atago} run specs
```
#### Then
- after `${atago} run specs`:
  - exit code is `3`
  - stderr contains `no *.atago.yaml`, `specs`, `atago init`

### Scenario: a cwd that traverses out of the workdir is refused before running
#### Given
- Fixture file `escape.atago.yaml` is created.
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `escape.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: runs somewhere else
    steps:
      - run:
          shell: true
          command: pwd
          cwd: "../../../.."
```
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: runs in a sub-directory
    steps:
      - run: {shell: true, command: "mkdir -p sub"}
      - run: {shell: true, command: "pwd", cwd: sub}
      - assert:
          exit_code: 0
          stdout:
            contains: sub
```
#### When
```shell
${atago} run escape.atago.yaml
${atago} run ok.atago.yaml
```
#### Then
- after `${atago} run escape.atago.yaml`:
  - exit code is `2`
  - stderr contains `run.cwd`, `escapes the scenario workdir`
- after `${atago} run ok.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: a gate with no condition is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    only: {}
    steps: [{run: {command: echo}}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `only must name a condition (os, env, or command)`

### Scenario: skip and only naming the same condition are rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    skip: {os: linux}
    only: {os: linux}
    steps: [{run: {command: echo}}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `skip.os and only.os both name`, `can never run anywhere`

### Scenario: gates naming different fields still load
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    skip: {os: windows}
    only: {command: "no-such-tool-zzz"}
    steps: [{run: {command: echo}}]
```
#### When
```shell
${atago} run ok.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 skipped`

### Scenario: an empty deterministic compare list is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps: [{run: {command: echo, deterministic: {compare: []}}}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `deterministic.compare must not be empty`

### Scenario: an empty-matching pattern under a count bound is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {stdout: {matches: "q*", max_count: 0}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `matches the empty string`

### Scenario: an empty-matching store capture is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - store: {name: v, from: {stdout: {matches: "[0-9]*"}}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `captures "" from any output`

### Scenario: an empty-matching scrub rule is rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scrub:
  - {pattern: "[0-9]*", placeholder: "<ID>"}
scenarios:
  - name: a
    steps: [{run: {command: echo}}]
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `matches between every byte`

### Scenario: matchers of one assert that contradict each other are rejected
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {stdout: {contains: [abc], not_contains: [abc]}}
  - name: b
    steps:
      - assert: {dir: {path: d, contains: [x], count: 0}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `contains and not_contains both list "abc"`, `count: 0 cannot hold together with contains`

### Scenario: a file assertion with no matcher names the size bounds too
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {file: {path: out.txt}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `assert.file: must set one of exists/executable/`, `/equals_file/size/min_size/max_size`

### Scenario: a file assertion with two whole-content matchers names them
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert: {file: {path: out.txt, exists: true, equals: x, snapshot: s.txt}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2104`, `equals/snapshot cannot be combined with another content matcher`

### Scenario: a list written where one value belongs names the key and the shape
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert:
          stdout:
            matches:
              - "^h"
              - "i$"
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `scenarios[0].steps[1].assert.stdout.matches: expected a string, not a list`, `"matches" takes a single value, not a list`, `one assert per pattern`

### Scenario: of several unknown keys the first one written is reported
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert:
          exit_cod: 0
          stdut: {contains: x}
          stderrr: {contains: y}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2005: [8:11] unknown field "exit_cod"`, `did you mean "exit_code"?`, does not contain `"stdut"`, `"stderrr"`

### Scenario: a mapping written where text belongs names the key too
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: x}
scenarios:
  - name: a
    steps:
      - run:
          command:
            bin: echo
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `"command" takes a single value, not a mapping`

## atago self-hosting / manifest
Source: `test/e2e/atago/manifest.atago.yaml`
### Scenario: manifest emits a stable JSON summary without running the spec
#### Given
- Fixture file `sample.atago.yaml` is created.

#### Inputs
_Fixture `sample.atago.yaml`:_
```text
version: "1"
suite:
  name: demo
secrets:
  - TOKEN
scenarios:
  - name: "greets ${who}"
    tags: [smoke]
    matrix:
      - { who: Alice }
      - { who: Bob }
    steps:
      - run:
          command: echo ${who}
      - assert:
          stdout:
            contains: ${who}
          file:
            path: out.txt
            exists: true
```
#### When
```shell
${atago} manifest sample.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.schema_version` equals `1`
- stdout at `$.specs[0].suite` equals `demo`
- stdout at `$.specs[0].secrets[0]` equals `TOKEN`
- stdout at `$.specs[0].scenarios` has length 2
- stdout at `$.specs[0].scenarios[0].vars.who` equals `Alice`
- stdout at `$.specs[0].scenarios[0].generates[0]` equals `out.txt`
- stdout at `$.specs[0].source.line` equals `3`
- stdout at `$.specs[0].scenarios[0].source.line` equals `7`
- stdout at `$.specs[0].scenarios[1].source.line` equals `7`
- stdout at `$.specs[0].scenarios[0].steps[0].source.line` equals `13`

### Scenario: manifest does not execute the spec's commands
#### Given
- Fixture file `side_effect.atago.yaml` is created.

#### Inputs
_Fixture `side_effect.atago.yaml`:_
```text
version: "1"
suite:
  name: side
scenarios:
  - name: would write a file
    steps:
      - run:
          shell: true
          command: touch executed.marker
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} manifest side_effect.atago.yaml
```
#### Then
- exit code is `0`
- file `executed.marker` does not exist

### Scenario: manifest carries the declarative fields of steps and runners
#### Given
- Fixture file `fields.atago.yaml` is created.

#### Inputs
_Fixture `fields.atago.yaml`:_
```text
version: "1"
suite:
  name: fields
runners:
  slowbox: {type: cmd, cwd: ./sub, timeout: 45s}
  jump: {type: ssh, host: "shell.example:2222", user: deploy, password: hunter2, insecure_host_key: true}
scenarios:
  - name: declarative knobs
    steps:
      - run:
          command: build-tool compile
          cwd: sub/dir
          timeout: 90s
          stdout_to: logs/build.log
          stderr_to: logs/build.err
```
#### When
```shell
${atago} manifest fields.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.specs[0].scenarios[0].steps[0].cwd` equals `sub/dir`; at `$.specs[0].scenarios[0].steps[0].timeout` equals `90s`; at `$.specs[0].scenarios[0].steps[0].stdout_to` equals `logs/build.log`; at `$.specs[0].scenarios[0].steps[0].stderr_to` equals `logs/build.err`; at `$.specs[0].runners[0].insecure_host_key` equals `true`; at `$.specs[0].runners[0].user` equals `deploy`; at `$.specs[0].runners[1].cwd` equals `./sub`; at `$.specs[0].runners[1].timeout` equals `45s`
- stdout does not contain `hunter2`

### Scenario: manifest describes the suite lifecycle outputs and the subject build
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `suitegen.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
subject:
  name: mytool
  artifact: bin/mytool
  build:
    command: "curl -s https://build.example/prebuilt > $${artifact}"
    shell: true
```
_Fixture `suitegen.atago.yaml`:_
```text
version: "1"
suite:
  name: suitegen
  setup:
    - run: {command: seed, stdout_to: build/seed.txt}
  teardown:
    - run: {command: audit, stdout_to: logs/suite-audit.log}
scenarios:
  - name: quiet
    steps:
      - run: {command: echo}
```
#### When
```shell
${atago} manifest suitegen.atago.yaml
${atago} explain suitegen.atago.yaml
```
#### Then
- after `${atago} manifest suitegen.atago.yaml`:
  - exit code is `0`
  - stdout at `$.specs[0].suite_generates[0]` equals `build/seed.txt`; at `$.specs[0].suite_generates[1]` equals `logs/suite-audit.log`; at `$.specs[0].subject.name` equals `mytool`; at `$.specs[0].subject.shell` equals `true`; at `$.specs[0].suite_security[0]` equals `shell execution enabled (subject build mytool): curl -s https://build.example/prebuilt > $${artifact}`
  - stdout contains `"project_path"`
- after `${atago} explain suitegen.atago.yaml`:
  - exit code is `0`
  - stdout contains `Subject under test: mytool (built by: curl -s https://build.example/prebuilt > $${artifact}, shell)`, `Suite generates:`, `build/seed.txt`, `network access (subject build mytool)`

### Scenario: an assert step carries the assertion, not only its target
#### Given
- Fixture file `strong.atago.yaml` is created.
- Fixture file `weak.atago.yaml` is created.

#### Inputs
_Fixture `strong.atago.yaml`:_
```text
version: "1"
suite: {name: same}
scenarios:
  - name: checks
    steps:
      - run: {command: echo hi}
      - assert:
          exit_code: 0
          stdout: {equals: "hi\n"}
```
_Fixture `weak.atago.yaml`:_
```text
version: "1"
suite: {name: same}
scenarios:
  - name: checks
    steps:
      - run: {command: echo hi}
      - assert:
          exit_code: {in: [0, 1, 2]}
          stdout: {not_contains: "zzz"}
```
#### When
```shell
${atago} manifest strong.atago.yaml
${atago} manifest weak.atago.yaml
```
#### Then
- after `${atago} manifest strong.atago.yaml`:
  - exit code is `0`
  - file `strong.json` contains `exit code is 0`, `stdout equals exact text`
- after `${atago} manifest weak.atago.yaml`:
  - exit code is `0`
  - file `weak.json` contains `exit code in [0, 1, 2]`, `stdout does not contain`
  - file `weak.json` does not contain `exit code is 0`, `stdout equals exact text`

#### Generated artifacts
- `strong.json`
- `weak.json`

### Scenario: explain and manifest substitute a matrix row into the step text
#### Given
- Fixture file `rows.atago.yaml` is created.

#### Inputs
_Fixture `rows.atago.yaml`:_
```text
version: "1"
suite: {name: rows}
scenarios:
  - name: greets $${who}
    matrix:
      - {who: alice}
      - {who: bob}
    steps:
      - run: {command: "echo $${who}"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} explain rows.atago.yaml
${atago} manifest rows.atago.yaml
```
#### Then
- after `${atago} explain rows.atago.yaml`:
  - exit code is `0`
  - stdout contains `echo alice`, `echo bob`, does not contain `echo ${who}`
- after `${atago} manifest rows.atago.yaml`:
  - exit code is `0`
  - stdout contains `"command": "echo alice"`, `"command": "echo bob"`, does not contain `"command": "echo ${who}"`
  - stdout at `$.specs[0].scenarios[0].vars.who` equals `alice`

## atago self-hosting / matrix scenarios
Source: `test/e2e/atago/matrix.atago.yaml`
### Scenario: matrix expands into one scenario per row
#### Given
- Fixture file `matrix.atago.yaml` is created.

#### Inputs
_Fixture `matrix.atago.yaml`:_
```text
version: "1"
suite:
  name: greetings
scenarios:
  - name: "greets ${who}"
    matrix:
      - { who: Alice }
      - { who: Bob }
    steps:
      - run:
          shell: true
          command: echo ${who}
      - assert:
          stdout:
            contains: ${who}
```
#### When
```shell
${atago} run --report junit matrix.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `name="greets Alice"`, `name="greets Bob"`

### Scenario: matrix without a templated name gets a deterministic suffix
#### Given
- Fixture file `suffix.atago.yaml` is created.

#### Inputs
_Fixture `suffix.atago.yaml`:_
```text
version: "1"
suite:
  name: suffixed
scenarios:
  - name: row
    matrix:
      - { n: "1" }
      - { n: "2" }
    steps:
      - run:
          shell: true
          command: echo ${n}
      - assert:
          stdout:
            contains: ${n}
```
#### When
```shell
${atago} run --report junit suffix.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `name="row [n=1]"`, `name="row [n=2]"`

### Scenario: escaped matrix name reference stays literal when row binds it
#### Given
- Fixture file `escaped-name.atago.yaml` is created.

#### Inputs
_Fixture `escaped-name.atago.yaml`:_
```text
version: "1"
suite:
  name: escaped name
scenarios:
  - name: "writes $$${who} verbatim"
    matrix:
      - { who: Alice }
      - { who: Bob }
    steps:
      - run:
          command: echo
```
#### When
```shell
${atago} run --report junit escaped-name.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `name="writes $$${who} verbatim [who=Alice]"`, `name="writes $$${who} verbatim [who=Bob]"`

### Scenario: stdout_to expands a matrix variable into the redirect target [who=alice]
#### When
```shell
printf hello-alice
```
#### Then
- exit code is `0`
- file `out-alice.txt` contains `hello-alice`

#### Generated artifacts
- `out-alice.txt`

### Scenario: stdout_to expands a matrix variable into the redirect target [who=bob]
#### When
```shell
printf hello-bob
```
#### Then
- exit code is `0`
- file `out-bob.txt` contains `hello-bob`

#### Generated artifacts
- `out-bob.txt`

## atago self-hosting / matrix expansion boundary values
Source: `test/e2e/atago/matrix_edges.atago.yaml`
### Scenario: each row substitutes into the scenario name
#### Given
- Fixture file `names.atago.yaml` is created.

#### Inputs
_Fixture `names.atago.yaml`:_
```text
version: "1"
suite: {name: names}
scenarios:
  - name: "case ${n}"
    matrix:
      - {n: "1"}
      - {n: "2"}
      - {n: "3"}
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json names.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].scenarios` has length 3; at `$.suites[0].scenarios[0].name` equals `case 1`; at `$.suites[0].scenarios[2].name` equals `case 3`

### Scenario: a row with several variables substitutes all of them
#### Given
- Fixture file `multi.atago.yaml` is created.

#### Inputs
_Fixture `multi.atago.yaml`:_
```text
version: "1"
suite: {name: multi}
scenarios:
  - name: "${who} speaks ${lang}"
    matrix:
      - {who: Alice, lang: en}
      - {who: Bob, lang: fr}
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json multi.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].scenarios[0].name` equals `Alice speaks en`; at `$.suites[0].scenarios[1].name` equals `Bob speaks fr`

### Scenario: a single-row matrix expands to exactly one scenario
#### Given
- Fixture file `single.atago.yaml` is created.

#### Inputs
_Fixture `single.atago.yaml`:_
```text
version: "1"
suite: {name: single}
scenarios:
  - name: "only ${k}"
    matrix:
      - {k: solo}
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --ci --report json single.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].scenarios` has length 1; at `$.suites[0].scenarios[0].name` equals `only solo`

### Scenario: an empty matrix row list is a load-time error
#### Given
- Fixture file `emptymx.atago.yaml` is created.

#### Inputs
_Fixture `emptymx.atago.yaml`:_
```text
version: "1"
suite: {name: emptymx}
scenarios:
  - name: "e ${n}"
    matrix: []
    steps: [{run: {shell: true, command: "exit 0"}}]
```
#### When
```shell
${atago} run emptymx.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `ATG2202: `, `matrix must contain at least one row`

### Scenario: rows that expand to the same name are rejected as duplicates
#### Given
- Fixture file `dupmx.atago.yaml` is created.

#### Inputs
_Fixture `dupmx.atago.yaml`:_
```text
version: "1"
suite: {name: dupmx}
scenarios:
  - name: "dup ${n}"
    matrix:
      - {n: same}
      - {n: same}
    steps: [{run: {shell: true, command: "exit 0"}}]
```
#### When
```shell
${atago} run dupmx.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `duplicate scenario name "dup same"`

### Scenario: a row that leaves a referenced name unbound is a load-time error
#### Given
- Fixture file `unbound.atago.yaml` is created.
- Fixture file `escaped.atago.yaml` is created.

#### Inputs
_Fixture `unbound.atago.yaml`:_
```text
version: "1"
suite: {name: unbound}
scenarios:
  - name: "greets ${who}"
    matrix:
      - {who: Alice}
      - {name: Bob}
    steps: [{run: {shell: true, command: "exit 0"}}]
```
_Fixture `escaped.atago.yaml`:_
```text
version: "1"
suite: {name: escaped}
scenarios:
  - name: "writes $$${who} verbatim ${n}"
    matrix:
      - {n: "1"}
    steps: [{run: {shell: true, command: "exit 0"}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run unbound.atago.yaml
${atago} run --ci --report json escaped.atago.yaml
```
#### Then
- after `${atago} run unbound.atago.yaml`:
  - exit code is `2`
  - stderr contains `ATG2403: `, `does not bind ${who}`
- after `${atago} run --ci --report json escaped.atago.yaml`:
  - exit code is `0`
  - stdout at `$.suites[0].scenarios[0].name` equals `writes $$${who} verbatim 1`

## atago self-hosting / mock http server (offline API-client testing)
Source: `test/e2e/atago/mock_server.atago.yaml`
### Scenario: count, header, and body-json asserts pass against a real client
#### Given
- Stub HTTP server `api` serves 1 canned route(s) at `${api.url}` and records every request (#24).
- Fixture file `client.atago.yaml` is created.

#### Inputs
_Fixture `client.atago.yaml`:_
```text
version: "1"
suite:
  name: client
runners:
  api:
    type: http
    base_url: ${api.url}
scenarios:
  - name: post a report
    steps:
      - http:
          runner: api
          method: POST
          path: /v1/reports
          header: { Authorization: "Bearer tok-123" }
          json: { title: "report" }
      - assert:
          status: 201
```
#### When
```shell
${atago} run client.atago.yaml
```
#### Then
- exit code is `0`
- mock `api` received `POST /v1/reports` exactly 1 time(s)

### Scenario: a route payload can name its own server
#### Given
- Stub HTTP server `api` serves 2 canned route(s) at `${api.url}` and records every request (#24).
- Fixture file `client.atago.yaml` is created.

#### Inputs
_Fixture `client.atago.yaml`:_
```text
version: "1"
suite:
  name: client
runners:
  api:
    type: http
    base_url: ${api.url}
scenarios:
  - name: follow the links
    steps:
      - http: { runner: api, method: GET, path: /v1/items }
      - assert:
          status: 200
          body:
            json:
              - { path: "$.items[0].thumb", equals: "${api.url}/img/1.png" }
              - { path: "$.next", equals: "${api.url}/v1/items?page=2" }
              - { path: "$.items[0].id", equals: 1 }
      - http: { runner: api, method: GET, path: /v1/where }
      - assert:
… (truncated, 2 more lines)
```
#### When
```shell
${atago} run client.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: a query matcher checks the parameters the client sent
#### Given
- Stub HTTP server `api` serves 1 canned route(s) at `${api.url}` and records every request (#24).
- Fixture file `client.atago.yaml` is created.

#### Inputs
_Fixture `client.atago.yaml`:_
```text
version: "1"
suite:
  name: client
runners:
  api:
    type: http
    base_url: ${api.url}
scenarios:
  - name: search
    steps:
      - http: { runner: api, method: GET, path: "/v1/search?q=rust%20lang&limit=5" }
      - assert: { status: 200 }
```
#### When
```shell
${atago} run client.atago.yaml
```
#### Then
- exit code is `0`
- mock `api` received `/v1/search` exactly 1 time(s)
- mock `api` received `/v1/search`

### Scenario: where filters which requests count and min/max bound them
#### Given
- Stub HTTP server `api` serves 1 canned route(s) at `${api.url}` and records every request (#24).
- Fixture file `client.atago.yaml` is created.

#### Inputs
_Fixture `client.atago.yaml`:_
```text
version: "1"
suite:
  name: client
runners:
  api:
    type: http
    base_url: ${api.url}
scenarios:
  - name: open o1 twice with read-ahead in between
    steps:
      - http: { runner: api, method: POST, path: "/api/notes/show?via=open", json: { noteId: o1 } }
      - http: { runner: api, method: POST, path: "/api/notes/show?via=ahead", json: { noteId: o2 } }
      - http: { runner: api, method: POST, path: "/api/notes/show?via=open", json: { noteId: o1 } }
      - http: { runner: api, method: POST, path: "/api/notes/show?via=ahead", json: { noteId: o3 } }
      - assert: { status: 200 }
```
#### When
```shell
${atago} run client.atago.yaml
```
#### Then
- exit code is `0`
- mock `api` received `/api/notes/show` where body exactly 2 time(s)
- mock `api` received `/api/notes/show` where query via exactly 2 time(s)
- mock `api` received `/api/notes/show` between 2 and 4 times
- mock `api` received `/api/notes/show` where body exactly 0 time(s)

### Scenario: an invalid where filter fails instead of matching nothing
#### Given
- Fixture file `literal.atago.yaml` is created.
- Fixture file `expanded.atago.yaml` is created.

#### Inputs
_Fixture `literal.atago.yaml`:_
```text
version: "1"
suite: {name: literal}
scenarios:
  - name: bad path
    mock_servers:
      - name: api
        routes:
          - { method: POST, path: /x, json: { ok: true } }
    steps:
      - assert:
          mock:
            name: api
            count: 0
            where: { body: { json: { path: "$[", equals: 7 } } }
```
_Fixture `expanded.atago.yaml`:_
```text
version: "1"
suite: {name: expanded}
runners:
  api: {type: http, base_url: "${api.url}"}
scenarios:
  - name: bad path from a variable
    mock_servers:
      - name: api
        routes:
          - { method: POST, path: /x, json: { ok: true } }
    steps:
      - run: {shell: true, command: "printf '['"}
      - store: {name: brk, from: {stdout: {trim: true}}}
      - http: { runner: api, method: POST, path: /x, json: { id: 7 } }
      - assert:
          mock:
            name: api
            count: 0
            where: { body: { json: { path: "$.id${brk}", equals: 7 } } }
```
#### When
```shell
${atago} run literal.atago.yaml
${atago} run expanded.atago.yaml
```
#### Then
- after `${atago} run literal.atago.yaml`:
  - exit code is `2`
  - stderr contains `path "$[" is not a valid JSON path`
- after `${atago} run expanded.atago.yaml`:
  - exit code is `1`
  - stdout contains `the where filter cannot be evaluated`

### Scenario: a body check on a body larger than the capture limit fails
_skipped on Windows_
#### Given
- Fixture file `big.atago.yaml` is created.

#### Inputs
_Fixture `big.atago.yaml`:_
```text
version: "1"
suite: {name: big}
runners:
  api: {type: http, base_url: "${api.url}"}
scenarios:
  - name: marker past 8 MiB
    mock_servers:
      - name: api
        routes:
          - { method: POST, path: /upload, status: 204 }
    steps:
      - run: {shell: true, command: "head -c 8388608 /dev/zero | tr '\\0' a > big.txt && printf FORBIDDEN >> big.txt"}
      - http: { runner: api, method: POST, path: /upload, body_file: big.txt }
      - assert:
          mock:
            name: api
            path: /upload
            body: { not_contains: FORBIDDEN }
```
#### When
```shell
${atago} run big.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `larger than the 8 MiB atago keeps of a request body`

### Scenario: a failing where count marks the requests that matched
#### Given
- Fixture file `outer.atago.yaml` is created.

#### Inputs
_Fixture `outer.atago.yaml`:_
```text
version: "1"
suite:
  name: outer
runners:
  api:
    type: http
    base_url: ${api.url}
scenarios:
  - name: one o1 and one read-ahead
    mock_servers:
      - name: api
        routes:
          - { method: POST, path: /api/notes/show, json: { id: any } }
    steps:
      - http: { runner: api, method: POST, path: /api/notes/show, json: { noteId: o1 } }
      - http: { runner: api, method: POST, path: /api/notes/show, json: { noteId: o2 } }
      - assert:
          mock:
            name: api
            path: /api/notes/show
… (truncated, 4 more lines)
```
#### When
```shell
${atago} run outer.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `at least 2 requests for /api/notes/show where body`, `1 matching of 2 recorded`, `1: POST /api/notes/show -> 200 (matched)`
- stdout does not contain `2: POST /api/notes/show -> 200 (matched)`

### Scenario: contradictory mock count bounds are load-time errors
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: bounds
    mock_servers:
      - name: api
        routes: [{method: GET, path: /}]
    steps:
      - run: {command: echo hi}
      - assert:
          mock: {name: api, count: 1, min_count: 1}
      - assert:
          mock: {name: api, max_count: 0, body: {contains: x}}
      - assert:
          mock: {name: api, where: {}}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `count is the exact form; use min_count/max_count for a range`, `max_count: 0 cannot be combined with header/query/body matchers`, `where must set at least one of header, query, or body`

### Scenario: a failing count summarizes the recorded requests
#### Given
- Stub HTTP server `stub` serves 1 canned route(s) at `${stub.url}` and records every request (#24).
- Fixture file `outer.atago.yaml` is created.

#### Inputs
_Fixture `outer.atago.yaml`:_
```text
version: "1"
suite:
  name: outer
runners:
  api:
    type: http
    base_url: ${stub.url}
scenarios:
  - name: wrong path then failing count
    mock_servers:
      - name: inner
        routes:
          - method: GET
            path: /right
    steps:
      - http:
          runner: api
          method: GET
          path: /wrong
      - assert:
… (truncated, 6 more lines)
```
#### When
```shell
${atago} run outer.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `1 request for /right`, `0 matching of 0 recorded`

### Scenario: an unknown mock name in an assert is a load-time error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: wrong name
    mock_servers:
      - name: api
        routes: [{method: GET, path: /}]
    steps:
      - run: {command: echo hi}
      - assert:
          mock: {name: apo, count: 1}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `not a declared mock server (declared: api)`

### Scenario: a route that can never answer is a load-time error
#### Given
- Fixture file `dead.atago.yaml` is created.
- Fixture file `query.atago.yaml` is created.

#### Inputs
_Fixture `dead.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: two routes for one pair
    mock_servers:
      - name: api
        routes:
          - {method: GET, path: /ping, status: 200, body: first}
          - {method: get, path: /ping, status: 500, body: second}
    steps:
      - run: {command: echo hi}
```
_Fixture `query.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: a route declaring a query
    mock_servers:
      - name: api
        routes:
          - {method: GET, path: "/search?q=x", status: 200, body: hit}
    steps:
      - run: {command: echo hi}
```
#### When
```shell
${atago} run dead.atago.yaml
${atago} run query.atago.yaml
```
#### Then
- after `${atago} run dead.atago.yaml`:
  - exit code is `2`
  - stderr contains `duplicate route GET /ping`
- after `${atago} run query.atago.yaml`:
  - exit code is `2`
  - stderr contains `must not contain a query string`

### Scenario: a Host header and json null reach the wire
#### Given
- Stub HTTP server `api` serves 2 canned route(s) at `${api.url}` and records every request (#24).
- Fixture file `client.atago.yaml` is created.

#### Inputs
_Fixture `client.atago.yaml`:_
```text
version: "1"
suite:
  name: client
runners:
  api:
    type: http
    base_url: ${api.url}
scenarios:
  - name: send null to a virtual host
    steps:
      - http:
          runner: api
          method: POST
          path: /v1/reset
          header: { Host: tenant.example }
          json: null
      - assert:
          status: 204
      - http:
          runner: api
… (truncated, 6 more lines)
```
#### When
```shell
${atago} run client.atago.yaml
```
#### Then
- exit code is `0`
- mock `api` received `/v1/reset` exactly 1 time(s)
- mock `api` received `/v1/reset`

## atago self-hosting / combined stream matchers
Source: `test/e2e/atago/multi_matcher.atago.yaml`
### Scenario: contains and not_contains hold together
#### When
```shell
echo "hello world"
```
#### Then
- stdout contains `hello`, does not contain `goodbye`

### Scenario: matches and not_matches hold together
#### When
```shell
echo "release 1.2.3"
```
#### Then
- stdout matches `/[0-9]+\.[0-9]+\.[0-9]+/`, does not match `/(?i)error/`

### Scenario: all four text matchers compose
#### When
```shell
echo "Alice and Bob"
```
#### Then
- stdout contains `Alice`, `Bob`, does not contain `Carol`, matches `/A.+e/`, does not match `/Dave/`

### Scenario: a combined matcher composes with a line selector
#### When
```shell
printf 'first line\nsecond line\n'
```
#### Then
- stdout line `2` contains `second`, does not contain `first`

### Scenario: a failing member fails the inner spec and names the offender
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: contains holds but not_contains does not
    steps:
      - run:
          command: echo "hello goodbye"
      - assert:
          stdout:
            contains: hello
            not_contains: goodbye
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `goodbye`, does not contain `internal error`

### Scenario: mixing a whole-stream matcher with a text matcher is a load error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: equals cannot combine
    steps:
      - run:
          command: echo hi
      - assert:
          stdout:
            equals: hi
            contains: h
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `cannot be combined with another matcher`

## atago self-hosting / not_equals matcher
Source: `test/e2e/atago/not_equals.atago.yaml`
### Scenario: not_equals passes when stdout differs from the given text
#### When
```shell
echo Bob
```
#### Then
- stdout does not equal an exact value

### Scenario: not_equals is trailing-newline tolerant like equals
#### When
```shell
echo hello
```
#### Then
- stdout does not equal an exact value

### Scenario: not_equals composes with a line selector
#### When
```shell
printf 'first\nsecond\n'
```
#### Then
- stdout line `2` does not equal an exact value

### Scenario: not_equals fails the inner spec when the text matches exactly
#### Given
- Fixture file `ne.atago.yaml` is created.

#### Inputs
_Fixture `ne.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: stdout equals the forbidden text
    steps:
      - run:
          command: echo same
      - assert:
          stdout:
            not_equals: same
```
#### When
```shell
${atago} run ne.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `unexpectedly equaled`

## atago self-hosting / observing_proxy
Source: `test/e2e/atago/observing_proxy.atago.yaml`
### Scenario: observing_proxy succeeds through the CLI
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: observe requests to a live upstream
  setup:
    - mock_server:
        name: backend
        routes:
          - {method: POST, path: /api/notes, status: 201, json: {accepted: true}, header: {X-Upstream: original}}
    - mock_server: {name: shared_proxy, upstream: "${backend.url}"}
runners: {api: {type: http}}
scenarios:
  - name: filter foreground requests while forwarding background requests
    mock_servers:
      - {name: observe, upstream: "${backend.url}"}
    steps:
      - http:
          runner: api
          method: POST
          path: "${observe.url}/api/notes?mode=background"
          header: {Authorization: Bearer token}
… (truncated, 27 more lines)
```
#### When
```shell
${atago} run --report json inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: an expanded remote upstream is refused before requests run
#### Given
- Fixture file `remote.atago.yaml` is created.

#### Inputs
_Fixture `remote.atago.yaml`:_
```text
version: "1"
suite: {name: blocked upstream}
scenarios:
  - name: remote
    matrix: [{up: "http://203.0.113.1"}]
    mock_servers:
      - {name: observe, upstream: "${up}"}
    steps:
      - run:
          command: >-
            ${atago} version
```
#### When
```shell
${atago} run --report console remote.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `remote.atago.yaml:7:`, `not loopback`, `allow_remote: true`

### Scenario: a literal remote upstream is refused at load time
#### Given
- Fixture file `remote.atago.yaml` is created.

#### Inputs
_Fixture `remote.atago.yaml`:_
```text
version: "1"
suite: {name: blocked upstream}
scenarios:
  - name: remote
    mock_servers:
      - {name: observe, upstream: "http://203.0.113.1"}
    steps:
      - run:
          command: >-
            ${atago} version
```
#### When
```shell
${atago} run remote.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `not loopback`, `line 6, column`

### Scenario: service readiness can supply the upstream URL
_skipped on Windows_
#### Given
- Fixture file `service.atago.yaml` is created.

#### Inputs
_Fixture `service.atago.yaml`:_
```text
version: "1"
suite: {name: service address}
runners: {api: {type: http}}
scenarios:
  - name: ready address
    mock_servers:
      - {name: observe, upstream: "${service}"}
      - name: backend
        routes: [{method: GET, path: /ping, body: pong}]
    services:
      - name: publisher
        shell: true
        command: "printf '%s' '${backend.url}' > address; sleep 30"
        ready: {file: address, store: service, timeout: 5s}
    steps:
      - http: {runner: api, method: GET, path: "${observe.url}/ping"}
      - assert: {status: 200, body: {equals: pong}}
      - assert: {mock: {name: observe, count: 1}}
```
#### When
```shell
${atago} run --report json service.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

## atago self-hosting / parallel
Source: `test/e2e/atago/parallel.atago.yaml`
### Scenario: parallel run passes and stays deterministic
#### Given
- Fixture file `many.atago.yaml` is created.

#### Inputs
_Fixture `many.atago.yaml`:_
```text
version: "1"
suite:
  name: many
scenarios:
  - name: a
    steps: [{run: {shell: true, command: echo a}}, {assert: {stdout: {contains: a}}}]
  - name: b
    steps: [{run: {shell: true, command: echo b}}, {assert: {stdout: {contains: b}}}]
  - name: c
    steps: [{run: {shell: true, command: echo c}}, {assert: {stdout: {contains: c}}}]
```
#### When
```shell
${atago} run --parallel 3 many.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `3 passed`

### Scenario: fail-fast stops after the first failure
#### Given
- Fixture file `ff.atago.yaml` is created.

#### Inputs
_Fixture `ff.atago.yaml`:_
```text
version: "1"
suite:
  name: ff
scenarios:
  - name: boom
    steps: [{run: {shell: true, command: "exit 1"}}, {assert: {exit_code: 0}}]
  - name: never
    steps: [{run: {shell: true, command: echo hi}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --parallel 1 --fail-fast ff.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `1 skipped`

### Scenario: scenario-scoped services stay isolated under parallel workers
_skipped on Windows_
#### Given
- Fixture file `par-svc.atago.yaml` is created.

#### Inputs
_Fixture `par-svc.atago.yaml`:_
```text
version: "1"
suite:
  name: par-svc
scenarios:
  - name: one
    services:
      - name: peer1
        shell: true
        command: 'echo token-1 > addr.txt; sleep 30'
        ready: {file: addr.txt, store: tok, timeout: 5s}
    steps:
      - run: {shell: true, command: "echo got ${tok}"}
      - assert: {exit_code: 0, stdout: {contains: got token-1}}
  - name: two
    services:
      - name: peer2
        shell: true
        command: 'echo token-2 > addr.txt; sleep 30'
        ready: {file: addr.txt, store: tok, timeout: 5s}
    steps:
… (truncated, 11 more lines)
```
#### When
```shell
${atago} run --parallel 3 par-svc.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `3 passed`

## atago self-hosting / forward-slash spec paths resolve on every OS
Source: `test/e2e/atago/paths_portable.atago.yaml`
### Scenario: stdout_to creates a nested parent directory
#### When
```shell
echo produced
```
#### Then
- exit code is `0`
- file `out/logs/result.txt` contains `produced`

#### Generated artifacts
- `out/logs/result.txt`

### Scenario: stderr_to creates its own nested parent directory
#### When
```shell
echo oops 1>&2
```
#### Then
- exit code is `0`
- file `errs/deep/err.txt` contains `oops`

#### Generated artifacts
- `errs/deep/err.txt`

### Scenario: a fixture at a nested forward-slash path is created and addressable
#### Given
- Fixture file `data/config/app.json` is created.

#### Inputs
_Fixture `data/config/app.json`:_
```text
{"k":1}
```
#### Then
- file `data/config/app.json` at `$.k` equals `1`

### Scenario: a file assert reaches a deeply nested fixture by forward-slash path
#### Given
- Fixture file `a/b/c/leaf.txt` is created.

#### Inputs
_Fixture `a/b/c/leaf.txt`:_
```text
at the bottom
```
#### Then
- file `a/b/c/leaf.txt` contains `at the bottom`

### Scenario: a dir assert addresses a nested tree and child by forward-slash path
#### Given
- Fixture file `pkg/mod/one.go` is created.
- Fixture file `pkg/mod/two.go` is created.
- Fixture file `pkg/mod/sub/three.go` is created.

#### Inputs
_Fixture `pkg/mod/one.go`:_
```text
package mod
```
_Fixture `pkg/mod/two.go`:_
```text
package mod
```
_Fixture `pkg/mod/sub/three.go`:_
```text
package sub
```
#### Then
- dir `pkg/mod` exists, contains `one.go`, contains `two.go`, contains `sub/three.go`, does not contain `missing.go`

### Scenario: equals_file compares two files addressed by forward-slash paths
#### Given
- Fixture file `golden/expected.bin` is created.
- Fixture file `build/actual.bin` is created.

#### Then
- file `build/actual.bin` is byte-identical to `golden/expected.bin`

### Scenario: a redirect path may not escape the workdir via a nested traversal
#### Given
- Fixture file `probe.atago.yaml` is created.

#### Inputs
_Fixture `probe.atago.yaml`:_
```text
version: "1"
suite:
  name: escape
scenarios:
  - name: nested traversal is rejected
    steps:
      - run:
          shell: true
          command: echo x
          stdout_to: sub/../../escape.txt
```
#### When
```shell
${atago} run probe.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `escapes the scenario workdir`

## atago self-hosting / pdf assertion
Source: `test/e2e/atago/pdf.atago.yaml`
### Scenario: pdf assertions cover page count, metadata, and text
#### Given
- Fixture file `report.pdf` is created.

#### Inputs
_Fixture `report.pdf`:_
```text
%PDF-1.4
1 0 obj
<< /Type /Catalog /Pages 2 0 R >>
endobj
2 0 obj
<< /Type /Pages /Kids [3 0 R] /Count 1 >>
endobj
3 0 obj
<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R >>
endobj
4 0 obj
<< /Length 46 >>
stream
BT /F1 24 Tf 72 700 Td (Hello atago report) Tj ET
endstream
endobj
6 0 obj
<< /Title (Quarterly Report) /Author (atago) >>
endobj
trailer
… (truncated, 2 more lines)
```
#### Then
- pdf `report.pdf` 1 page, >= 1 page, <= 3 pages, author contains `atago`, title contains `Quarterly`, text contains `Hello atago report`

#### Generated artifacts
- `report.pdf`

### Scenario: a non-pdf file fails the pdf target
#### Given
- Fixture file `notpdf.txt` is created.

#### Inputs
_Fixture `notpdf.txt`:_
```text
just text
```
#### When
```shell
${atago} version
```
#### Then
- exit code is `0`

### Scenario: metadata is found inside a compressed object stream
#### Given
- Fixture file `objstm.atago.yaml` is created.

#### Inputs
_Fixture `objstm.atago.yaml`:_
```text
version: "1"
suite: {name: objstm}
scenarios:
  - name: the title lives in a Flate-compressed object stream
    steps:
      - fixture:
          path: compressed.pdf
          base64: JVBERi0xLjUKMSAwIG9iago8PCAvVHlwZSAvUGFnZSA+PgplbmRvYmoKMiAwIG9iago8PCAvVHlwZSAvT2JqU3RtIC9OIDEgL0ZpcnN0IDAgL0ZpbHRlciAvRmxhdGVEZWNvZGUgL0xlbmd0aCA1MCA+PgpzdHJlYW0KeJyzsdEPySzJSdVwzs8tKEotLk5NUQALaOo7lpZk5BdpBJcUpSbmKkB4mnZ2AMDhEaAKZW5kc3RyZWFtCmVuZG9iagp0cmFpbGVyCjw8IC9Sb290IDEgMCBSID4+CiUlRU9GCg==
      - run: {command: echo produced}
      - assert:
          pdf:
            path: compressed.pdf
            metadata:
              title: Compressed Title
              author: Stream Author
```
#### When
```shell
${atago} run objstm.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASSED`

### Scenario: a wrong expectation still fails against compressed metadata
#### Given
- Fixture file `wrongmeta.atago.yaml` is created.

#### Inputs
_Fixture `wrongmeta.atago.yaml`:_
```text
version: "1"
suite: {name: wrongmeta}
scenarios:
  - name: the title is not what the spec claims
    steps:
      - fixture:
          path: compressed.pdf
          base64: JVBERi0xLjUKMSAwIG9iago8PCAvVHlwZSAvUGFnZSA+PgplbmRvYmoKMiAwIG9iago8PCAvVHlwZSAvT2JqU3RtIC9OIDEgL0ZpcnN0IDAgL0ZpbHRlciAvRmxhdGVEZWNvZGUgL0xlbmd0aCA1MCA+PgpzdHJlYW0KeJyzsdEPySzJSdVwzs8tKEotLk5NUQALaOo7lpZk5BdpBJcUpSbmKkB4mnZ2AMDhEaAKZW5kc3RyZWFtCmVuZG9iagp0cmFpbGVyCjw8IC9Sb290IDEgMCBSID4+CiUlRU9GCg==
      - run: {command: echo produced}
      - assert:
          pdf:
            path: compressed.pdf
            metadata:
              title: Not This Title
```
#### When
```shell
${atago} run wrongmeta.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `Compressed Title`

### Scenario: a stream that ends without a newline does not swallow the next object
#### Given
- Fixture file `nonewline.atago.yaml` is created.

#### Inputs
_Fixture `nonewline.atago.yaml`:_
```text
version: "1"
suite: {name: nonewline}
scenarios:
  - name: both pages contribute their text
    steps:
      - fixture:
          path: two-pages.pdf
          base64: JVBERi0xLjUKMSAwIG9iago8PCAvVHlwZSAvUGFnZSA+PgplbmRvYmoKMiAwIG9iago8PCAvRmlsdGVyIC9GbGF0ZURlY29kZSA+PgpzdHJlYW0KeJxzClHQcMssKi5RKEhMT1Uozy9KKdZUCMlScA0BAHn8CLNlbmRzdHJlYW0KZW5kb2JqCjMgMCBvYmoKPDwgL1R5cGUgL1BhZ2UgPj4KZW5kb2JqCjQgMCBvYmoKPDwgL0ZpbHRlciAvRmxhdGVEZWNvZGUgPj4Kc3RyZWFtCniccwpR0AhOTc7PS1EoSExPVSjPL0op1lQIyVJwDQEAgxUJBwplbmRzdHJlYW0KZW5kb2JqCnRyYWlsZXIKPDwgL1Jvb3QgMSAwIFIgPj4KJSVFT0YK
      - run: {command: echo produced}
      - assert:
          pdf:
            path: two-pages.pdf
            pages: 2
      - assert:
          pdf:
            path: two-pages.pdf
            text:
              contains: ["First 
… (truncated)
```
#### When
```shell
${atago} run nonewline.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASSED`

### Scenario: page count and text come from the document structure
#### Given
- Fixture file `drawn.pdf` is created.

#### Inputs
_Fixture `drawn.pdf`:_
```text
%PDF-1.4
1 0 obj
<< /Type /Catalog /Pages 2 0 R >>
endobj
2 0 obj
<< /Type /Pages /Kids [3 0 R] /Count 1 >>
endobj
3 0 obj
<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>
endobj
4 0 obj
<< /Length 53 >>
stream
BT /F1 12 Tf (/Type /Page) Tj (not drawn) /F2 9 Tf ET
endstream
endobj
trailer
<< /Root 1 0 R >>
%%EOF
```
#### Then
- pdf `drawn.pdf` 1 page, text contains `/Type /Page`, does not contain `not drawn`

#### Generated artifacts
- `drawn.pdf`

## atago self-hosting / peak_rss
Source: `test/e2e/atago/peak_rss.atago.yaml`
### Scenario: peak_rss succeeds through the CLI
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: peak resident memory
scenarios:
  - name: bound a local process without sampling
    steps:
      - run:
          command: echo memory
          shell: true
          max_rss: 1073741824
      - assert: {exit_code: 0}
  - name: bound a terminal process
    skip: {os: windows}
    steps:
      - pty:
          command: cat
          max_rss: 1073741824
          session:
            - send: {key: ctrl-d}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run --report json inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: a one-byte budget fails with the measured RSS
_only on Linux_
#### Given
- Fixture file `check.atago.yaml` is created.

#### Inputs
_Fixture `check.atago.yaml`:_
```text
version: "1"
suite: {name: tiny budget}
scenarios:
  - name: cannot fit
    steps:
      - run:
          command: >-
            ${atago} version
          max_rss: 1
```
#### When
```shell
${atago} run --report console check.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `assert peak RSS`, `at most 1 bytes`

## atago self-hosting / directory manifest
Source: `test/e2e/atago/project_manifest.atago.yaml`
### Scenario: a manifest applies to a spec nested below it
_skipped on Windows_
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `corpus/golden.txt` is created.
- Fixture file `deep/nested/inner.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
env:
  PROJECT_WIDE: from-manifest
fixtures_dir: corpus
```
_Fixture `corpus/golden.txt`:_
```text
committed corpus
```
_Fixture `deep/nested/inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: reads the manifest env and the fixture corpus
    steps:
      - run:
          shell: true
          command: "echo v=$PROJECT_WIDE && cat $${fixtures}/golden.txt"
      - assert:
          stdout:
            contains:
              - "v=from-manifest"
              - "committed corpus"
```
#### When
```shell
${atago} run deep/nested/inner.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: the nearest manifest wins
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `deep/atago.project.yaml` is created.
- Fixture file `deep/spec.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
env:
  WHICH: outer
```
_Fixture `deep/atago.project.yaml`:_
```text
env:
  WHICH: inner
```
_Fixture `deep/spec.atago.yaml`:_
```text
version: "1"
suite:
  name: nearest
scenarios:
  - name: reads the nearer manifest
    steps:
      - run:
          shell: true
          command: "echo which=$WHICH"
      - assert:
          stdout:
            contains: "which=inner"
```
#### When
```shell
${atago} run deep/spec.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: a spec's own values beat the manifest
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
env:
  SHARED: manifest
  ONLY_HERE: yes
defaults:
  run:
    shell: true
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: precedence
  env:
    SHARED: spec
scenarios:
  - name: the spec wins per key, and inherits the rest
    steps:
      - run:
          command: "echo shared=$SHARED only=$ONLY_HERE"
      - assert:
          stdout:
            contains: "shared=spec only=yes"
```
#### When
```shell
${atago} run spec.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: specdir points at the spec's own directory
_skipped on Windows_
#### Given
- Fixture file `sub/marker.txt` is created.
- Fixture file `sub/spec.atago.yaml` is created.

#### Inputs
_Fixture `sub/marker.txt`:_
```text
beside the spec
```
_Fixture `sub/spec.atago.yaml`:_
```text
version: "1"
suite:
  name: specdir
scenarios:
  - name: reads a file beside itself
    steps:
      - run:
          shell: true
          command: "cat $${specdir}/marker.txt"
      - assert:
          stdout:
            contains: "beside the spec"
```
#### When
```shell
${atago} run sub/spec.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: explain names the manifest that applied
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `corpus/keep.txt` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
env:
  SHOWN: yes
fixtures_dir: corpus
```
_Fixture `corpus/keep.txt`:_
```text
x
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: shown
scenarios:
  - name: one
    steps:
      - run:
          command: echo hi
```
#### When
```shell
${atago} explain spec.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `Project manifest:`, `atago.project.yaml`, `Fixtures ($${fixtures}):`

### Scenario: a manifest pointing at a missing fixtures dir fails to load
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
fixtures_dir: not-there
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: one
    steps:
      - run:
          command: echo hi
```
#### When
```shell
${atago} run spec.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `fixtures_dir "not-there" does not exist`

### Scenario: an unknown manifest key is rejected
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
scenarios: []
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: bad key
scenarios:
  - name: one
    steps:
      - run:
          command: echo hi
```
#### When
```shell
${atago} run spec.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `scenarios`

## atago self-hosting / pty
Source: `test/e2e/atago/pty.atago.yaml`
### Scenario: a pty step sees a terminal where a run step sees a pipe
_skipped on Windows_
#### Given
- Fixture file `tty.atago.yaml` is created.

#### Inputs
_Fixture `tty.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: tty
    steps:
      - pty:
          shell: true
          command: 'if [ -t 0 ]; then echo saw-a-tty; else echo saw-a-pipe; fi'
      - assert:
          exit_code: 0
          stdout:
            contains: saw-a-tty
```
#### When
```shell
${atago} run tty.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: a never-matching expect fails with the pattern in the block
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: waits forever
    steps:
      - pty:
          command: cat
          timeout: 2s
          session:
            - expect: "prompt-that-never-comes"
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `pty expect /prompt-that-never-comes/`, `never appeared in the terminal transcript`

### Scenario: named keys transmit their documented bytes and ctrl-c aborts
_skipped on Windows_
#### When
```shell
# interactive (pty): cat -v
```
#### Then
- exit code is `0`
- stdout contains `^[[B`, `^_`, `^[[45;5u`

### Scenario: shift-tab, meta chords, and modified arrows transmit their xterm bytes
_skipped on Windows_
#### When
```shell
# interactive (pty): cat -v
# interactive (pty): stty raw -echo; printf "READY\r\n"; head -c 3 | cat -v
# interactive (pty): cat -v
# interactive (pty): cat -v
# interactive (pty): trap 'exit 130' INT; echo waiting; while true; do sleep 0.1; done
```
#### Then
- after `interactive (pty): cat -v`:
  - exit code is `0`
  - stdout contains `^[[Z`, `^[b`, `^[[1;5D`, `^[[1;2A`, `^[[2~`
- after `interactive (pty): stty raw -echo; printf "READY\r\n"; head -c 3 | cat -v`:
  - exit code is `0`
  - stdout contains `^[^?X`
- after `interactive (pty): cat -v`:
  - exit code is `0`
  - stdout contains `^[[B^[[B^[[B`
- after `interactive (pty): cat -v`:
  - exit code is `0`
  - stdout contains `^[[Z`
- after `interactive (pty): trap 'exit 130' INT; echo waiting; while true; do sleep 0.1; done`:
  - exit code is `130`

### Scenario: a bracketed paste is delivered wrapped, and refused when unasked for
_skipped on Windows_
#### Given
- Fixture file `unasked.atago.yaml` is created.

#### Inputs
_Fixture `unasked.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: pastes at a program that never asked
    steps:
      - pty:
          command: cat
          timeout: 5s
          session:
            - send: {paste: "ab"}
```
#### When
```shell
# interactive (pty): stty raw -echo; printf "\033[?2004hREADY\r\n"; head -c 14 | cat -v
${atago} run unasked.atago.yaml
```
#### Then
- after `interactive (pty): stty raw -echo; printf "\033[?2004hREADY\r\n"; head -c 14 | cat -v`:
  - exit code is `0`
  - stdout contains `^[[200~ab^[[201~`
- after `${atago} run unasked.atago.yaml`:
  - exit code is `4`
  - stdout contains `has not enabled bracketed paste`, `ESC [?2004h`

### Scenario: a resize delivers the new size and the screen follows it
_skipped on Windows_
#### When
```shell
# interactive (pty): trap "stty size; exit 0" WINCH; stty size; while :; do sleep 0.05; done
# interactive (pty): printf 'abcdefghijKL
'; sleep 0.2
```
#### Then
- after `interactive (pty): trap "stty size; exit 0" WINCH; stty size; while :; do sleep 0.05; done`:
  - exit code is `0`
  - stdout contains `40 100`
- after `interactive (pty): printf 'abcdefghijKL
'; sleep 0.2`:
  - rendered screen contains `"abcdefghij\nKL"`

### Scenario: a session can change the world and watch the program notice
_skipped on Windows_
#### Given
- Fixture file `badexec.atago.yaml` is created.

#### Inputs
_Fixture `badexec.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: the helper fails
    steps:
      - pty:
          shell: true
          command: 'sleep 5'
          timeout: 10s
          session:
            - exec: {command: "exit 7", shell: true}
            - expect: never-comes
```
#### When
```shell
# interactive (pty): while :; do if [ -f marker.txt ]; then echo FOUND; break; fi; sleep 0.05; done
${atago} run badexec.atago.yaml
```
#### Then
- after `interactive (pty): while :; do if [ -f marker.txt ]; then echo FOUND; break; fi; sleep 0.05; done`:
  - exit code is `0`
  - stdout contains `FOUND`
  - file `marker.txt` exists
- after `${atago} run badexec.atago.yaml`:
  - exit code is `4`
  - stdout contains `exited 7`, `the change the session waits for was not made`

#### Generated artifacts
- `marker.txt`

### Scenario: a mouse click is delivered as an SGR report, and refused when unasked for
_skipped on Windows_
#### Given
- Fixture file `unasked_mouse.atago.yaml` is created.

#### Inputs
_Fixture `unasked_mouse.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: clicks at a program that never asked
    steps:
      - pty:
          command: cat
          timeout: 5s
          session:
            - send: {mouse: {row: 1, col: 1}}
```
#### When
```shell
# interactive (pty): stty raw -echo; printf "\033[?1002h\033[?1006hREADY\r\n"; head -c 20 | cat -v
${atago} run unasked_mouse.atago.yaml
```
#### Then
- after `interactive (pty): stty raw -echo; printf "\033[?1002h\033[?1006hREADY\r\n"; head -c 20 | cat -v`:
  - exit code is `0`
  - stdout contains `^[[<0;12;5M^[[<0;12;5m`
- after `${atago} run unasked_mouse.atago.yaml`:
  - exit code is `4`
  - stdout contains `has not enabled mouse reporting`, `ESC [?1000h`

### Scenario: screen attrs check colors and styling, not only text
_skipped on Windows_
#### Given
- Fixture file `badattrs.atago.yaml` is created.
- Fixture file `badflag.atago.yaml` is created.

#### Inputs
_Fixture `badattrs.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: the error is not green
    steps:
      - pty:
          shell: true
          command: "printf '\\033[31mERROR\\033[0m\\r\\n'"
          rows: 4
          cols: 20
      - assert:
          screen:
            attrs:
              - {text: ERROR, fg: green}
```
_Fixture `badflag.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: plain text is not italic
    steps:
      - pty:
          shell: true
          command: "printf 'PLAIN\\r\\n'"
          rows: 4
          cols: 20
      - assert:
          screen:
            attrs:
              - {text: PLAIN, italic: true}
```
#### When
```shell
# interactive (pty): printf '\033[1;31mERROR\033[0m plain\r\n\033[7mSELECTED\033[0m\r\n'
# interactive (pty): printf '\033[3mITAL\033[0m \033[4mUNDER\033[0m \033[5mBLINK\033[0m \033[41mONRED\033[0m\r\n'
${atago} run badattrs.atago.yaml
${atago} run badflag.atago.yaml
```
#### Then
- after `interactive (pty): printf '\033[1;31mERROR\033[0m plain\r\n\033[7mSELECTED\033[0m\r\n'`:
  - rendered screen contains `ERROR` and shows "ERROR" in bold red and shows "plain" in not bold default and shows "SELECTED" in reverse on row 2
- after `interactive (pty): printf '\033[3mITAL\033[0m \033[4mUNDER\033[0m \033[5mBLINK\033[0m \033[41mONRED\033[0m\r\n'`:
  - rendered screen shows "ITAL" in italic and shows "UNDER" in underlined and shows "BLINK" in blinking and shows "ONRED" in on red and shows "ITAL" in not underlined not blinking on default
- after `${atago} run badattrs.atago.yaml`:
  - exit code is `1`
  - stdout contains `fg=red (wanted green)`
- after `${atago} run badflag.atago.yaml`:
  - exit code is `1`
  - stdout contains `italic`

### Scenario: an unknown key name is a load-time error listing the vocabulary
#### Given
- Fixture file `badkey.atago.yaml` is created.

#### Inputs
_Fixture `badkey.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: typo'd key
    steps:
      - pty:
          command: cat
          session:
            - send: { key: entr }
```
#### When
```shell
${atago} run badkey.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `not a supported key (supported: enter, tab`

### Scenario: screen asserts see the final frame where the transcript sees history
_skipped on Windows_
#### When
```shell
# interactive (pty): printf 'loading...'; printf 'done.      
'
```
#### Then
- rendered screen line `1` equals an exact value
- rendered screen does not contain `loading`
- stdout contains `loading`

### Scenario: a wide character at the right margin autowraps
_skipped on Windows_
#### When
```shell
# interactive (pty): printf '日本X'; sleep 0.2
```
#### Then
- rendered screen line `1` equals an exact value
- rendered screen line `2` equals an exact value

### Scenario: a wide character that no longer fits wraps instead of vanishing
_skipped on Windows_
#### When
```shell
# interactive (pty): printf '日本語'; sleep 0.2
```
#### Then
- rendered screen line `1` equals an exact value
- rendered screen line `2` equals an exact value

### Scenario: screen preserves a decomposed grapheme's combining mark
_skipped on Windows_
#### When
```shell
# interactive (pty): printf '\303\251 e\314\201'; sleep 0.2
```
#### Then
- rendered screen line `1` equals an exact value
- rendered screen contains `é`

### Scenario: a screen snapshot round-trips through update and compare
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: menu frame
    steps:
      - pty:
          shell: true
          command: "printf '\\033[2J\\033[HMain Menu\\r\\n> Settings\\r\\n'"
          rows: 10
          cols: 40
      - assert:
          screen:
            snapshot: snapshots/menu.txt
```
#### When
```shell
${atago} run --update-snapshots inner.atago.yaml
${atago} run inner.atago.yaml
```
#### Then
- after `${atago} run --update-snapshots inner.atago.yaml`:
  - exit code is `0`
  - file `snapshots/menu.txt` contains `> Settings`
- after `${atago} run inner.atago.yaml`:
  - exit code is `0`

### Scenario: a screen assert without a pty step is a load-time error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: no pty
    steps:
      - run: {command: echo hi}
      - assert:
          screen: {contains: hi}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `requires a preceding pty step`

### Scenario: a send referencing an undefined variable is an execution error, not typed literally
_skipped on Windows_
#### Given
- Fixture file `typo.atago.yaml` is created.

#### Inputs
_Fixture `typo.atago.yaml`:_
```text
version: "1"
suite:
  name: typo
scenarios:
  - name: typo in a send variable
    steps:
      - pty:
          command: cat
          timeout: 5s
          session:
            - send: "${no_such_var}\n"
```
#### When
```shell
${atago} run typo.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `no variable with that name is defined`, `$${no_such_var}`

### Scenario: an expect does not match the echo of its own send
_skipped on Windows_
#### Given
- Fixture file `echo.atago.yaml` is created.

#### Inputs
_Fixture `echo.atago.yaml`:_
```text
version: "1"
suite:
  name: echo
scenarios:
  - name: the program never produced this
    steps:
      - pty:
          command: "sh -c 'echo ready; sleep 30'"
          timeout: 4s
          session:
            - expect: "ready"
            - send: "NEVER-PRODUCED-BY-THE-PROGRAM\n"
            - expect: "NEVER-PRODUCED-BY-THE-PROGRAM"
```
#### When
```shell
${atago} run echo.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `pty expect /NEVER-PRODUCED-BY-THE-PROGRAM/`, `never appeared in the terminal transcript`

### Scenario: a program's own copy of the input still satisfies an expect
_skipped on Windows_
#### When
```shell
# interactive (pty): cat
```
#### Then
- exit code is `0`

### Scenario: a signaled child reports 128+signal from both runners
_skipped on Windows_
#### When
```shell
# interactive (pty): sh -c 'kill -TERM $$'
kill -TERM $$
# interactive (pty): sh -c 'kill -INT $$'
```
#### Then
- after `interactive (pty): sh -c 'kill -TERM $$'`:
  - exit code is `143`
- after `kill -TERM $$`:
  - exit code is `143`
- after `interactive (pty): sh -c 'kill -INT $$'`:
  - exit code is `130`

## atago self-hosting / pty graphics
Source: `test/e2e/atago/pty_graphics.atago.yaml`
### Scenario: a kitty terminal acknowledges the graphics query and reports its cell size
_skipped on Windows_
#### When
```shell
# interactive (pty): stty raw -echo; printf '\033_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\033\\\033[16t\033[c'; r=$(dd bs=1 count=27 2>/dev/null); stty sane; printf '%s\n' "$r" | tr '\033' E
```
#### Then
- exit code is `0`
- rendered screen equals an exact value

### Scenario: without graphics the terminal answers only DA1
_skipped on Windows_
#### When
```shell
# interactive (pty): stty raw -echo; printf '\033_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\033\\\033[16t\033[c'; r=$(dd bs=1 count=5 2>/dev/null); stty sane; printf '%s\n' "$r" | tr '\033' E
```
#### Then
- exit code is `0`
- rendered screen equals an exact value

### Scenario: a status report does not overtake an earlier device-attributes reply
_skipped on Windows_
#### When
```shell
# interactive (pty): stty raw -echo; printf '\033[c\033[5n'; r=$(dd bs=1 count=9 2>/dev/null); stty sane; printf '%s\n' "$r" | tr '\033' E
```
#### Then
- exit code is `0`
- rendered screen equals an exact value

### Scenario: drawn images are recorded whether sent as PNG or as chunked raw pixels
_skipped on Windows_
#### Given
- Fixture file `expected.png` is created.

#### When
```shell
# interactive (pty): printf '\033_Ga=T,q=2,f=100;iVBORw0KGgoAAAANSUhEUgAAAAQAAAACCAYAAAB/qH1jAAAAFUlEQVR4nGP4z8DwHwwZ/oMBA7oAADT7E+1KaAUsAAAAAElFTkSuQmCC\033\\'; printf '\033_Ga=T,q=2,f=32,s=4,v=2,m=1;/wAA/wD/AP8AAP////////8A\033\\'; printf '\033_Gm=0;AP8A/wD/AAD///////8=\033\\'; printf 'drawn\r\n'
```
#### Then
- exit code is `0`
- rendered screen contains `drawn` and shows exactly 2 image(s) and an image width 4px, height 2px, without transparency and an image like expected.png
- rendered screen shows an image width 4px, height 2px, like expected.png

### Scenario: a session waits for an image to arrive
_skipped on Windows_
#### When
```shell
# interactive (pty): sleep 0.3; printf '\033_Ga=T,q=2,f=32,s=1,v=1;/wAA/w==\033\\'; read -r line
```
#### Then
- exit code is `0`
- rendered screen shows exactly 1 image(s) and an image width 1px, height 1px

### Scenario: images the program deletes leave the screen and a hidden one can come back
_skipped on Windows_
#### When
```shell
# interactive (pty): printf '\033_Gi=1,a=T,q=2,f=32,s=1,v=1;/wAA/w==\033\\'; printf '\033_Gi=2,a=T,q=2,f=100;iVBORw0KGgoAAAANSUhEUgAAAAQAAAACCAYAAAB/qH1jAAAAFUlEQVR4nGP4z8DwHwwZ/oMBA7oAADT7E+1KaAUsAAAAAElFTkSuQmCC\033\\'; read -r line; printf '\033_Ga=d,d=i,i=1,q=2\033\\'; read -r line; printf '\033_Ga=p,i=1,q=2\033\\'; read -r line; printf '\033_Ga=d,d=A,q=2\033\\\033_Ga=p,i=1,q=2\033\\'; printf 'cleared\r\n'
```
#### Then
- exit code is `0`
- rendered screen contains `cleared` and shows exactly 0 image(s)

### Scenario: an image that was not drawn fails and lists what was
_skipped on Windows_
#### Given
- Fixture file `missing.atago.yaml` is created.
- Fixture file `nographics.atago.yaml` is created.

#### Inputs
_Fixture `missing.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: wrong size
    steps:
      - pty:
          shell: true
          graphics: kitty
          command: "printf '\\033_Ga=T,q=2,f=32,s=1,v=1;/wAA/w==\\033\\\\'"
      - assert:
          screen:
            images:
              contains:
                - { width: 40 }
```
_Fixture `nographics.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: forgot graphics
    steps:
      - pty:
          shell: true
          command: "printf '\\033_Ga=T,q=2,f=32,s=1,v=1;/wAA/w==\\033\\\\'"
      - assert:
          screen:
            images: { count: 1 }
```
#### When
```shell
${atago} run missing.atago.yaml
${atago} run nographics.atago.yaml
```
#### Then
- after `${atago} run missing.atago.yaml`:
  - exit code is `1`
  - stdout contains `assert screen shows an image width 40px`, `1 image(s) on screen (1: 1x1)`
- after `${atago} run nographics.atago.yaml`:
  - exit code is `1`
  - stdout contains `no images on screen`, `images are recorded only by a pty step with graphics: kitty`

### Scenario: graphics and images mistakes are load-time errors
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: bad
    steps:
      - pty:
          command: "true"
          graphics: sixel
          session:
            - expect_screen:
                images:
                  contains:
                    - { similar_to: a.png }
      - assert:
          screen:
            images: {}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `graphics "sixel" is not supported`, `images needs at least one of count/min_count/contains`

### Scenario: cached kitty pixels survive alternate screen exit and live comparisons resolve workdir baselines
_skipped on Windows_
#### Given
- Fixture file `blue.png` is created.
- Fixture file `draw.sh` is created.

#### Inputs
_Fixture `draw.sh`:_
```text
stty -echo
printf '\033[?1049h\033_Ga=T,U=1,i=42,q=2,f=24,s=1,v=1,c=1,r=1;AAD/\033\\'
printf '\033[38;5;42m'
printf '\364\216\273\256\314\205\314\205'
printf '\033[3;1H\364\216\273\256\314\205\314\205\033[0mREADY'
read -r answer
printf '\033[?1049l'
```
#### When
```shell
# interactive (pty): sh draw.sh
```
#### Then
- exit code is `0`
- rendered screen shows exactly 1 image(s) and an image like blue.png
- rendered screen shows currently visible placements and exactly 0 image(s)

## atago self-hosting / pty (portable)
Source: `test/e2e/atago/pty_portable.atago.yaml`
### Scenario: a pty step starts a command, captures its output, and reports exit 0
#### When
```shell
# interactive (pty): echo hello from a pty
```
#### Then
- exit code is `0`
- stdout contains `hello from a pty`

### Scenario: a pty step surfaces a command's non-zero exit code
#### When
```shell
# interactive (pty): echo bye && exit 3
```
#### Then
- exit code is `3`

### Scenario: sequential expects match successive output in declaration order
#### When
```shell
# interactive (pty): echo first && echo second && echo third
```
#### Then
- exit code is `0`
- stdout contains `first`, `third`

### Scenario: an expect pattern is a regular expression, not a literal
#### When
```shell
# interactive (pty): echo item-42-done
```
#### Then
- exit code is `0`

### Scenario: a screen assert reads the rendered frame sized by rows and cols
#### When
```shell
# interactive (pty): echo rendered line
```
#### Then
- exit code is `0`
- rendered screen contains `rendered line`

### Scenario: a mid-session resize succeeds on every platform
#### When
```shell
# interactive (pty): echo before resize && echo after resize
```
#### Then
- exit code is `0`
- stdout contains `before resize`, `after resize`
- rendered screen contains `after resize`

### Scenario: a pty step drives the atago binary directly with no shell
#### When
```shell
# interactive (pty): ${atago} version
```
#### Then
- exit code is `0`
- stdout contains `atago`

### Scenario: a pty drives atago running an inner spec to a green result
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: echo
    steps:
      - run:
          shell: true
          command: echo inner-ok
      - assert:
          exit_code: 0
          stdout:
            contains: inner-ok
```
#### When
```shell
# interactive (pty): ${atago} run inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: a never-matching expect fails and names the pattern in the transcript
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: waits for output that never comes
    steps:
      - pty:
          shell: true
          command: echo present
          timeout: 2s
          session:
            - expect: "absent-forever"
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `pty expect /absent-forever/`, `never appeared in the terminal transcript`

### Scenario: a stable_for above the session budget is a load-time error
#### Given
- Fixture file `stable.atago.yaml` is created.

#### Inputs
_Fixture `stable.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: waits longer than the session allows
    steps:
      - pty:
          shell: true
          command: echo hi
          timeout: 2s
          session:
            - expect_screen: {contains: hi, stable_for: 60s}
```
#### When
```shell
${atago} run stable.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `must not exceed`

## atago self-hosting / pty_repeat
Source: `test/e2e/atago/pty_repeat.atago.yaml`
### Scenario: pty_repeat succeeds through the CLI
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: bounded terminal navigation
scenarios:
  - name: repeat sends and screen waits then stop at a screen condition
    skip: {os: windows}
    steps:
      - fixture:
          path: list.sh
          content: |
            printf 'item ready\n'
            read -r first
            read -r second
            read -r third
            printf '\033[2J\033[Hitem END\n'
            read -r quit
      - pty:
          command: sh list.sh
          timeout: 5s
          session:
… (truncated, 14 more lines)
```
#### When
```shell
${atago} run --report json inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: until exhaustion names the last allowed iteration
_skipped on Windows_
#### Given
- Fixture file `check.atago.yaml` is created.

#### Inputs
_Fixture `check.atago.yaml`:_
```text
version: "1"
suite: {name: bounded}
scenarios:
  - name: no end marker
    steps:
      - pty:
          command: cat
          session:
            - repeat:
                max_count: 2
                until: {contains: END}
                steps: [{send: "next\n"}]
```
#### When
```shell
${atago} run --report console check.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `repeat iteration 2`, `until condition not reached`

### Scenario: failed repeated waits retain iteration and timing
_skipped on Windows_
#### Given
- Fixture file `check.atago.yaml` is created.

#### Inputs
_Fixture `check.atago.yaml`:_
```text
version: "1"
suite: {name: wait timeout}
scenarios:
  - name: timeout
    steps:
      - pty:
          command: cat
          session:
            - repeat:
                count: 2
                steps:
                  - send: "next\n"
                  - expect_screen: {contains: IMPOSSIBLE, timeout: 20ms, record: missing}
```
#### When
```shell
${atago} run --report json check.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `repeat iteration 1`, `"matched": false`, `"record": "missing"`

## atago self-hosting / record (spec skeleton from an observed run)
Source: `test/e2e/atago/record.atago.yaml`
### Scenario: record then run round-trips green
#### When
```shell
${atago} record --out recorded.atago.yaml -- ${atago} version
${atago} run recorded.atago.yaml
```
#### Then
- after `${atago} record --out recorded.atago.yaml -- ${atago} version`:
  - exit code is `0`
  - stderr contains `wrote recorded.atago.yaml`
  - file `recorded.atago.yaml` contains `contains: atago`
- after `${atago} run recorded.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: recorded arguments with quotes and backslashes replay unchanged
#### When
```shell
${atago} record --out apostrophe.atago.yaml -- ${atago} explain "O'Reilly notes.atago.yaml"
${atago} run apostrophe.atago.yaml
${atago} record --out backslash.atago.yaml -- ${atago} explain 'no such dir\'
${atago} run backslash.atago.yaml
```
#### Then
- after `${atago} record --out apostrophe.atago.yaml -- ${atago} explain "O'Reilly notes.atago.yaml"`:
  - exit code is `0`
- after `${atago} run apostrophe.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`
- after `${atago} record --out backslash.atago.yaml -- ${atago} explain 'no such dir\'`:
  - exit code is `0`
- after `${atago} run backslash.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: refusing to overwrite without --force
#### Given
- Fixture file `existing.atago.yaml` is created.

#### Inputs
_Fixture `existing.atago.yaml`:_
```text
precious
```
#### When
```shell
${atago} record --out existing.atago.yaml -- ${atago} version
${atago} record --force --out existing.atago.yaml -- ${atago} version
```
#### Then
- after `${atago} record --out existing.atago.yaml -- ${atago} version`:
  - exit code is `3`
  - stderr contains `use --force to overwrite`
  - file `existing.atago.yaml` contains `precious`
- after `${atago} record --force --out existing.atago.yaml -- ${atago} version`:
  - exit code is `0`
  - file `existing.atago.yaml` contains `exit_code: 0`

### Scenario: record --pty refuses an existing --out before driving the session
#### Given
- Fixture file `taken.atago.yaml` is created.

#### Inputs
_Fixture `taken.atago.yaml`:_
```text
precious
```
#### When
```shell
${atago} record --pty --out taken.atago.yaml -- echo hi
```
#### Then
- exit code is `3`
- stderr contains `use --force to overwrite`
- file `taken.atago.yaml` contains `precious`

### Scenario: an observed stderr diagnostic is anchored, not dropped
_skipped on Windows_
#### When
```shell
${atago} record --shell --out diag.atago.yaml -- 'echo "error: unknown flag" >&2; exit 2'
${atago} run diag.atago.yaml
```
#### Then
- after `${atago} record --shell --out diag.atago.yaml -- 'echo "error: unknown flag" >&2; exit 2'`:
  - exit code is `0`
  - file `diag.atago.yaml` contains `exit_code: 2`, `stderr:`, `error: unknown flag`
  - file `diag.atago.yaml` does not contain `empty: true`
- after `${atago} run diag.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: created files become exists asserts (shell mode)
_skipped on Windows_
#### When
```shell
${atago} record --shell --out gen.atago.yaml -- 'echo made > out.txt; echo done'
${atago} run gen.atago.yaml
```
#### Then
- after `${atago} record --shell --out gen.atago.yaml -- 'echo made > out.txt; echo done'`:
  - exit code is `0`
  - file `gen.atago.yaml` contains `path: out.txt`, `exists: true`
  - file `gen.atago.yaml` contains `shell: true`
- after `${atago} run gen.atago.yaml`:
  - exit code is `0`

### Scenario: a shell command line with a tab in it records a spec that loads
_skipped on Windows_
#### When
```shell
${atago} record --shell --out gen.atago.yaml -- "echo /tmp/x; printf '%s\n' 'a	b'"
${atago} run gen.atago.yaml
```
#### Then
- after `${atago} record --shell --out gen.atago.yaml -- "echo /tmp/x; printf '%s\n' 'a	b'"`:
  - exit code is `0`
  - file `gen.atago.yaml` contains `name: echo`
- after `${atago} run gen.atago.yaml`:
  - exit code is `0`

### Scenario: snapshot mode writes a golden the run then matches
_skipped on Windows_
#### When
```shell
${atago} record --snapshot --out snapdemo.atago.yaml -- echo stable output
${atago} run snapdemo.atago.yaml
```
#### Then
- after `${atago} record --snapshot --out snapdemo.atago.yaml -- echo stable output`:
  - exit code is `0`
  - file `snapdemo.atago.yaml` contains `snapshot: snapshots/snapdemo.stdout.txt`
  - file `snapshots/snapdemo.stdout.txt` contains `stable output`
- after `${atago} run snapdemo.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: no command is a usage error
#### When
```shell
${atago} record
```
#### Then
- exit code is `3`
- stderr contains `no command given`

### Scenario: argv boundaries survive spaced arguments
_skipped on Windows_
#### When
```shell
${atago} record --out spaced.atago.yaml -- printf %s 'hello world'
${atago} run spaced.atago.yaml
```
#### Then
- after `${atago} record --out spaced.atago.yaml -- printf %s 'hello world'`:
  - exit code is `0`
  - file `spaced.atago.yaml` contains `contains: hello world`
- after `${atago} run spaced.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: a shell metacharacter argument stays one token
_skipped on Windows_
#### When
```shell
${atago} record --out meta.atago.yaml -- printf %s "foo|bar"
${atago} run meta.atago.yaml
```
#### Then
- after `${atago} record --out meta.atago.yaml -- printf %s "foo|bar"`:
  - exit code is `0`
  - file `meta.atago.yaml` contains `contains: foo|bar`
- after `${atago} run meta.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: record --pty records a live session and the generated spec replays green
_skipped on Windows_
#### When
```shell
# interactive (pty): ${atago} record --pty --out generated.atago.yaml -- sh -c 'printf PROMPT; read n; echo hi-$n'
${atago} run generated.atago.yaml
```
#### Then
- after `interactive (pty): ${atago} record --pty --out generated.atago.yaml -- sh -c 'printf PROMPT; read n; echo hi-$n'`:
  - exit code is `0`
  - file `generated.atago.yaml` contains `- pty:`, `- send:`
- after `${atago} run generated.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: record --pty replays two prompt-gated sends
_skipped on Windows_
#### When
```shell
# interactive (pty): ${atago} record --pty --out two.atago.yaml -- sh -c 'printf FIRST; read a; printf SECOND-$a; read b; printf DONE-$b'
${atago} run two.atago.yaml
```
#### Then
- after `interactive (pty): ${atago} record --pty --out two.atago.yaml -- sh -c 'printf FIRST; read a; printf SECOND-$a; read b; printf DONE-$b'`:
  - exit code is `0`
  - file `two.atago.yaml` contains `- expect:`, `- send:`, `SECOND-a`
- after `${atago} run two.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: record --pty of a silent program anchors on nothing rather than on the echo
_skipped on Windows_
#### When
```shell
# interactive (pty): ${atago} record --pty --out silent.atago.yaml -- sh -c 'read a; read b; echo done'
${atago} run silent.atago.yaml
```
#### Then
- after `interactive (pty): ${atago} record --pty --out silent.atago.yaml -- sh -c 'read a; read b; echo done'`:
  - exit code is `0`
  - file `silent.atago.yaml` does not contain `- expect:`
- after `${atago} run silent.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: record --pty of a no-input command yields a session-less spec that replays green
_skipped on Windows_
#### When
```shell
# interactive (pty): ${atago} record --pty --out echo.atago.yaml -- echo done
${atago} run echo.atago.yaml
```
#### Then
- after `interactive (pty): ${atago} record --pty --out echo.atago.yaml -- echo done`:
  - exit code is `0`
  - file `echo.atago.yaml` contains `- pty:`, `command: echo done`
  - file `echo.atago.yaml` does not contain `- send:`, `session:`
- after `${atago} run echo.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: a prompt with regex metacharacters is escaped in the generated expect
_skipped on Windows_
#### When
```shell
# interactive (pty): ${atago} record --pty --out meta.atago.yaml -- sh -c 'printf "Continue? (y/n): "; read a; echo got-$a'
${atago} run meta.atago.yaml
```
#### Then
- after `interactive (pty): ${atago} record --pty --out meta.atago.yaml -- sh -c 'printf "Continue? (y/n): "; read a; echo got-$a'`:
  - exit code is `0`
  - file `meta.atago.yaml` contains `expect: "Continue\\? \\(y/n\\):"`, `- send:`
- after `${atago} run meta.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: recorded text containing dollar-brace round-trips as literal text
_skipped on Windows_
#### When
```shell
${atago} record --out dollar.atago.yaml -- printf %s 'literal $${HOME} here'
${atago} run dollar.atago.yaml
```
#### Then
- after `${atago} record --out dollar.atago.yaml -- printf %s 'literal $${HOME} here'`:
  - exit code is `0`
  - file `dollar.atago.yaml` contains `$$${HOME}`
- after `${atago} run dollar.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: a recorded secret placeholder replays green with the env set and is guarded when unset
_skipped on Windows_
#### Given
- Environment variables are set: ATAGO_SECRET_1.

#### When
```shell
# interactive (pty): ${atago} record --pty --out sec.atago.yaml -- sh -c 'stty -echo; printf "Password: "; read pw; stty echo; printf "\naccepted\n"'
${atago} run sec.atago.yaml
${atago} run sec.atago.yaml
```
#### Then
- after `interactive (pty): ${atago} record --pty --out sec.atago.yaml -- sh -c 'stty -echo; printf "Password: "; read pw; stty echo; printf "\naccepted\n"'`:
  - exit code is `0`
  - file `sec.atago.yaml` contains `${env:ATAGO_SECRET_1}`
  - file `sec.atago.yaml` does not contain `hunter2`
- after `${atago} run sec.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`
- after `${atago} run sec.atago.yaml`:
  - exit code is `4`
  - stdout contains `ATAGO_SECRET_1 is not set`

### Scenario: a raw-mode (TUI) keystroke is recorded literally, not as a secret
_skipped on Windows_
#### When
```shell
# interactive (pty): ${atago} record --pty --out tui.atago.yaml -- sh -c 'stty -icanon -echo min 1 time 0; printf READY; head -c 1 >/dev/null; stty sane; echo BYE'
${atago} run tui.atago.yaml
```
#### Then
- after `interactive (pty): ${atago} record --pty --out tui.atago.yaml -- sh -c 'stty -icanon -echo min 1 time 0; printf READY; head -c 1 >/dev/null; stty sane; echo BYE'`:
  - exit code is `0`
  - file `tui.atago.yaml` contains `- send: "j"`
  - file `tui.atago.yaml` does not contain `ATAGO_SECRET`
- after `${atago} run tui.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

### Scenario: record --pty of a never-exiting program times out instead of hanging
_skipped on Windows_
#### When
```shell
${atago} record --pty --timeout 2s --out wedged.atago.yaml -- tail -f /dev/null
```
#### Then
- exit code is `4`
- stderr contains `did not exit within 2s`
- stderr contains `use --timeout to adjust`
- file `wedged.atago.yaml` contains `- pty:`

## atago self-hosting / report formats agree on outcomes
Source: `test/e2e/atago/report_formats.atago.yaml`
### Scenario: json report carries per-scenario verdicts and a failures array
#### Given
- Fixture file `mixed.atago.yaml` is created.

#### Inputs
_Fixture `mixed.atago.yaml`:_
```text
version: "1"
suite:
  name: mixed
scenarios:
  - name: alpha passes
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
  - name: beta passes
    steps:
      - run: {shell: true, command: "echo hi"}
      - assert: {stdout: {contains: hi}}
  - name: gamma fails
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 9}
  - name: delta is skipped
    skip: {env: PATH}
    steps:
      - run: {shell: true, command: "exit 0"}
```
#### When
```shell
${atago} run --ci --report json mixed.atago.yaml
```
#### Then
- exit code is `1`
- stdout at `$.suites[0].status` equals `failed`; at `$.suites[0].scenarios[0].status` equals `passed`; at `$.suites[0].scenarios[2].status` equals `failed`; at `$.suites[0].scenarios[3].status` equals `skipped`; at `$.suites[0].failures[0].scenario` equals `gamma fails`

### Scenario: junit report tallies tests, failures, skipped, and errors
#### Given
- Fixture file `mixed.atago.yaml` is created.

#### Inputs
_Fixture `mixed.atago.yaml`:_
```text
version: "1"
suite:
  name: mixed
scenarios:
  - name: alpha passes
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
  - name: beta passes
    steps:
      - run: {shell: true, command: "echo hi"}
      - assert: {stdout: {contains: hi}}
  - name: gamma fails
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 9}
  - name: delta is skipped
    skip: {env: PATH}
    steps:
      - run: {shell: true, command: "exit 0"}
```
#### When
```shell
${atago} run --ci --report junit mixed.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `tests="4"`, `failures="1"`, `errors="0"`, `skipped="1"`, `<skipped`

### Scenario: tap report emits the plan, a not ok line, and a SKIP directive
#### Given
- Fixture file `mixed.atago.yaml` is created.

#### Inputs
_Fixture `mixed.atago.yaml`:_
```text
version: "1"
suite:
  name: mixed
scenarios:
  - name: alpha passes
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
  - name: beta passes
    steps:
      - run: {shell: true, command: "echo hi"}
      - assert: {stdout: {contains: hi}}
  - name: gamma fails
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 9}
  - name: delta is skipped
    skip: {env: PATH}
    steps:
      - run: {shell: true, command: "exit 0"}
```
#### When
```shell
${atago} run --ci --report tap mixed.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `TAP version 13`, `1..4`, `not ok 3 - mixed / gamma fails`, `# SKIP`

### Scenario: gha report annotates the failure and summarizes the counts
#### Given
- Fixture file `mixed.atago.yaml` is created.

#### Inputs
_Fixture `mixed.atago.yaml`:_
```text
version: "1"
suite:
  name: mixed
scenarios:
  - name: alpha passes
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
  - name: beta passes
    steps:
      - run: {shell: true, command: "echo hi"}
      - assert: {stdout: {contains: hi}}
  - name: gamma fails
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 9}
  - name: delta is skipped
    skip: {env: PATH}
    steps:
      - run: {shell: true, command: "exit 0"}
```
#### When
```shell
${atago} run --ci --report gha mixed.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `::error title=mixed / gamma fails::`, `::notice title=atago::4 scenarios: 2 passed, 1 failed, 0 errored, 1 skipped`

### Scenario: console report prints the same counts in its summary line
#### Given
- Fixture file `mixed.atago.yaml` is created.

#### Inputs
_Fixture `mixed.atago.yaml`:_
```text
version: "1"
suite:
  name: mixed
scenarios:
  - name: alpha passes
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
  - name: beta passes
    steps:
      - run: {shell: true, command: "echo hi"}
      - assert: {stdout: {contains: hi}}
  - name: gamma fails
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 9}
  - name: delta is skipped
    skip: {env: PATH}
    steps:
      - run: {shell: true, command: "exit 0"}
```
#### When
```shell
${atago} run --ci --report console mixed.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `4 scenarios: 2 passed, 1 failed, 0 errored, 1 skipped`

### Scenario: an all-passing run reports a zero-failure suite and exits zero
#### Given
- Fixture file `allpass.atago.yaml` is created.

#### Inputs
_Fixture `allpass.atago.yaml`:_
```text
version: "1"
suite:
  name: allpass
scenarios:
  - name: only passes
    steps:
      - run: {shell: true, command: "echo ok"}
      - assert: {stdout: {contains: ok}}
```
#### When
```shell
${atago} run --ci --report json allpass.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`; at `$.suites[0].scenarios[0].status` equals `passed`

### Scenario: a spec that failed to load is named by every report format
#### Given
- Fixture file `good.atago.yaml` is created.
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `good.atago.yaml`:_
```text
version: "1"
suite:
  name: good
scenarios:
  - name: passes
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
```
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: broken}
scenarios: [ this is not a scenario
```
#### When
```shell
${atago} run --report json .
${atago} run --report junit .
${atago} run --report tap .
${atago} run --report gha .
```
#### Then
- after `${atago} run --report json .`:
  - exit code is `2`
  - stdout at `$.load_failures[0].spec_path` equals `bad.atago.yaml`; at `$.suites[0].status` equals `passed`
- after `${atago} run --report junit .`:
  - exit code is `2`
  - stdout contains `errors="1"`, `bad.atago.yaml`
- after `${atago} run --report tap .`:
  - exit code is `2`
  - stdout contains `1..2`, `not ok 1 - bad.atago.yaml`
- after `${atago} run --report gha .`:
  - exit code is `2`
  - stdout contains `::error file=bad.atago.yaml,title=bad.atago.yaml`, `1 spec failed to load`

### Scenario: a run whose specs all failed to load still reports them
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: broken}
scenarios: [ this is not a scenario
```
#### When
```shell
${atago} run --report json .
${atago} run --report tap .
```
#### Then
- after `${atago} run --report json .`:
  - exit code is `2`
  - stdout at `$.load_failures[0].spec_path` equals `bad.atago.yaml`
- after `${atago} run --report tap .`:
  - exit code is `2`
  - stdout contains `1..1`, `not ok 1 - bad.atago.yaml`

### Scenario: an errored step is counted as an error, not a failure, across formats
#### Given
- Fixture file `errored.atago.yaml` is created.

#### Inputs
_Fixture `errored.atago.yaml`:_
```text
version: "1"
suite:
  name: errored
scenarios:
  - name: missing stdin file errors
    steps:
      - run: {shell: true, command: "cat", stdin: {file: "nope.txt"}}
```
#### When
```shell
${atago} run --ci --report junit errored.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `errors="1"`, `failures="0"`, `<error`

### Scenario: a failed teardown surfaces in junit, tap, and gha without changing the verdict
#### Given
- Fixture file `td.atago.yaml` is created.

#### Inputs
_Fixture `td.atago.yaml`:_
```text
version: "1"
suite:
  name: td
scenarios:
  - name: passes but cleanup fails
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
    teardown:
      - run: {shell: true, command: "exit 7"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run --ci --report junit td.atago.yaml
${atago} run --ci --report tap td.atago.yaml
${atago} run --ci --report gha td.atago.yaml
```
#### Then
- after `${atago} run --ci --report junit td.atago.yaml`:
  - exit code is `0`
  - stdout contains `failures="0"`, `<system-err>teardown failed`, `exit code 7`
- after `${atago} run --ci --report tap td.atago.yaml`:
  - exit code is `0`
  - stdout contains `ok 1 - td / passes but cleanup fails`, `# teardown failed: assert exit_code is 0`
- after `${atago} run --ci --report gha td.atago.yaml`:
  - exit code is `0`
  - stdout contains `::warning title=td / passes but cleanup fails::teardown failed`, does not contain `::error`

### Scenario: a snapshot rewrite is reported by the console and every machine format
#### Given
- Fixture file `snap.atago.yaml` is created.

#### Inputs
_Fixture `snap.atago.yaml`:_
```text
version: "1"
suite:
  name: snap
scenarios:
  - name: greets
    steps:
      - run: {shell: true, command: "echo greetings"}
      - assert: {stdout: {snapshot: greet.snap}}
```
#### When
```shell
${atago} run --ci --update-snapshots snap.atago.yaml
${atago} run --ci --update-snapshots --report json snap.atago.yaml
${atago} run --ci --update-snapshots --report gha snap.atago.yaml
${atago} run --ci --update-snapshots --report tap snap.atago.yaml
${atago} run --ci snap.atago.yaml
```
#### Then
- after `${atago} run --ci --update-snapshots snap.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 snapshot updated`
- after `${atago} run --ci --update-snapshots --report json snap.atago.yaml`:
  - exit code is `0`
  - stdout at `$.snapshots_updated` equals `1`
- after `${atago} run --ci --update-snapshots --report gha snap.atago.yaml`:
  - exit code is `0`
  - stdout contains `::warning title=atago::1 snapshot updated`
- after `${atago} run --ci --update-snapshots --report tap snap.atago.yaml`:
  - exit code is `0`
  - stdout contains `# 1 snapshot updated`
- after `${atago} run --ci snap.atago.yaml`:
  - exit code is `0`
  - stdout does not contain `snapshot updated`

### Scenario: tap diagnostics stay valid YAML for awkward captured output
_skipped on Windows_
#### Given
- Fixture file `odd.atago.yaml` is created.

#### Inputs
_Fixture `odd.atago.yaml`:_
```text
version: "1"
suite: {name: odd}
scenarios:
  - name: noncharacter
    steps:
      - run: {shell: true, command: "printf 'a\\357\\277\\276b'"}
      - assert: {stdout: {equals: x}}
  - name: line separator
    steps:
      - run: {shell: true, command: "printf 'c\\342\\200\\250d'"}
      - assert: {stdout: {equals: x}}
```
#### When
```shell
${atago} run --report tap odd.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `data: |2`, `Actual: a�b`, `data: "Step:`, `c\u2028d`, does not contain `￾`, ` `

## atago self-hosting / reports
Source: `test/e2e/atago/reports.atago.yaml`
### Scenario: JUnit report is XML with a testsuite and testcase
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: echo
    steps:
      - run:
          command: echo hi
      - assert:
          stdout:
            contains: hi
```
#### When
```shell
${atago} run --report junit ok.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `<testsuites`, `<testcase`

### Scenario: GitHub Actions annotations are emitted on failure
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: nope
    steps:
      - run:
          command: echo Bob
      - assert:
          stdout:
            contains: Alice
```
#### When
```shell
${atago} run --report gha bad.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `::error`

### Scenario: TAP report is a numbered TAP 13 stream with ok / not ok points
#### Given
- Fixture file `mixed.atago.yaml` is created.

#### Inputs
_Fixture `mixed.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: good
    steps:
      - run:
          command: echo hi
      - assert:
          stdout:
            contains: hi
  - name: bad
    steps:
      - run:
          command: echo Bob
      - assert:
          stdout:
            contains: Alice
```
#### When
```shell
${atago} run --report tap mixed.atago.yaml
```
#### Then
- exit code is `1`
- stdout line `1` equals an exact value
- stdout line `2` equals an exact value
- stdout contains `ok 1 - sample / good`, `not ok 2 - sample / bad`

### Scenario: TAP escapes a backslash before a hash so a name cannot forge a SKIP
#### Given
- Fixture file `hash.atago.yaml` is created.

#### Inputs
_Fixture `hash.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: 'bug \# SKIP'
    steps:
      - run:
          command: echo Bob
      - assert:
          stdout:
            contains: Alice
```
#### When
```shell
${atago} run --report tap hash.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `not ok 1 - sample / bug \\\# SKIP`

### Scenario: failure artifacts are written and referenced in the JSON report
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: nope
    steps:
      - run:
          command: echo Bob
      - assert:
          stdout:
            contains: Alice
```
#### When
```shell
${atago} run --report json --artifacts-dir arts bad.atago.yaml
cat arts/*/*/step-*-stdout.actual.txt
```
#### Then
- after `${atago} run --report json --artifacts-dir arts bad.atago.yaml`:
  - exit code is `1`
  - stdout contains `"artifacts"`, `.actual.txt`
- after `cat arts/*/*/step-*-stdout.actual.txt`:
  - exit code is `0`
  - stdout contains `Bob`

### Scenario: a multi-line snapshot failure renders a unified diff with hunks
#### Given
- Fixture file `diffspec.atago.yaml` is created.
- Fixture file `diffspec.atago.yaml` is created.

#### Inputs
_Fixture `diffspec.atago.yaml`:_
```text
version: "1"
suite:
  name: diffdemo
scenarios:
  - name: multi-line output matches its golden
    steps:
      - run:
          shell: true
          command: "printf 'alpha\\nbeta\\ngamma\\n'"
      - assert:
          stdout:
            snapshot: snaps/out.txt
```
_Fixture `diffspec.atago.yaml`:_
```text
version: "1"
suite:
  name: diffdemo
scenarios:
  - name: multi-line output matches its golden
    steps:
      - run:
          shell: true
          command: "printf 'alpha\\nBETA\\ngamma\\n'"
      - assert:
          stdout:
            snapshot: snaps/out.txt
```
#### When
```shell
${atago} run --update-snapshots diffspec.atago.yaml
${atago} run diffspec.atago.yaml
${atago} run --report json diffspec.atago.yaml
```
#### Then
- after `${atago} run --update-snapshots diffspec.atago.yaml`:
  - exit code is `0`
- after `${atago} run diffspec.atago.yaml`:
  - exit code is `1`
  - stdout contains `Diff (-expected +actual):`, `--- snapshot (golden)`, `-beta`, `+BETA`, `snaps/out.txt`
- after `${atago} run --report json diffspec.atago.yaml`:
  - exit code is `1`
  - stdout contains `"diff":`

### Scenario: a failure names the command it was observed under
#### Given
- Fixture file `attrib.atago.yaml` is created.

#### Inputs
_Fixture `attrib.atago.yaml`:_
```text
version: "1"
suite: {name: attrib}
scenarios:
  - name: the first command fails and a later one passes
    steps:
      - run: {shell: true, command: "printf 'early\n'; exit 3"}
      - assert: {exit_code: 0}
      - run: {shell: true, command: "printf 'later-and-fine\n'"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run attrib.atago.yaml
${atago} run --report json attrib.atago.yaml
```
#### Then
- after `${atago} run attrib.atago.yaml`:
  - exit code is `1`
  - stdout contains `printf 'early`
  - stdout does not contain `later-and-fine`
- after `${atago} run --report json attrib.atago.yaml`:
  - exit code is `1`
  - stdout at `$.suites[0].failures[0].command` matches `/early/`

### Scenario: a failure against an empty stream reports the stream as empty
#### Given
- Fixture file `silent.atago.yaml` is created.

#### Inputs
_Fixture `silent.atago.yaml`:_
```text
version: "1"
suite: {name: silent}
scenarios:
  - name: a command that prints nothing is asserted to have printed
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {stdout: {contains: "PASSED"}}
```
#### When
```shell
${atago} run silent.atago.yaml
```
#### Then
- exit code is `1`
- stdout matches `/Actual:\n  \(empty\)/`

### Scenario: an exit_code failure states that the command printed nothing
#### Given
- Fixture file `quiet.atago.yaml` is created.

#### Inputs
_Fixture `quiet.atago.yaml`:_
```text
version: "1"
suite: {name: quiet}
scenarios:
  - name: exit code failure with no output at all
    steps:
      - run: {shell: true, command: "exit 7"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run quiet.atago.yaml
```
#### Then
- exit code is `1`
- stdout matches `/Stdout/Stderr:\n  \(empty\)/`

### Scenario: a stdout failure points at stderr when the text is there
#### Given
- Fixture file `wrongstream.atago.yaml` is created.

#### Inputs
_Fixture `wrongstream.atago.yaml`:_
```text
version: "1"
suite: {name: wrongstream}
scenarios:
  - name: assert stdout when the tool prints to stderr
    steps:
      - run: {shell: true, command: "printf 'boom: no such file\n' 1>&2; exit 1"}
      - assert: {exit_code: 1, stdout: {contains: "boom"}}
```
#### When
```shell
${atago} run wrongstream.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `` stderr satisfies this assertion (assert `stderr:` instead?) ``

### Scenario: an empty stream that ended early says so in the failure block
_skipped on Windows_
#### Given
- Fixture file `earlyeof.atago.yaml` is created.

#### Inputs
_Fixture `earlyeof.atago.yaml`:_
```text
version: "1"
suite: {name: earlyeof}
scenarios:
  - name: a command that closes stdout then keeps running
    steps:
      - run: {shell: true, command: "exec 1>&-; sleep 1; exit 0"}
      - assert:
          exit_code: 0
          stdout: {contains: "anything"}
```
#### When
```shell
${atago} run earlyeof.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `before the command exited`, `never connected to atago's pipe`

## atago self-hosting / rerun-failed
Source: `test/e2e/atago/rerun.atago.yaml`
### Scenario: a null rerun ledger is rejected instead of reading as empty
#### Given
- Fixture file `green.atago.yaml` is created.
- Fixture file `.atago/last-failed.json` is created.

#### Inputs
_Fixture `green.atago.yaml`:_
```text
version: "1"
suite: {name: green}
scenarios:
  - name: passes
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
```
_Fixture `.atago/last-failed.json`:_
```text
null
```
#### When
```shell
${atago} run --rerun-failed green.atago.yaml
```
#### Then
- exit code is `3`
- stderr contains `contains null instead of a rerun state object`

### Scenario: a failing run is recorded and rerun-failed selects only it
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: always-green
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
  - name: always-red
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run inner.atago.yaml
${atago} run --rerun-failed inner.atago.yaml
```
#### Then
- after `${atago} run inner.atago.yaml`:
  - exit code is `1`
  - file `.atago/last-failed.json` exists
  - file `.atago/last-failed.json` at `$.failed[0].scenario` equals `always-red`
- after `${atago} run --rerun-failed inner.atago.yaml`:
  - exit code is `1`
  - stdout contains `always-red`

#### Generated artifacts
- `.atago/last-failed.json`

### Scenario: rerun-failed with nothing recorded is a no-op success
#### Given
- Fixture file `green.atago.yaml` is created.

#### Inputs
_Fixture `green.atago.yaml`:_
```text
version: "1"
suite:
  name: green
scenarios:
  - name: passes
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run --rerun-failed green.atago.yaml
```
#### Then
- exit code is `0`
- stderr contains `nothing to rerun`

### Scenario: rerun-failed with a filter preserves the still-failing scenarios it did not run
#### Given
- Fixture file `two.atago.yaml` is created.

#### Inputs
_Fixture `two.atago.yaml`:_
```text
version: "1"
suite:
  name: two
scenarios:
  - name: red-a
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
  - name: red-b
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run two.atago.yaml
${atago} run --rerun-failed --filter red-a two.atago.yaml
```
#### Then
- after `${atago} run two.atago.yaml`:
  - exit code is `1`
- after `${atago} run --rerun-failed --filter red-a two.atago.yaml`:
  - exit code is `1`
  - file `.atago/last-failed.json` contains `red-a`, `red-b`

### Scenario: a fail-fast run keeps the recorded failures it never got to
#### Given
- Fixture file `two.atago.yaml` is created.
- Fixture file `two.atago.yaml` is created.

#### Inputs
_Fixture `two.atago.yaml`:_
```text
version: "1"
suite:
  name: two
scenarios:
  - name: red-a
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
  - name: red-b
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
_Fixture `two.atago.yaml`:_
```text
version: "1"
suite:
  name: two
scenarios:
  - name: red-a
    steps:
      - run: {shell: true, command: "exit 0"}
      - assert: {exit_code: 0}
  - name: red-b
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run two.atago.yaml
${atago} run --fail-fast --parallel 1 two.atago.yaml
${atago} run --rerun-failed two.atago.yaml
```
#### Then
- after `${atago} run two.atago.yaml`:
  - exit code is `1`
- after `${atago} run --fail-fast --parallel 1 two.atago.yaml`:
  - exit code is `1`
  - stdout contains `1 skipped`
  - file `.atago/last-failed.json` contains `red-a`, `red-b`
- after `${atago} run --rerun-failed two.atago.yaml`:
  - exit code is `1`
  - stdout contains `red-b`

### Scenario: a fail-fast run does not blame a rename for the spec it never loaded
#### Given
- Fixture file `a.atago.yaml` is created.
- Fixture file `b.atago.yaml` is created.

#### Inputs
_Fixture `a.atago.yaml`:_
```text
version: "1"
suite:
  name: a
scenarios:
  - name: red-a
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
_Fixture `b.atago.yaml`:_
```text
version: "1"
suite:
  name: b
scenarios:
  - name: red-b
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run a.atago.yaml b.atago.yaml
${atago} run --rerun-failed --fail-fast --parallel 1 a.atago.yaml b.atago.yaml
```
#### Then
- after `${atago} run a.atago.yaml b.atago.yaml`:
  - exit code is `1`
- after `${atago} run --rerun-failed --fail-fast --parallel 1 a.atago.yaml b.atago.yaml`:
  - exit code is `1`
  - stderr does not contain `renamed or removed`
  - file `.atago/last-failed.json` contains `red-a`, `red-b`

### Scenario: rerun-failed names the recorded failures that no longer match
#### Given
- Fixture file `two.atago.yaml` is created.
- Fixture file `two.atago.yaml` is created.

#### Inputs
_Fixture `two.atago.yaml`:_
```text
version: "1"
suite:
  name: two
scenarios:
  - name: red-a
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
  - name: red-b
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
_Fixture `two.atago.yaml`:_
```text
version: "1"
suite:
  name: two
scenarios:
  - name: red-a-renamed
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
  - name: red-b
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run two.atago.yaml
${atago} run --rerun-failed two.atago.yaml
```
#### Then
- after `${atago} run two.atago.yaml`:
  - exit code is `1`
- after `${atago} run --rerun-failed two.atago.yaml`:
  - exit code is `1`
  - stderr contains `1 recorded failing scenario did not match`, `red-a`
  - file `.atago/last-failed.json` contains `red-a`, `red-b`

### Scenario: rerun-failed does not blame a rename for a spec it was not aimed at
#### Given
- Fixture file `a.atago.yaml` is created.
- Fixture file `b.atago.yaml` is created.

#### Inputs
_Fixture `a.atago.yaml`:_
```text
version: "1"
suite:
  name: a
scenarios:
  - name: red-a
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
_Fixture `b.atago.yaml`:_
```text
version: "1"
suite:
  name: b
scenarios:
  - name: red-b
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run a.atago.yaml b.atago.yaml
${atago} run --rerun-failed a.atago.yaml
```
#### Then
- after `${atago} run a.atago.yaml b.atago.yaml`:
  - exit code is `1`
- after `${atago} run --rerun-failed a.atago.yaml`:
  - exit code is `1`
  - stderr does not contain `renamed or removed`
  - stderr contains `outside this run's targets`, `red-b`
  - file `.atago/last-failed.json` contains `red-a`, `red-b`

### Scenario: rerun-failed stays quiet when every recorded failure still exists
#### Given
- Fixture file `two.atago.yaml` is created.

#### Inputs
_Fixture `two.atago.yaml`:_
```text
version: "1"
suite:
  name: two
scenarios:
  - name: red-a
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
  - name: red-b
    steps:
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run two.atago.yaml
${atago} run --rerun-failed two.atago.yaml
```
#### Then
- after `${atago} run two.atago.yaml`:
  - exit code is `1`
- after `${atago} run --rerun-failed two.atago.yaml`:
  - exit code is `1`
  - stderr does not contain `did not match the current specs`

## atago self-hosting / retry until
Source: `test/e2e/atago/retry.atago.yaml`
### Scenario: retry polls until the condition becomes true
#### Given
- Fixture file `ready.atago.yaml` is created.

#### Inputs
_Fixture `ready.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: becomes ready on a later attempt
    steps:
      - run:
          shell: true
          command: "if [ -f marker ]; then echo ready; else touch marker; echo waiting; fi"
          retry:
            times: 5
            interval: 10ms
            until:
              stdout:
                contains: ready
      - assert:
          stdout:
            contains: ready
```
#### When
```shell
${atago} run ready.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `passed`

### Scenario: retry fails the inner spec when until never holds
#### Given
- Fixture file `never.atago.yaml` is created.

#### Inputs
_Fixture `never.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: never ready
    steps:
      - run:
          command: echo waiting
          retry:
            times: 3
            interval: 1ms
            until:
              stdout:
                contains: ready
```
#### When
```shell
${atago} run never.atago.yaml
```
#### Then
- exit code is `1`

### Scenario: until with a changes target is a load-time error
#### Given
- Fixture file `badchanges.atago.yaml` is created.

#### Inputs
_Fixture `badchanges.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: unsatisfiable until
    steps:
      - run:
          command: echo hi
          retry:
            times: 3
            until:
              changes:
                created: [out.txt]
```
#### When
```shell
${atago} run badchanges.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `retry.until.changes cannot be satisfied`, `steps[0].run`

## atago self-hosting / run
Source: `test/e2e/atago/run.atago.yaml`
### Scenario: a passing spec exits zero and reports PASS
#### Given
- Fixture file `passing.atago.yaml` is created.

#### Inputs
_Fixture `passing.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: exit 0 succeeds
    steps:
      - run:
          shell: true
          command: "exit 0"
      - assert:
          exit_code: 0
          stderr:
            empty: true
```
#### When
```shell
${atago} run passing.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASS`
- stderr is empty

### Scenario: a failing assertion exits one and reports the failure
#### Given
- Fixture file `failing.atago.yaml` is created.

#### Inputs
_Fixture `failing.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: exit 1 should pass
    steps:
      - run:
          shell: true
          command: "exit 1"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run failing.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `FAILED`, `expected exit code 0`, `(failing.atago.yaml)`

### Scenario: an exit_code failure surfaces the command's stderr
_skipped on Windows_
#### Given
- Fixture file `stderr_cause.atago.yaml` is created.

#### Inputs
_Fixture `stderr_cause.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: converter fails loudly
    steps:
      - run:
          shell: true
          command: "echo conversion aborted: bad header 1>&2; exit 3"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run stderr_cause.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `Stderr:`, `conversion aborted: bad header`

### Scenario: an exit_code failure surfaces the command's stderr (windows)
_only on Windows_
#### Given
- Fixture file `stderr_cause.atago.yaml` is created.

#### Inputs
_Fixture `stderr_cause.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: converter fails loudly
    steps:
      - run:
          shell: true
          command: "echo conversion aborted: bad header 1>&2 & exit 3"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run stderr_cause.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `Stderr:`, `conversion aborted: bad header`

### Scenario: an exit_code failure falls back to stdout when stderr is silent
_skipped on Windows_
#### Given
- Fixture file `stdout_cause.atago.yaml` is created.

#### Inputs
_Fixture `stdout_cause.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: converter fails on stdout
    steps:
      - run:
          shell: true
          command: "echo wrote 0 of 3 files; exit 3"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run stdout_cause.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `Stdout:`, `wrote 0 of 3 files`

### Scenario: an exit_code failure falls back to stdout when stderr is silent (windows)
_only on Windows_
#### Given
- Fixture file `stdout_cause.atago.yaml` is created.

#### Inputs
_Fixture `stdout_cause.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: converter fails on stdout
    steps:
      - run:
          shell: true
          command: "echo wrote 0 of 3 files & exit 3"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run stdout_cause.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `Stdout:`, `wrote 0 of 3 files`

### Scenario: a parse error exits with code two
#### Given
- Fixture file `broken.atago.yaml` is created.

#### Inputs
_Fixture `broken.atago.yaml`:_
```text
version: "1"
suite:
  : not valid yaml
```
#### When
```shell
${atago} run broken.atago.yaml
```
#### Then
- exit code is `2`

### Scenario: JSON report is valid JSON with a passed status
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: echo
    steps:
      - run:
          shell: true
          command: echo hello
      - assert:
          stdout:
            contains: hello
```
#### When
```shell
${atago} run --report json ok.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.schema_version` equals `1`
- stdout at `$.suites[0].status` equals `passed`
- stdout at `$.suites[0].scenarios` has length 1

### Scenario: a flag after the spec path is still a flag
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: echo
    steps:
      - run:
          shell: true
          command: "exit 0"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run ok.atago.yaml --report json
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: a flag between two spec paths is still a flag
#### Given
- Fixture file `ok.atago.yaml` is created.
- Fixture file `second.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: echo
    steps:
      - run:
          shell: true
          command: "exit 0"
      - assert:
          exit_code: 0
```
_Fixture `second.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: echo
    steps:
      - run:
          shell: true
          command: "exit 0"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run ok.atago.yaml --report json second.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites` has length 2

### Scenario: a double dash keeps later arguments as paths
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: echo
    steps:
      - run:
          shell: true
          command: "exit 0"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run -- ok.atago.yaml --report
```
#### Then
- exit code is `3`
- stderr contains `cannot access "--report"`

## atago self-hosting / run feedback
Source: `test/e2e/atago/run_feedback.atago.yaml`
### Scenario: warnings print before the run and a count closes stderr
#### Given
- Fixture file `old.atago.yaml` is created.

#### Inputs
_Fixture `old.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: writes the old key
    steps:
      - fixture: {file: in.txt, content: hi}
      - assert: {file: {path: in.txt, contains: hi}}
```
#### When
```shell
${atago} run --verbose --report json old.atago.yaml
```
#### Then
- exit code is `0`
- stderr matches `/(?s)^old\.atago\.yaml:6:19: warning: ATG2109: .*writes the old key.*\natago run: warnings: 1 \(ATG2109: 1\)\n$/`
- stderr contains `warning: ATG2109` exactly 1 time

### Scenario: a run without warnings prints no count
#### Given
- Fixture file `new.atago.yaml` is created.

#### Inputs
_Fixture `new.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: clean
    steps:
      - fixture: {path: in.txt, content: hi}
```
#### When
```shell
${atago} run new.atago.yaml
```
#### Then
- exit code is `0`
- stderr does not contain `warnings:`

### Scenario: under gha a warning is the annotation alone and the count a notice
#### Given
- Fixture file `old.atago.yaml` is created.

#### Inputs
_Fixture `old.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: writes the old key
    steps:
      - fixture: {file: in.txt, content: hi}
```
#### When
```shell
${atago} run --report gha old.atago.yaml
```
#### Then
- exit code is `0`
- stderr does not contain `ATG2109`
- stdout contains `::warning file=old.atago.yaml,line=6,col=19,title=ATG2109 deprecated key::` exactly 1 time
- stdout contains `::notice title=atago warnings::warnings: 1 (ATG2109: 1)`

### Scenario: under tap a warning is the stderr line alone
#### Given
- Fixture file `old.atago.yaml` is created.

#### Inputs
_Fixture `old.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: writes the old key
    steps:
      - fixture: {file: in.txt, content: hi}
```
#### When
```shell
${atago} run --report tap old.atago.yaml
```
#### Then
- exit code is `0`
- stdout does not contain `ATG2109`
- stderr contains `old.atago.yaml:6:19: warning: ATG2109` exactly 1 time

### Scenario: an unchecked non-zero exit fails at the step that exited
#### Given
- Fixture file `build.atago.yaml` is created.

#### Inputs
_Fixture `build.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: uses the build
    steps:
      - run: {command: '${atago} run missing.atago.yaml'}
      - run: {command: '${atago} version'}
      - assert: {stdout: {contains: built}}
```
#### When
```shell
${atago} run build.atago.yaml
${atago} run --report junit build.atago.yaml
```
#### Then
- after `${atago} run build.atago.yaml`:
  - exit code is `1`
  - stdout contains `run exits 0`, `exit code 3`, `ATG3201: cannot access "missing.atago.yaml"`, does not contain `Earlier step`
- after `${atago} run --report junit build.atago.yaml`:
  - exit code is `1`
  - stdout contains `run exits 0`

### Scenario: an exit the spec checks gets no earlier-step note
#### Given
- Fixture file `checked.atago.yaml` is created.

#### Inputs
_Fixture `checked.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: expects the failure
    steps:
      - run: {command: '${atago} run missing.atago.yaml'}
      - assert: {exit_code: 3}
      - run: {command: '${atago} version'}
      - assert: {stdout: {contains: built}}
```
#### When
```shell
${atago} run checked.atago.yaml
```
#### Then
- exit code is `1`
- stdout does not contain `Earlier step`

### Scenario: a JSON path that selects nothing shows the document
#### Given
- Fixture file `miss.atago.yaml` is created.

#### Inputs
_Fixture `miss.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: misspelled key
    steps:
      - fixture: {path: doc.json, content: '{"user": {"name": "alice"}}'}
      - assert: {file: {path: doc.json, json: {path: $.user.nmae, exists: true}}}
```
#### When
```shell
${atago} run miss.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `"Actual:\n  no match in:\n  {\"user\": {\"name\": \"alice\"}}\n"`

### Scenario: the summary counts failed checks when they outnumber failed scenarios
#### Given
- Fixture file `two.atago.yaml` is created.

#### Inputs
_Fixture `two.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: two checks fail
    steps:
      - run: {command: '${atago} version'}
      - assert: {stdout: {contains: one}}
      - assert: {stdout: {contains: two}}
  - name: passes
    steps:
      - run: {command: '${atago} version'}
```
#### When
```shell
${atago} run two.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `FAILED  2 scenarios (2 failed checks): 1 passed, 1 failed, 0 errored, 0 skipped`

### Scenario: a quiet run prints a progress line on stderr
_tags: slow_
#### Given
- Fixture file `quiet.atago.yaml` is created.

#### Inputs
_Fixture `quiet.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: waits quietly
    steps:
      - run:
          command: '${atago} version'
          retry:
            times: 2
            interval: 31s
            until: {stdout: {contains: never}}
```
#### When
```shell
${atago} run --report json quiet.atago.yaml
```
#### Then
- exit code is `1`
- stdout does not contain `scenarios done`
- stderr matches `/atago: 0/1 scenarios done, running: waits quietly, 3[01]s elapsed\n/` exactly 1 time

### Scenario: a short run prints no progress line
#### Given
- Fixture file `short.atago.yaml` is created.

#### Inputs
_Fixture `short.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: quick
    steps:
      - run: {command: '${atago} version'}
```
#### When
```shell
${atago} run --report json short.atago.yaml
```
#### Then
- exit code is `0`
- stderr does not contain `scenarios done`

## atago self-hosting / sandbox_home (isolated per-OS home)
Source: `test/e2e/atago/sandbox_home.atago.yaml`
### Scenario: Unix XDG family — write config, read it back, inspect it under the workdir
_skipped on Windows_
#### Given
- The command runs with an isolated home under `${workdir}/.atago-home` (HOME and the XDG directories, or APPDATA, redirected; the inherited DBUS_SESSION_BUS_ADDRESS withheld).
- The command runs with an isolated home under `${workdir}/.atago-home` (HOME and the XDG directories, or APPDATA, redirected; the inherited DBUS_SESSION_BUS_ADDRESS withheld).

#### When
```shell
mkdir -p "$XDG_CONFIG_HOME/mytool" && printf editor=vim > "$XDG_CONFIG_HOME/mytool/config"
cat "$XDG_CONFIG_HOME/mytool/config"
```
#### Then
- after `mkdir -p "$XDG_CONFIG_HOME/mytool" && printf editor=vim > "$XDG_CONFIG_HOME/mytool/config"`:
  - exit code is `0`
- after `cat "$XDG_CONFIG_HOME/mytool/config"`:
  - exit code is `0`
  - stdout equals an exact value
  - file `.atago-home/.config/mytool/config` contains `editor=vim`

### Scenario: Windows APPDATA family — write config, read it back, inspect it under the workdir
_only on Windows_
#### Given
- The command runs with an isolated home under `${workdir}/.atago-home` (HOME and the XDG directories, or APPDATA, redirected; the inherited DBUS_SESSION_BUS_ADDRESS withheld).
- The command runs with an isolated home under `${workdir}/.atago-home` (HOME and the XDG directories, or APPDATA, redirected; the inherited DBUS_SESSION_BUS_ADDRESS withheld).

#### When
```shell
mkdir "%APPDATA%\mytool" & echo editor=vim>"%APPDATA%\mytool\config.txt"
type "%APPDATA%\mytool\config.txt"
```
#### Then
- after `mkdir "%APPDATA%\mytool" & echo editor=vim>"%APPDATA%\mytool\config.txt"`:
  - exit code is `0`
- after `type "%APPDATA%\mytool\config.txt"`:
  - exit code is `0`
  - stdout contains `editor=vim`
  - file `.atago-home/AppData/Roaming/mytool/config.txt` contains `editor=vim`

### Scenario: cwd anchors the run, but sandbox_home stays at the workdir ROOT (Unix)
_skipped on Windows_
#### Given
- The command runs with an isolated home under `${workdir}/.atago-home` (HOME and the XDG directories, or APPDATA, redirected; the inherited DBUS_SESSION_BUS_ADDRESS withheld).

#### When
```shell
mkdir -p sub
mkdir -p "$XDG_CONFIG_HOME/mytool" && printf editor=vim > "$XDG_CONFIG_HOME/mytool/config"
```
#### Then
- after `mkdir -p "$XDG_CONFIG_HOME/mytool" && printf editor=vim > "$XDG_CONFIG_HOME/mytool/config"`:
  - exit code is `0`
  - file `.atago-home/.config/mytool/config` contains `editor=vim`
  - file `sub/.atago-home/.config/mytool/config` does not exist

### Scenario: Unix sandbox_home withholds the session bus and the host runtime dir
_skipped on Windows_
#### Given
- Fixture file `bus.atago.yaml` is created.
- Environment variables are set: DBUS_SESSION_BUS_ADDRESS, DISPLAY, XDG_RUNTIME_DIR.

#### Inputs
_Fixture `bus.atago.yaml`:_
```text
version: "1"
suite: {name: bus}
scenarios:
  - name: no host session
    steps:
      - run:
          shell: true
          sandbox_home: true
          command: 'printf "bus=%s run=%s display=%s" "${DBUS_SESSION_BUS_ADDRESS-unset}" "$XDG_RUNTIME_DIR" "$DISPLAY"'
      - assert:
          stdout:
            contains: [bus=unset, display=:42]
            matches: 'run=.+/\.atago-runtime display='
```
#### When
```shell
${atago} run bus.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: Unix service sandbox_home sees the isolated home
_skipped on Windows_
#### Given
- Background service `server` is started: `printf "%s" "$HOME" > home.txt; echo up; sleep 30`.
- Service `server` runs with an isolated home under `${workdir}/.atago-home`.

#### Then
- file `home.txt` matches `//\.atago-home$/`

## verbatim scalars
Source: `test/e2e/atago/scalar_verbatim.atago.yaml`
### Scenario: unquoted literals keep their digits in matchers, env, and fixtures
#### Given
- Fixture file `child.atago.yaml` is created.

#### Inputs
_Fixture `child.atago.yaml`:_
```text
version: "1"
suite: {name: child}
scenarios:
  - name: a trailing zero survives into an exact match
    steps:
      - run: {command: echo 1.20}
      - assert: {stdout: {equals: "1.20"}}
  - name: leading zeros reach the program under test
    steps:
      - run: {shell: true, command: 'echo "[$V]"', env: {V: 007}}
      - assert: {stdout: {equals: "[007]"}}
  - name: a fixture keeps the digits it was written with
    steps:
      - fixture: {path: version.txt, content: 1.10}
      - assert: {file: {path: version.txt, equals_bytes: "1.10"}}
  - name: a boolean-looking command still names the program
    steps:
      - run: {command: true}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run --parallel 1 child.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `4 passed`

### Scenario: output that lacks the literal fails instead of matching a shortened one
#### Given
- Fixture file `child.atago.yaml` is created.

#### Inputs
_Fixture `child.atago.yaml`:_
```text
version: "1"
suite: {name: child}
scenarios:
  - name: a
    steps:
      - run: {command: echo 1.2}
      - assert: {stdout: {contains: 1.20}}
```
#### When
```shell
${atago} run child.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `1.20`

### Scenario: a json matcher keeps YAML's typing, so true is not the text true
#### When
```shell
echo '{"ok": true, "name": "true"}'

```
#### Then
- stdout at `$.ok` equals `true`; at `$.name` equals `true`

## atago self-hosting / screen_geometry
Source: `test/e2e/atago/screen_geometry.atago.yaml`
### Scenario: screen_geometry succeeds through the CLI
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: grapheme cell geometry}
scenarios:
  - name: wide graphemes keep the right border aligned
    skip: {os: windows}
    steps:
      - fixture:
          path: layout.sh
          content: |
            printf '│👨‍👩‍👧👍🏽🇯🇵☀️漢│\r\n│          │'
            read -r done
      - pty:
          command: sh layout.sh
          rows: 8
          cols: 30
          session:
            - expect_screen:
                geometry:
                  - left: {matches: '👨‍👩‍👧', measure: width}
                    op: eq
… (truncated, 14 more lines)
```
#### When
```shell
${atago} run --report json inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: incorrect expected grapheme width fails
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: grapheme cell geometry}
scenarios:
  - name: wide graphemes keep the right border aligned
    skip: {os: windows}
    steps:
      - fixture:
          path: layout.sh
          content: |
            printf '│👨‍👩‍👧👍🏽🇯🇵☀️漢│\r\n│          │'
            read -r done
      - pty:
          command: sh layout.sh
          rows: 8
          cols: 30
          session:
            - expect_screen:
                geometry:
                  - left: {matches: '👨‍👩‍👧', measure: width}
                    op: eq
… (truncated, 14 more lines)
```
#### When
```shell
${atago} run --report console bad.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `observed 10 eq 9 is false`

## atago self-hosting / screen_image_regions
Source: `test/e2e/atago/screen_image_regions.atago.yaml`
### Scenario: screen_image_regions succeeds through the CLI
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: images belong to each text block}
scenarios:
  - name: every visible post has its own thumbnail below the label
    skip: {os: windows}
    steps:
      - fixture:
          path: posts.sh
          content: |
            printf 'Post one\033[4;1HPost two\033[7;1HFooter'
            printf '\033[2;1H\033_Ga=T,f=24,s=1,v=1,c=2,r=1,i=1,q=2;AAAA\033\\'
            printf '\033[5;1H\033_Ga=T,f=24,s=1,v=1,c=2,r=1,i=2,q=2;AAAB\033\\'
            read -r done
      - pty:
          command: sh posts.sh
          graphics: kitty
          rows: 10
          cols: 30
          session:
            - expect_screen:
… (truncated, 9 more lines)
```
#### When
```shell
${atago} run --report json inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: a missing thumbnail cannot borrow another blocks image
_skipped on Windows_
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite: {name: images belong to each text block}
scenarios:
  - name: every visible post has its own thumbnail below the label
    skip: {os: windows}
    steps:
      - fixture:
          path: posts.sh
          content: |
            printf 'Post one\033[4;1HPost two\033[7;1HFooter'
            printf '\033[2;1H\033_Ga=T,f=24,s=1,v=1,c=2,r=1,i=1,q=2;AAAA\033\\'
            printf '\033[5;1H\033_Ga=T,f=24,s=1,v=1,c=2,r=1,i=2,q=2;AAAB\033\\'
            read -r done
      - pty:
          command: sh posts.sh
          graphics: kitty
          rows: 10
          cols: 30
          session:
            - expect_screen:
… (truncated, 9 more lines)
```
#### When
```shell
${atago} run --report console bad.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `got 1 images, need at least 2`

### Scenario: kitty placeholders count in live waits and final regions
_skipped on Windows_
#### Given
- Fixture file `placeholders.atago.yaml` is created.

#### Inputs
_Fixture `placeholders.atago.yaml`:_
```text
version: "1"
suite: {name: kitty placeholder regions}
scenarios:
  - name: kitty placeholders put a copy of the thumbnail in each post
    skip: {os: windows}
    steps:
      - fixture:
          path: placeholders.sh
          content: |
            printf 'Post one\033[4;1HPost two\033[7;1HFooter'
            # U=1 uploads an invisible prototype. These two visible copies share its ID.
            printf '\033_Ga=T,U=1,f=24,s=1,v=1,c=2,r=1,i=66051,q=2;AAAB\033\\'
            # RGB 1,2,3 encodes image ID 66051. U+10EEEE is F4 8E BB AE in UTF-8.
            # The first row uses U+0305 (0) and U+030D (1) for source coordinates.
            printf '\033[2;1H\033[38;2;1;2;3m\364\216\273\256\314\205\314\205\364\216\273\256\314\205\314\215\033[0m'
            # The second copy uses a contiguous
… (truncated, 19 more lines)
```
#### When
```shell
${atago} run --report json placeholders.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: a kitty placeholder copy cannot satisfy another blocks minimum
_skipped on Windows_
#### Given
- Fixture file `missing.atago.yaml` is created.

#### Inputs
_Fixture `missing.atago.yaml`:_
```text
version: "1"
suite: {name: kitty placeholder regions}
scenarios:
  - name: kitty placeholders put a copy of the thumbnail in each post
    skip: {os: windows}
    steps:
      - fixture:
          path: placeholders.sh
          content: |
            printf 'Post one\033[4;1HPost two\033[7;1HFooter'
            # U=1 uploads an invisible prototype. These two visible copies share its ID.
            printf '\033_Ga=T,U=1,f=24,s=1,v=1,c=2,r=1,i=66051,q=2;AAAB\033\\'
            # RGB 1,2,3 encodes image ID 66051. U+10EEEE is F4 8E BB AE in UTF-8.
            # The first row uses U+0305 (0) and U+030D (1) for source coordinates.
            printf '\033[2;1H\033[38;2;1;2;3m\364\216\273\256\314\205\314\205\364\216\273\256\314\205\314\215\033[0m'
            # The second copy uses a contiguous
… (truncated, 19 more lines)
```
#### When
```shell
${atago} run --report console missing.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `got 1 images, need at least 2`

### Scenario: max_count catches a block that draws its picture twice
_skipped on Windows_
#### Given
- Fixture file `twice.atago.yaml` is created.

#### Inputs
_Fixture `twice.atago.yaml`:_
```text
version: "1"
suite: {name: one picture per block}
scenarios:
  - name: the second post draws two thumbnails
    skip: {os: windows}
    steps:
      - fixture:
          path: posts.sh
          content: |
            printf 'Post one\033[4;1HPost two\033[7;1HFooter'
            printf '\033[2;1H\033_Ga=T,f=24,s=1,v=1,c=2,r=1,i=1,q=2;AAAA\033\\'
            printf '\033[5;1H\033_Ga=T,f=24,s=1,v=1,c=2,r=1,i=2,q=2;AAAB\033\\'
            printf '\033[6;1H\033_Ga=T,f=24,s=1,v=1,c=2,r=1,i=3,q=2;AAAC\033\\'
            read -r done
      - pty:
          command: sh posts.sh
          graphics: kitty
          rows: 10
          cols: 30
          session:
… (truncated, 10 more lines)
```
#### When
```shell
${atago} run --report console twice.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `got 2 images, allow at most 1`

## atago self-hosting / security
Source: `test/e2e/atago/security.atago.yaml`
### Scenario: retry keeps a security violation from an earlier attempt
_skipped on Windows_
#### Given
- Fixture file `retry_source.txt` is created.
- Fixture file `retry_policy.atago.yaml` is created.

#### Inputs
_Fixture `retry_source.txt`:_
```text
ready
```
_Fixture `retry_policy.atago.yaml`:_
```text
version: "1"
suite: {name: guarded retry}
permissions:
  network:
    allow: [allowed.example]
runners:
  api: {type: http, base_url: "http://denied.example"}
scenarios:
  - name: denied before retry
    steps:
      - run: {shell: true, command: "echo ready"}
      - fixture: {path: source.txt, from: "${workdir}/retry_source.txt"}
      - http: {runner: api, method: GET, path: /}
    teardown:
      - run: {shell: true, command: "rm -f '${workdir}/retry_source.txt'"}
```
#### When
```shell
${atago} run --retry-failed 1 --report json retry_policy.atago.yaml
```
#### Then
- exit code is `6`
- stdout at `$.suites[0].security_violation` equals `true`

### Scenario: repeat keeps a security violation from a later iteration
_skipped on Windows_
#### Given
- Fixture file `repeat_policy.atago.yaml` is created.

#### Inputs
_Fixture `repeat_policy.atago.yaml`:_
```text
version: "1"
suite: {name: guarded repeat}
permissions:
  network:
    allow: [allowed.example]
runners:
  api: {type: http, base_url: "http://denied.example"}
scenarios:
  - name: denied on second iteration
    steps:
      - run: {shell: true, command: "echo ready"}
      - fixture: {path: source.txt, from: "${workdir}/source.txt"}
      - http: {runner: api, method: GET, path: /}
    teardown:
      - run: {shell: true, command: "touch '${workdir}/source.txt'"}
```
#### When
```shell
${atago} run --repeat 2 --report json repeat_policy.atago.yaml
```
#### Then
- exit code is `6`
- stdout at `$.suites[0].security_violation` equals `true`

### Scenario: security denial in teardown is a failing report
_skipped on Windows_
#### Given
- Fixture file `teardown_policy.atago.yaml` is created.

#### Inputs
_Fixture `teardown_policy.atago.yaml`:_
```text
version: "1"
suite: {name: guarded}
permissions:
  network:
    allow: [allowed.example]
runners:
  api: {type: http, base_url: "http://denied.example"}
scenarios:
  - name: passes before cleanup
    steps:
      - run: {shell: true, command: "echo ok"}
      - assert: {stdout: {contains: ok}}
    teardown:
      - http: {runner: api, method: GET, path: /}
```
#### When
```shell
${atago} run --report json teardown_policy.atago.yaml
${atago} run --report junit teardown_policy.atago.yaml
```
#### Then
- after `${atago} run --report json teardown_policy.atago.yaml`:
  - exit code is `6`
  - stdout at `$.suites[0].security_violation` equals `true`; at `$.suites[0].scenarios[0].status` equals `passed`
- after `${atago} run --report junit teardown_policy.atago.yaml`:
  - exit code is `6`
  - stdout contains `errors="1"`

### Scenario: declared secrets are masked in failure output
#### Given
- Fixture file `sec.atago.yaml` is created.
- Environment variables are set: DEMO_TOKEN.

#### Inputs
_Fixture `sec.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
secrets:
  - DEMO_TOKEN
scenarios:
  - name: leaky
    steps:
      - run:
          shell: true
          command: echo "token=$DEMO_TOKEN"
      - assert:
          stdout:
            contains: NOPE
```
#### When
```shell
${atago} run sec.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `token=***`

### Scenario: a secret supplied through a captured value is masked
_skipped on Windows_
#### Given
- Fixture file `captured.atago.yaml` is created.

#### Inputs
_Fixture `captured.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
secrets:
  - DEMO_TOKEN
scenarios:
  - name: leaky
    steps:
      - run: {shell: true, command: echo issued-c4pt-9z8y7x}
      - store:
          name: issued
          from: {stdout: {matches: "c4pt-[a-z0-9]+"}}
      - run:
          shell: true
          command: echo "token=$DEMO_TOKEN"
          env: {DEMO_TOKEN: "${issued}"}
      - assert:
          stdout:
            contains: NOPE
```
#### When
```shell
${atago} run captured.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `token=***`, does not contain `token=c4pt-9z8y7x`

### Scenario: a file assertion path may not escape the scenario workdir
#### Given
- Fixture file `escape.atago.yaml` is created.

#### Inputs
_Fixture `escape.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: traversal
    steps:
      - run:
          shell: true
          command: echo hi
      - assert:
          file:
            path: ../../../etc/hosts
            exists: true
```
#### When
```shell
${atago} run escape.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `escapes the scenario workdir`

### Scenario: a file assertion may not read through a symlinked directory
_skipped on Windows_
#### Given
- Fixture file `link_read.atago.yaml` is created.

#### Inputs
_Fixture `link_read.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: read through the link
    steps:
      - run:
          command: ln -s .. escape
      - assert:
          file:
            path: escape/anything.txt
            exists: false
```
#### When
```shell
${atago} run link_read.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `escapes the scenario workdir`

### Scenario: a redirect may not write through a symlinked directory
_skipped on Windows_
#### Given
- Fixture file `link_write.atago.yaml` is created.

#### Inputs
_Fixture `link_write.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: write through the link
    steps:
      - run:
          command: ln -s .. escape
      - run:
          shell: true
          command: echo planted
          stdout_to: escape/planted.txt
```
#### When
```shell
${atago} run link_write.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `escapes the scenario workdir`

### Scenario: a symlinked directory inside the workdir still resolves
_skipped on Windows_
#### Given
- Fixture file `link_ok.atago.yaml` is created.

#### Inputs
_Fixture `link_ok.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: read and write through an in-workdir link
    steps:
      - run:
          command: mkdir real
      - run:
          command: ln -s real alias
      - run:
          shell: true
          command: echo through the alias
          stdout_to: alias/out.txt
      - assert:
          file:
            path: real/out.txt
            contains: through the alias
```
#### When
```shell
${atago} run link_ok.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: no key that reads a file follows a symlink out of the workdir
_skipped on Windows_
#### Given
- Fixture file `leaf_links.atago.yaml` is created.

#### Inputs
_Fixture `leaf_links.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
runners: {api: {type: http}}
scenarios:
  - name: store
    steps:
      - run: {command: ln -s /etc/hosts out.txt}
      - store: {name: v, from: {file: {path: out.txt, text: true}}}
  - name: stdin
    steps:
      - run: {command: ln -s /etc/hosts in.txt}
      - run: {command: cat, stdin: {file: in.txt}}
  - name: ready file
    services:
      - name: svc
        shell: true
        command: "ln -s /etc/hosts addr.txt; sleep 30"
        ready: {file: addr.txt, store: addr, timeout: 1s}
    steps:
      - run: {command: "true"}
… (truncated, 26 more lines)
```
#### When
```shell
${atago} run leaf_links.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `9 scenarios: 0 passed, 4 failed, 5 errored`, `out.txt" (it escapes the scenario root)`, `in.txt" (it escapes the scenario root)`, `addr.txt" (it escapes the scenario root)`, `body.bin" (it escapes the scenario root)`, `part.bin" (it escapes the scenario root)`, `out.pdf" (it escapes the scenario root)`, `out.png" (it escapes the scenario root)`, `assert.image.path "../../../../../../../../etc/hosts" escapes the scenario workdir`, `assert.image.path "/etc/hosts" escapes the scenario workdir`

### Scenario: a snapshot path may not escape the spec directory
#### Given
- Fixture file `snap_escape.atago.yaml` is created.

#### Inputs
_Fixture `snap_escape.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: traversal
    steps:
      - run:
          shell: true
          command: echo hi
      - assert:
          stdout:
            snapshot: ../../../tmp/leak.snap
```
#### When
```shell
${atago} run snap_escape.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `escapes the spec directory`

### Scenario: a workdir replaced by a link to a host directory is not written or read through
_skipped on Windows_
#### Given
- Fixture file `host/secret.txt` is created.
- Fixture file `swap_workdir.atago.yaml` is created.

#### Inputs
_Fixture `host/secret.txt`:_
```text
HOST-SECRET
```
_Fixture `swap_workdir.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: write after the swap
    steps:
      - run:
          shell: true
          command: 'mv "$${workdir}" "$${workdir}.moved" && ln -s "${workdir}/host" "$${workdir}"'
      - fixture:
          path: planted.txt
          content: written outside
    teardown:
      - run:
          shell: true
          command: 'unlink "$${workdir}" && mv "$${workdir}.moved" "$${workdir}"'
  - name: read after the swap
    steps:
      - run:
          shell: true
… (truncated, 9 more lines)
```
#### When
```shell
${atago} run swap_workdir.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `no longer names the directory atago created`, `0 passed`
- file `host/planted.txt` does not exist

## atago self-hosting / selection
Source: `test/e2e/atago/select.atago.yaml`
### Scenario: --filter runs only matching scenarios
#### Given
- Fixture file `many.atago.yaml` is created.

#### Inputs
_Fixture `many.atago.yaml`:_
```text
version: "1"
suite:
  name: many
scenarios:
  - name: keep this one
    steps: [{run: {shell: true, command: echo a}}, {assert: {exit_code: 0}}]
  - name: drop that one
    steps: [{run: {shell: true, command: echo b}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --filter keep many.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: --filter selects multiple scenarios with OR (comma and repeated)
#### Given
- Fixture file `three.atago.yaml` is created.

#### Inputs
_Fixture `three.atago.yaml`:_
```text
version: "1"
suite:
  name: three
scenarios:
  - name: alpha one
    steps: [{run: {shell: true, command: echo a}}, {assert: {exit_code: 0}}]
  - name: beta two
    steps: [{run: {shell: true, command: echo b}}, {assert: {exit_code: 0}}]
  - name: gamma three
    steps: [{run: {shell: true, command: echo c}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --filter alpha,beta three.atago.yaml
${atago} run --filter alpha --filter gamma three.atago.yaml
```
#### Then
- after `${atago} run --filter alpha,beta three.atago.yaml`:
  - exit code is `0`
  - stdout contains `2 passed`
- after `${atago} run --filter alpha --filter gamma three.atago.yaml`:
  - exit code is `0`
  - stdout contains `2 passed`

### Scenario: --skip-tag drops tagged scenarios
#### Given
- Fixture file `tagged.atago.yaml` is created.

#### Inputs
_Fixture `tagged.atago.yaml`:_
```text
version: "1"
suite:
  name: tagged
scenarios:
  - name: quick
    tags: [fast]
    steps: [{run: {shell: true, command: echo a}}, {assert: {exit_code: 0}}]
  - name: heavy
    tags: [slow]
    steps: [{run: {shell: true, command: echo b}}, {assert: {exit_code: 0}}]
```
#### When
```shell
${atago} run --skip-tag slow tagged.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: a repeated tag on one scenario is a load-time error
#### Given
- Fixture file `duptag.atago.yaml` is created.
- Fixture file `shared.atago.yaml` is created.

#### Inputs
_Fixture `duptag.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: tagged twice
    tags: [smoke, smoke]
    steps:
      - run: {shell: true, command: "true"}
```
_Fixture `shared.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: first
    tags: [smoke]
    steps:
      - run: {shell: true, command: "true"}
  - name: second
    tags: [smoke]
    steps:
      - run: {shell: true, command: "true"}
```
#### When
```shell
${atago} run duptag.atago.yaml
${atago} doc shared.atago.yaml
```
#### Then
- after `${atago} run duptag.atago.yaml`:
  - exit code is `2`
  - stderr contains `duplicate tag "smoke"`
- after `${atago} doc shared.atago.yaml`:
  - exit code is `0`
  - stdout contains `` `smoke` (2) ``

### Scenario: an empty tag is a load-time error
#### Given
- Fixture file `emptytag.atago.yaml` is created.

#### Inputs
_Fixture `emptytag.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: carries an empty tag
    tags: ["", smoke]
    steps:
      - run: {shell: true, command: "true"}
```
#### When
```shell
${atago} run emptytag.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `tag must not be empty`

### Scenario: a ready.store that shadows a built-in is a load-time error
#### Given
- Fixture file `readyshadow.atago.yaml` is created.

#### Inputs
_Fixture `readyshadow.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: shadows the workdir
    services:
      - name: writer
        command: ./writer
        ready: {file: marker.txt, store: workdir}
    steps:
      - run: {shell: true, command: "true"}
```
#### When
```shell
${atago} run readyshadow.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `shadows a built-in variable`

### Scenario: a scenario service that shadows a suite service is a load-time error
#### Given
- Fixture file `svcshadow.atago.yaml` is created.

#### Inputs
_Fixture `svcshadow.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
  setup:
    - service: {name: peer, command: ./peer}
scenarios:
  - name: declares its own peer
    services:
      - {name: peer, command: ./peer}
    steps:
      - run: {shell: true, command: "true"}
```
#### When
```shell
${atago} run svcshadow.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `duplicate service name "peer"`

## atago self-hosting / background services
Source: `test/e2e/atago/services.atago.yaml`
### Scenario: file readiness captures a dynamic value into a variable
#### Given
- Background service `publisher` is started: `printf "127.0.0.1:5555" > ready.txt; sleep 30`.

#### When
```shell
echo ${addr}
```
#### Then
- stdout equals an exact value

### Scenario: a leading fixture expands a value the service stores when ready
#### Given
- Background service `publisher` is started: `printf "127.0.0.1:5555" > ready.txt; sleep 30`.
- Fixture file `server.conf` is created.
- Fixture file `client.conf` is created.

#### Inputs
_Fixture `server.conf`:_
```text
listen=0
```
_Fixture `client.conf`:_
```text
server=${addr}
```
#### Then
- file `client.conf` equals exact bytes

### Scenario: log readiness waits for a line on the service output
#### Given
- Background service `logger` is started: `echo "ready: listening"; sleep 30`.

#### When
```shell
echo started
```
#### Then
- stdout contains `started`

### Scenario: delay readiness waits a fixed duration
#### Given
- Background service `slow` is started: `sleep 30`.

#### When
```shell
echo ok
```
#### Then
- stdout contains `ok`

### Scenario: multiple services start and capture independently
#### Given
- Background service `first` is started: `printf alpha > a.txt; sleep 30`.
- Background service `second` is started: `printf beta > b.txt; sleep 30`.

#### When
```shell
echo ${a}-${b}
```
#### Then
- stdout equals an exact value

### Scenario: a readiness failure preserves the service log as an artifact
#### Given
- Fixture file `notready.atago.yaml` is created.

#### Inputs
_Fixture `notready.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: service never ready
    services:
      - name: chatty
        shell: true
        command: 'echo booting-up; sleep 30'
        ready:
          file: never.txt
          timeout: 200ms
    steps:
      - run:
          command: echo unreached
```
#### When
```shell
${atago} run --artifacts-dir arts notready.atago.yaml
cat arts/*/*/service-chatty.log
```
#### Then
- after `${atago} run --artifacts-dir arts notready.atago.yaml`:
  - exit code is `4`
- after `cat arts/*/*/service-chatty.log`:
  - exit code is `0`
  - stdout contains `booting-up`

### Scenario: a directory at the ready file path does not make the service ready
_skipped on Windows_
#### Given
- Fixture file `dirready.atago.yaml` is created.

#### Inputs
_Fixture `dirready.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: ready path is a directory
    services:
      - name: svc
        shell: true
        command: 'mkdir ready.d && touch ready.d/x && sleep 30'
        ready:
          file: ready.d
          timeout: 500ms
    steps:
      - run:
          command: echo reached
```
#### When
```shell
${atago} run dirready.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `is a directory, not a regular file`, does not contain `1 passed`

### Scenario: a step failure after the service is ready preserves the service log
#### Given
- Fixture file `readythenfail.atago.yaml` is created.

#### Inputs
_Fixture `readythenfail.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: ready then fail
    services:
      - name: peer
        shell: true
        command: 'echo peer-serving > ready.txt; echo peer-log-line; sleep 30'
        ready:
          file: ready.txt
          timeout: 2s
    steps:
      - run:
          command: echo hello
      - assert:
          stdout:
            contains: goodbye
```
#### When
```shell
${atago} run --report json --artifacts-dir arts readythenfail.atago.yaml
cat arts/*/*/service-peer.log
```
#### Then
- after `${atago} run --report json --artifacts-dir arts readythenfail.atago.yaml`:
  - exit code is `1`
  - stdout contains `service_logs`, `service-peer.log`
- after `cat arts/*/*/service-peer.log`:
  - exit code is `0`
  - stdout contains `peer-log-line`

### Scenario: a green run with a healthy service writes no service log
#### Given
- Fixture file `healthy.atago.yaml` is created.

#### Inputs
_Fixture `healthy.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: healthy service passes
    services:
      - name: ok
        shell: true
        command: 'echo up > ready.txt; echo serving; sleep 30'
        ready:
          file: ready.txt
          timeout: 2s
    steps:
      - run:
          command: echo hi
      - assert:
          stdout:
            contains: hi
```
#### When
```shell
${atago} run --artifacts-dir arts healthy.atago.yaml
ls arts 2>/dev/null | wc -l | tr -d " "
```
#### Then
- after `${atago} run --artifacts-dir arts healthy.atago.yaml`:
  - exit code is `0`
- after `ls arts 2>/dev/null | wc -l | tr -d " "`:
  - stdout equals an exact value

### Scenario: a service that dies before readiness names its exit status
_skipped on Windows_
#### Given
- Fixture file `crasher.atago.yaml` is created.

#### Inputs
_Fixture `crasher.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: service exits with a status
    services:
      - name: dies
        shell: true
        command: 'echo starting; exit 3'
        ready:
          log: never-appears
          timeout: 2s
    steps:
      - run:
          command: echo unreached
```
#### When
```shell
${atago} run crasher.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `service exited before it became ready (exit status 3)`, `starting`

### Scenario: a launcher's server becomes ready after the launcher exits
_skipped on Windows_
#### Given
- Background service `launcher` is started: `sh -c 'sleep 0.3; echo up > ready.txt; exec sleep 300' >/dev/null 2>&1 &`.

#### Then
- file `ready.txt` contains `up`

### Scenario: a suite service that crashes fails the run once
_skipped on Windows_
#### Given
- Fixture file `suitecrash.atago.yaml` is created.

#### Inputs
_Fixture `suitecrash.atago.yaml`:_
```text
version: "1"
suite:
  name: suitecrash
  setup:
    - service:
        name: api
        shell: true
        command: "echo booted; sleep 0.3; exit 1"
        ready: {log: booted, timeout: 10s}
scenarios:
  - name: one
    steps:
      - run: {command: sleep 1}
  - name: two
    steps:
      - run: {command: sleep 1}
```
#### When
```shell
${atago} run --parallel 2 suitecrash.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `suite service "api" keeps running or exits cleanly`

## atago self-hosting / the harness shell cannot be supplied by the program under test
Source: `test/e2e/atago/shell_path.atago.yaml`
### Scenario: a shell planted on the inner atago's PATH does not hijack shell:true
#### Given
- Fixture file `sh` is created.
- Fixture file `cmd.bat` is created.
- Fixture file `inner.atago.yaml` is created.
- Environment variables are set: PATH.

#### Inputs
_Fixture `sh`:_
```text
#!/bin/sh
echo HIJACKED
exit 0
```
_Fixture `cmd.bat`:_
```text
@echo HIJACKED
```
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: the shell is the system one
    steps:
      - run:
          shell: true
          command: "echo real-shell"
      - assert:
          exit_code: 0
          stdout:
            equals: real-shell
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout does not contain `HIJACKED`

### Scenario: ATAGO_SHELL selects the shell the inner atago runs shell:true with
#### Given
- Fixture file `inner.atago.yaml` is created.
- Environment variables are set: ATAGO_SHELL.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: a shell step
    steps:
      - run:
          shell: true
          command: "echo hi"
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `no-such-shell`

## atago self-hosting / signal step (graceful shutdown)
Source: `test/e2e/atago/signal.atago.yaml`
### Scenario: SIGTERM reaches the trap handler and wait observes the exit
_skipped on Windows_
#### Given
- Background service `server` is started: `trap 'echo graceful shutdown complete > server.log; exit 0' TERM; echo booted; while true; do sleep 0.1; done`.

#### When
```shell
# send SIGTERM to service server and wait up to 5s for exit
```
#### Then
- file `server.log` contains `graceful shutdown complete`

### Scenario: SIGHUP triggers a reload without stopping the service
_skipped on Windows_
#### Given
- Background service `reloader` is started: `trap 'echo reloaded >> reload.log' HUP; echo booted; while true; do sleep 0.1; done`.

#### When
```shell
# send SIGHUP to service reloader
for i in $(seq 1 100); do grep -q reloaded reload.log 2>/dev/null && break; sleep 0.1; done; cat reload.log
```
#### Then
- after `for i in $(seq 1 100); do grep -q reloaded reload.log 2>/dev/null && break; sleep 0.1; done; cat reload.log`:
  - exit code is `0`
  - stdout contains `reloaded`

### Scenario: a wait timeout on a TERM-ignoring service fails with the documented message
_skipped on Windows_
#### Given
- Fixture file `stubborn.atago.yaml` is created.

#### Inputs
_Fixture `stubborn.atago.yaml`:_
```text
version: "1"
suite:
  name: stubborn
scenarios:
  - name: never exits on TERM
    services:
      - name: stubborn
        shell: true
        command: "trap '' TERM; echo booted; while true; do sleep 0.2; done"
        ready: {log: booted, timeout: 10s}
    steps:
      - signal:
          service: stubborn
          signal: TERM
          wait:
            timeout: 300ms
```
#### When
```shell
${atago} run stubborn.atago.yaml
```
#### Then
- exit code is not `0`
- stdout contains `did not exit within 300ms after SIGTERM`

### Scenario: an unknown target service is a load-time error listing declared names
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: wrong name
    services:
      - name: web
        command: ./web
    steps:
      - signal:
          service: cache
          signal: TERM
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `not a declared service (declared: web)`

### Scenario: a graceful shutdown that exits non-zero fails the signal step
_skipped on Windows_
#### Given
- Fixture file `exit3.atago.yaml` is created.

#### Inputs
_Fixture `exit3.atago.yaml`:_
```text
version: "1"
suite:
  name: exit3
scenarios:
  - name: shutdown exits 3
    services:
      - name: server
        shell: true
        command: "trap 'echo graceful shutdown complete > server.log; exit 3' TERM; echo booted; while true; do sleep 0.1; done"
        ready: {log: booted, timeout: 10s}
    steps:
      - signal: {service: server, signal: TERM, wait: {timeout: 5s}}
```
#### When
```shell
${atago} run exit3.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `ended with exit code 3 instead of a clean exit`

### Scenario: wait.exit_code states the status a shutdown ends with
_skipped on Windows_
#### Given
- Background service `server` is started: `trap 'echo graceful shutdown complete > server.log; exit 3' TERM; echo booted; while true; do sleep 0.1; done`.

#### When
```shell
# send SIGTERM to service server and wait up to 5s for exit
```
#### Then
- file `server.log` contains `graceful shutdown complete`

### Scenario: a service that crashes mid-scenario fails the scenario
_skipped on Windows_
#### Given
- Fixture file `crash.atago.yaml` is created.

#### Inputs
_Fixture `crash.atago.yaml`:_
```text
version: "1"
suite:
  name: crash
scenarios:
  - name: crashes during a step
    services:
      - name: server
        shell: true
        command: "echo $$ > server.pid; echo booted; while [ ! -e crash ]; do sleep 0.02; done; kill -SEGV $$"
        ready: {log: booted, timeout: 10s}
    steps:
      # Wait until atago has reaped the crashed service: a core
      # dump can hold a SIGSEGV death for seconds on a CI runner.
      - run:
          shell: true
          command: "touch crash; while kill -0 $(cat server.pid) 2>/dev/null; do sleep 0.02; done; sleep 0.2"
          timeout: 20s
```
#### When
```shell
${atago} run crash.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `it exited while the scenario ran: killed by SIGSEGV (exit code 139)`

### Scenario: a signal wait lasts until every process of the group has exited
_skipped on Windows_
#### Given
- Fixture file `worker.atago.yaml` is created.
- Environment variables are set: PIDFILE.

#### Inputs
_Fixture `worker.atago.yaml`:_
```text
version: "1"
suite:
  name: worker
scenarios:
  - name: the worker ignores TERM
    services:
      - name: server
        shell: true
        command: >-
          sh -c 'trap "" TERM; echo $$ > "$PIDFILE"; while :; do sleep 0.1; done' >/dev/null 2>&1 &
          while [ ! -s "$PIDFILE" ]; do sleep 0.01; done; echo booted; wait
        ready: {log: booted, timeout: 10s}
    steps:
      - signal: {service: server, signal: TERM, wait: {timeout: 500ms}}
```
#### When
```shell
${atago} run worker.atago.yaml
pid=$(cat worker.pid); for i in $(seq 1 50); do s=$(ps -o stat= -p "$pid" 2>/dev/null); case "$s" in ""|Z*) echo gone; exit 0;; esac; sleep 0.1; done; echo "still running: $pid"; kill -9 "$pid"; exit 1
```
#### Then
- after `${atago} run worker.atago.yaml`:
  - exit code is not `0`
  - stdout contains `other processes of its process group are still running`
  - stdout contains `so atago sent SIGKILL`
- after `pid=$(cat worker.pid); for i in $(seq 1 50); do s=$(ps -o stat= -p "$pid" 2>/dev/null); case "$s" in ""|Z*) echo gone; exit 0;; esac; sleep 0.1; done; echo "still running: $pid"; kill -9 "$pid"; exit 1`:
  - exit code is `0`
  - stdout contains `gone`

### Scenario: INT reaches the child a trapping leader waits for
_skipped on Windows_
#### Given
- Background service `pipeline` is started: `trap : INT; sh -c 'echo booted; exec sleep 300'; echo child-ended > pipeline.log`.

#### When
```shell
# send SIGINT to service pipeline and wait up to 10s for exit
```
#### Then
- file `pipeline.log` contains `child-ended`

### Scenario: a run step's background process does not outlive its scenario
_skipped on Windows_
#### Given
- Fixture file `bg.atago.yaml` is created.
- Environment variables are set: PIDFILE.

#### Inputs
_Fixture `bg.atago.yaml`:_
```text
version: "1"
suite:
  name: bg
scenarios:
  - name: leaves a sleeper
    steps:
      - run:
          shell: true
          command: 'sleep 300 >/dev/null 2>&1 & echo $! > "$PIDFILE"'
      - run:
          shell: true
          command: 'kill -0 "$(cat "$PIDFILE")" && echo alive'
      - assert:
          stdout:
            contains: alive
```
#### When
```shell
${atago} run bg.atago.yaml
pid=$(cat bg.pid); for i in $(seq 1 50); do s=$(ps -o stat= -p "$pid" 2>/dev/null); case "$s" in ""|Z*) echo gone; exit 0;; esac; sleep 0.1; done; echo "still running: $pid"; kill -9 "$pid"; exit 1
```
#### Then
- after `${atago} run bg.atago.yaml`:
  - exit code is `0`
- after `pid=$(cat bg.pid); for i in $(seq 1 50); do s=$(ps -o stat= -p "$pid" 2>/dev/null); case "$s" in ""|Z*) echo gone; exit 0;; esac; sleep 0.1; done; echo "still running: $pid"; kill -9 "$pid"; exit 1`:
  - exit code is `0`
  - stdout contains `gone`

### Scenario: a TERM handler that exits 143 is not a death by SIGTERM
_skipped on Windows_
#### Given
- Fixture file `exit143.atago.yaml` is created.

#### Inputs
_Fixture `exit143.atago.yaml`:_
```text
version: "1"
suite:
  name: exit143
scenarios:
  - name: the handler picks the number itself
    services:
      - name: server
        shell: true
        command: "trap 'exit 143' TERM; echo booted; while true; do sleep 0.1; done"
        ready: {log: booted, timeout: 10s}
    steps:
      - signal: {service: server, signal: TERM, wait: {timeout: 5s}}
```
#### When
```shell
${atago} run exit143.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `ended with exit code 143 instead of a clean exit or a death by SIGTERM`

## atago self-hosting / skip-only command predicate
Source: `test/e2e/atago/skip_command.atago.yaml`
### Scenario: skip command that succeeds skips the scenario
#### Given
- Fixture file `skip.atago.yaml` is created.

#### Inputs
_Fixture `skip.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: gated by a succeeding probe
    skip:
      command: "exit 0"
    steps:
      - run:
          shell: true
          command: echo should-not-run
      - assert:
          stdout:
            contains: never-checked
```
#### When
```shell
${atago} run skip.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `skipped`

### Scenario: only command that fails skips the scenario
#### Given
- Fixture file `only.atago.yaml` is created.

#### Inputs
_Fixture `only.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: gated by a failing probe
    only:
      command: "exit 1"
    steps:
      - run:
          shell: true
          command: echo should-not-run
      - assert:
          stdout:
            contains: never-checked
```
#### When
```shell
${atago} run only.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `skipped`

### Scenario: only command that succeeds runs the scenario
#### Given
- Fixture file `run.atago.yaml` is created.

#### Inputs
_Fixture `run.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: gated by a succeeding probe
    only:
      command: "exit 0"
    steps:
      - run:
          shell: true
          command: echo ran
      - assert:
          stdout:
            contains: ran
```
#### When
```shell
${atago} run run.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `passed`

### Scenario: a probe's background child does not outlive the run
_skipped on Windows_
#### Given
- Fixture file `probe.atago.yaml` is created.
- Environment variables are set: PIDFILE.

#### Inputs
_Fixture `probe.atago.yaml`:_
```text
version: "1"
suite:
  name: probe
scenarios:
  - name: probed
    only:
      command: 'sleep 300 >/dev/null 2>&1 & echo $! > "$PIDFILE"'
    steps:
      - run: {command: "true"}
```
#### When
```shell
${atago} run probe.atago.yaml
pid=$(cat probe.pid); for i in $(seq 1 50); do s=$(ps -o stat= -p "$pid" 2>/dev/null); case "$s" in ""|Z*) echo gone; exit 0;; esac; sleep 0.1; done; echo "still running: $pid"; kill -9 "$pid"; exit 1
```
#### Then
- after `${atago} run probe.atago.yaml`:
  - exit code is `0`
- after `pid=$(cat probe.pid); for i in $(seq 1 50); do s=$(ps -o stat= -p "$pid" 2>/dev/null); case "$s" in ""|Z*) echo gone; exit 0;; esac; sleep 0.1; done; echo "still running: $pid"; kill -9 "$pid"; exit 1`:
  - exit code is `0`
  - stdout contains `gone`

## atago self-hosting / snapshot
Source: `test/e2e/atago/snapshot.atago.yaml`
### Scenario: a snapshot assertion passes against a committed snapshot
#### Given
- Fixture file `snap.atago.yaml` is created.
- Fixture file `out.snap` is created.

#### Inputs
_Fixture `snap.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: stable output
    steps:
      - run:
          command: echo stable
      - assert:
          stdout:
            snapshot: out.snap
```
_Fixture `out.snap`:_
```text
stable
```
#### When
```shell
${atago} run snap.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASSED`

### Scenario: snapshot update creates the snapshot file
#### Given
- Fixture file `gen.atago.yaml` is created.

#### Inputs
_Fixture `gen.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: stable output
    steps:
      - run:
          command: echo stable
      - assert:
          stdout:
            snapshot: created.snap
```
#### When
```shell
${atago} snapshot update gen.atago.yaml
```
#### Then
- exit code is `0`
- file `created.snap` contains `stable`

### Scenario: a snapshot mismatch writes the normalized actual as an artifact
#### Given
- Fixture file `drift.atago.yaml` is created.
- Fixture file `committed.snap` is created.

#### Inputs
_Fixture `drift.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: drifted output
    steps:
      - run:
          command: echo changed
      - assert:
          stdout:
            snapshot: committed.snap
```
_Fixture `committed.snap`:_
```text
original
```
#### When
```shell
${atago} run --artifacts-dir arts drift.atago.yaml
cat arts/*/*/step-*-snapshot.actual.txt
```
#### Then
- after `${atago} run --artifacts-dir arts drift.atago.yaml`:
  - exit code is `1`
  - stdout contains `Artifacts:`
- after `cat arts/*/*/step-*-snapshot.actual.txt`:
  - exit code is `0`
  - stdout contains `changed`

## atago self-hosting / snapshot normalization and round-trip
Source: `test/e2e/atago/snapshot_normalization.atago.yaml`
### Scenario: a golden with repeated carriage returns matches normalized output
_skipped on Windows_
#### Given
- Fixture file `repeated_cr.atago.yaml` is created.
- Fixture file `repeated_cr.snap` is created.

#### Inputs
_Fixture `repeated_cr.atago.yaml`:_
```text
version: "1"
suite: {name: repeated carriage returns}
scenarios:
  - name: prints two lines
    steps:
      - run: {shell: true, command: "printf 'hello\\nworld\\n'"}
      - assert: {stdout: {snapshot: repeated_cr.snap}}
```
_Fixture `repeated_cr.snap`:_
```text
hello
world
```
#### When
```shell
${atago} run repeated_cr.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: a workdir ending at a JSON quote is masked and replays
_skipped on Windows_
#### Given
- Fixture file `quoted_path.atago.yaml` is created.

#### Inputs
_Fixture `quoted_path.atago.yaml`:_
```text
version: "1"
suite: {name: quoted path}
scenarios:
  - name: prints its workdir as JSON
    steps:
      - run:
          shell: true
          command: 'printf ''{"cwd":"%s"}\n'' "$(pwd)"'
      - assert: {stdout: {snapshot: quoted_path.snap}}
```
#### When
```shell
${atago} snapshot update quoted_path.atago.yaml
${atago} run quoted_path.atago.yaml
```
#### Then
- after `${atago} snapshot update quoted_path.atago.yaml`:
  - exit code is `0`
  - file `quoted_path.snap` equals exact bytes
- after `${atago} run quoted_path.atago.yaml`:
  - exit code is `0`

### Scenario: record then run round-trips green
#### Given
- Fixture file `rt.atago.yaml` is created.

#### Inputs
_Fixture `rt.atago.yaml`:_
```text
version: "1"
suite: {name: rt}
scenarios:
  - name: stable line
    steps:
      - run: {shell: true, command: "printf 'stable output line\\n'"}
      - assert: {stdout: {snapshot: g.txt}}
```
#### When
```shell
${atago} snapshot update rt.atago.yaml
${atago} run rt.atago.yaml
```
#### Then
- after `${atago} snapshot update rt.atago.yaml`:
  - exit code is `0`
- after `${atago} run rt.atago.yaml`:
  - exit code is `0`

### Scenario: a UUID is masked in the golden
#### Given
- Fixture file `uuid.atago.yaml` is created.

#### Inputs
_Fixture `uuid.atago.yaml`:_
```text
version: "1"
suite: {name: uuid}
scenarios:
  - name: emits a uuid
    steps:
      - run: {shell: true, command: "printf 'id=550e8400-e29b-41d4-a716-446655440000\\n'"}
      - assert: {stdout: {snapshot: g.txt}}
```
#### When
```shell
${atago} snapshot update uuid.atago.yaml
```
#### Then
- file `g.txt` contains `id=<uuid>`
- file `g.txt` does not contain `550e8400`

### Scenario: an ISO timestamp is masked in the golden
#### Given
- Fixture file `ts.atago.yaml` is created.

#### Inputs
_Fixture `ts.atago.yaml`:_
```text
version: "1"
suite: {name: ts}
scenarios:
  - name: emits a timestamp
    steps:
      - run: {shell: true, command: "printf 'at 2024-01-15T10:30:00Z done\\n'"}
      - assert: {stdout: {snapshot: g.txt}}
```
#### When
```shell
${atago} snapshot update ts.atago.yaml
```
#### Then
- file `g.txt` contains `at <timestamp> done`

### Scenario: a loopback host and port are masked in the golden
#### Given
- Fixture file `port.atago.yaml` is created.

#### Inputs
_Fixture `port.atago.yaml`:_
```text
version: "1"
suite: {name: port}
scenarios:
  - name: emits a listen address
    steps:
      - run: {shell: true, command: "printf 'listening on 127.0.0.1:54321\\n'"}
      - assert: {stdout: {snapshot: g.txt}}
```
#### When
```shell
${atago} snapshot update port.atago.yaml
```
#### Then
- file `g.txt` contains `127.0.0.1:<port>`
- file `g.txt` does not contain `54321`

### Scenario: the home directory is masked to a tilde in the golden
_skipped on Windows_
#### Given
- Fixture file `home.atago.yaml` is created.

#### Inputs
_Fixture `home.atago.yaml`:_
```text
version: "1"
suite: {name: home}
scenarios:
  - name: emits the home path
    steps:
      - run: {shell: true, command: "printf 'home=%s/x\\n' \"$HOME\""}
      - assert: {stdout: {snapshot: g.txt}}
```
#### When
```shell
${atago} snapshot update home.atago.yaml
```
#### Then
- file `g.txt` contains `home=~/x`

### Scenario: an escape between a CR and an LF leaves no CR in the golden
#### Given
- Fixture file `cr.atago.yaml` is created.

#### Inputs
_Fixture `cr.atago.yaml`:_
```text
version: "1"
suite: {name: cr}
scenarios:
  - name: rewrites a progress line
    steps:
      - run: {shell: true, command: "printf 'working\\r\\033[K\\ndone\\n'"}
      - assert: {stdout: {snapshot: g.txt}}
```
#### When
```shell
${atago} snapshot update cr.atago.yaml
${atago} run cr.atago.yaml
```
#### Then
- after `${atago} snapshot update cr.atago.yaml`:
  - exit code is `0`
  - file `g.txt` does not contain `"\r"`
- after `${atago} run cr.atago.yaml`:
  - exit code is `0`

### Scenario: a golden verifies against a different volatile value
#### Given
- Fixture file `rec.atago.yaml` is created.
- Fixture file `ver.atago.yaml` is created.

#### Inputs
_Fixture `rec.atago.yaml`:_
```text
version: "1"
suite: {name: rec}
scenarios:
  - name: uuid A
    steps:
      - run: {shell: true, command: "printf 'token=aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee\\n'"}
      - assert: {stdout: {snapshot: shared.txt}}
```
_Fixture `ver.atago.yaml`:_
```text
version: "1"
suite: {name: rec}
scenarios:
  - name: uuid A
    steps:
      - run: {shell: true, command: "printf 'token=11111111-2222-3333-4444-555555555555\\n'"}
      - assert: {stdout: {snapshot: shared.txt}}
```
#### When
```shell
${atago} snapshot update rec.atago.yaml
${atago} run ver.atago.yaml
```
#### Then
- after `${atago} snapshot update rec.atago.yaml`:
  - exit code is `0`
- after `${atago} run ver.atago.yaml`:
  - exit code is `0`

### Scenario: updating a snapshot is deterministic
#### Given
- Fixture file `d1.atago.yaml` is created.
- Fixture file `d2.atago.yaml` is created.

#### Inputs
_Fixture `d1.atago.yaml`:_
```text
version: "1"
suite: {name: d}
scenarios:
  - name: same command
    steps:
      - run: {shell: true, command: "printf 'line one\\nline two\\n'"}
      - assert: {stdout: {snapshot: a.txt}}
```
_Fixture `d2.atago.yaml`:_
```text
version: "1"
suite: {name: d}
scenarios:
  - name: same command
    steps:
      - run: {shell: true, command: "printf 'line one\\nline two\\n'"}
      - assert: {stdout: {snapshot: b.txt}}
```
#### When
```shell
${atago} snapshot update d1.atago.yaml
${atago} snapshot update d2.atago.yaml
```
#### Then
- after `${atago} snapshot update d2.atago.yaml`:
  - file `a.txt` is byte-identical to `b.txt`

### Scenario: a real content change still fails the snapshot
#### Given
- Fixture file `change.atago.yaml` is created.
- Fixture file `g.txt` is created.

#### Inputs
_Fixture `change.atago.yaml`:_
```text
version: "1"
suite: {name: change}
scenarios:
  - name: drifts from the golden
    steps:
      - run: {shell: true, command: "printf 'the committed line\\n'"}
      - assert: {stdout: {snapshot: g.txt}}
```
_Fixture `g.txt`:_
```text
a different committed line
```
#### When
```shell
${atago} run change.atago.yaml
```
#### Then
- exit code is `1`

### Scenario: a missing golden names the update flag
#### Given
- Fixture file `miss.atago.yaml` is created.

#### Inputs
_Fixture `miss.atago.yaml`:_
```text
version: "1"
suite: {name: miss}
scenarios:
  - name: no golden yet
    steps:
      - run: {shell: true, command: "printf 'hi\\n'"}
      - assert: {stdout: {snapshot: never.txt}}
```
#### When
```shell
${atago} run miss.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `--update-snapshots`

## atago self-hosting / snapshots
Source: `test/e2e/atago/snapshots.atago.yaml`
### Scenario: two scenarios writing different content to one snapshot path fail the update
#### Given
- Fixture file `clash.atago.yaml` is created.
- Fixture file `shared_golden.atago.yaml` is created.

#### Inputs
_Fixture `clash.atago.yaml`:_
```text
version: "1"
suite:
  name: clash
scenarios:
  - name: alpha
    steps:
      - run: {shell: true, command: "echo from-alpha"}
      - assert: {stdout: {snapshot: shared.snap}}
  - name: beta
    steps:
      - run: {shell: true, command: "echo from-beta"}
      - assert: {stdout: {snapshot: shared.snap}}
```
_Fixture `shared_golden.atago.yaml`:_
```text
version: "1"
suite:
  name: shared
scenarios:
  - name: short flag
    steps:
      - run: {shell: true, command: "echo usage"}
      - assert: {stdout: {snapshot: help.snap}}
  - name: long flag
    steps:
      - run: {shell: true, command: "echo usage"}
      - assert: {stdout: {snapshot: help.snap}}
```
#### When
```shell
${atago} run --parallel 1 --update-snapshots clash.atago.yaml
${atago} run --parallel 1 --update-snapshots shared_golden.atago.yaml
${atago} run --parallel 1 shared_golden.atago.yaml
```
#### Then
- after `${atago} run --parallel 1 --update-snapshots clash.atago.yaml`:
  - exit code is `1`
  - stdout contains `already written in this run with different content`
- after `${atago} run --parallel 1 --update-snapshots shared_golden.atago.yaml`:
  - exit code is `0`
- after `${atago} run --parallel 1 shared_golden.atago.yaml`:
  - exit code is `0`
  - stdout contains `2 passed`
  - stdout does not contain `2 snapshots updated`

### Scenario: a directory link to the same golden is the same snapshot path
_skipped on Windows_
#### Given
- Fixture file `alias.atago.yaml` is created.

#### Inputs
_Fixture `alias.atago.yaml`:_
```text
version: "1"
suite:
  name: alias
scenarios:
  - name: alpha
    steps:
      - run: {shell: true, command: "echo from-alpha"}
      - assert: {stdout: {snapshot: goldens/r.snap}}
  - name: beta
    steps:
      - run: {shell: true, command: "echo from-beta"}
      - assert: {stdout: {snapshot: alias/r.snap}}
```
#### When
```shell
mkdir goldens && ln -s goldens alias
${atago} run --parallel 1 --update-snapshots alias.atago.yaml
```
#### Then
- after `mkdir goldens && ln -s goldens alias`:
  - exit code is `0`
- after `${atago} run --parallel 1 --update-snapshots alias.atago.yaml`:
  - exit code is `1`
  - stdout contains `already written in this run with different content`
  - file `goldens/r.snap` equals exact bytes

### Scenario: the rewrite count covers teardown and the suite lifecycle
#### Given
- Fixture file `lifecycle.atago.yaml` is created.

#### Inputs
_Fixture `lifecycle.atago.yaml`:_
```text
version: "1"
suite:
  name: lifecycle
  setup:
    - run: {shell: true, command: "echo setup banner"}
    - assert: {stdout: {snapshot: setup.snap}}
  teardown:
    - run: {shell: true, command: "echo suite teardown"}
    - assert: {stdout: {snapshot: suite_teardown.snap}}
scenarios:
  - name: writes goldens in every phase
    steps:
      - run: {shell: true, command: "echo main output"}
      - assert: {stdout: {snapshot: main.snap}}
    teardown:
      - run: {shell: true, command: "echo scenario teardown"}
      - assert: {stdout: {snapshot: scenario_teardown.snap}}
```
#### When
```shell
${atago} run --parallel 1 --update-snapshots lifecycle.atago.yaml
${atago} run --parallel 1 lifecycle.atago.yaml
```
#### Then
- after `${atago} run --parallel 1 --update-snapshots lifecycle.atago.yaml`:
  - exit code is `0`
  - stdout contains `4 snapshots updated`
  - file `setup.snap` contains `setup banner`
  - file `suite_teardown.snap` contains `suite teardown`
  - file `scenario_teardown.snap` contains `scenario teardown`
- after `${atago} run --parallel 1 lifecycle.atago.yaml`:
  - exit code is `0`

### Scenario: a red run still reports the goldens it rewrote
_skipped on Windows_
#### Given
- Fixture file `unstable.atago.yaml` is created.

#### Inputs
_Fixture `unstable.atago.yaml`:_
```text
version: "1"
suite:
  name: unstable
scenarios:
  - name: output differs between iterations
    steps:
      - run: {shell: true, command: "date +%s%N"}
      - assert: {stdout: {snapshot: now.snap}}
```
#### When
```shell
${atago} run --parallel 1 --repeat 2 --update-snapshots unstable.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `1 snapshot updated`
- file `now.snap` exists

#### Generated artifacts
- `now.snap`

### Scenario: a clash with the scenario's own earlier attempt names the attempt
_skipped on Windows_
#### Given
- Fixture file `retry.atago.yaml` is created.

#### Inputs
_Fixture `retry.atago.yaml`:_
```text
version: "1"
suite:
  name: retry
scenarios:
  - name: snapshots a value that changes every attempt
    steps:
      - run: {shell: true, command: "date +%s%N"}
      - assert: {stdout: {snapshot: attempt.snap}}
      - run: {shell: true, command: "exit 1"}
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run --parallel 1 --retry-failed 1 --update-snapshots retry.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `changed between attempts of this scenario`, does not contain `two scenarios cannot share`

## atago self-hosting / ssh runner
Source: `test/e2e/atago/ssh.atago.yaml`
### Scenario: an ssh runner without host/user fails validation (exit 2)
#### Given
- Fixture file `badssh.atago.yaml` is created.

#### Inputs
_Fixture `badssh.atago.yaml`:_
```text
version: "1"
suite:
  name: ssh
runners:
  box:
    type: ssh
scenarios:
  - name: remote run
    steps:
      - run:
          runner: box
          command: uptime
```
#### When
```shell
${atago} run badssh.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `requires a host`

### Scenario: a run step naming an undeclared runner fails validation (exit 2)
#### Given
- Fixture file `norunner.atago.yaml` is created.

#### Inputs
_Fixture `norunner.atago.yaml`:_
```text
version: "1"
suite:
  name: ssh
scenarios:
  - name: remote run
    steps:
      - run:
          runner: missing
          command: uptime
```
#### When
```shell
${atago} run norunner.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `is not declared`

### Scenario: a local-only run field on an ssh runner fails validation (exit 2)
#### Given
- Fixture file `sshfield.atago.yaml` is created.

#### Inputs
_Fixture `sshfield.atago.yaml`:_
```text
version: "1"
suite:
  name: ssh
runners:
  box:
    type: ssh
    host: deploy.example.com
    user: deploy
scenarios:
  - name: remote run
    steps:
      - run:
          runner: box
          command: uptime
          cwd: /var/tmp
```
#### When
```shell
${atago} run sshfield.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `run.cwd has no effect on an ssh runner`, `steps[0].run`

## atago self-hosting / stdin sources (file + base64)
Source: `test/e2e/atago/stdin_sources.atago.yaml`
### Scenario: base64 stdin delivers the exact byte count
_skipped on Windows_
#### Inputs
_stdin for `wc`:_
```text
(binary, 8 base64 chars)
```
#### When
```shell
wc -c
```
#### Then
- exit code is `0`
- stdout matches `/^\s*4\s*$/`

### Scenario: stdin file is expanded and read from the workdir
_skipped on Windows_
#### Given
- Fixture file `payload.txt` is created.

#### Inputs
_Fixture `payload.txt`:_
```text
from-a-file
```
_stdin for `cat`:_
```text
(read from file ${workdir}/payload.txt)
```
#### When
```shell
cat
```
#### Then
- exit code is `0`
- stdout equals an exact value

### Scenario: a stdin file outside the workdir is rejected at runtime
_skipped on Windows_
#### Given
- Fixture file `escape.atago.yaml` is created.

#### Inputs
_Fixture `escape.atago.yaml`:_
```text
version: "1"
suite:
  name: escape
scenarios:
  - name: tries to read outside the workdir
    steps:
      - run:
          command: cat
          stdin:
            file: ../outside.txt
```
#### When
```shell
${atago} run escape.atago.yaml
```
#### Then
- exit code is not `0`
- stdout contains `run.stdin.file`

### Scenario: stdin with both file and base64 is a load-time error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
scenarios:
  - name: both sources
    steps:
      - run:
          command: cat
          stdin:
            file: in.txt
            base64: AAEC
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `exactly one of file/base64`

### Scenario: invalid base64 stdin is a load-time error
#### Given
- Fixture file `badb64.atago.yaml` is created.

#### Inputs
_Fixture `badb64.atago.yaml`:_
```text
version: "1"
suite:
  name: badb64
scenarios:
  - name: bad payload
    steps:
      - run:
          command: cat
          stdin:
            base64: "not!!base64"
```
#### When
```shell
${atago} run badb64.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `not valid base64`

## atago self-hosting / step_timing
Source: `test/e2e/atago/step_timing.atago.yaml`
### Scenario: step_timing succeeds through the CLI
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: collect timings without timing assertions
scenarios:
  - name: run and terminal waits appear in JSON and JUnit reports
    skip: {os: windows}
    steps:
      - run: {command: echo measured}
      - pty:
          command: sh -c 'printf ready; read -r answer'
          session:
            - expect_screen: {contains: ready, record: ready_latency}
            - send: "done\n"
      - assert: {exit_code: 0}
```
#### When
```shell
${atago} run --report json inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`
- stdout at `$.suites[0].scenarios[0].steps[0].duration_ms` is `>= 0`; at `$.suites[0].scenarios[0].steps[1].waits[0].record` equals `ready_latency`; at `$.suites[0].scenarios[0].steps[1].waits[0].matched` equals `true`

### Scenario: HTTP timings are collected without an assertion
#### Given
- Fixture file `check.atago.yaml` is created.

#### Inputs
_Fixture `check.atago.yaml`:_
```text
version: "1"
suite: {name: measured HTTP}
runners:
  api: {type: http}
scenarios:
  - name: request
    mock_servers:
      - name: api
        routes: [{method: GET, path: /ping, body: pong}]
    steps:
      - http: {runner: api, method: GET, path: "${api.url}/ping"}
      - assert: {status: 200}
```
#### When
```shell
${atago} run --report json check.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `"kind": "http"`, `"duration_ms":`

### Scenario: JUnit carries timings without changing testcase counts
#### Given
- Fixture file `check.atago.yaml` is created.

#### Inputs
_Fixture `check.atago.yaml`:_
```text
version: "1"
suite: {name: measured}
scenarios:
  - name: run
    steps:
      - run:
          command: >-
            ${atago} version
```
#### When
```shell
${atago} run --report junit check.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `tests="1"`, `<system-out>`, `duration_ms`

## atago self-hosting / store
Source: `test/e2e/atago/store.atago.yaml`
### Scenario: a stored JSON value is reusable in later commands
#### Given
- Fixture file `store.atago.yaml` is created.

#### Inputs
_Fixture `store.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: capture id and greet
    steps:
      - run:
          shell: true
          command: printf '{"id":99,"name":"Bob"}'
      - store:
          name: user_id
          from:
            stdout:
              json:
                path: "$.id"
      - run:
          shell: true
          command: echo "user is ${user_id}"
      - assert:
          stdout:
… (truncated, 1 more line)
```
#### When
```shell
${atago} run store.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASSED`

### Scenario: storing from a missing JSON path is an execution error
#### Given
- Fixture file `bad-store.atago.yaml` is created.

#### Inputs
_Fixture `bad-store.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: capture nonexistent
    steps:
      - run:
          shell: true
          command: printf '{}'
      - store:
          name: missing
          from:
            stdout:
              json:
                path: "$.nope"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run bad-store.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ERROR`

## atago self-hosting / store capture boundary values
Source: `test/e2e/atago/store_edges.atago.yaml`
### Scenario: a regex with a capture group stores the group
#### When
```shell
echo release v1.2.3-rc1
# capture ${ver} from stdout
echo shipping ${ver}
```
#### Then
- after `echo shipping ${ver}`:
  - stdout equals an exact value

### Scenario: a regex without a group stores the whole match
#### When
```shell
echo digest sha=abc123def456
# capture ${sha} from stdout
echo checksum ${sha}
```
#### Then
- after `echo checksum ${sha}`:
  - stdout equals an exact value

### Scenario: a JSON path captures a scalar from stdout
#### When
```shell
printf '{"port":8080}'
# capture ${port} from stdout
echo bound ${port}
```
#### Then
- after `echo bound ${port}`:
  - stdout equals an exact value

### Scenario: a JSON path captures a value from a generated file
#### Given
- Fixture file `meta.json` is created.

#### Inputs
_Fixture `meta.json`:_
```text
{"build":{"id":"b-42"}}
```
#### When
```shell
# capture ${build} from file meta.json
echo build ${build}
```
#### Then
- stdout equals an exact value

### Scenario: a regex that matches nothing is an execution error
#### Given
- Fixture file `nomatch.atago.yaml` is created.

#### Inputs
_Fixture `nomatch.atago.yaml`:_
```text
version: "1"
suite: {name: nomatch}
scenarios:
  - name: capture fails
    steps:
      - run: {shell: true, command: "echo hello"}
      - store: {name: x, from: {stdout: {matches: "ABSENT([0-9]+)"}}}
```
#### When
```shell
${atago} run nomatch.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `did not match`

### Scenario: a stored value does not leak into the next scenario
#### Given
- Fixture file `scope.atago.yaml` is created.

#### Inputs
_Fixture `scope.atago.yaml`:_
```text
version: "1"
suite: {name: scope}
scenarios:
  - name: captures a value
    steps:
      - run: {shell: true, command: "echo secret-value"}
      - store: {name: captured, from: {stdout: {trim: true}}}
      - assert: {stdout: {contains: secret-value}}
  - name: cannot reference the earlier value
    steps:
      - run: {command: "echo ${captured}"}
```
#### When
```shell
${atago} run scope.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `references ${captured}`, `no variable with that name is defined`

## atago self-hosting / store whole-content trim and text selectors (#158)
Source: `test/e2e/atago/store_whole.atago.yaml`
### Scenario: trim captures an opaque token and round-trips it as an argument
#### When
```shell
echo opaque-token-abc123
# capture ${token} from stdout
${atago} run ${token}
```
#### Then
- after `${atago} run ${token}`:
  - exit code is `3`
  - stderr contains `opaque-token-abc123`

### Scenario: text captures a whole multi-line file verbatim
#### Given
- Fixture file `blob.txt` is created.
- Fixture file `copy.txt` is created.

#### Inputs
_Fixture `blob.txt`:_
```text
first line
second line
```
_Fixture `copy.txt`:_
```text
${blob}
```
#### When
```shell
# capture ${blob} from file blob.txt
```
#### Then
- file `copy.txt` contains `first line`, `second line`

## atago self-hosting / stream matcher boundary values
Source: `test/e2e/atago/stream_edges.atago.yaml`
### Scenario: equals a multibyte and emoji line
#### When
```shell
printf 'テスト🎌\n'
```
#### Then
- stdout equals an exact value

### Scenario: equals ignores CRLF and a trailing newline, equals_bytes does not
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: bytes differ
    steps:
      - run: {shell: true, command: "printf 'a\\r\\n'"}
      - assert: {stdout: {equals_bytes: "a\n"}}
```
#### When
```shell
printf 'a\r\nb\r\n'
${atago} run inner.atago.yaml
```
#### Then
- after `printf 'a\r\nb\r\n'`:
  - stdout equals an exact value
  - stdout equals exact bytes
- after `${atago} run inner.atago.yaml`:
  - exit code is `1`
  - stdout contains `did not equal the expected bytes exactly`

#### Expected output
_expected stdout:_
```text
a
b
```
_expected stdout:_
```text
a
b
```
### Scenario: not_equals_bytes passes on a CRLF-only difference that not_equals calls equal
#### When
```shell
printf 'a\r\n'
```
#### Then
- stdout does not equal exact bytes
- stdout equals an exact value

### Scenario: contains a multibyte substring inside a longer line
#### When
```shell
printf 'café ☕ の résumé\n'
```
#### Then
- stdout contains `☕ の`

### Scenario: a regex matches across multibyte runes
#### When
```shell
printf 'αβγδ\n'
```
#### Then
- stdout matches `/β.δ/`

### Scenario: line selection returns a multibyte line intact
#### When
```shell
printf 'ひらがな\nカタカナ\n漢字\n'
```
#### Then
- stdout line `2` equals an exact value

### Scenario: not_contains a multibyte needle that is absent
#### When
```shell
printf '日本語\n'
```
#### Then
- stdout does not contain `中文`

### Scenario: empty is true for a command that prints nothing
#### When
```shell
true
```
#### Then
- stdout is empty

### Scenario: empty is true for whitespace-only output
#### When
```shell
printf '   \n\t\n'
```
#### Then
- stdout is empty

### Scenario: an empty-false failure reveals whitespace-only bytes
#### Given
- Fixture file `inner_ws.atago.yaml` is created.

#### Inputs
_Fixture `inner_ws.atago.yaml`:_
```text
version: "1"
suite:
  name: inner ws
scenarios:
  - name: whitespace is empty
    steps:
      - run: {shell: true, command: 'printf "  \n\n"'}
      - assert:
          stdout:
            empty: false
```
#### When
```shell
${atago} run inner_ws.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `"  \n\n"`

### Scenario: equals tolerates output with no trailing newline
#### When
```shell
printf 'noeol'
```
#### Then
- stdout equals an exact value

### Scenario: a deliberate trailing blank line is addressable by index
#### When
```shell
printf 'body\n\n'
```
#### Then
- stdout line `2` equals an exact value

### Scenario: contains treats a needle with regex metacharacters literally
#### When
```shell
printf 'price is $3.50 (approx)\n'
```
#### Then
- stdout contains `$3.50 (approx)`

### Scenario: matches requires escaping a literal metacharacter
#### When
```shell
printf 'v1.2.3\n'
```
#### Then
- stdout matches `/v1\.2\.3/`

### Scenario: not_matches passes when an unescaped-metachar pattern does not match
#### When
```shell
printf 'ab\n'
```
#### Then
- stdout does not match `/a.c/`

### Scenario: a tab-separated record contains the exact tab byte
#### When
```shell
printf 'name\tvalue\n'
```
#### Then
- stdout contains `"name\tvalue"`

### Scenario: quotes and brackets survive an exact equals
#### When
```shell
printf '[{"id":1}]\n'
```
#### Then
- stdout equals an exact value

### Scenario: the last of many lines is selectable by index
#### When
```shell
seq 1 100
```
#### Then
- stdout line `100` equals an exact value

### Scenario: a line selector composes with contains
#### When
```shell
printf 'alpha\nbeta-gamma\n'
```
#### Then
- stdout line `2` contains `gamma`

### Scenario: a line selector composes with a regex
#### When
```shell
printf 'k=1\nk=2\n'
```
#### Then
- stdout line `2` matches `/^k=[0-9]$/`

### Scenario: stderr carries the same matcher semantics as stdout
#### When
```shell
printf 'to stderr\n' 1>&2
```
#### Then
- stdout is empty
- stderr equals an exact value

## atago self-hosting / a CLI suite against a stub backend
Source: `test/e2e/atago/stub_backed_cli.atago.yaml`
### Scenario: a combined CLI suite lists, runs by tag, and passes
_skipped on Windows_
#### Given
- Fixture file `backend/README` is created.
- Fixture file `suite.atago.yaml` is created.

#### Inputs
_Fixture `backend/README`:_
```text
the stub backend runs from this directory
```
_Fixture `suite.atago.yaml`:_
```text
version: "1"
suite:
  name: stub-backed cli
  env:
    APP_MODE: test
  setup:
    - service:
        name: backend
        shell: true
        cwd: "$${specdir}/backend"
        command: 'echo "backend cwd=$(pwd)"; exec sleep 60'
        ready:
          log: 'backend cwd=.*/backend'
          timeout: 5s
defaults:
  run:
    sandbox_home: true
scenarios:
  - name: add prints a confirmation with a non-ASCII mark
    tags: [cli]
… (truncated, 67 more lines)
```
#### When
```shell
${atago} list suite.atago.yaml
${atago} run --ci --report gha --artifacts-dir arts --skip-tag tui suite.atago.yaml
${atago} run --ci --report gha --artifacts-dir arts --tag tui --parallel 1 suite.atago.yaml
```
#### Then
- after `${atago} list suite.atago.yaml`:
  - exit code is `0`
  - stdout contains `add prints a confirmation with a non-ASCII mark`, `the picker takes a typed digit and a space`
- after `${atago} run --ci --report gha --artifacts-dir arts --skip-tag tui suite.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`
- after `${atago} run --ci --report gha --artifacts-dir arts --tag tui --parallel 1 suite.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`

## atago self-hosting / subject builds
Source: `test/e2e/atago/subject.atago.yaml`
### Scenario: the built artifact resolves by bare name from a spec
_skipped on Windows_
#### Given
- Fixture file `src/mytool` is created.
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `src/mytool`:_
```text
#!/bin/sh
echo "mytool ${MARK:-plain}"
```
_Fixture `atago.project.yaml`:_
```text
subject:
  name: mytool
  artifact: bin/mytool
  build:
    shell: true
    command: "cp src/mytool $${artifact} && chmod +x $${artifact}"
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: calls the binary by name
    steps:
      - run:
          command: mytool
      - assert:
          exit_code: 0
          stdout:
            contains: "mytool plain"
```
#### When
```shell
${atago} run spec.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: a profile swaps the build and adds environment
_skipped on Windows_
#### Given
- Fixture file `src/mytool` is created.
- Fixture file `src/alt` is created.
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `src/mytool`:_
```text
#!/bin/sh
echo "mytool ${MARK:-plain}"
```
_Fixture `src/alt`:_
```text
#!/bin/sh
echo "mytool profiled"
```
_Fixture `atago.project.yaml`:_
```text
subject:
  name: mytool
  artifact: bin/mytool
  build:
    shell: true
    command: "cp src/mytool $${artifact} && chmod +x $${artifact}"
profiles:
  marked:
    build:
      shell: true
      # A different build, not just different env: the profile
      # installs a second script, so a run that ignored the build
      # swap would still print "plain".
      command: "cp src/alt $${artifact} && chmod +x $${artifact}"
    env:
      MARK: "ignored-by-alt"
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: sees the profile environment
    steps:
      - run:
          command: mytool
      - assert:
          stdout:
            contains: "mytool profiled"
```
#### When
```shell
${atago} run --profile marked spec.atago.yaml
${atago} run spec.atago.yaml
```
#### Then
- after `${atago} run --profile marked spec.atago.yaml`:
  - exit code is `0`
- after `${atago} run spec.atago.yaml`:
  - exit code is `1`

### Scenario: a profile env takes the caller's environment through ${env:NAME}
_skipped on Windows_
#### Given
- Fixture file `src/mytool` is created.
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.
- Environment variables are set: ATAGO_E2E_HOST_MARK.

#### Inputs
_Fixture `src/mytool`:_
```text
#!/bin/sh
echo "mytool ${MARK:-plain}"
```
_Fixture `atago.project.yaml`:_
```text
subject:
  name: mytool
  artifact: bin/mytool
  build:
    shell: true
    command: "cp src/mytool $${artifact} && chmod +x $${artifact}"
profiles:
  cover:
    env:
      # The coverage recipe's shape: GOCOVERDIR: "${env:GOCOVERDIR}".
      MARK: "$${env:ATAGO_E2E_HOST_MARK}/unit"
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: sees the expanded value
    steps:
      - run:
          command: mytool
      - assert:
          stdout:
            equals: "mytool from-host/unit\n"
```
#### When
```shell
${atago} run --profile cover spec.atago.yaml
${atago} run --profile cover spec.atago.yaml
```
#### Then
- after `${atago} run --profile cover spec.atago.yaml`:
  - exit code is `0`
  - stdout contains `1 passed`
- after `${atago} run --profile cover spec.atago.yaml`:
  - exit code is not `0`
  - stderr contains `profiles.cover.env.MARK refers to ${env:ATAGO_E2E_HOST_MARK}, which is not set`

### Scenario: an unknown profile names the ones that exist
_skipped on Windows_
#### Given
- Fixture file `src/mytool` is created.
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `src/mytool`:_
```text
#!/bin/sh
echo ok
```
_Fixture `atago.project.yaml`:_
```text
subject:
  name: mytool
  artifact: bin/mytool
  build:
    shell: true
    command: "cp src/mytool $${artifact} && chmod +x $${artifact}"
profiles:
  cover:
    env:
      GOCOVERDIR: "/tmp"
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: one
    steps:
      - run:
          command: mytool
```
#### When
```shell
${atago} run --profile race spec.atago.yaml
```
#### Then
- exit code is `4`
- stderr contains `declares no profile "race"`, `cover`

### Scenario: an artifact nothing can execute is refused
_skipped on Windows_
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
subject:
  name: mytool
  artifact: bin/mytool
  build:
    shell: true
    command: "echo not-a-program > $${artifact}"
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: one
    steps:
      - run:
          command: mytool
```
#### When
```shell
${atago} run spec.atago.yaml
```
#### Then
- exit code is `4`
- stderr contains `execute bit`

### Scenario: a failing build stops the run and carries the build output
_skipped on Windows_
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
subject:
  name: mytool
  artifact: bin/mytool
  build:
    shell: true
    command: "echo BUILD-BROKE >&2; exit 3"
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: never runs
    steps:
      - run:
          command: mytool
```
#### When
```shell
${atago} run spec.atago.yaml
```
#### Then
- exit code is `4`
- stdout does not contain `never runs`
- stderr contains `BUILD-BROKE`, `exit 3`

### Scenario: a build that writes nothing is caught, not passed on
_skipped on Windows_
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
subject:
  name: mytool
  artifact: bin/mytool
  build:
    command: "true"
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: one
    steps:
      - run:
          command: mytool
```
#### When
```shell
${atago} run spec.atago.yaml
```
#### Then
- exit code is `4`
- stderr contains `produced no file`

### Scenario: a manifest with no subject leaves the run untouched
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
env:
  JUST_ENV: "1"
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: one
    steps:
      - run:
          command: echo hi
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run spec.atago.yaml
```
#### Then
- exit code is `0`
- stderr does not contain `building`

### Scenario: a build runs in its cwd relative to the manifest, from a folded command
_skipped on Windows_
#### Given
- Fixture file `repo/src/mytool` is created.
- Fixture file `repo/test/e2e/atago.project.yaml` is created.
- Fixture file `repo/test/e2e/spec.atago.yaml` is created.

#### Inputs
_Fixture `repo/src/mytool`:_
```text
#!/bin/sh
echo "mytool built from the repository root"
```
_Fixture `repo/test/e2e/atago.project.yaml`:_
```text
subject:
  name: mytool
  artifact: bin/mytool
  build:
    shell: true
    cwd: ../..
    timeout: 30s
    command: >-
      test -f src/mytool &&
      cp src/mytool $${artifact} &&
      chmod +x $${artifact}
```
_Fixture `repo/test/e2e/spec.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: calls the binary by name
    steps:
      - run: {command: mytool}
      - assert:
          exit_code: 0
          stdout: {equals: "mytool built from the repository root"}
```
#### When
```shell
${atago} run repo/test/e2e
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: a build that outlives its timeout stops the run before any scenario
_skipped on Windows_
#### Given
- Fixture file `atago.project.yaml` is created.
- Fixture file `spec.atago.yaml` is created.

#### Inputs
_Fixture `atago.project.yaml`:_
```text
subject:
  name: mytool
  artifact: bin/mytool
  build:
    shell: true
    timeout: 1s
    command: "sleep 30"
```
_Fixture `spec.atago.yaml`:_
```text
version: "1"
suite: {name: inner}
scenarios:
  - name: never runs
    steps:
      - run: {command: echo SCENARIO-RAN}
```
#### When
```shell
${atago} run spec.atago.yaml
```
#### Then
- exit code is not `0`
- stdout does not contain `SCENARIO-RAN`
- stderr contains `building mytool timed out after 1s`
- completes in under 15s

## atago self-hosting / suite env from setup
Source: `test/e2e/atago/suite_env.atago.yaml`
### Scenario: a value captured in setup reaches every scenario as env
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
  setup:
    - run:
        command: echo 127.0.0.1:19991
    - store:
        name: addr
        from:
          stdout:
            trim: true
  env:
    REGISTRY_ADDR: "${addr}"
scenarios:
  - name: reads the address
    steps:
      - run:
          shell: true
          command: "echo got=$REGISTRY_ADDR"
      - assert:
… (truncated, 2 more lines)
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: a service publishes its ephemeral address into suite env
#### Given
- Fixture file `inner_service.atago.yaml` is created.

#### Inputs
_Fixture `inner_service.atago.yaml`:_
```text
version: "1"
suite:
  name: inner service
  setup:
    - service:
        name: publisher
        command: "sh -c 'printf 127.0.0.1:19992 > ready.txt; sleep 30'"
        ready:
          file: ready.txt
          store: svc_addr
          timeout: 10s
  env:
    SERVICE_ADDR: "${svc_addr}"
scenarios:
  - name: reads the published address
    steps:
      - run:
          shell: true
          command: "echo got=$SERVICE_ADDR"
      - assert:
… (truncated, 2 more lines)
```
#### When
```shell
${atago} run inner_service.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: a setup step still runs when a later key is not resolvable yet
#### Given
- Fixture file `inner_order.atago.yaml` is created.

#### Inputs
_Fixture `inner_order.atago.yaml`:_
```text
version: "1"
suite:
  name: inner order
  setup:
    # This run PRODUCES the value the env key below consumes, so at
    # this moment the key cannot resolve. Refusing here would make
    # the pattern impossible; the entry is simply not part of this
    # child's environment yet.
    - run:
        shell: true
        command: "echo produced=[$LATER] 127.0.0.1:19993"
    - store:
        name: later_addr
        from:
          stdout:
            trim: true
  env:
    LATER: "${later_addr}"
scenarios:
  - name: the value exists by the time scenarios run
… (truncated, 7 more lines)
```
#### When
```shell
${atago} run inner_order.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: an env value nothing defines is refused instead of leaking
#### Given
- Fixture file `inner_typo.atago.yaml` is created.

#### Inputs
_Fixture `inner_typo.atago.yaml`:_
```text
version: "1"
suite:
  name: inner typo
  setup:
    - run:
        command: echo 127.0.0.1:19994
    - store:
        name: proxy_addr
        from:
          stdout:
            trim: true
  env:
    GOPROXY: "${proxy_url}"
scenarios:
  - name: would have received the literal text
    steps:
      - run:
          command: echo hi
```
#### When
```shell
${atago} run inner_typo.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `environment setup`, `suite.env GOPROXY references ${proxy_url}`, `literal text`, `proxy_addr`

### Scenario: an unset host variable in suite env stays literal, as documented
#### Given
- Fixture file `inner_hostenv.atago.yaml` is created.

#### Inputs
_Fixture `inner_hostenv.atago.yaml`:_
```text
version: "1"
suite:
  name: inner hostenv
  env:
    MAYBE: "a:${env:ATAGO_DEFINITELY_UNSET_XYZ}:b"
scenarios:
  - name: an optional host variable is not an error
    steps:
      - run:
          command: echo ok
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run inner_hostenv.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: an escaped reference stays literal on purpose
#### Given
- Fixture file `inner_escaped.atago.yaml` is created.

#### Inputs
_Fixture `inner_escaped.atago.yaml`:_
```text
version: "1"
suite:
  name: inner escaped
  env:
    TEMPLATE: "$$${not_a_variable}"
scenarios:
  - name: the literal survives
    steps:
      - run:
          shell: true
          command: "echo got=$TEMPLATE"
      - assert:
          stdout:
            contains: "got=$${not_a_variable}"
```
#### When
```shell
${atago} run inner_escaped.atago.yaml
```
#### Then
- exit code is `0`

## atago self-hosting / suite setup
Source: `test/e2e/atago/suite_setup.atago.yaml`
### Scenario: setup runs once, shares stores and env, and teardown always runs
_skipped on Windows_
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
  env:
    FLAG: suite-env-flag
  setup:
    - run:
        shell: true
        command: "echo boot-42 > ${suitedir}/t.txt && cat ${suitedir}/t.txt"
    - store:
        name: bootid
        from:
          stdout:
            matches: "boot-[0-9]+"
  teardown:
    - run:
        shell: true
        command: "echo swept ${bootid}"
scenarios:
  - name: one
… (truncated, 12 more lines)
```
#### When
```shell
${atago} run --verbose ok.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `2 passed`

### Scenario: a failing setup errors every scenario and none runs (exit 4)
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
  setup:
    - run: {command: definitely-not-a-real-binary-xyz}
scenarios:
  - name: never runs
    steps:
      - run: {shell: true, command: echo unreached}
  - name: never runs either
    steps:
      - run: {shell: true, command: echo unreached}
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `suite setup`, `0 passed`, `2 errored`
- stdout does not contain `unreached`

### Scenario: a setup command killed by its timeout fails setup (exit 4)
_skipped on Windows_
#### Given
- Fixture file `hang.atago.yaml` is created.

#### Inputs
_Fixture `hang.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
  setup:
    - run: {shell: true, command: sleep 5, timeout: 200ms}
scenarios:
  - name: needs setup
    steps:
      - run: {shell: true, command: echo unreached}
```
#### When
```shell
${atago} run hang.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `suite setup`, `timed out`, `1 errored`, does not contain `unreached`

### Scenario: a suite service starts once and its store reaches every scenario
_skipped on Windows_
#### Given
- Fixture file `svc.atago.yaml` is created.

#### Inputs
_Fixture `svc.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
  setup:
    - service:
        name: peer
        shell: true
        command: "echo addr-9999 > ${suitedir}/ready.txt && sleep 30"
        ready:
          file: "${suitedir}/ready.txt"
          store: addr
          timeout: 5s
scenarios:
  - name: dials
    steps:
      - run: {shell: true, command: "echo dial ${addr}"}
      - assert:
          stdout: {contains: dial addr-9999}
```
#### When
```shell
${atago} run svc.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`

### Scenario: a failing suite teardown is loud but does not flip the verdict
#### Given
- Fixture file `td.atago.yaml` is created.

#### Inputs
_Fixture `td.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
  setup:
    - run: {shell: true, command: echo fine}
  teardown:
    - run: {command: definitely-not-a-real-binary-xyz}
scenarios:
  - name: passes
    steps:
      - run: {shell: true, command: echo ok}
      - assert:
          stdout: {contains: ok}
```
#### When
```shell
${atago} run td.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `1 passed`, `SUITE TEARDOWN FAILED`

## atago self-hosting / terminal_images
Source: `test/e2e/atago/terminal_images.atago.yaml`
### Scenario: terminal_images succeeds through the CLI
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: terminal image placement and frames
scenarios:
  - name: images fit the Photos panel
    skip: {os: windows}
    steps:
      - fixture:
          path: picture.sh
          content: |
            printf '+--------+\r\n|Photos  |\r\n|        |\r\n+--------+\033[3;2H'
            printf '\033_Ga=T,f=24,s=1,v=1,c=2,r=1;AAAA\033\\'
            read -r answer
      - pty:
          command: sh picture.sh
          graphics: kitty
          session:
            - expect_screen:
                images:
                  min_count: 1
… (truncated, 34 more lines)
```
#### When
```shell
${atago} run --report json inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.suites[0].status` equals `passed`

### Scenario: a picture crossing the panel border fails
_skipped on Windows_
#### Given
- Fixture file `check.atago.yaml` is created.

#### Inputs
_Fixture `check.atago.yaml`:_
```text
version: "1"
suite: {name: overflow}
scenarios:
  - name: crossing
    steps:
      - pty:
          command: printf '\033[2;2H\033_Ga=T,f=24,s=1,v=1,c=4,r=1;AAAA\033\\'
          graphics: kitty
      - assert:
          screen:
            images:
              min_count: 1
              where: {row: 2, col: 2, rows: 2, cols: 3}
```
#### When
```shell
${atago} run --report console check.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `spills outside the region`

### Scenario: maximum bounds cap the images and the frames
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.
- Fixture file `over.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite: {name: image maximums}
scenarios:
  - name: two frames fit under max_frames and max_count
    skip: {os: windows}
    steps:
      - fixture:
          path: frames.sh
          content: |
            printf ready
            read -r start
            sleep 0.1
            printf '\033[2;2H\033_Ga=T,f=24,s=1,v=1,i=1,q=2;AAAB\033\\'
            printf '\033[2;2H\033_Ga=T,f=24,s=1,v=1,i=1,q=2;AAAC\033\\'
            read -r done
      - pty:
          command: sh frames.sh
          graphics: kitty
          timeout: 5s
          session:
… (truncated, 13 more lines)
```
_Fixture `over.atago.yaml`:_
```text
version: "1"
suite: {name: image maximums}
scenarios:
  - name: two frames break max_frames 1
    skip: {os: windows}
    steps:
      - fixture:
          path: frames.sh
          content: |
            printf ready
            read -r start
            sleep 0.1
            printf '\033[2;2H\033_Ga=T,f=24,s=1,v=1,i=1,q=2;AAAB\033\\'
            printf '\033[2;2H\033_Ga=T,f=24,s=1,v=1,i=1,q=2;AAAC\033\\'
            read -r done
      - pty:
          command: sh frames.sh
          graphics: kitty
          timeout: 5s
          session:
… (truncated, 8 more lines)
```
#### When
```shell
${atago} run --report json inner.atago.yaml
${atago} run --report console over.atago.yaml
```
#### Then
- after `${atago} run --report json inner.atago.yaml`:
  - exit code is `0`
  - stdout at `$.suites[0].status` equals `passed`
- after `${atago} run --report console over.atago.yaml`:
  - exit code is `1`
  - stdout contains `at most 1 distinct frames over 500ms`, `2 distinct frames`

## atago self-hosting / step timeouts (suite default + escape hatch)
Source: `test/e2e/atago/timeouts.atago.yaml`
### Scenario: suite.timeout kills a hanging step and the hint names it
_skipped on Windows_
#### Given
- Fixture file `hang.atago.yaml` is created.

#### Inputs
_Fixture `hang.atago.yaml`:_
```text
version: "1"
suite:
  name: hang
  timeout: 1s
scenarios:
  - name: sleeps past the suite bound
    steps:
      - run:
          shell: true
          command: sleep 300
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run hang.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `timed out`, `suite.timeout`

### Scenario: a step timeout beats the suite timeout and the hint says run.timeout
_skipped on Windows_
#### Given
- Fixture file `step_wins.atago.yaml` is created.

#### Inputs
_Fixture `step_wins.atago.yaml`:_
```text
version: "1"
suite:
  name: step-wins
  timeout: 30s
scenarios:
  - name: the step's own 1s bound fires first
    steps:
      - run:
          shell: true
          command: sleep 300
          timeout: 1s
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run step_wins.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `timed out`, `run.timeout`

### Scenario: timeout zero disables a short suite bound
_skipped on Windows_
#### Given
- Fixture file `optout.atago.yaml` is created.

#### Inputs
_Fixture `optout.atago.yaml`:_
```text
version: "1"
suite:
  name: optout
  timeout: 1s
scenarios:
  - name: the opted-out step outlives the suite bound
    steps:
      - run:
          shell: true
          command: sleep 2
          timeout: "0"
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run optout.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: a killed step fails even when nothing asserts on it
_skipped on Windows_
#### Given
- Fixture file `unobserved.atago.yaml` is created.

#### Inputs
_Fixture `unobserved.atago.yaml`:_
```text
version: "1"
suite:
  name: unobserved
  timeout: 1s
scenarios:
  - name: nothing looks at the killed command
    steps:
      - run:
          shell: true
          command: sleep 300
```
#### When
```shell
${atago} run unobserved.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `run completes before its timeout`, `was killed`, `suite.timeout`

### Scenario: an assert that ignores the result does not mask the kill
_skipped on Windows_
#### Given
- Fixture file `file_assert.atago.yaml` is created.

#### Inputs
_Fixture `file_assert.atago.yaml`:_
```text
version: "1"
suite:
  name: file-assert
scenarios:
  - name: the assert reads a file the step did not produce
    steps:
      - fixture:
          path: made.txt
          content: |
            hi
      - run:
          shell: true
          command: sleep 300
          timeout: 500ms
      - assert:
          file:
            path: made.txt
            contains: hi
```
#### When
```shell
${atago} run file_assert.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `run completes before its timeout`, `run.timeout`

### Scenario: timed_out true accepts a kill the spec means
_skipped on Windows_
#### Given
- Fixture file `observed.atago.yaml` is created.

#### Inputs
_Fixture `observed.atago.yaml`:_
```text
version: "1"
suite:
  name: observed
scenarios:
  - name: the assert says the kill is the outcome
    steps:
      - run:
          shell: true
          command: sleep 300
          timeout: 500ms
      - assert:
          timed_out: true
```
#### When
```shell
${atago} run observed.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: reading the killed result does not accept the kill
_skipped on Windows_
#### Given
- Fixture file `read.atago.yaml` is created.

#### Inputs
_Fixture `read.atago.yaml`:_
```text
version: "1"
suite:
  name: read
scenarios:
  - name: a negative exit code check
    steps:
      - run:
          shell: true
          command: echo ready; sleep 300
          timeout: 500ms
      - assert:
          exit_code:
            not: 0
  - name: the partial output
    steps:
      - run:
          shell: true
          command: echo ready; sleep 300
          timeout: 500ms
      - assert:
… (truncated, 2 more lines)
```
#### When
```shell
${atago} run read.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `2 failed`, `assert timed_out: true after the step`

### Scenario: timeout zero keeps an unasserted step green
_skipped on Windows_
#### Given
- Fixture file `optout_bare.atago.yaml` is created.

#### Inputs
_Fixture `optout_bare.atago.yaml`:_
```text
version: "1"
suite:
  name: optout-bare
  timeout: 500ms
scenarios:
  - name: the opted-out step is never killed so nothing fails it
    steps:
      - run:
          shell: true
          command: sleep 1
          timeout: "0"
```
#### When
```shell
${atago} run optout_bare.atago.yaml
```
#### Then
- exit code is `0`

### Scenario: an invalid suite.timeout is a load-time error
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: bad
  timeout: fast
scenarios:
  - name: never runs
    steps:
      - run:
          command: echo hi
```
#### When
```shell
${atago} run bad.atago.yaml
```
#### Then
- exit code is `2`
- stderr contains `suite.timeout`

### Scenario: a session outlived by its program says so instead of blaming the clock
_skipped on Windows_
#### Given
- Fixture file `outlived.atago.yaml` is created.

#### Inputs
_Fixture `outlived.atago.yaml`:_
```text
version: "1"
suite: {name: outlived}
scenarios:
  - name: the session ends with cat still reading
    steps:
      - pty:
          command: cat
          timeout: 2s
          session:
            - send: "hello\n"
            - expect: "hello"
```
#### When
```shell
${atago} run outlived.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `the program was still running`, `send its quit key as the last action`
- stdout does not contain `raise the timeout if the command is merely slow`

### Scenario: an expect that never matches still reports the pattern, not the quit advice
_skipped on Windows_
#### Given
- Fixture file `nomatch.atago.yaml` is created.

#### Inputs
_Fixture `nomatch.atago.yaml`:_
```text
version: "1"
suite: {name: nomatch}
scenarios:
  - name: the prompt never appears
    steps:
      - pty:
          command: cat
          timeout: 2s
          session:
            - expect: "never-going-to-appear"
```
#### When
```shell
${atago} run nomatch.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `never-going-to-appear`, `never appeared in the terminal transcript`
- stdout does not contain `send its quit key`

### Scenario: a timeout that expires before the process starts is still a timeout
#### Given
- Fixture file `prestart.atago.yaml` is created.

#### Inputs
_Fixture `prestart.atago.yaml`:_
```text
version: "1"
suite:
  name: prestart
scenarios:
  - name: the budget is spent before the process exists
    steps:
      - run:
          shell: true
          command: echo hi
          timeout: 1ns
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run prestart.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `timed out`, `run.timeout`, does not contain `failed to execute`

## atago self-hosting / tui
Source: `test/e2e/atago/tui.atago.yaml`
### Scenario: a pty step exports a usable TERM by default
_skipped on Windows_
#### When
```shell
# interactive (pty): echo "TERM=[$TERM]"
```
#### Then
- exit code is `0`
- stdout contains `TERM=[xterm-256color]`

### Scenario: an explicit TERM overrides the default
_skipped on Windows_
#### When
```shell
# interactive (pty): echo "TERM=[$TERM]"
```
#### Then
- exit code is `0`
- stdout contains `TERM=[vt100]`

### Scenario: an expect does not re-match a consumed pattern
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: stale expect must not re-match
    steps:
      - pty:
          shell: true
          command: 'printf "AAA\n"'
          timeout: 1s
          session:
            - expect: "AAA"
            - expect: "AAA"
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `1 failed`

### Scenario: a failing screen assert frames a CJK screen squarely
_skipped on Windows_
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
scenarios:
  - name: screen assert that must fail
    steps:
      - pty:
          shell: true
          command: 'printf "abcdefgh\r\n日本語メニュー\r\n"'
          rows: 4
          cols: 20
      - assert:
          screen:
            contains: "NOT ON THIS SCREEN"
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `| abcdefgh       |`, `| 日本語メニュー |`

### Scenario: a screen assert sees wide characters at their true width
_skipped on Windows_
#### When
```shell
# interactive (pty): printf "\033[2J\033[1;1H日本語\033[1;7H[OK]"
```
#### Then
- rendered screen contains `日本語[OK]`, does not contain `日本語 [OK]`

### Scenario: less -X renders a real pager onto the screen
_only when `command -v less` succeeds · skipped on Windows_
#### Given
- Fixture file `page.txt` is created.

#### Inputs
_Fixture `page.txt`:_
```text
Alpha line
Beta line
Gamma line
```
#### When
```shell
# interactive (pty): less -X page.txt
```
#### Then
- rendered screen contains `Alpha line`
- rendered screen contains `Gamma line`

## atago self-hosting / variable resolution semantics
Source: `test/e2e/atago/var_resolution.atago.yaml`
### Scenario: a doubled dollar keeps the braces literal
_skipped on Windows_
#### When
```shell
echo pre-$${keep}-post
```
#### Then
- stdout contains `${keep}`

### Scenario: the workdir builtin expands to the scenario directory
#### When
```shell
echo at=${workdir}
```
#### Then
- stdout does not contain `$${workdir}`

### Scenario: the atago builtin resolves to the binary under test
#### When
```shell
${atago} --version
```
#### Then
- exit code is `0`
- stdout contains `atago`

### Scenario: an env reference expands from the host environment
#### When
```shell
echo path=${env:PATH}
```
#### Then
- stdout matches `/path=.+/`

### Scenario: shell true defers an unknown reference to the shell
#### When
```shell
echo [${undefined_in_atago}]
```
#### Then
- exit code is `0`
- stdout equals an exact value

### Scenario: an unresolved variable is a hard error, not a silent empty
#### Given
- Fixture file `typo.atago.yaml` is created.

#### Inputs
_Fixture `typo.atago.yaml`:_
```text
version: "1"
suite: {name: typo}
scenarios:
  - name: a misspelled variable stops the run
    steps:
      - run: {command: "echo ${reuslt}"}
```
#### When
```shell
${atago} run typo.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `references ${reuslt}`, `no variable with that name is defined`

### Scenario: an unset env reference names the missing variable
#### Given
- Fixture file `unsetenv.atago.yaml` is created.

#### Inputs
_Fixture `unsetenv.atago.yaml`:_
```text
version: "1"
suite: {name: unsetenv}
scenarios:
  - name: an unset env var stops the run
    steps:
      - run: {command: "echo ${env:ATAGO_SURELY_UNSET_VAR}"}
```
#### When
```shell
${atago} run unsetenv.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `environment variable ATAGO_SURELY_UNSET_VAR is not set`

### Scenario: the same rule covers the command that starts a pty session
_skipped on Windows_
#### Given
- Fixture file `ptytypo.atago.yaml` is created.

#### Inputs
_Fixture `ptytypo.atago.yaml`:_
```text
version: "1"
suite: {name: ptytypo}
scenarios:
  - name: a misspelled variable in a pty command stops the run
    steps:
      - pty:
          command: "cat $${no_such_file}"
          timeout: 10s
          session:
            - send: {key: ctrl-d}
```
#### When
```shell
${atago} run ptytypo.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4505`, `pty.command references ${no_such_file}`

### Scenario: an unresolved reference reports one diagnostic code everywhere
#### Given
- Fixture file `coded.atago.yaml` is created.

#### Inputs
_Fixture `coded.atago.yaml`:_
```text
version: "1"
suite: {name: coded}
scenarios:
  - name: a run step
    steps:
      - run: {command: "echo $${no_such_var}"}
```
#### When
```shell
${atago} run coded.atago.yaml
```
#### Then
- exit code is `4`
- stdout contains `ATG4505`, `run.command references ${no_such_var}`

### Scenario: the scenario builtin expands to the name of the running scenario
#### When
```shell
echo ${scenario}
```
#### Then
- stdout equals an exact value

#### Expected output
_expected stdout:_
```text
the scenario builtin expands to the name of the running scenario
```
### Scenario: a matrix instance's scenario builtin carries its row, and a binding named scenario wins
#### Given
- Fixture file `inner.atago.yaml` is created.

#### Inputs
_Fixture `inner.atago.yaml`:_
```text
version: "1"
suite:
  name: inner
  env:
    LABEL: "cov/$${scenario}"
scenarios:
  - name: per format
    matrix:
      - {fmt: json}
    steps:
      - run: {command: "echo $${scenario}"}
      - assert: {stdout: {equals: "per format [fmt=json]"}}
  - name: suite env sees the scenario name
    skip:
      os: windows   # printenv is POSIX
    steps:
      - run: {command: printenv LABEL}
      - assert: {stdout: {equals: "cov/suite env sees the scenario name"}}
  - name: "an author binding of $${scenario} keeps working"
    matrix:
… (truncated, 4 more lines)
```
#### When
```shell
${atago} run inner.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `0 failed`, `0 errored`

## atago self-hosting / verbose
Source: `test/e2e/atago/verbose.atago.yaml`
### Scenario: verbose shows a passing scenario's command, output, and verdicts
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: greets
    steps:
      - run:
          shell: true
          command: echo hello-trace
      - assert:
          exit_code: 0
          stdout:
            contains: hello-trace
```
#### When
```shell
${atago} run --verbose ok.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `sample / greets`, `echo hello-trace`, `exit 0`, `ok   assert`

### Scenario: without --verbose the trace is absent
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: greets
    steps:
      - run:
          shell: true
          command: echo hello-trace
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run ok.atago.yaml
```
#### Then
- exit code is `0`
- stdout does not contain `echo hello-trace`

### Scenario: verbose with a JSON report keeps stdout pure and traces to stderr
#### Given
- Fixture file `ok.atago.yaml` is created.

#### Inputs
_Fixture `ok.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: greets
    steps:
      - run:
          shell: true
          command: echo hello-trace
      - assert:
          exit_code: 0
```
#### When
```shell
${atago} run --verbose --report json ok.atago.yaml
```
#### Then
- exit code is `0`
- stdout at `$.schema_version` equals `1`
- stderr contains `exit 0`

### Scenario: a failing run under --verbose renders the FAILED block exactly once
#### Given
- Fixture file `bad.atago.yaml` is created.

#### Inputs
_Fixture `bad.atago.yaml`:_
```text
version: "1"
suite:
  name: sample
scenarios:
  - name: mismatch
    steps:
      - run:
          shell: true
          command: echo hello
      - assert:
          stdout:
            contains: goodbye
```
#### When
```shell
${atago} run --verbose bad.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `FAIL assert`, `FAILED:`
- stdout does not match `/(?s)FAILED:.*FAILED:/`

## atago self-hosting / version
Source: `test/e2e/atago/version.atago.yaml`
### Scenario: version command prints the binary name
#### When
```shell
${atago} version
```
#### Then
- exit code is `0`
- stdout contains `atago`
- stderr is empty

### Scenario: unknown command is a configuration error
#### When
```shell
${atago} frobnicate
```
#### Then
- exit code is `3`
- stderr contains `unknown command`

## atago self-hosting / yaml stream matcher
Source: `test/e2e/atago/yaml.atago.yaml`
### Scenario: a yaml stream matcher selects and asserts a decoded value (#9)
#### Given
- Fixture file `yaml_ok.atago.yaml` is created.

#### Inputs
_Fixture `yaml_ok.atago.yaml`:_
```text
version: "1"
suite:
  name: yaml-matcher
scenarios:
  - name: command emits yaml and the matcher reads it
    steps:
      - fixture:
          path: data.yaml
          content: |
            name: alice
            items:
              - id: 1
              - id: 2
      - run:
          command: cat data.yaml
      - assert:
          stdout:
            yaml:
              path: "$.name"
              equals: alice
… (truncated, 5 more lines)
```
#### When
```shell
${atago} run yaml_ok.atago.yaml
```
#### Then
- exit code is `0`
- stdout contains `PASS`
- stdout does not contain `matcher not supported yet`

### Scenario: a yaml matcher mismatch fails the inner spec (#9)
#### Given
- Fixture file `yaml_fail.atago.yaml` is created.

#### Inputs
_Fixture `yaml_fail.atago.yaml`:_
```text
version: "1"
suite:
  name: yaml-matcher-fail
scenarios:
  - name: wrong expected value
    steps:
      - fixture:
          path: data.yaml
          content: |
            name: alice
      - run:
          command: cat data.yaml
      - assert:
          stdout:
            yaml:
              path: "$.name"
              equals: bob
```
#### When
```shell
${atago} run yaml_fail.atago.yaml
```
#### Then
- exit code is `1`
- stdout contains `FAILED`
