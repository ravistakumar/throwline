# How throwline works

throwline is a table of rows, a matcher that picks one row or none, and a few commands around them.
This page describes what the program does today. The row format is in [rows.md](rows.md), replay is
in [replay.md](replay.md), and each agent's hook is in [agents.md](agents.md).

## The pieces

| Piece | What it does | Code |
| --- | --- | --- |
| Rows | Plain-text files in `hints/`, one per tool, embedded in the binary when it is built | `hints/`, `internal/row` |
| Matcher | Given a command, its output, its exit status and the system, picks one row or none | `internal/match` |
| `why` | Reads output from a file or stdin and prints the chosen row's hint line | `internal/cli` |
| `hook` | Reads one agent's hook payload, asks the matcher, and answers in that agent's format | `internal/hook` |
| `replay` | Runs each row's failing and fixed scripts against the real tools and checks the outcome | `internal/replay` |
| `gen` | Writes the pages in `docs/hints/`, `docs/hints.json` and the skill's per-system tables | `internal/gen` |

## The hint line

```text
hint: write: <write> | cause: <cause> [throwline <ID>]
```

`write` comes first because it is what the reader needs; `cause` says why; the ID names the row, so
`throwline show <ID>` prints it and the ID is a heading on the tool's page in
[hints/](hints/README.md). The whole line is at most 200 bytes, and lint refuses a row whose line
would be longer.

## Matching

The matcher works only on what it is given: the command (empty when unknown), the output (stdout
and stderr together), the exit status (or unknown) and the system (`darwin` or `linux`). It reads
no files, runs no programs and reads no environment.

1. An exit status of 0 gives no hint.
2. An output longer than 64 KiB is cut to its first 32 KiB and its last 32 KiB, joined by a
   newline so that no text matches across the gap.
3. A row is a candidate when all of these hold:
   - its `os` covers the system (`any` covers both);
   - every `seen` text occurs in the output, and every `seen-re` matches it;
   - every `cmd-re` matches the command, and a row with a `cmd-re` is never a candidate when the
     command is unknown;
   - when the command is known and no `tool` of the row is `shell`, one of its `tool` values is a
     command word of the command.
4. Among the candidates it chooses rows with a `cmd-re` first, then the larger total length of the
   `seen` texts, then the earlier file name, then the earlier row in the file. It returns exactly
   one row or none.

Command words: the command is split on white space and on `;`, `|`, `&`, `(`, `)` and newlines.
At the start of each command, `VAR=value` words are dropped. Quote marks and backquotes are trimmed
from each word, and each word is reduced to its base name. So `LC_ALL=C /usr/bin/sed -i x` has the
command words `sed`, `-i` and `x`. Every word counts, so in `echo sed` the word `sed` is a command
word too; a row that must be sure of the command carries a `cmd-re`.

## Commands and exit statuses

| Command | Does | Exit status |
| --- | --- | --- |
| `throwline why [--cmd C] [--exit N] [--os OS] [--json] [FILE]` | Reads output from FILE or stdin; prints the hint line, or with `--json` the row as JSON | 0 hint printed; 1 no hint, nothing printed; 2 usage |
| `throwline hook AGENT` | Reads that agent's hook payload on stdin; prints its reply when there is a hint | always 0 |
| `throwline rows [--tool T] [--json]` | Lists the rows | 0; 2 usage |
| `throwline show ID` | Prints one row as written | 0; 1 unknown ID; 2 usage |
| `throwline lint [PATH...]` | Checks row files; with no PATH, the compiled-in rows | 0 clean; 1 a row is wrong; 2 usage |
| `throwline replay [--skips FILE] [--only ID] [--json] [PATH...]` | Replays rows on this machine ([replay.md](replay.md)) | 0 all passed and the skips agree with the pin file; 1 a row is wrong; 2 usage; 3 could not tell |
| `throwline gen --out DIR [--check]` | Writes the generated files under DIR, or checks that they are current | 0; 1 stale or a row is wrong; 2 usage |
| `throwline setup AGENT` | Prints the hook configuration for an agent and the file it goes in; edits nothing | 0; 2 usage |
| `throwline version` | Prints the version from the build information, or `dev` | 0 |

Rules every command follows: a refusal says what to do first and why second; errors go to stderr;
on a non-zero exit the last line never reads like a pass (summaries start with `FAILED: `);
`--json` output is one JSON document on stdout. `why --json` with no hint prints nothing, so that
"no hint, nothing printed" holds for it too.

## Hooks

An agent harness runs `throwline hook AGENT` after a shell command and sends a payload in its own
format on stdin. The adapter for that agent finds the command, the output and the exit status in
the payload, asks the matcher, and prints the reply in the shape that agent reads back into the
model's context. With no hint it prints nothing. A payload it cannot read, an unknown agent name,
or an internal error gives no reply, at most one line on stderr, and exit status 0. The payload is
read up to 64 MiB.

The adapters are `claude`, `codex`, `grok-build` (also accepted as `cursor`), `copilot`,
`agent-plugins` and `plain`.
`throwline setup AGENT` prints what to add to that agent's settings. [agents.md](agents.md) has one
section per agent; none of the adapters has been run on a real install of its agent yet.

`plain` is for any program that can send one JSON object:

```json
{"command": "sed -i 's/a/b/' f.txt", "output": "sed: 1: \"f.txt\n\": invalid command code f", "exit": 1}
```

It prints the hint line or nothing. `exit` may be an integer (`1`), a number with no fraction
(`1.0`) or a string of digits (`"1"`); any other value, `null`, or leaving it out means the exit
status is unknown.

## Extra rows

`why`, `hook`, `rows` and `show` use the compiled-in rows and then the rows in the folders named in
`THROWLINE_ROWS`, separated by colons. Rows are never read from the working folder, so a cloned
repository cannot add hints by shipping a `.hints` file. An extra file with any lint problem is
left out whole, with one line on stderr. `lint` and `replay` read the files named on their command
line, or the compiled-in rows when none is named.

## Generated files

`throwline gen --out .` (or `make gen`) writes, from the compiled-in rows:

- `docs/hints/<file>.md`: one page per row file, a table first, then a `## <ID>` section per row
  with the seen text, the cause, what to write and the scripts it was proved with;
- `docs/hints/README.md`: the index, with the rows per system;
- `docs/hints.json`: every row as JSON;
- `skills/fix-failed-shell-commands/references/table-darwin.md` and `table-linux.md`: the rows for
  each system, for an agent that cannot run the program.

`make check` runs `throwline gen --out . --check`, which fails when any of them is stale.

## The promises and what backs them

| Promise | Backed by |
| --- | --- |
| Only on failure, only when sure: no row, no output; exit 0, no hint | `internal/match`: `TestMatch`, `TestProperties` (random inputs: one row or none, never one on exit 0); `internal/cli`: `TestWhy`, `TestWhyJSON` |
| `why` and `hook` never run, block or change anything | `internal/match`: `TestPure`, which checks that the matcher's full dependency set (`go list -deps`) has no `os/exec`, `os/signal`, `net`, package under `net/` or `crypto/tls`; that no file in `internal/match`, `internal/row` or `internal/plural` imports `syscall`, `unsafe`, `io/ioutil` or `runtime`; and that only `internal/row/files.go` imports `os`, `io/fs` or `path/filepath`, which are used only in `FromFS` and `FromPaths`, two functions the matcher never calls. `internal/hook`: `TestRunUnknownName`, `TestRunRecoversFromAPanic`; `internal/cli`: `TestExitStatuses` |
| Every shipped row is replayed against the real tool | `make replay` in `make check` and in CI; `internal/replay`: `TestMustFail` (each broken fixture in `testdata/must-fail/` refused with its own code) |
| Remedy first, one line of at most 200 bytes | `internal/row`: `TestHint`, `TestParseProblems` (`E-ROW-BUDGET`, `E-ROW-TEXT`) |
| Local only: no network, no telemetry, no files written by `why` or `hook` | `cmd/throwline`: `TestNoNetworkPackages` (`go list -deps` of the program for darwin and linux has no `net`, package under `net/`, `crypto/tls` or `vendor/golang.org/x/net/...`); `internal/cli`: `TestWhyAndHookWriteNothing`, `TestRowsAreNotTakenFromTheWorkingFolder`, `TestExtraRows` |
| Standard library only | the CI step that checks `go.mod` has no requirements and `go.sum` does not exist |

Rows are replayed on macOS today. Linux replay runs in CI and has not run yet.

## Not in v0.1

Running or rewriting commands; fetching rows over the network; keeping a record of failures; rows
for commands that succeed but hide a problem; Windows; an MCP server.
