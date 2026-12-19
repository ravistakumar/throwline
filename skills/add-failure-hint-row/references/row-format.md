# The row format

Open this when you write or fix a row. It covers every key that `throwline lint` accepts, how a row
is chosen, and the lint and replay codes. `throwline show ID` prints any row as written, which is
the quickest model to copy.

## A file of rows

A row file is plain UTF-8 text named `<tool>.hints`, with LF line ends. Lines that start with `#`
and blank lines between rows are ignored.

```text
== sed-inplace-suffix
tool: sed
os: darwin
seen: invalid command code
cmd-re: \bsed(\s+-[A-Za-z]+)*\s+-i(\s|$)
cause: BSD sed (macOS) reads the argument after -i as the backup suffix.
write: sed -i '' 's/a/b/' FILE
ref: man sed, option -i
fails:
    printf 'a\n' > f.txt
    sed -i 's/a/b/' f.txt
works:
    printf 'a\n' > f.txt
    sed -i '' 's/a/b/' f.txt
not: sed: 1: "s/a/b": unterminated substitute pattern
```

- `== ID` starts a row. The ID is lowercase letters and digits in words joined by single hyphens,
  at most 48 bytes, and unique across all files. Begin it with the tool's name, as most rows do.
- `key: value` takes everything after the first `: ` to the end of the line, as it is. There is no
  quoting and no escaping, so a value never needs backslashes for the format's sake.
- `key:` alone on a line starts a block: the lines under it, indented by exactly four spaces.
  Blank lines inside a block are kept. The block ends at the first line that is not indented.
- Tabs as indentation, unknown keys, a key before the first `==`, a single-valued key written
  twice, and spaces at the end of a value are lint errors.

## Keys

| Key | How many | What it holds |
| --- | --- | --- |
| `tool` | 1 or more | A program name. When the command is known, one of them must be a command word in it. `shell` means the shell itself printed the error, and turns this check off. |
| `os` | 1 | `darwin`, `linux`, `any`, or `darwin linux`. |
| `seen` | 0 or more | Text copied from the real output. Every `seen` line must occur. |
| `seen-re` | 0 or more | An RE2 regular expression that must match the output. A row needs at least one `seen` or `seen-re`. |
| `cmd-re` | 0 or more | An RE2 regular expression that must match the command. A row with one stays silent when the command is unknown. |
| `shell` | 0 or 1 | The shell that runs the scripts: `sh` (default), `bash`, `zsh` or `dash`. |
| `needs` | 0 or more | The programs replay needs, one per line. With no `needs` line, every `tool` except `shell` is needed. With one or more, exactly these are, so list the tool as well when the scripts run it. The row's shell is always needed. A needed program that is missing makes replay skip the row with `E-REPLAY-UNPINNED`. |
| `cause` | 1 | One true sentence. Each fact in it is checkable against `ref` or shown by the row's own `works` script. |
| `write` | 1 | What to write instead: a command, or a short instruction such as "ask the user to start Docker". |
| `ref` | 0 or more | Where the cause can be checked: a man page and section, or a URL. |
| `fails` | 1 block | A script whose last non-blank line is the failing command. The lines above it are setup. |
| `works` | 1 block | The same setup; its last non-blank line is the fixed command. |
| `not` | 0 or more | Output of a near miss that, with the failing command, must not choose this row. |

## The hint line

```text
hint: write: <write> | cause: <cause> [throwline <ID>]
```

It may be at most 200 bytes, the ID included. Measure it before you lint, for a file with one row:

```sh
printf 'hint: write: %s | cause: %s [throwline %s]' \
  "$(sed -n 's/^write: //p' FILE)" "$(sed -n 's/^cause: //p' FILE)" ID | wc -c
```

When it is longer, lint refuses it with `E-ROW-BUDGET` and says by how many bytes. Shorten `cause`
or `write`, since the ID is the row's name everywhere. `cause` and `write` are one line of printable
characters each. No row may hold a path into a home folder (under `/home`, or `/Users` on macOS)
or an e-mail address outside the reserved example domains: use a relative path or a placeholder
such as DIR, and an address at `example.com`.

## How a row is chosen

A row is a candidate when its `os` covers the system, every `seen` occurs in the output, every
`seen-re` matches it, every `cmd-re` matches the command, and, when the command is known, one
`tool` is a command word of it. Command words are the words of the command split at spaces and at
`; | & ( )`, without leading `VAR=value` words, each cut to its base name. Among candidates, rows
with a `cmd-re` win, then the longer total of `seen` text, then the file name, then the order in the
file. Exactly one hint is printed, or none. A command that exited 0 gets none.

So when two rows share an error text, the one with the narrower `cmd-re` should carry the more
specific fix, as the `date-*` rows in `hints/date.hints` do.

## Lint codes

Every lint message starts with what to change and ends with its code.

| Code | Meaning |
| --- | --- |
| `E-ROW-SYNTAX` | A line that is not a header, a key, a block line or a comment. |
| `E-ROW-ID` | An ID that breaks the ID rule. |
| `E-ROW-DUP-ID` | An ID used twice, in any file. |
| `E-ROW-KEY` | An unknown key. |
| `E-ROW-ORPHAN` | A key before the first `==` line. |
| `E-ROW-TAB` | A tab used as indentation. |
| `E-ROW-INDENT` | An indented line that is not a four-space block line. |
| `E-ROW-DUP-KEY` | A single-valued key written twice. |
| `E-ROW-MISSING` | A required key left out (`tool`, `os`, `cause`, `write`, `fails`, `works`). |
| `E-ROW-NO-SEEN` | Neither `seen` nor `seen-re`. |
| `E-ROW-OS` | An `os` value other than those listed above. |
| `E-ROW-SHELL` | A `shell` value other than `sh`, `bash`, `zsh` or `dash`. |
| `E-ROW-REGEX` | A `seen-re` or `cmd-re` that does not compile as RE2. |
| `E-ROW-BUDGET` | A hint line over 200 bytes. |
| `E-ROW-TEXT` | Control or unprintable characters in `cause` or `write`. |
| `E-ROW-BLOCK` | A block key written inline, or a one-line key written as a block. |
| `E-ROW-EMPTY` | An empty value or block. |
| `E-ROW-SPACE` | White space at the end of a value. |
| `E-ROW-PROGRAM` | A `tool` or `needs` value that is not one program name. |
| `E-ROW-CRLF` | A carriage return in the file. |
| `E-ROW-UTF8` | Bytes that are not UTF-8. |
| `E-ROW-PRIVATE` | A path into a home folder, or an e-mail address outside the example domains. |

## Replay codes

`throwline replay` exits 0 when every row passed, 1 when a row is wrong, 2 on a usage error, and 3
when it could not tell. The skill's "Reading a refused replay" says what to do for each.

| Code | Meaning |
| --- | --- |
| `E-REPLAY-FAILS-PASSED` | The `fails` script exited 0. |
| `E-REPLAY-FAILS-MISSED` | The failing output did not choose this row. |
| `E-REPLAY-FAILS-OTHER` | The failing output chose another row. |
| `E-REPLAY-WORKS-FAILED` | The `works` script did not exit 0. |
| `E-REPLAY-WORKS-HINT` | The output of `works` drew a hint. |
| `E-REPLAY-NOT-SELECTS` | A `not` text chooses this row. |
| `E-REPLAY-TIMEOUT` | A script ran past the 20-second limit. |
| `E-REPLAY-RUN` | The shell could not start a script at all. |
| `E-REPLAY-UNPINNED` | A needed program is missing, and the pin file does not name the row (exit 3). |
| `E-REPLAY-STALE-PIN` | A pinned row replayed, or a pin names no row for this system (exit 3). |
| `E-REPLAY-NO-ROWS` | No row in the given path is for this system (exit 3). |
