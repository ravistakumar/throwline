# Install

Every way to install throwline: the skills alone, the program, the agent plugins and the hook. The
short version is in the [README](../README.md#start).

## The skills only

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

Any other agent that reads `SKILL.md` folders takes the folders under [skills/](../skills/) as they
are.

## The program

throwline runs on macOS and Linux. It needs Go 1.25 or later to build.

```sh
go install github.com/ravistakumar/throwline/cmd/throwline@latest
throwline version
```

Before the first release it prints a pseudo-version such as `throwline v0.0.0-<date>-<commit>`.
If the shell can't find `throwline` afterwards, add `$(go env GOPATH)/bin` to your `PATH`.
From a clone, `make build` writes `bin/throwline`. Release archives with `SHA256SUMS` will come
with the first release ([docs/releasing.md](releasing.md)); the macOS binaries in them are
not signed.

## Agent plugins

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

## The hook

`throwline setup AGENT` prints the hook configuration for that agent and the file it belongs in.
It edits nothing; you add it yourself. The agents are `claude`, `codex`, `grok-build` (also
accepted as `cursor`), `copilot`, `agent-plugins` and `plain` (any program that can send a small
JSON object).
[docs/agents.md](agents.md) has one section per agent: the event, the configuration and how to
check it. Every adapter was written from the vendor's documentation, read on 2026-12-19, and none
has been run on a real install of that agent yet.

## What each skill does

| Skill | Used when | Started by | Needs |
| --- | --- | --- | --- |
| [fix-failed-shell-commands](../skills/fix-failed-shell-commands/SKILL.md) | a shell command just failed and the error does not say what to type | the agent | nothing; with the program on PATH, the match is exact |
| [set-up-failure-hint-hook](../skills/set-up-failure-hint-hook/SKILL.md) | you want a hint after every failed command in your agent | you, by asking | the program, which it installs with Go 1.25 or later |
| [add-failure-hint-row](../skills/add-failure-hint-row/SKILL.md) | a failure has no hint yet, or a hint was wrong | you or the agent | a clone of this repository and Go 1.25 or later |

Each skill is a folder under [skills/](../skills/) with a `SKILL.md` in the open Agent Skills format.
The first one also carries a table of every row for macOS and for Linux, made from the rows. When
`throwline` is not on PATH, it looks the error up there and runs no `throwline` command; the
program also checks each row's command pattern, which by hand is up to the agent. No skill saves
a settings file, changes a shell profile or installs Go without the user's yes. Whether an agent
picks a skill on its own depends on the agent; the skills' trigger tests have not been run yet.
