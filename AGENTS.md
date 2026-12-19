# AGENTS.md

Instructions for coding agents, and the people working with them, who change **this repository**.
People should also read [CONTRIBUTING.md](CONTRIBUTING.md). To use throwline from an agent instead,
see the [README](README.md#using-throwline-from-a-coding-agent).

throwline prints one short, tested hint when a shell command fails. Its value is that a hint is
right: an agent acts on what it reads, so a wrong hint is worse than none. Every rule below protects
that. The binding description of the program is in [docs/how-it-works.md](docs/how-it-works.md),
the row format in [docs/rows.md](docs/rows.md), and replay in [docs/replay.md](docs/replay.md).

## Commands

```sh
make check        # gofmt check, go vet, tests, build, lint, replay, generated files current. Run before finishing.
make build        # bin/throwline (the rows are compiled in: rebuild after editing hints/)
make test         # Go tests only
make lint         # bin/throwline lint on the compiled-in rows
make replay       # replay every row on this machine, with the pin file for this system
make gen          # rewrite the generated files from the rows
make fmt          # gofmt -w .
sh scripts/e2e.sh # the program end to end, with real failing commands; run it when CLI behaviour changes

bin/throwline lint hints/sed.hints                         # one file, read from disk (no rebuild)
bin/throwline replay --only sed-inplace-suffix hints/sed.hints  # one row, read from disk
```

The Makefile runs Go with `GOTOOLCHAIN=local`, so it never downloads a toolchain, and with Go's own
per-user build cache. In a sandbox that cannot write that cache, set `GOCACHE` to a folder only you
can write, such as one under a per-user `TMPDIR`; never a shared path like `/tmp/gocache`. Run Go by
hand the same way: `GOTOOLCHAIN=local go test ./...`.

## Adding or changing a row

1. Find the failure on this machine. A row must add something the error message does not already
   say; skip failures whose message names the fix.
2. Write the row in `hints/<tool>.hints` with a `fails` script (setup, then the failing command as
   its last line) and a `works` script (the same setup, then the fixed command). Scripts need no
   network and touch only their working folder.
3. Get the `seen` text from a real run, never from memory. Put a placeholder in `seen`, run
   `bin/throwline replay --only ID hints/<tool>.hints`, and copy the text from the failing output
   that replay prints. Add `cmd-re` when the text alone could come from another command, and a
   `not` line for each real near miss that must not select the row.
4. Write `cause` as one true sentence that the `ref` lets a reader check, and `write` as the command
   to use instead, with placeholders such as FILE and DIR. The hint line must stay within 200 bytes.
5. `bin/throwline lint hints/<tool>.hints`, then `bin/throwline replay --only ID hints/<tool>.hints`,
   until both pass.
6. Break it on purpose: change `seen` to text that is not in the output and check that replay
   fails; put the failing command as the last line of `works` and check that replay fails. Restore
   the row.
7. `make gen`, then `make check`. `make replay` checks the row against the whole table, so a row
   that takes over another row's failure shows up there.

Expect two to four rounds of replay for a new row. A row that cannot pass here does not ship; list
it as a candidate in your pull request instead.

## Definition of done

- `make check` exits 0. Paste its last replay line in your report or pull request.
- For a change to Go code: a test that failed before the change and passes after it.
- For a change to what a command prints or how it exits: `sh scripts/e2e.sh` exits 0.
- The generated files are current (`make gen`), and docs and `CHANGELOG.md` (under
  `## [Unreleased]`) say what changed.

## Never

- Type a `seen` text from memory, or widen `seen`, `seen-re` or `cmd-re` until a row passes.
- Weaken a `works` script to make it pass: no `|| true`, `2>/dev/null`, `--force`, `-k`,
  `--no-verify` or the like.
- Add a line to `replay/skips-*.txt` to hide a failing row. A pin is only for a row whose programs
  are missing on that system.
- Raise the 200-byte hint limit or the 20-second script limit, skip a test, or weaken a check to get
  a pass.
- Edit generated files by hand: `docs/hints/`, `docs/hints.json` and
  `skills/fix-failed-shell-commands/references/table-*.md` come from `make gen`.
- Make throwline run a command, use the network, write files from `why` or `hook`, or read rows from
  the working folder. Extra rows come only from `THROWLINE_ROWS`.
- Let `throwline hook` exit non-zero or block. An agent's hook must never break the agent.
- Add a module. throwline uses the Go standard library only, and `go.sum` must not exist.
- Put a home path, a user name, an e-mail address or a secret in a row, a test or a doc.
- Push, tag, release, or change repository settings or CI secrets.

## Commits

One change per commit, and each commit builds. The subject is `area: lower-case sentence`, where
the area is a folder or a tool, for example:

```text
hints: add a row for find -printf on macOS
replay: stop the script's process group on timeout
```

Commits carry no assistant attribution lines: no trailer that names a coding agent as co-author, and
no line saying that a tool wrote the change. The person who submits a change answers for it.

## Where things stand

v0.1 is not released. The rows are replayed on macOS; Linux replay waits for the first CI run. The
hook adapters were written from the vendors' documentation and have not been run on a real install.
