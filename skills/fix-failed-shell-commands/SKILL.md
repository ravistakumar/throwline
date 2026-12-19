---
name: fix-failed-shell-commands
description: Turns a failed shell command into one tested fix from throwline. It reads the hint line a hook put beside the error, asks the throwline program, or looks the error up in a table shipped with this skill. Use when a shell command exited non-zero with errors such as illegal option, invalid command code, unrecognized option, command not found, bad substitution, unbound variable or not a git repository, above all BSD-versus-GNU differences of sed, date, find, xargs and stat on macOS, and when the same command failed twice. Skip it for failing test assertions, compile errors in the project's own code, and commands that succeeded.
license: Apache-2.0
compatibility: Steps 1 and 2 need the throwline program on PATH (built with Go 1.25 or later); step 3 needs only this folder. macOS and Linux. Works offline and never runs a command for you.
metadata:
  project: throwline
  version: "0.1.0"
---

# Fix failed shell commands

throwline holds rows. A row is one known failure: the text it prints, its cause, and what to write
instead. Every row was replayed against the real tool, so a hint is a tested fix for that failure,
not a guess. Paths that start with `references/` are in this skill's folder. Paths that start with
`hints/` or `docs/` are in the throwline repository, https://github.com/ravistakumar/throwline;
when this skill is installed on its own, `throwline show ID` prints any row without it.

Skip throwline for a test assertion that failed and for a compile error in the project's own code:
no row covers those, so fix them as usual. Skip it, too, for a command that exited 0.

If the same command has failed twice already, read "After two failures" first. Otherwise take the
first step that applies.

1. A line that starts with `hint: write:` sits beside the error. A hook put it there. Read it as
   "Reading a hint line" below says, fit its `write` part to your command, and run that. If the
   command ran on another system (see the end of step 2), the hook chose the hint for this one:
   ask again as step 2 says before you apply it.
2. No hint line, and `command -v throwline` prints a path. Ask the program. Give `--cmd` the
   command exactly as you ran it, in single quotes, with each `'` inside written as `'\''`; put
   the error output between the `EOF` lines exactly as it was printed; give `--exit` its status,
   or leave `--exit` out when you do not know it:

   ```sh
   throwline why --exit 1 --cmd 'sed -i '\''s/a/b/'\'' f.txt' <<'EOF'
   sed: 1: "f.txt
   ": invalid command code f
   EOF
   ```

   Exit 0 prints the hint; exit 1 prints nothing. Always pass `--cmd`, since many rows match only
   when the command fits: without it, this example prints nothing. The output can also come from a
   file: `throwline why --exit 1 --cmd '...' out.txt`. There is no option that reads the command
   from a file, but the shell can: when the command holds many single quotes, write it as one line
   to a scratch file with your file tool and pass `--cmd "$(cat cmd.txt)"`, which needs no escaping.

   If the command ran on another system, inside `docker run` or `docker exec` or over `ssh`, add
   `--os linux` (or `--os darwin`) for that system. Without it, throwline picks rows for the
   system it runs on, and a macOS hint is wrong inside a Linux container:

   ```sh
   throwline why --os linux --exit 1 --cmd "$(cat cmd.txt)" out.txt
   ```

   If that prints nothing, no row covers the failure on that system. A hint you got without
   `--os`, from the hook or an earlier call, does not apply: drop it and go to step 4.
3. No program. Search the table for the system the command ran on, with two or three plain words
   of the error: `references/table-linux.md` for Linux, which includes a Linux container or a
   Linux host over ssh, and `references/table-darwin.md` for macOS. For a command that ran here,
   `uname -s` prints `Darwin` or `Linux`. A row in the other system's table does not apply.

   ```sh
   grep -i -F 'invalid command code' references/table-darwin.md
   ```

   Search with words, not punctuation, since the table escapes `|`, `*`, `>` and `[` for
   Markdown. A row applies only when its Tool column is the program you ran (`shell` means the
   shell itself printed the error) and, where it says "command matches", the pattern fits your
   command. When several rows share the error text, that pattern is what tells them apart.
4. Nothing found. No row knows this failure, and that says nothing about your command. Go on as
   you would without throwline, and see "When no hint comes" if you expected one.

Done when the corrected command exits 0. For the example above: `sed -i '' 's/a/b/' f.txt`
exits 0.

## Reading a hint line

This is what step 2 printed, on macOS:

```text
hint: write: sed -i '' 's/a/b/' FILE | cause: BSD sed (macOS) reads the argument after -i as the backup suffix. [throwline sed-inplace-suffix]
```

And this is what step 3 found for the same error:

```text
| sed | `invalid command code`<br>command matches `\bsed(\s+-[A-Za-z]+)*\s+-i(\s\|$)` | `sed -i '' 's/a/b/' FILE` | BSD sed (macOS) reads the argument after -i as the backup suffix. | sed-inplace-suffix |
```

- `write:` is what to write instead. Words in capitals, such as FILE, DIR, NAME, CMD, URL and RE,
  are placeholders for your own values. Sample values such as `'s/a/b/'` stand for your own
  script. Keep the rest of your command and change only what the cause is about: for
  `sed -i 's/foo/bar/g' src/*.txt` the fix is `sed -i '' 's/foo/bar/g' src/*.txt`.
- `cause:` is one sentence on why the command failed. Read it before the write part, since it
  tells you whether the hint is about your case.
- `[throwline ID]` names the row. Several rows can cover one mistake, told apart by the error
  text, so your hint may name a row other than the one shown here. `throwline show ID` prints the
  whole row, with the failing example under `fails:` and the fixed one under `works:`. Compare
  `fails` with your command when you are unsure the row fits:

```text
$ throwline show date-d-relative
== date-d-relative
tool: date
os: darwin
seen: date: illegal option --
cmd-re: (^|\s)(-d|--date)
cmd-re: (?i)(yesterday|tomorrow|ago|\b(next|last)\s+[a-z]|[0-9]+\s*(sec|min|hour|day|week|month|year))
cause: BSD date (macOS) has no -d; -v moves the date instead: -v-1d, -v+2H, -v-1m.
write: date -v-1d +%Y-%m-%d
ref: man date, option -v
fails:
    date -d yesterday +%Y-%m-%d
works:
    date -v-1d +%Y-%m-%d
not: -1x: Cannot apply date adjustment
```

Some write parts are an instruction rather than a command, such as "rewrite without declare -A:
a case lookup or two indexed arrays". Follow the instruction.

## When to apply the write part, and when not

Apply it when the program in the cause is the one that failed and the cause is true here. Most
hints are of this kind, and applying them saves the guessing round.

Do not apply it as it stands in these cases:

- The write part says to ask or show the user, as in "ask the user to start Docker" or "show the
  user before git clean -fd". Ask, and wait for the answer, since those rows guard steps that need
  the user's consent, account or machine. When no one can answer, as in a subagent or a scheduled
  run, do not take that step: do the rest of the task, and end your report with the question.
- The write part carries a warning, such as "do not force-push". Keep the warning; it is part of
  the fix.
- The fix would change what your command does, for example by dropping an option you need. Use
  the cause and write your own fix for the same reason.
- The command ran on another system: inside `docker run` or `docker exec`, or over `ssh`. Ask
  again with `--os` as step 2 says. If that prints nothing, drop the first hint.

A hint is advice for your next command. throwline never runs, blocks or changes a command, so
nothing is fixed until you run the corrected command and it exits 0.

## After two failures

The same command, or the same fix, has failed twice. Something has to change before the next run,
since the same input gives the same error.

1. Compare the two error outputs. If the first error line differs, this is a new failure: start
   again at step 1 with the new output. If it is the same, your change did not touch the cause.
2. If you applied a hint and the same error came back, the hint did not fit this case. Run
   `throwline show ID` and compare its `fails` lines with your command; the difference is what
   the row does not cover. Fix the command from the cause, and tell the user which row ID did not
   fit, so the row can be corrected with the `add-failure-hint-row` skill.
3. Read the first error line in full, then the program's own help: `CMD --help` or `man CMD`.
   `command -v CMD` shows which copy runs. On macOS the copies in `/usr/bin` are BSD tools, and
   GNU options often fail there.
4. If a third, changed attempt fails too, stop and tell the user the command, its first error line
   and what you tried. A fourth guess costs the user more than the question does.

## When no hint comes

No hint is the normal result for most failures. throwline prints a hint only when one row matches
for sure, and it has rows only for failures whose own message does not already say what to type.
So read the error and fix it as usual. Check these before you conclude that no row applies:

- The command exited 0. A command that succeeded never gets a hint, even if it printed an error.
- `--cmd` was left out. Rows with a command pattern stay silent without it.
- The output was edited. Rows match the printed text literally, so paste it unchanged.
- The command ran on another system than throwline and `--os` was left out. Pass it. If it then
  prints nothing, no row covers the failure on that system, and a hint for this one does not apply.

## What to copy

| To | Open or run |
| --- | --- |
| See every row for this system in one table | `references/table-darwin.md`, `references/table-linux.md` |
| See one tool's rows with their failing and fixed examples | [docs/hints/sed.md](https://github.com/ravistakumar/throwline/blob/main/docs/hints/sed.md); one page per tool in `docs/hints/` of the repository |
| See one row as written | `throwline show sed-inplace-suffix`, or [hints/sed.hints](https://github.com/ravistakumar/throwline/blob/main/hints/sed.hints) |
| Read all rows from a program | `throwline rows --json`, or [docs/hints.json](https://github.com/ravistakumar/throwline/blob/main/docs/hints.json) |
| Get hints without asking, after every failed command | the `set-up-failure-hint-hook` skill |
| Add a hint for a failure that has none, or fix a wrong one | the `add-failure-hint-row` skill |

The two table files are generated from the rows by `throwline gen`. Do not edit them; a change
belongs in the row, in `hints/` of https://github.com/ravistakumar/throwline.
