# throwline and coding agents

An agent's hook runs `throwline hook NAME` after a shell command and sends the agent's own payload
on stdin. When a row fits the failure, throwline prints the reply that agent reads back into the
model's context, with one hint line in it. Otherwise it prints nothing. It always exits 0: a
payload it cannot read, an unknown tool, a missing field or an internal error gives no reply, so
the hook can never block or break the agent.

`throwline setup NAME` prints the configuration for one agent and the file it belongs in. It edits
nothing; you add it yourself. Each configuration is also kept as a ready file under
[examples/hooks/](../examples/hooks/).

| Agent | NAME | Event | Hint goes back in | Ready file |
| --- | --- | --- | --- | --- |
| Claude Code | `claude` | `PostToolUseFailure`, matcher `Bash` | `hookSpecificOutput.additionalContext` | [settings.json](../examples/hooks/claude/settings.json) |
| OpenAI Codex CLI | `codex` | `PostToolUse`, matcher `Bash` | `hookSpecificOutput.additionalContext` | [hooks.json](../examples/hooks/codex/hooks.json) |
| Grok Build Agents Window (formerly Cursor) | `grok-build`, also `cursor` | `postToolUseFailure`, matcher `Shell` | `additional_context` | [hooks.json](../examples/hooks/grok-build/hooks.json) |
| GitHub Copilot CLI and cloud agent | `copilot` | `postToolUseFailure` | `additionalContext` | [throwline.json](../examples/hooks/copilot/throwline.json) |
| Agent Plugins, the portable format | `agent-plugins` | `PostToolUse` | `additional_context` | [hooks.json](../examples/hooks/agent-plugins/hooks.json) |
| Any other program | `plain` | after a failed command | the hint line as text | none needed |

Every adapter was written from the vendor's documentation, read on 2026-12-19, and tested against
payloads built from that documentation. None has been run on a real install of its agent yet.

All hooks need the `throwline` program on the PATH the agent starts with. `go install` puts it in
`$(go env GOPATH)/bin` unless `GOBIN` is set; an agent started from a desktop app may not have
that folder on its PATH. Every configuration below checks for the program first
(`command -v throwline >/dev/null 2>&1 || exit 0`): without it, the hook does nothing, quietly
and with status 0. So a settings file shared by a team does not break for someone who has not
installed throwline.

## How to check a hook

1. Run `throwline setup NAME`. Near the end it prints a line that starts with `printf`: a sample
   payload for a failed `git status`, piped to `throwline hook NAME`. Run that line. It should
   print one line of JSON with the hint in it. For `claude`, run on 2026-12-19:

   ```
   {"hookSpecificOutput":{"hookEventName":"PostToolUseFailure","additionalContext":"hint: write: cd into the repository, or git -C DIR ARGS; git init only for a new project | cause: No .git was found here or in any parent folder. [throwline git-not-a-repo]"}}
   ```

2. Add the configuration, start a new session, and ask the agent to run `git status` in a folder
   that is not a git repository. The hint should appear next to the error, as context the agent
   reads. On macOS, `sed -i 's/a/b/' FILE` on any file is a second test.
3. If nothing appears: check that `throwline` is on the agent's PATH, that the agent loaded the hook
   (some agents ask you to trust a new hook first), and that the agent sent the event this adapter
   reads.

## Claude Code (`claude`)

**Event.** `PostToolUseFailure` with matcher `Bash`. Claude Code runs it when a tool call fails, and
a Bash command that exits non-zero is such a failure. The payload's `error` field holds a first
line `Exit code N`, then stdout and stderr together. throwline reads the command from
`tool_input.command`. An interrupted call (`is_interrupt`) and a failure with no `Exit code` line
(Claude Code could not start the shell) get no hint. The reply is
`{"hookSpecificOutput":{"hookEventName":"PostToolUseFailure","additionalContext":"HINT"}}`, which
Claude Code places next to the tool result.

**Config.** Either install the plugin or add the block, not both, or the hint shows twice.

- Plugin: this repository is a Claude Code plugin. [.claude-plugin/plugin.json](../.claude-plugin/plugin.json)
  is the manifest, [.claude-plugin/marketplace.json](../.claude-plugin/marketplace.json) lists it,
  and [hooks/hooks.json](../hooks/hooks.json) holds the hook. The plugin also carries the skills.
  The install lines are in the [README](../README.md#agent-plugins).
- Settings: add this to `.claude/settings.json` (the project, shared), `.claude/settings.local.json`
  (only you) or `~/.claude/settings.json` (every project). If the file already has a `hooks`
  object, add the `PostToolUseFailure` entry to it.

```json
{
  "hooks": {
    "PostToolUseFailure": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "command -v throwline >/dev/null 2>&1 || exit 0; exec throwline hook claude",
            "timeout": 10
          }
        ]
      }
    ]
  }
}
```

**Check.** `throwline setup claude`, then the steps above.

**Status:** written from the vendor's documentation, read 2026-12-19; not yet run on a real install.

## OpenAI Codex CLI (`codex`)

**Event.** `PostToolUse` with matcher `Bash`. Codex has no failure event: this one runs after every
Bash command, including one that exited 0. throwline gives a hint only when it finds an exit status
other than 0 in `tool_response`, and prints nothing when the status is 0 or cannot be found. Codex's
docs type `tool_response` as any JSON value and do not say where the status is, so the adapter
reads the likely forms:

- an object with `exit_code`, or `metadata.exit_code`, and the output in `output`,
  `aggregated_output`, or `stdout` and `stderr`;
- the same object encoded as a JSON string;
- text whose header has a line `Exit code: N`, `Exit code N` or `Process exited with code N`.

If a real install sends another shape, the adapter stays silent; please open an issue showing the
shape, with any private text taken out. The reply is
`{"hookSpecificOutput":{"hookEventName":"PostToolUse","additionalContext":"HINT"}}`, which Codex adds
as developer context.

**Config.** Save this as `~/.codex/hooks.json` (or `$CODEX_HOME/hooks.json`) for every project, or as
`.codex/hooks.json` in a trusted project. Codex runs a new or changed hook only after you trust it:
open `/hooks` in Codex and trust this one.

```json
{
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "command -v throwline >/dev/null 2>&1 || exit 0; exec throwline hook codex",
            "timeout": 10
          }
        ]
      }
    ]
  }
}
```

Codex also reads the Agent Plugins `plugin.json` at this repository's root. Whether it then runs
the portable `hooks.json` has not been checked, so use the file above.

There is no Codex marketplace file yet. Set the hook up with `throwline setup codex`.

**Check.** `throwline setup codex`, then the steps above.

**Status:** written from the vendor's documentation, read 2026-12-19; not yet run on a real install.

## Grok Build Agents Window, formerly Cursor (`grok-build`, also `cursor`)

**Event.** `postToolUseFailure` with matcher `Shell`. A forum test on 2026 versions found that a
Shell command that exits non-zero fires it; the docs themselves do not state the mapping. The payload
has the command in `tool_input.command` and the command's stderr in `error_message`, and no exit
status. Only `failure_type` `"error"` gets a hint; a timeout or a denied permission does not. The
reply is `{"additional_context":"HINT"}`.

**Config.** Add this to `.cursor/hooks.json` in the project, or to `~/.cursor/hooks.json` for every
project. If the file already has a `hooks` object, add the `postToolUseFailure` entry to it.

```json
{
  "version": 1,
  "hooks": {
    "postToolUseFailure": [
      {
        "command": "command -v throwline >/dev/null 2>&1 || exit 0; exec throwline hook grok-build",
        "matcher": "Shell",
        "timeout": 10
      }
    ]
  }
}
```

Grok Build also loads hooks from Claude Code settings files, but its map of Claude events leaves out
`PostToolUseFailure`, so the Claude Code hook does not run there and this file is needed. The Grok
Build terminal UI documents no way for a hook to add context, so it gets no hint.

The check for the program is shell syntax. Grok Build's docs show a script path as the command
and do not say whether the command runs through a shell. If a real install shows that it does
not, use `"command": "throwline hook grok-build"` instead, which needs the program on PATH.

**Check.** `throwline setup grok-build`, then the steps above.

**Status:** written from the vendor's documentation, read 2026-12-19; not yet run on a real install.

## GitHub Copilot CLI and Copilot cloud agent (`copilot`)

**Event.** `postToolUseFailure`. That event takes no matcher, so throwline checks that `toolName` is
`bash` itself. The payload has the command in `toolArgs.command` (as an object or a JSON string;
the adapter reads both) and the failure text in `error`, and no exit status. The reply is
`{"additionalContext":"HINT"}` with exit status 0.

Two things the docs leave open, and that only a real install can settle: whether a bash command
that exits non-zero fires `postToolUseFailure` at all, and whether `additionalContext` is read when
the hook exits 0 (the docs also describe exit status 2 with stdout, which throwline never uses,
because a hook of ours always exits 0).

**Config.** Save this as `.github/hooks/throwline.json` in the repository, which both the CLI and the
cloud agent read, or as `~/.copilot/hooks/throwline.json` for every project with the CLI.

```json
{
  "version": 1,
  "hooks": {
    "postToolUseFailure": [
      {
        "type": "command",
        "bash": "command -v throwline >/dev/null 2>&1 || exit 0; exec throwline hook copilot",
        "timeoutSec": 10
      }
    ]
  }
}
```

The cloud agent reads only `.github/hooks/*.json` and only the `bash` field, and it runs the hook
only where `throwline` is installed in its environment. Copilot reads this repository's root
`plugin.json` as an Agent Plugins package; Copilot's own hooks for that format live in a file this
repository does not have, so use the file above.

**Check.** `throwline setup copilot`, then the steps above.

**Status:** written from the vendor's documentation, read 2026-12-19; not yet run on a real install.

## Agent Plugins, the portable format (`agent-plugins`)

**Event.** `PostToolUse` (spec 1.1.0). It has no matcher and runs after every completed call, failed
or not. throwline answers only for the `shell` tool profile, whose result is
`{"output": TEXT, "exit_code": N}`, and only when `exit_code` is there and not 0. The reply is
`{"additional_context":"HINT"}`; empty stdout means no opinion. Where the payload keeps the command
was not recorded when the spec was read: the adapter looks in `tool_profile.input` and
`tool_profile.arguments`. Without a command, rows that need one do not match.

**Config.** This repository is an Agent Plugins package: [plugin.json](../plugin.json) and
[hooks.json](../hooks.json) at its root. A handler's `command` must be a single program, and the
spec does not expand variables in it, so the hook runs `sh`, which does nothing, quietly and with
status 0, when `throwline` is not on PATH:

```json
{
  "hooks": {
    "PostToolUse": [
      {
        "command": "sh",
        "args": ["-c", "command -v throwline >/dev/null 2>&1 || exit 0; exec throwline hook agent-plugins"]
      }
    ]
  }
}
```

The Antigravity app (2.39.0 and later) documents portable hooks for this
spec. Codex, the Copilot CLI and Grok Build accept Agent Plugins packages; whether they run the
portable hooks has not been checked.

**Check.** `throwline setup agent-plugins`, then the steps above.

**Status:** written from the vendor's documentation, read 2026-12-19; not yet run on a real install.

## Any other program (`plain`)

A program that can run a command after a shell command fails can send
`{"command": "...", "output": "...", "exit": 1}` to `throwline hook plain`, which prints the hint
line or nothing. `throwline setup plain` shows the form, and how to call `throwline why` by hand.

## Agents with no hook throwline can use

- Aider: no hook.
- Goose: `PostToolUseFailure` fires, but no documented way to put text into the model's context.
- Grok Build terminal UI: hooks run, but no documented field lets one add context.
- Claude Duet, Grok Bot and OpenAI dots: no hook; they hand coding to Claude Code, Grok Build and
  Codex, which are covered above.
- These have hooks or plugins that could carry a hint, but throwline has no adapter for them in
  v0.1: Devin (formerly Windsurf), Gemini CLI (replaced by Antigravity CLI), Muse Code, OpenCode,
  Kilo Code, Pi, Amp, Cline, Hermes Agent and OpenClaw. Antigravity's own hooks can only replace a
  tool's result, so it has no adapter either; its app may run the Agent Plugins package above.

They get two things instead. The skill
[fix-failed-shell-commands](../skills/fix-failed-shell-commands/SKILL.md) tells the agent to pass a
failed command's output to `throwline why`, or, without the program, to look the error up in a
table that ships with the skill. It needs no binary, and
`npx skills add ravistakumar/throwline --skill fix-failed-shell-commands` adds it; the README's
[skills install](../README.md#the-skills-only) lists the other ways and the folder each agent
reads. And these three lines in a project's `AGENTS.md` do the same in short:

```markdown
## When a shell command fails
Before you retry, pipe its error text to `throwline why --cmd 'THE COMMAND' --exit STATUS` (skip this if throwline is not installed).
A printed `hint: write: ... | cause: ...` line says what to write instead and why; no output means no known fix, so go on as usual.
```
