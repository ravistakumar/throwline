# The row format

A row says: when a command fails with this text, write this instead, because of this cause. Rows
live in `hints/<tool>.hints`, one file per tool or theme, and are compiled into the binary. Extra
rows in the same format can be loaded from folders named in `THROWLINE_ROWS`
([how-it-works.md](how-it-works.md#extra-rows)). The real rows in [hints/](../hints/) are the best
examples.

## An example

```text
# sed: rows for failures of sed.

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

Its hint line:

```text
hint: write: sed -i '' 's/a/b/' FILE | cause: BSD sed (macOS) reads the argument after -i as the backup suffix. [throwline sed-inplace-suffix]
```

## The file

- Plain UTF-8 text with LF line ends. A carriage return or a byte that is not UTF-8 is an error.
- A line that starts with `#` is a comment. Comments and blank lines between keys are ignored.
- `== ID` starts a row: two equals signs, one space, the ID. Every key belongs to the row above it;
  a key before the first `==` is an error.

## IDs

Lowercase letters and digits in words joined by single hyphens (`[a-z0-9]+(-[a-z0-9]+)*`), at most
48 bytes, and unique across every file read together. Start the ID with the tool's name. The ID
ends every hint line and names the row's heading on its page in [hints/](hints/README.md), so do
not rename a row that has shipped without a reason.

## Keys

`key: value` sets a key. The value is everything after the first `: `, to the end of the line,
taken as written: no quoting and no escapes. Exactly one space follows the colon, and white space at
the end of the line is an error, because it would become part of the value.

`key:` alone on its line starts a block (only `fails` and `works` take one). The block is the
following lines indented by exactly four spaces, with the four spaces removed. Deeper indentation
is kept. Blank lines inside the block are kept; blank lines at its end are dropped. The block ends
at the first line that is neither blank nor indented, and a `#` line at the left edge ends it too.
A tab before the four spaces is an error; a tab after them is part of the script (a Makefile line
or a here-document can need one).

| Key | How many | Meaning |
| --- | --- | --- |
| `tool` | 1 or more | A program name, one per line, no folder. When the command is known, one `tool` must be a command word of it ([how-it-works.md](how-it-works.md#matching)). The value `shell` turns this filter off, for errors printed by the shell itself. |
| `os` | 1 | `darwin`, `linux`, `any`, or `darwin linux`. |
| `seen` | 0 or more | Literal text that must occur in the output. Every `seen` must occur. |
| `seen-re` | 0 or more | An RE2 regular expression ([Go's syntax](https://pkg.go.dev/regexp/syntax)) that must match the output. Every one must match. A row needs at least one `seen` or `seen-re`. |
| `cmd-re` | 0 or more | An RE2 regular expression that must match the command. Every one must match. A row with a `cmd-re` never fires when the command is unknown, and is preferred over rows without one. |
| `shell` | 0 or 1 | The shell that runs `fails` and `works` in replay: `sh` (the default), `bash`, `zsh` or `dash`. |
| `needs` | 0 or more | The programs replay needs, one per line. With no `needs` line, every `tool` except `shell` is needed; with one or more, exactly those are. The `shell` program is always needed. Use it when a `tool` may be absent where replay runs, for example `tool: python` with `needs: python3`. |
| `cause` | 1 | One true sentence saying why the command failed, which the `ref` lets a reader check. |
| `write` | 1 | What to write instead: a command with placeholders such as `FILE`, `DIR`, `N` or `NAME`, or a short instruction such as `ask the user to run gh auth login`. |
| `ref` | 0 or more | Where the cause can be checked: a man page and section (`man sed, option -i`), or a URL. |
| `fails` | 1 block | A script whose last non-blank line is the failing command. Earlier lines are setup. |
| `works` | 1 block | The same setup, and the fixed command as its last non-blank line. |
| `not` | 0 or more | An output that, with the failing command, must not select this row: a near miss, copied from a real run. |

A row must have `tool`, `os`, `cause`, `write`, `fails`, `works`, and a `seen` or a `seen-re`.
`os`, `shell`, `cause` and `write` may appear once each; an unknown key is an error.

## The hint line

```text
hint: write: <write> | cause: <cause> [throwline <ID>]
```

The whole line may have at most 200 bytes. `cause` and `write` must be one line of printable
characters: no control characters and no tabs.

## What makes a good row

- **It adds something.** The tool's own message does not already say what to write.
- **Its `seen` text was copied from a real run** on the system the row is for, never typed from
  memory. Replay prints the failing output when a row does not match, which is the easy way to copy
  it ([replay.md](replay.md)).
- **It is narrow.** Short or common texts such as `No such file or directory` need a `cmd-re` that
  pins the command. Each `not` line is a real near miss that must stay out.
- **Its `write` is safe to follow.** If the fix deletes, forces, or changes global settings, the
  `write` says to ask the user first.
- **Its scripts are honest.** `works` runs the same setup as `fails` and then the fixed command; it
  is never made to pass with `|| true`, `2>/dev/null`, `--force` or a skipped check. Scripts use no
  network and touch only their working folder.
- **It holds nothing private:** no home path, no user name, no real e-mail address.

## Lint

`throwline lint [PATH...]` checks row files; with no PATH it checks the compiled-in rows. Each
problem is one line, `FILE:LINE: row ID: <what to do> [CODE]`, and the last line is
`lint: N rows in F files, P problems` (singular for 1), starting with `FAILED: ` when P is not 0.
The codes are stable:

| Code | Problem |
| --- | --- |
| `E-ROW-SYNTAX` | A line that is not a header, a key, a block line or a comment |
| `E-ROW-ID` | An ID that breaks the ID rule |
| `E-ROW-DUP-ID` | An ID used twice, in any of the files read together |
| `E-ROW-KEY` | An unknown key |
| `E-ROW-ORPHAN` | A key before the first `==` header |
| `E-ROW-TAB` | A tab used as indentation |
| `E-ROW-INDENT` | An indented line that is not a four-space block line |
| `E-ROW-DUP-KEY` | `os`, `shell`, `cause`, `write`, `fails` or `works` written twice |
| `E-ROW-MISSING` | A required key left out |
| `E-ROW-NO-SEEN` | Neither `seen` nor `seen-re` |
| `E-ROW-OS` | An `os` value that is not one of the four forms |
| `E-ROW-SHELL` | A `shell` value that is not `sh`, `bash`, `zsh` or `dash` |
| `E-ROW-REGEX` | A `seen-re` or `cmd-re` that does not compile |
| `E-ROW-BUDGET` | A hint line over 200 bytes |
| `E-ROW-TEXT` | A control or unprintable character in `cause` or `write` |
| `E-ROW-BLOCK` | `fails` or `works` written on one line, or another key written as a block |
| `E-ROW-EMPTY` | An empty value or an empty block |
| `E-ROW-SPACE` | White space at the end of a value |
| `E-ROW-PROGRAM` | A `tool` or `needs` value with a space or a slash |
| `E-ROW-CRLF` | A carriage return in the file |
| `E-ROW-UTF8` | Bytes that are not UTF-8 |
| `E-ROW-PRIVATE` | A path into a home folder (under `/Users` on macOS or `/home` on Linux), or an e-mail address outside the reserved example domains |

Lint cannot recognise a user name in a row, so check that yourself before you open a pull request.

After lint, [replay](replay.md) proves that each row does what it says.
