---
name: add-failure-hint-row
description: Writes a new throwline row from a real failing run - the error text as printed, its cause, what to write instead, and a failing and a fixed script - then lints and replays it until the real tool proves it, and breaks it once on purpose. Use when a shell command failed with an error throwline gives no hint for, when someone asks for a hint for an error message or wants to contribute a row, when a hint was wrong, or when throwline lint or throwline replay prints an E-ROW or E-REPLAY code. Skip it for fixing the user's own failed command (use fix-failed-shell-commands) and for errors whose message already says what to type.
license: Apache-2.0
compatibility: Needs a clone of the throwline repository, Go 1.25 or later and make to build the program in it, a POSIX shell, and the failing tool on this machine. macOS and Linux. No network after the clone.
metadata:
  project: throwline
  version: "0.1.0"
---

# Add a failure hint row

A row teaches throwline one failure. It ships only when replay has run its failing and its fixed
script against the real tool on this machine, so the work is: reproduce, copy, write, replay, break.
Paths below are relative to the throwline repository root, except `references/`, which is in this
skill's folder. `throwline` is the program on PATH, or `bin/throwline` after `make build`.

This skill needs a clone of the repository and Go 1.25 or later, even for a row you keep for
yourself: replay runs the row with the program, and step 7 replays it against the shipped rows.
Check before you start. `command -v go` must print a path and `go version` must say 1.25 or
later; when it does not, stop, run no `go` or `make` command, and tell the user what is missing.
Without a clone, and after the user agrees, get one and build the program in it:

```sh
git clone https://github.com/ravistakumar/throwline && cd throwline && make build
```

Then `bin/throwline version` prints the version, and `REPO` in step 7 is this folder.

Where the row goes:

- To contribute it: `hints/<tool>.hints` in a clone of the repository (a new tool gets a new file).
- For your own use: a `.hints` file in a folder you choose. throwline reads that folder only when
  `THROWLINE_ROWS` names it, so it never picks up rows from whatever folder it runs in.

The steps, with the real output of a trial run on macOS:

1. Reproduce the failure in an empty folder, and keep its output and exit status:

   ```sh
   d=$(mktemp -d "${TMPDIR:-/tmp}/row.XXXXXX") && cd "$d" && pwd
   printf 'a\tb\n' > f.txt
   cat -A f.txt > out.txt 2>&1; echo "exit $?"
   ```

   Go on only when `pwd` printed the new folder. A bare `mktemp -d` on macOS uses the per-user
   temp folder before `TMPDIR` (`man mktemp`, option -t), so a sandbox can refuse it, and a
   `cd` to its empty output leaves you where you were. Here the last line printed `exit 1`, and
   `out.txt` held:

   ```text
   cat: illegal option -- A
   usage: cat [-belnstuv] [file ...]
   ```

2. Check that no row has it already:

   ```sh
   throwline why --exit 1 --cmd 'cat -A f.txt' out.txt; echo "exit $?"
   ```

   It printed only `exit 1`, so no row knows this failure. A printed hint means a row exists: fix
   that row if its hint is wrong, otherwise stop. Stop too when the error already says what to
   type, since a row must add something.
3. Write the row. Copy the shape of `sed-inplace-suffix` in `hints/sed.hints`; every key is in
   `references/row-format.md`. Save it as `rows/cat.hints` here (after `mkdir rows`), or as
   `hints/cat.hints` in the repository; steps 4 to 6 name that file or its folder.

   ```text
   == cat-show-all
   tool: cat
   os: darwin
   seen: cat: illegal option -- A
   cause: BSD cat (macOS) has no -A; -vet shows the same: tabs as ^I, line ends as $.
   write: cat -vet FILE
   ref: man cat, options -e, -t and -v
   fails:
       printf 'a\tb\n' > f.txt
       cat -A f.txt
   works:
       printf 'a\tb\n' > f.txt
       cat -vet f.txt
   not: cat: illegal option -- B
   ```

   Copy `seen` from `out.txt`: the shortest part that names this failure and holds no path, temp
   name or count that changes between runs. Replay runs with `LC_ALL=C` and no colours, so when its
   output differs from your shell's, copy from the output a refused replay prints (step 6 shows
   one). Add a `cmd-re` only when the same text also comes from other mistakes. `fails` and
   `works` share their setup and differ in the last line. A `not` line holds the output of a near
   miss, which this row must not claim.

   The whole hint line, `hint: write: W | cause: C [throwline ID]`, may be at most 200 bytes, so a
   long ID leaves less room. Measure it before you lint (this reads a file with one row):

   ```sh
   printf 'hint: write: %s | cause: %s [throwline %s]' \
     "$(sed -n 's/^write: //p' rows/cat.hints)" "$(sed -n 's/^cause: //p' rows/cat.hints)" \
     cat-show-all | wc -c
   ```

   It printed `136`. Over 200, shorten `cause` or `write` by the difference.
4. Lint it: `throwline lint rows` printed `lint: 1 row in 1 file, 0 problems`, exit 0. A hint
   line that is too long is refused with the size to cut, as a trial cause did:
   `shorten write or cause by 38 bytes; the hint line is 238 bytes and may have at most 200
   [E-ROW-BUDGET]`.
5. Replay it. On macOS, put the system folders first on PATH, as `make replay` does, so that a
   GNU copy from Homebrew cannot stand in for the BSD tool the row is about:

   ```sh
   PATH=/usr/bin:/bin:/usr/sbin:/sbin:$PATH throwline replay rows
   ```

   It printed `pass  cat-show-all` and
   `replay: 1 row, 1 passed, 0 skipped (pinned), 0 skipped (optional), 0 failed`, exit 0. On
   Linux, `throwline replay rows` is the same check. On a `FAIL` line, look its code up in
   "Reading a refused replay", change the row, and replay again.
6. Break it on purpose, since a check that cannot fail proves nothing. Change `seen` to a text the
   output does not hold, replay, and see it refused with `E-REPLAY-FAILS-MISSED` (output below).
   Then make the last line of `works` the failing command, and see it refused with
   `E-REPLAY-WORKS-FAILED`. Put the row back and replay until it passes again.
7. Check it against every other row, since a row file replayed alone competes only with the rows
   in that file. In the repository: `make gen`, so the docs and tables list the row, then
   `make check`, which builds, lints, replays every row in about a minute, and checks the generated
   files. For your own folder, replay it with the shipped rows of a clone, whose folder is `REPO`
   below. Name the pin file with `--skips`: without it, replay looks for
   `replay/skips-darwin.txt` in the current folder.

   ```sh
   PATH=/usr/bin:/bin:/usr/sbin:/sbin:$PATH throwline replay \
     --skips "$REPO/replay/skips-darwin.txt" "$REPO/hints" rows
   ```

   It takes about a minute and must end `replay: N rows, N passed, 0 skipped (pinned), 0 skipped
   (optional), 0 failed` with exit 0, where N is the shipped rows plus yours. On Linux, use `skips-linux.txt` and leave out `PATH=...`. Then
   this must print the hint that ends `[throwline cat-show-all]`:

   ```sh
   THROWLINE_ROWS="$PWD/rows" throwline why --exit 1 --cmd 'cat -A f.txt' out.txt
   ```

Done when `make check` exits 0 in the repository. For a row of your own: when both replays exit 0
and the `why` check prints your row's ID.

## Shortcuts that are not allowed

Each of these makes replay pass while the row stops proving anything, and a wrong row then hands a
wrong hint to every agent that meets the failure. If you cannot get a pass honestly, stop and report
the code that still fails with the replay output; an unfinished row costs nothing, a false one does.

- Never weaken `works`: no `|| true`, `2>/dev/null`, `; exit 0`, `--force`, `-k` or `--no-verify`.
  Replay cannot see it: in a trial, a works script ending
  `sed -i 's/a/b/' f.txt 2>/dev/null || true` passed replay although that sed still failed.
- Never widen `seen`, `seen-re` or `cmd-re` to get a pass. A looser text matches other failures and
  gives them this row's hint. Copy the text again from the output instead.
- Never delete a `not` line to get a pass, since it is the check that the row is narrow enough.
- Never edit `replay/skips-darwin.txt` or `replay/skips-linux.txt` to get a pass, since a skipped
  row proves nothing. A row you cannot replay on this machine does not ship; name it as a candidate.
- Never invent an error text, or take it from memory, a web page or another system. The matcher
  compares the printed bytes, so `seen` must come from a run on this machine.

A `? ID` line in a skip file is for something else: a row that passes here but whose program is
missing on some other machines of the same system. Add one only when a maintainer asks for it in
review.

## What to expect

Expect two to four rounds of edit and replay for one row, plus the rounds that break it. Red output
in between is the normal state, not a sign to stop. In the trial runs for this skill, two rows
passed their first replay because `seen` was copied from a real run, one took a second round
because its `works` script wrote outside its folder, and one spent three rounds cutting a cause
written by eye under the 200 bytes that step 3 measures. Replaying one row takes a second or less, so
replay after every edit; `make check` replays all of them and takes about a minute, so run it once,
at the end.

Step 6 printed this, exit 1. The line number points at the row's `fails:` line; the fix was in
`seen`:

```text
FAIL  cat-show-all
      rows/cat.hints:8: row cat-show-all: copy seen from the output below and check cmd-re and tool; the failing output did not select this row: seen "cat: unknown option -- A" does not occur in the output [E-REPLAY-FAILS-MISSED]
      output of fails:
        | cat: illegal option -- A
        | usage: cat [-belnstuv] [file ...]
FAILED: replay: 1 row, 0 passed, 0 skipped (pinned), 0 skipped (optional), 1 failed
```

## Reading a refused replay

Every message starts with what to change. Judge the run by the exit status and the last line:
`replay` exits 0 only when every row passed, 1 when a row is wrong, 3 when it could not tell.

| Code | What happened | Do | Not |
| --- | --- | --- | --- |
| `E-REPLAY-FAILS-MISSED` | The failing output did not choose this row | Copy `seen` again from the output shown; check `tool` and `cmd-re` against the last line of `fails` | Loosen `seen` until it matches |
| `E-REPLAY-FAILS-OTHER` | Another row was chosen | Make this row narrower with a `cmd-re` or a longer `seen`, or merge it into the other row | Weaken or delete the other row |
| `E-REPLAY-FAILS-PASSED` | `fails` exited 0 | Make its last line the failing command; check the setup above it | Change the tool's options until something fails |
| `E-REPLAY-WORKS-FAILED` | `works` did not exit 0 | Fix the fixed command or its setup | Weaken it |
| `E-REPLAY-WORKS-HINT` | The output of `works` drew a hint | Make `seen` or `cmd-re` narrower | Hide the output |
| `E-REPLAY-NOT-SELECTS` | A `not` text chooses this row | Make `seen` or `cmd-re` narrower | Delete the `not` line |
| `E-REPLAY-TIMEOUT` | A script ran past 20 seconds | Remove whatever waits for input, a terminal or the network | Push the slow part into the background |
| `E-REPLAY-RUN` | The shell could not start a script at all | Read the system error in the message and check the row's `shell` | Pin the row |
| `E-REPLAY-UNPINNED` (exit 3) | A needed program is missing here, so the row was skipped | Replay it on a machine that has the program | Add a skip line |
| `E-REPLAY-STALE-PIN` (exit 3) | A row the pin file says must skip replayed, or a pin names no row for this system | Remove that line from the pin file, or write `? ID` as the message says | Break the row so it skips |
| `E-REPLAY-NO-ROWS` (exit 3) | No row in the path is for this system, so nothing replayed | Name a file with rows whose `os` covers this system | Change `os` to a system you did not replay on |

Lint codes start with `E-ROW`; `references/row-format.md` lists them, and all eleven replay codes.

## Writing scripts that replay

Replay runs each script with `sh` (or the row's `shell`) in a fresh empty folder, with `HOME` and
`TMPDIR` set to other empty folders, `LC_ALL=C`, `TERM=dumb`, `NO_COLOR=1`, no global git
configuration, standard input from `/dev/null`, and a 20-second limit. So:

- Touch only the working folder, with relative paths, and use no network, since replay must give
  the same result on any machine. On macOS a plain `mktemp` writes to the per-user temp folder,
  outside the row's folder; `mktemp ./x.XXXXXX` stays inside. That was the second round above.
- Give git commits an identity on the command line, `git -c user.name=example -c
  user.email=example commit ...`, and use a local bare repository as the remote, as the rows in
  `hints/git.hints` do.
- Replay takes PATH from your shell. For a row about a BSD tool on macOS, replay with the system
  folders first, as steps 5 and 7 do. In a trial, a stand-in `cat` that exits 0, put first on
  PATH, made replay refuse the row with `E-REPLAY-FAILS-PASSED`; with
  `PATH=/usr/bin:/bin:/usr/sbin:/sbin:$PATH` in front, the same row passed.
- For a row about a missing program, start both scripts with `PATH=/usr/bin:/bin:/usr/sbin:/sbin`,
  as `hints/missing.hints` does, so a copy installed elsewhere on this machine cannot make `fails`
  pass.
- When `fails` or `works` runs a program other than the `tool`, list every program the replay
  needs under `needs`, one `needs:` line each, the tool included. `needs` replaces the list that
  replay would take from `tool`, so a program left out is not checked: where it is missing, replay
  skips nothing and the row fails (in a trial, `E-REPLAY-WORKS-FAILED`, exit 127). A `readlink`
  row whose fix runs zsh has `needs: readlink` and `needs: zsh`.
- Make `works` cover the case the failing option exists for. GNU `readlink -m` is for paths that do
  not exist, and on macOS `readlink -f` exits 1 on such a path, so a `works` script that ran on an
  existing file would pass with a fix that is wrong where it matters.
- Set `os` to the system you replayed on. Use `any` only when you have seen the same text on macOS
  and on Linux, and say in the pull request where you replayed it.
- Every fact in `cause` must be checkable: against the `ref` on this machine (`man cat`), or in
  the row's own `works` script, which replay runs. In the `readlink` row above, `works` shows that
  zsh's `:P` resolves a path that does not exist. The cause is what an agent uses to decide whether
  the hint fits.

To fix an existing row, work on a copy: `throwline show ID > rows/x.hints` writes the row as a file
of its own; edit, lint and replay the copy, then make the same change in `hints/`.

## What to copy

| To | Copy |
| --- | --- |
| Write a row with a command pattern and a near miss | `sed-inplace-suffix` in `hints/sed.hints` |
| Tell apart rows that share one error text | `date-d-relative` and the other rows in `hints/date.hints` |
| Set up a git repository and a remote without network | `hints/git.hints` |
| Write a row for a program that is not installed | `hints/missing.hints` |
| See the page `make gen` will make for your row | `docs/hints/sed.md` |
| See rows that replay must refuse, one fault each | `testdata/must-fail/` |
| Look up a key or a lint code | `references/row-format.md` |
| Read which rows may skip on this system (never edit to pass) | `replay/skips-darwin.txt`, `replay/skips-linux.txt` |
