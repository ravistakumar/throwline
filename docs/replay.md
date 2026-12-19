# Replay: how rows are proved

`throwline replay` runs every row's failing and fixed scripts against the real tools on this
machine and checks that the row does what it says. A row that does not pass replay does not ship.
`make replay` (part of `make check`) replays the whole table with this system's pin file, and CI
runs it on macOS and Linux.

```sh
make replay                                             # every row, with replay/skips-<system>.txt
bin/throwline replay --only sed-inplace-suffix          # one compiled-in row (rebuild first: make build)
bin/throwline replay --only ID hints/<tool>.hints       # one row, read from the file on disk
bin/throwline replay hints/<tool>.hints                 # one file, read from disk
bin/throwline replay --json                             # the report as one JSON document
```

## What is checked

For each row whose `os` covers this machine:

1. **`fails` must fail.** It must exit non-zero, and the matcher, given its last line as the
   command, its output and its exit status, must choose this row and no other.
2. **`works` must work.** It must exit 0, and the matcher, given its last line and its output with
   the exit status left unknown, must choose no row at all.
3. **Each `not` text** is given to the matcher with the failing command; it must not make this row a
   candidate.
4. A row with a lint problem fails without being run.

The matcher chooses among all the rows being replayed, so `make replay` also catches a row that
takes over another row's failure, or whose `works` output draws some other row's hint. With file
arguments, only the rows in those files take part.

A row that fails is shown with what to change and the first lines of the script's output. That is
also how to copy a `seen` text for a new row: put a placeholder in `seen`, replay the row, and copy
the text from the output shown.

```text
FAIL  demo-cut-bytes
      demo.hints:7: row demo-cut-bytes: copy seen from the output below and check cmd-re and tool; the failing output did not select this row: seen "PLACEHOLDER" does not occur in the output [E-REPLAY-FAILS-MISSED]
      output of fails:
        | cut: [-bcf] list: illegal list value
FAILED: replay: 1 row, 0 passed, 0 skipped (pinned), 0 skipped (optional), 1 failed
```

## Where and how the scripts run

Each script runs in a fresh root folder under the system's temporary folder, holding three empty
folders: `work/` (the working folder), `home/` and `tmp/`. The script is written to a file in the
root, outside `work/`, and run as `<shell> FILE` with the row's `shell` (`sh` by default). Stdin is
`/dev/null`. Its environment is exactly:

| Variable | Value |
| --- | --- |
| `PATH` | inherited |
| `HOME` | the root's `home/` |
| `TMPDIR` | the root's `tmp/` |
| `LC_ALL`, `LANG` | `C` |
| `TERM` | `dumb` |
| `NO_COLOR` | `1` |
| `GIT_CONFIG_GLOBAL` | `/dev/null` |
| `GIT_CONFIG_NOSYSTEM` | `1` |
| `RUSTUP_HOME`, `CARGO_HOME` | inherited when set, otherwise the real home's `.rustup` and `.cargo` when they exist, so that rustup's `cargo` and `rustc` find a toolchain |

Each script may run for 20 seconds. The shell gets a process group of its own; on a time-out the
whole group is killed, and anything a script leaves running in the background is killed when it
ends. The root folder is removed afterwards. Rows run one after another. The output is captured
the way the matcher reads it: in full up to 64 KiB, otherwise the first and last 32 KiB.

This is not a sandbox: the scripts run as you, with your `PATH`. Read a row's scripts before
replaying rows you did not write.

Things row authors have run into:

- **macOS tools.** The macOS rows expect the system's BSD tools and `/bin/bash` 3.2 first on `PATH`.
  With Homebrew's GNU tools or a newer bash first, their `fails` scripts succeed and replay reports
  them as failing. `make replay` puts the system folders first on macOS; when you run
  `bin/throwline replay` yourself, do the same:
  `PATH=/usr/bin:/bin:/usr/sbin:/sbin:$PATH bin/throwline replay`.
- **Go and the temporary folder.** `go` ignores a `go.mod` that sits directly in the system
  temporary folder, and replay sets `TMPDIR` to the root's `tmp/`; rows put their module in a
  subfolder of the working folder.
- **zsh here-documents** write their temporary file under `/tmp` (zsh's `TMPPREFIX`), not `TMPDIR`,
  so they fail where `/tmp` cannot be written. Rows with `shell: zsh` avoid them.
- **Programs that wait for a terminal** (an editor, a pager) can run until the time limit, because
  stdin is `/dev/null` and `TERM` is `dumb`.

## Tool versions the rows were proved with

A row proves the error text of the program that replay finds, so a different version can fail a
row whose text changed. The rows were replayed on 2026-12-19 on macOS 27.2.1 (Apple silicon), with
the system's own tools first on `PATH`, as `make replay` puts them:

| Program | Version |
| --- | --- |
| bash (`/bin/bash`) | GNU bash 3.2.57 |
| zsh | 5.9 |
| dash | `/bin/dash` of macOS 27.2.1 |
| sed, find, xargs, date, stat, grep, awk, base64 | the BSD versions of macOS 27.2.1 |
| tar | bsdtar 3.5.3 (libarchive 3.7.4) |
| unzip | UnZip 6.00 (Apple) |
| rsync | openrsync (protocol 29) |
| make | GNU Make 3.81 |
| git | 2.54.0 (Apple Git-157) |
| curl | 8.7.1 |
| jq | 1.7.1 (Apple) |
| ssh | OpenSSH 10.5p1 |
| node, npm | Node 22.22.3, npm 10.9.8 |
| python3 | 3.9.6 (`/usr/bin/python3`) |
| go | 1.27.0 |
| cargo | 1.97.0 (rustup) |
| docker | 29.9.2 (CLI only; the row needs no engine) |

What the rows need, where a version matters:

- **node**: a Node that runs `.ts` files by erasing their types and reads each `node --test`
  argument as a file or a glob: by Node's release notes, 22.18 or later (versions before 22.22.3
  were not run here). They also passed with Node 26.7.0 and npm 11.19.0. CI installs Node 22 with
  `actions/setup-node`.
- **go**: the go rows prove Go 1.27's texts. CI installs Go 1.27 for replay with
  `actions/setup-go`.
- **python3**: the macOS rows marked `-old` run `/usr/bin/python3` by its full path and need it to
  be Python 3.9, as macOS ships it. The other python rows were replayed with 3.9.6 only.
- **git, docker, cargo** and the system tools are not pinned in CI: the runner's own versions are
  used, and CI prints them before `make check`. On Linux they have not been replayed yet.

## Skips and pin files

A row whose programs (its `needs`, or else its `tool` values, and its `shell`) are not on `PATH` is
**skipped**. A skip is never evidence that a row works, so every skip must be expected. The pin
file for this system, `replay/skips-darwin.txt` or `replay/skips-linux.txt` (or the file given with
`--skips`), says which:

```text
# comment lines and blank lines are ignored
ID<TAB>reason           the row must be skipped here; replay fails if it runs
? ID<TAB>reason         the row may be skipped: it runs where its programs are found
```

- A row skipped with no line in the pin file: exit 3.
- A row with a must-skip line that ran: exit 3.
- In a full run (no file arguments and no `--only`), a line for an ID that is not a row for this
  system: exit 3. A partial run ignores lines for rows it did not consider.
- With no `--skips`, `replay/skips-<system>.txt` in the working folder is used when it exists.

Use `? ` when a program is present on some machines of a system and not on others (docker on one
Mac and not on CI's). A pin is for a missing program only; it is never a way to hide a row that
fails.

## Exit status and the last line

| Exit | Meaning |
| --- | --- |
| 0 | Every replayed row passed, and the skips agree with the pin file |
| 1 | A row is wrong |
| 2 | The command line was wrong (an unknown `--only` ID, a pin file that cannot be read) |
| 3 | Replay could not tell: a skip without a pin line, a stale pin, no rows at all, or an interrupt |

The last line is always

```text
replay: N rows, P passed, S skipped (pinned), M skipped (optional), F failed
```

(`1 row` when N is 1), where S counts skips a plain pin line requires and M skips a `? ` line
allows. A skip with no pin line is in neither count and is named on its own line above. When the
exit status is not 0, the line starts with `FAILED: `. A row that is wrong (exit 1) wins over could-not-tell (exit 3).

## How replay itself is tested

The engine's tests in `internal/replay` replay fixtures in `testdata/must-fail/`, each with one
defect: a `fails` script that passes, a `works` script that fails, a `seen` text that never
appears, a hint over 200 bytes, a duplicate ID, an unknown key, a skipped row with no pin, a pinned
row that is not skipped, a `not` text that selects its row, a `works` output that draws a hint, and
a script that runs past the time limit. Each must be refused with its own code.
