# throwline

**When your coding agent's command fails, throwline tells it what to type instead.** One short line, tested on the real tool, or nothing at all.

<p align="center"><a href="docs/film.mp4"><img src="docs/film.gif" alt="A robot in a boat runs sed -i on a Mac. The command fails and the robot falls overboard. throwline throws a life ring with one line, what to write and why, and the corrected command works. Then the flow: a command fails, the agent asks throwline, which checks 190 known failures and gives one line or stays silent." width="800"></a></p>

<p align="center"><sub>33 seconds, no sound. <a href="docs/film.mp4">Sharper video</a>. The commands and errors are real; the hint is shortened, and split in two to fit.</sub></p>

## Start

In your project folder, with Node.js installed:

```sh
npx skills add ravistakumar/throwline
```

Claude Code, Codex, Copilot, OpenCode and other agents that read Agent Skills can now look a
failed command up in throwline's table.

**Want the hint after every failure, without the agent asking?** Install the program (Go 1.25 or
later, macOS or Linux) and add its hook:

```sh
go install github.com/ravistakumar/throwline/cmd/throwline@latest
throwline setup claude
```

`setup` prints a few lines and the settings file they belong in. It changes nothing itself. Use
`codex`, `copilot`, `grok-build` or [another agent](docs/agents.md) in place of `claude`.
If the shell can't find `throwline` afterwards, add `$(go env GOPATH)/bin` to your `PATH`.

The hooks follow each agent's documentation but have not been tried in a real agent yet.

Plugins, single skills and other ways: [docs/install.md](docs/install.md).

## Try it by hand

With the program installed, ask git for the status of a folder that is not a repository, and pass
the error to throwline:

```console
$ (cd / && git status) 2>&1 | throwline why --cmd 'git status' --exit 128
hint: write: cd into the repository, or git -C DIR ARGS; git init only for a new project | cause: No .git was found here or in any parent folder. [throwline git-not-a-repo]
```

The line has three parts:

- **write**, what to type instead: `git -C DIR ARGS`. Words in capitals are yours to fill in.
- **cause**, why it failed: no `.git` was found here or in any parent folder.
- **the hint's name**: `git-not-a-repo`. `throwline show git-not-a-repo` prints the examples that prove it.

The hint is only advice. The error stays as the tool printed it, and the agent or you decide.

## How it works

```mermaid
flowchart TD
    A[A command fails] --> B[throwline compares it with<br/>190 known failures]
    B -->|a sure match| C[One line:<br/>what to write, and why]
    B -->|not sure| D[Silence]
    C --> E[The agent tries again]
```

Each known failure is a row in a plain text file, with a command that fails and a command that works.
The checks run both on the real tool every time. More in [how it works](docs/how-it-works.md).

It helps most when the error doesn't say what to type: Linux habits on a Mac (`sed -i`, `date -d`,
`xargs`), bash syntax in another shell, and puzzling errors from git, docker, curl, jq, node, python, go
and others. A failing test or a type error in your own code gets no hint.

<details>
<summary><b>All the tools it knows</b></summary>
<br>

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
[openssl](docs/hints/openssl.md) ·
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

The [index](docs/hints/README.md) counts the rows for each system, and [hints.json](docs/hints.json)
has them all for programs.

</details>

## Status

v0.1, not released yet. All 190 rows passed on a Mac. 83 of them are for macOS only; the other
107 passed on Linux too. The hooks were written from each
agent's documentation and **have not been run in a real agent yet**. Whether an agent
picks the skill up by itself has not been tested either. If you try it, please
[say how it went](https://github.com/ravistakumar/throwline/issues).
[What was measured](docs/measured.md).

## Using throwline from a coding agent

```sh
out=$(COMMAND 2>&1); rc=$?
printf '%s\n' "$out" | throwline why --cmd 'COMMAND' --exit "$rc"
```

- Exit status 0: one hint line was printed. 1: no row is sure, and nothing was printed. 2: the
  command line was wrong, and the reason is on stderr.
- Pass `--cmd` whenever you can, because many rows need it. Leave out `--exit` if you don't know it.
  With `--exit 0` there is never a hint.
- `throwline hook AGENT` reads that agent's hook payload on stdin and always exits 0.
- No usable hook? [docs/agents.md](docs/agents.md) has three lines for your project's `AGENTS.md`.

## What it never does

1. **It never guesses.** If the command worked, or no row is a sure match, it prints nothing.
2. **`why` and `hook` never run, block or change anything.** The matcher executes nothing;
   `throwline hook` always exits 0, so it cannot stop an agent.
3. **It never ships a row that was not replayed.** Every row's failing example must fail with its
   own text and select the row; its fixed example must exit 0 and draw no hint. CI checks this on
   macOS and Linux (see [Measured](docs/measured.md)).
4. **A hint is never more than one line.** It puts the remedy first and is at most 200 bytes.
5. **It never sends or stores anything.** No network, no telemetry, and `why` and `hook` write no
   files. Rows are compiled in; extra rows load only from folders named in `THROWLINE_ROWS`.
6. **It never depends on anything outside Go's standard library.**

Each promise is backed by a test or a CI check; [docs/how-it-works.md](docs/how-it-works.md) says
which.

## Add a hint

Did a command fail and throwline stay silent? A row is a few lines of plain text, written from a
real failing run. [CONTRIBUTING.md](CONTRIBUTING.md) has the steps, and the
[add-failure-hint-row](skills/add-failure-hint-row/SKILL.md) skill walks an agent through them.

## More

[Install](docs/install.md) · [Agents and hooks](docs/agents.md) · [How it works](docs/how-it-works.md) ·
[Row format](docs/rows.md) · [How rows are proved](docs/replay.md) · [Measured](docs/measured.md) ·
[Demo](examples/demo/README.md) · [Changes](CHANGELOG.md) · [Security](SECURITY.md) ·
[Code of conduct](CODE_OF_CONDUCT.md)

[![CI](https://github.com/ravistakumar/throwline/actions/workflows/ci.yml/badge.svg)](https://github.com/ravistakumar/throwline/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25%2B-00ADD8.svg)](go.mod)
![Dependencies: none](https://img.shields.io/badge/dependencies-none-brightgreen.svg)

Apache-2.0. See [LICENSE](LICENSE).
