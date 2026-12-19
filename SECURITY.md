# Security policy

throwline puts text into a coding agent's context, and the agent may act on it. It also reads the
output of failed commands, which can hold secrets. A flaw in either can matter more than its size
suggests, so thank you for reporting one privately.

## Reporting a vulnerability

Please do not open a public issue. Report it through GitHub's private vulnerability reporting:
open the repository's **Security** tab and choose **Report a vulnerability**, or go to
<https://github.com/ravistakumar/throwline/security/advisories/new>.

Say what an attacker can do, give the steps or a test that shows it, and name the commit or version
you tested. You should get a reply within a week. When a fix is ready it is released and the
advisory is published, crediting you unless you ask otherwise.

## Supported versions

The latest release. Fixes go to `main` and into the next release.

## The threats that are specific to throwline

**Hint text enters an agent's context.** An agent reads a hint and may run what it says. So:

- The rows are compiled into the binary. throwline never fetches rows or hint text over the
  network, and has no code that could: `TestNoNetworkPackages` fails if the program, built for
  macOS or Linux, depends on `net`, a package under `net/` or `crypto/tls`.
- Every row is reviewed in a pull request before it ships, and is replayed against the real tool.
- Extra rows load only from folders named in the `THROWLINE_ROWS` environment variable. They are
  never read from the working folder, so a cloned repository cannot plant a hint by shipping a
  `.hints` file. Extra rows must pass the same lint as the built-in ones, or they are left out with
  one line on stderr.
- A hint is one line of at most 200 bytes. Lint refuses control and unprintable characters in a
  row's `cause` and `write`, so a row cannot carry terminal escape sequences or extra lines into the
  agent's context.

**Commands and their output can hold secrets** (tokens in a URL, a password in an error). So:

- throwline sends nothing anywhere. It has no telemetry and no network code (the same test
  checks that).
- `throwline why` and `throwline hook` write no files and keep no log. They read the output in
  memory, print one line or nothing, and exit.

**A hook must never break the agent it serves.** `throwline hook` always exits 0, whatever its
input. Its adapters ignore a payload they cannot read.

**`throwline replay` runs shell scripts.** Replay runs each row's `fails` and `works` scripts, as the
local user, in a fresh temporary folder with a small fixed environment and a 20-second limit. That
folder is not a sandbox. Read a row's scripts before you replay it, as you would read any script
before running it, and in particular before replaying rows from someone else's pull request or
from a folder you did not write. `why`, `hook`, `rows`, `show`, `lint` and `gen` run nothing.

**Regular expressions** in rows are Go's RE2, whose matching time grows in step with the input, so
neither a row nor a long output can make matching hang. The matcher reads at most the first and
last 32 KiB of an output.

## What counts as a vulnerability

Examples: a way to make `why` or `hook` run a program, reach the network or write a file; a way to
get text into a hint that did not come from a compiled-in row or a folder named in
`THROWLINE_ROWS`; rows read from the working folder; a payload that makes `throwline hook` exit
non-zero, hang or crash; output that makes the matcher take time out of proportion to its size; a
control character that reaches a hint line.

A hint whose advice is wrong is a bug in a row, not a vulnerability: report it with the "Wrong
hint" issue form. Rows in `THROWLINE_ROWS` say whatever their author wrote; choosing that folder is
your decision, as choosing what to put on `PATH` is.
