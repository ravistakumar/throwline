# Contributing to throwline

Thank you for helping. This guide is for people and for coding agents alike; agents should also
read [AGENTS.md](AGENTS.md), which holds the rules in short form. Everyone taking part follows the
[code of conduct](CODE_OF_CONDUCT.md). Security problems go through private reporting, not
issues: see [SECURITY.md](SECURITY.md).

The most useful contribution is a row: a failure you have seen an agent hit, with the hint that
would have saved it a retry. The second most useful is a report of a wrong hint.

## Getting set up

You need Go 1.25 or later, on macOS or Linux. There are no modules to download and no services to
start.

```sh
git clone https://github.com/ravistakumar/throwline
cd throwline
make check
```

`make check` checks formatting, vets the code, runs the tests, builds `bin/throwline`, lints the
rows, replays every row on your machine and checks that the generated files are current. Replay
takes a minute or two, because it runs every row's scripts against the real tools.

Replay needs the programs the rows name (git, make, jq, zsh, dash, node, python3, go, cargo and
so on). A row whose programs are missing is skipped, and a skip must be named in
`replay/skips-<system>.txt`, so on a machine that lacks one of them `make replay` names the row
and exits 3. Install the program, or replay only the files you changed:
`bin/throwline replay hints/<tool>.hints`.

On macOS the rows expect the system's own tools (BSD sed, find, date, bash 3.2) to come first on
`PATH`. `make replay` puts the system folders first for you. When you run `bin/throwline replay`
yourself and Homebrew's GNU tools come first on your `PATH`, do the same:
`PATH=/usr/bin:/bin:/usr/sbin:/sbin:$PATH bin/throwline replay`.

## Finding your way around

| Path | What it is |
| --- | --- |
| `hints/*.hints` | The rows, compiled into the binary ([docs/rows.md](docs/rows.md)) |
| `replay/skips-darwin.txt`, `replay/skips-linux.txt` | Rows that may or must be skipped on each system ([docs/replay.md](docs/replay.md)) |
| `cmd/throwline` | The program's entry point |
| `internal/row` | Parsing and linting row files |
| `internal/match` | The matcher: chooses one row or none. It cannot run a program, use the network or read a file: `TestPure` checks that its dependencies hold no `os/exec`, `os/signal`, `net` or `crypto/tls`, and that of its own packages only `internal/row/files.go` imports `os`, `io/fs` or `path/filepath`, for `FromFS` and `FromPaths`, which the matcher never calls |
| `internal/replay` | Runs each row's scripts and checks the outcome |
| `internal/hook` | One adapter per agent for `throwline hook` and `throwline setup` |
| `internal/cli` | The commands, their flags and exit statuses |
| `internal/gen` | The generated pages, `docs/hints.json` and the skill's tables |
| `testdata/` | Rows that the engine's tests use, including rows that must fail |
| `skills/` | The Agent Skills |
| `scripts/e2e.sh` | The program end to end with real failing commands |
| `scripts/dist.sh` | The release archives |

## Adding a row

1. **Find a failure worth a row.** An agent ran a command, it failed, and the message did not say
   what to type instead. A message that already names the fix needs no row.
2. **Write the row** in `hints/<tool>.hints` (a new file for a new tool). The format is in
   [docs/rows.md](docs/rows.md); [hints/sed.hints](hints/sed.hints) is a short example. The
   `fails` script ends with the failing command, the `works` script with the fixed one, after the
   same setup.
3. **Copy the error text from a real run.** Put a placeholder in `seen` and run
   `bin/throwline replay --only YOUR-ID hints/<tool>.hints`. Replay prints the output of the
   failing script; copy the part that names this failure into `seen`. Never type it from memory:
   tools word their errors differently across versions and systems, and a row must match the text
   the tool really prints.
4. **Narrow it.** If the text could come from another command, add a `cmd-re`. Run a few near
   misses (other failures of the same tool) and add each output that must not select the row as a
   `not` line.
5. **Replay it** until it passes: `bin/throwline lint hints/<tool>.hints`, then
   `bin/throwline replay --only YOUR-ID hints/<tool>.hints`. Fix the row, never the check: do not
   weaken `works` (no `|| true`, `2>/dev/null`, `--force`), do not widen `seen` to get a pass, and do
   not add a pin to `replay/skips-*.txt` for a row that fails.
6. **Break it on purpose.** Change `seen` to text that is not in the output and check that replay
   fails; make `works` end with the failing command and check that replay fails. Then restore it.
7. **Refresh and check:** `make gen` (the pages in `docs/hints/` and the tables are made from the
   rows), then `make check`.

A row for `os: any` that you could replay on one system only is fine: CI replays it on the other.
Say in the pull request where you ran it.

## Reporting a wrong hint

Use the "Wrong hint" issue form. Include the command, its full output, its exit status, your
system, the tool's version where it prints one (`git --version`, `bash --version`), and the hint
line. A wrong hint
is treated as a bug in the row: it gets narrowed or dropped.

## Changing the program

1. For anything larger than a small fix, open an issue first and describe the problem. throwline
   is small on purpose; agreeing on the approach first saves work.
2. Write the test first and watch it fail.
3. Keep the six promises in the [README](README.md#what-it-never-does). Each has a test; a change
   that needs one of them weakened will not be merged.
4. Run `make check`, and `sh scripts/e2e.sh` when a command's output or exit status changes.
5. Update the docs and `CHANGELOG.md` (under `## [Unreleased]`) in the same pull request.

throwline uses the Go standard library only. Do not add a module; `go.sum` must not exist.

## Commits

One change per commit, and each commit builds. The subject is `area: lower-case sentence`, where
the area is a folder or a tool:

```text
hints: add a row for xargs -r on macOS
match: strip VAR=value words after a pipe
```

The body says why, when that is not plain from the subject.

## Using coding agents

You are welcome to use coding agents. You answer for what you submit: read it, run it, and be ready
to explain it. Commits carry no assistant attribution lines (no trailer that names an agent as
co-author, no line saying that a tool wrote the change). Pull requests that are plainly unread
agent output may be closed.

## License

By contributing you agree that your contribution is licensed under the Apache License 2.0, the
project's license.
