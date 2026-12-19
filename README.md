# throwline

[![CI](https://github.com/ravistakumar/throwline/actions/workflows/ci.yml/badge.svg)](https://github.com/ravistakumar/throwline/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25%2B-00ADD8.svg)](go.mod)
![Dependencies: none](https://img.shields.io/badge/dependencies-none-brightgreen.svg)

**When a coding agent's shell command fails, throwline adds one short, tested hint: what to write instead, and why.**

<p align="center"><img src="docs/demo.gif" alt="throwline in 30 seconds: failed commands, the one-line hints, and the Claude Code hook" width="800"></p>

Add its three Agent Skills to your coding agent with one command. It needs Node.js, and no
throwline binary:

```sh
npx skills add ravistakumar/throwline
```

It puts the skills in `.agents/skills/` of the project you are in, where Codex, Copilot, Grok
Build, OpenCode, Antigravity and others read them, and links them into `.claude/skills/` for
Claude Code. Add `-g` to put them in your home folder for every project. Without the binary, the
fix skill looks the error up in a table that ships with it; [Skills](#skills) says what each skill
needs, and [Install](#install) gives the other ways.

throwline itself is one Go binary with a table of rows compiled in. Each row names an error text, its cause and
the command to write instead, and each row is proved by running a failing and a fixed example
against the real tool. An agent harness calls throwline from a hook after a failed command; an
agent or a person can also call it by hand. It works offline, and `why` and `hook` run nothing.

> Status: v0.1, not released yet. The engine, the rows and the command line work and are tested
> on macOS and Linux: CI replays every row on macOS, and on Linux every row marked for any system
> (106 of 190). The agent hook adapters were written from each vendor's documentation and have not
> been run on a real install. See [Measured](#measured).

## What a hint looks like

A real run on macOS, where `sed` is BSD sed:

```console
$ sed -i 's/a/b/' f.txt
sed: 1: "f.txt
": invalid command code f
$ sed -i 's/a/b/' f.txt 2>&1 | throwline why --cmd "sed -i 's/a/b/' f.txt" --exit 1
hint: write: sed -i '' 's/a/b/' FILE | cause: BSD sed (macOS) reads the argument after -i as the backup suffix. [throwline sed-inplace-suffix]
```

The line has three parts: `write:` is what to type instead (`FILE`, `DIR` and the like are
placeholders), `cause:` is why the command failed, and the ID in brackets names the row. Each ID is
a heading in the hint pages, here [docs/hints/sed.md](docs/hints/sed.md#sed-inplace-suffix), with the
failing and fixed examples it was proved with.

## Demo

`make demo` runs a short walkthrough in a temporary folder, in a few seconds. It shows macOS sed
and date failures (replayed from recorded macOS output), a live git failure and its hint, the same
failure through the Claude Code hook, the fixed command, and a failing test that gets no hint. See
[examples/demo](examples/demo/README.md) and the full [transcript](examples/demo/transcript.txt).
CI runs it on macOS and Linux and fails if the output differs from the transcript.

## What it is for, and what it is not

It is for failures whose message does not say what to type: GNU habits on macOS's BSD tools
(`sed -i`, `find`, `xargs`, `date`, `stat`), bash syntax under zsh or dash, Linux programs that macOS
lacks, and errors from git, make, curl, jq, docker, node, python, go and cargo where the fix is not
in the message. An agent that sees the hint can get it right on the next try instead of guessing.

It is not:

- **a runner.** It never runs, retries, blocks or rewrites a command. It reads output it is given.
- **an output filter.** The error stays as the tool printed it; the hint is one line beside it.
- **an auto-corrector.** The hint is advice. The agent or the person decides whether it fits.
- **a general error explainer.** No row means no hint. Failing tests, type errors in your own code
  and errors whose message already says what to do get nothing.

## Install

### The skills only

Each way below was run on 2026-12-19 against this repository, with `HOME` set to an empty folder
(the GitHub CLI way with `--agent claude-code --scope user`; without signing in, GitHub may refuse
it for a while with HTTP 403).

| Way | Command | Where the skills go |
| --- | --- | --- |
| [skills CLI](https://skills.sh/) (Node.js) | `npx skills add ravistakumar/throwline` | `.agents/skills/` in the project, linked into `.claude/skills/`; with `-g`, `~/.agents/skills/` and `~/.claude/skills/` |
| GitHub CLI (`gh skill` is in preview) | `gh skill install ravistakumar/throwline --all` | `.agents/skills/` in the project; `--agent claude-code` for `.claude/skills/`, `--scope user` for your home folder |
| By hand | `git clone --depth 1 https://github.com/ravistakumar/throwline`, then `mkdir -p .agents/skills && cp -R throwline/skills/* .agents/skills/` | wherever you copy them; see the table below |

To take one skill, add `--skill fix-failed-shell-commands` to `npx skills add`, or give
`gh skill install` the name instead of `--all`. Run without a terminal, as an agent runs it,
`npx skills add` asked nothing and installed all three; in a terminal it can ask, and `-y` skips
the questions. `gh skill install` adds `github-*` keys
under `metadata` in each copied `SKILL.md` so that `gh skill update` can find the source; when it
is not signed in, GitHub's limit on requests can stop it with `HTTP 403`.

Where each agent reads skills, from its documentation, read on 2026-12-19:

| Agent | In a project | For every project |
| --- | --- | --- |
| Claude Code | `.claude/skills/` | `~/.claude/skills/` |
| Codex | `.agents/skills/` | `~/.agents/skills/` |
| GitHub Copilot | `.github/skills/`, `.claude/skills/`, `.agents/skills/` | `~/.copilot/skills/`, `~/.agents/skills/` |
| Grok Build Agents Window (formerly Cursor) | `.agents/skills/`, `.cursor/skills/` | `~/.agents/skills/`, `~/.cursor/skills/` |
| OpenCode | `.opencode/skills/`, `.claude/skills/`, `.agents/skills/` | `~/.config/opencode/skills/`, `~/.claude/skills/`, `~/.agents/skills/` |
| Antigravity CLI and app (Gemini CLI's successor) | `.agents/skills/` | `~/.agents/skills/`, `~/.gemini/config/skills/` |

Any other agent that reads `SKILL.md` folders takes the folders under [skills/](skills/) as they
are.

### The program

throwline runs on macOS and Linux. It needs Go 1.25 or later to build.

```sh
go install github.com/ravistakumar/throwline/cmd/throwline@latest
throwline version
```

Before the first release it prints a pseudo-version such as `throwline v0.0.0-<date>-<commit>`.
From a clone, `make build` writes `bin/throwline`. Release archives with `SHA256SUMS` will come
with the first release ([docs/releasing.md](docs/releasing.md)); the macOS binaries in them are
not signed.

### Agent plugins

The repository is also a Claude Code plugin and an Agent Plugins package. A plugin carries the
three skills and the hook; the hook calls the `throwline` program and does nothing without it, so
install the program too. Install the plugin or the loose skills, not both, or every skill is
loaded twice. None of these lines has been run: each is the form its tool documents.

| Agent | Install line | Source |
| --- | --- | --- |
| Claude Code | `/plugin install ravistakumar/throwline` | Claude Code docs: v2.1.337 or later |
| Claude Code, from the shell | `claude plugin install throwline --marketplace ravistakumar/throwline` | Claude Code docs: v2.1.292 or later |
| Copilot CLI | `copilot plugin marketplace add ravistakumar/throwline`, then `copilot plugin install throwline@throwline` | Copilot CLI plugin reference: it also reads `.claude-plugin/marketplace.json` |
| Antigravity CLI | `agy plugin install https://github.com/ravistakumar/throwline` | Antigravity CLI docs: a `plugin.json` at the root |
| Codex | no plugin line yet: use the skills above, and `throwline setup codex` for the hook | |

### The hook

`throwline setup AGENT` prints the hook configuration for that agent and the file it belongs in.
It edits nothing; you add it yourself. The agents are `claude`, `codex`, `grok-build` (also
accepted as `cursor`), `copilot`, `agent-plugins` and `plain` (any program that can send a small
JSON object).
[docs/agents.md](docs/agents.md) has one section per agent: the event, the configuration and how to
check it. Every adapter was written from the vendor's documentation, read on 2026-12-19, and none
has been run on a real install of that agent yet.

## Using throwline from a coding agent

- `throwline why --cmd 'COMMAND' --exit STATUS` reads the failed command's output (stdout and stderr
  together) on stdin, or from a file named after the flags.
- Exit status 0: it printed one hint line. Exit status 1: no row is sure, and it printed nothing.
  Exit status 2: the command line was wrong, and the reason is on stderr.
- Leave out `--cmd` or `--exit` when they are not known. With `--exit 0` there is never a hint.
- `throwline show ID` prints the row behind a hint, with its failing and fixed examples.
- `throwline hook AGENT` reads that agent's hook payload on stdin and always exits 0.
- `why` and `hook` run nothing, write no files and use no network.

By hand, in any POSIX shell:

```sh
out=$(COMMAND 2>&1); rc=$?
printf '%s\n' "$out" | throwline why --cmd 'COMMAND' --exit "$rc"
```

For agents with no usable hook, [docs/agents.md](docs/agents.md) has a three-line snippet to add to a
project's `AGENTS.md`.

## Skills

| Skill | Used when | Started by | Needs |
| --- | --- | --- | --- |
| [fix-failed-shell-commands](skills/fix-failed-shell-commands/SKILL.md) | a shell command just failed and the error does not say what to type | the agent | nothing; with the program on PATH, the match is exact |
| [set-up-failure-hint-hook](skills/set-up-failure-hint-hook/SKILL.md) | you want a hint after every failed command in your agent | you, by asking | the program, which it installs with Go 1.25 or later |
| [add-failure-hint-row](skills/add-failure-hint-row/SKILL.md) | a failure has no hint yet, or a hint was wrong | you or the agent | a clone of this repository and Go 1.25 or later |

Each skill is a folder under [skills/](skills/) with a `SKILL.md` in the open Agent Skills format.
The first one also carries a table of every row for macOS and for Linux, made from the rows. When
`throwline` is not on PATH, it looks the error up there and runs no `throwline` command; the
program also checks each row's command pattern, which by hand is up to the agent. No skill saves
a settings file, changes a shell profile or installs Go without the user's yes. Whether an agent
picks a skill on its own depends on the agent; the skills' trigger tests have not been run yet.

## Measured

Run on 2026-12-19 on macOS 27.2.1 (Apple silicon), with `make check`:

```text
lint: 190 rows in 28 files, 0 problems
replay: 190 rows, 190 passed, 0 skipped (pinned), 0 skipped (optional), 0 failed
```

CI replays the rows on every push, on GitHub's `macos-latest` and `ubuntu-latest` runners. The first
fully green run on both that also checks the demo
([run 50493336263](https://github.com/ravistakumar/throwline/actions/runs/50493336263), on commit 21c68f1)
gave:

```text
macOS: replay: 179 rows, 178 passed, 0 skipped (pinned), 1 skipped (optional), 0 failed
Linux: replay: 99 rows, 99 passed, 0 skipped (pinned), 0 skipped (optional), 0 failed
```

On both, the demo's output matched [its transcript](examples/demo/transcript.txt) and the
end-to-end script passed.

The first run on Linux ([run 50492160004](https://github.com/ravistakumar/throwline/actions/runs/50492160004),
then 180 rows) gave:

```text
macOS: replay: 180 rows, 179 passed, 0 skipped (pinned), 1 skipped (optional), 0 failed
Linux: FAILED: replay: 100 rows, 99 passed, 0 skipped (pinned), 0 skipped (optional), 1 failed
```

Linux replays only the rows marked for any system, since the rest are for macOS. The macOS runner
has no Docker, so `docker-no-daemon` skips there, as its pin allows. The Linux failure was
`sh-pipefail`: newer dash accepts `set -o pipefail`, so its failing example did not fail. A row
cannot yet say which version of a program it is for, so it was dropped rather than pinned.

The versions of the tools in the local macOS run are listed in
[docs/replay.md](docs/replay.md#tool-versions-the-rows-were-proved-with).

Before release the rows were also run once against 448 real failures on macOS, each of which should
get no hint or one named hint. Rows that gave a wrong hint were narrowed or dropped until none did.
That set of failures is not in the repository yet, so this check is not repeated by CI.

`replay` runs each row's failing example and checks that it fails with the row's own text and
selects that row, runs its fixed example and checks that it exits 0 and draws no hint, and checks
that each near miss written in the row selects nothing. [docs/replay.md](docs/replay.md) says how.
The same run checks formatting, vets the code, runs the tests (including fixtures that a broken
row must fail) and checks that the generated pages are current.

Not run yet:

- **The agent adapters** on a real install of Claude Code, Codex, Grok Build, Copilot or an Agent
  Plugins client. Their tests use payloads written from the vendors' documentation.
- **The skills' trigger tests.**

## Hints by tool

One page per row file, with the error text, the cause, what to write and the examples each row was
proved with. The [index](docs/hints/README.md) counts the rows per system, and
[docs/hints.json](docs/hints.json) holds every row for programs.

[awk](docs/hints/awk.md) ·
[base64](docs/hints/base64.md) ·
[bash](docs/hints/bash.md) ·
[cargo](docs/hints/cargo.md) ·
[coreutils](docs/hints/coreutils.md) ·
[curl](docs/hints/curl.md) ·
[date](docs/hints/date.md) ·
[docker](docs/hints/docker.md) ·
[exec](docs/hints/exec.md) (running scripts and programs) ·
[find](docs/hints/find.md) ·
[git](docs/hints/git.md) ·
[go](docs/hints/go.md) ·
[grep](docs/hints/grep.md) ·
[jq](docs/hints/jq.md) ·
[make](docs/hints/make.md) ·
[missing](docs/hints/missing.md) (Linux programs macOS lacks) ·
[node](docs/hints/node.md) ·
[python](docs/hints/python.md) ·
[sed](docs/hints/sed.md) ·
[sh](docs/hints/sh.md) (dash) ·
[ssh](docs/hints/ssh.md) (rsync) ·
[stat](docs/hints/stat.md) ·
[tar](docs/hints/tar.md) ·
[tty](docs/hints/tty.md) (programs that need a terminal) ·
[unzip](docs/hints/unzip.md) ·
[xargs](docs/hints/xargs.md) ·
[zsh](docs/hints/zsh.md)

## What it never does

1. **It never hints without a failure or without a sure row.** Exit status 0 gives no hint, and no
   matching row prints nothing at all.
2. **`why` and `hook` never run, block or change anything.** The matcher executes nothing;
   `throwline hook` always exits 0, so it cannot stop an agent.
3. **It never ships a row that was not replayed.** Every row's failing example must fail with its
   own text and select the row; its fixed example must exit 0 and draw no hint. CI checks this on
   macOS and Linux (see [Measured](#measured)).
4. **A hint is never more than one line.** It puts the remedy first and is at most 200 bytes.
5. **It never sends or stores anything.** No network, no telemetry, and `why` and `hook` write no
   files. Rows are compiled in; extra rows load only from folders named in `THROWLINE_ROWS`.
6. **It never depends on anything outside Go's standard library.**

Each promise is backed by a test or a CI check; [docs/how-it-works.md](docs/how-it-works.md) says
which.

## Add a row

A row is a few lines of plain text in `hints/<tool>.hints`, written from a real failing run:

1. Run the failing command and copy the error text from its output. Never type it from memory.
2. Write the row: the text, the cause, what to write instead, and a failing and a fixed script.
   [docs/rows.md](docs/rows.md) has the format.
3. `make lint`, then `bin/throwline replay --only YOUR-ID`, until it passes without weakening the
   fixed script.
4. `make gen` to refresh the pages, then `make check`.

[CONTRIBUTING.md](CONTRIBUTING.md) has the whole loop and what a reviewer looks for. The
[add-failure-hint-row](skills/add-failure-hint-row/SKILL.md) skill walks an agent through it.

## Documentation

- [docs/how-it-works.md](docs/how-it-works.md): matching, the commands and their exit statuses
- [docs/rows.md](docs/rows.md): the row format
- [docs/replay.md](docs/replay.md): how rows are proved, and the pin files
- [docs/agents.md](docs/agents.md): the hook for each agent
- [docs/releasing.md](docs/releasing.md): how a release is made

## Contributing

Contributions are welcome, from people and from people working with coding agents. Start with
[CONTRIBUTING.md](CONTRIBUTING.md); agents should also read [AGENTS.md](AGENTS.md). Please follow
the [code of conduct](CODE_OF_CONDUCT.md), and report security problems privately as
[SECURITY.md](SECURITY.md) describes. Changes are listed in [CHANGELOG.md](CHANGELOG.md).

## License

Apache-2.0. See [LICENSE](LICENSE).
