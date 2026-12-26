# Changelog

Notable changes to throwline are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/). A release takes its notes from its section of this file
([docs/releasing.md](docs/releasing.md)).

## [Unreleased]

The first version, not released yet. throwline prints one short, tested hint when a coding agent's
shell command fails: what to write instead, and why. One Go binary, standard library only, for
macOS and Linux.

### Added

- **Rows** in `hints/*.hints`, compiled into the binary: GNU habits that fail on macOS's BSD tools
  (sed, grep, find, xargs, date, stat, tar, awk and others), bash syntax under zsh and dash, Linux
  programs that macOS lacks, scripts that cannot be run, programs that need a terminal, and errors
  from git, make, curl, jq, unzip, docker, rsync, node, python, go and cargo. Every row is replayed
  on macOS, and every row marked for any system on Linux, in CI.
- Rows for argument-order mistakes whose messages do not say what to write: a jq filter that
  is missing or after the file, `--arg` name and value swapped, `make -f` taking a target, go and
  git options before the command name, `go list` without `-f`, `git apply` with no patch, `openssl`
  without `-in`, and on macOS `openssl` with options after the file, `tar` without `-f`, and an awk
  program file without `-f`. A new file, `hints/openssl.hints`.
- **`throwline why`** reads a failed command's output and prints the one hint that fits, or nothing.
  Exit 0 for a hint, 1 for none, 2 for a usage error. `--json` prints the row instead.
- **`throwline hook AGENT`** answers an agent's hook call and always exits 0. Adapters: `claude`,
  `codex`, `grok-build`, `copilot`, `agent-plugins` and `plain`. They were written from each
  vendor's documentation and have not been run on a real install.
- **`throwline setup AGENT`** prints the hook configuration for an agent and where it goes. It edits
  nothing.
- **`throwline rows`, `show`, `lint`, `replay` and `gen`** to list, read, check, prove and document
  the rows. `replay` runs each row's failing and fixed scripts against the real tools in a fresh
  folder; pin files in `replay/` name the rows that may be skipped on a system.
- **Extra rows** from folders named in `THROWLINE_ROWS`, checked like the built-in ones. Rows are
  never read from the working folder.
- **Generated pages:** one page per row file in `docs/hints/`, `docs/hints.json`, and per-system
  tables for the `fix-failed-shell-commands` skill.
- **Three Agent Skills:** `fix-failed-shell-commands`, `set-up-failure-hint-hook` and
  `add-failure-hint-row`.
- **Skills without the binary:** the README leads with `npx skills add ravistakumar/throwline`, and `fix-failed-shell-commands` uses its tables first when `throwline` is not on PATH; each skill states what it needs.
- **CI** on macOS and Linux running `make check` and `scripts/e2e.sh`, and a release workflow that
  builds archives for linux and darwin, amd64 and arm64, with `SHA256SUMS`, as a draft release.
- **A 33 second film** of the whole flow at the top of the README (`docs/film.gif`, `docs/film.mp4`),
  and separate pages for [installing](docs/install.md) and [measurements](docs/measured.md).
- **A demo** in `examples/demo` (`make demo`) and `docs/demo.gif`: macOS sed and date failures
  (replayed), a live git failure through `throwline why` and the Claude Code hook, and the silence
  when no row is sure. CI checks on macOS and Linux that its output still matches `transcript.txt`.
