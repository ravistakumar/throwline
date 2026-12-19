---
name: set-up-failure-hint-hook
description: Installs the throwline program and adds its failure hook to the coding agent in use - Claude Code, Codex, Grok Build, Copilot CLI or an Agent Plugins client - so that every failed shell command gets one tested hint beside its error. It prints the exact change with throwline setup, shows it to the user, and saves no settings file until the user says yes. Use when the user asks to install, set up or configure throwline, to add a failure-hint hook, or says the agent keeps retrying the same failing command. Skip it when hint lines already follow failed commands, and when one hint is needed now (use fix-failed-shell-commands).
license: Apache-2.0
compatibility: Needs the throwline program, built with Go 1.25 or later (the skill installs it after a check), and write access to the agent's settings file after the user agrees. macOS and Linux. The hook itself runs offline and always exits 0.
metadata:
  project: throwline
  version: "0.1.0"
---

# Set up the failure hint hook

The hook runs `throwline hook NAME` after a shell command fails and puts the hint into the
agent's context, so the agent sees the fix without asking for it. Setting it up changes a settings
file that every later session reads, so the user sees the change and says yes before anything is
saved. Paths such as `examples/` and `docs/` are in the throwline repository,
https://github.com/ravistakumar/throwline; `throwline setup` prints all you need from them.

The hook needs the throwline program: this skill cannot work without it. Until the first release,
the program is built with Go, so step 2 needs Go 1.25 or later. Without the program, the
`fix-failed-shell-commands` skill still gives hints from its tables.

1. Check what is there. `command -v throwline` prints a path when the program is installed, and
   `throwline version` prints its version. If failed commands already show a line that starts
   with `hint:`, the hook works: stop here.
2. Install the program when `command -v throwline` printed nothing. First check for Go:
   `command -v go` prints a path when it is installed, and `go version` must say 1.25 or later.
   When `command -v go` prints nothing, stop here and run no `go` command; when the version is
   older, stop too. Tell the user that the hook needs the throwline program, that it builds with
   Go 1.25 or later, and that the `fix-failed-shell-commands` skill works without it. Install or
   update Go only after their yes. With Go:

   ```sh
   go install github.com/ravistakumar/throwline/cmd/throwline@latest
   ```

   It fetches the code from GitHub. In a clone of the repository, `go install ./cmd/throwline`
   installs the code at hand instead. Both put the program in `$(go env GOPATH)/bin`, or in `$GOBIN` when that is set. If
   `command -v throwline` still prints nothing, that folder is not on PATH: tell the user, and
   change a shell profile only after their yes.
3. Find the name of the agent you run in, in "Which agent" below.
4. Print the change: `throwline setup NAME`. It names the files the block can go in, prints the
   block and a check by hand, and ends with `Nothing was edited.` It changes nothing.
5. When it names more than one file, ask the user which one. A project file is shared with
   everyone who clones the project, and each of them then needs the program too; a file in the
   home folder applies to every project of this user.
6. Make the change on a copy, never on the file itself: `cp FILE "$TMPDIR/settings.new"`, then
   add the printed entry to the copy, keeping every key and hook already there. When FILE does not
   exist yet, the copy is the printed block alone. Then check the copy and show it:

   ```sh
   jq empty "$TMPDIR/settings.new"; echo "exit $?"
   diff -u FILE "$TMPDIR/settings.new"
   ```

   `jq empty` exits 0 when the copy is valid JSON; where jq is missing,
   `python3 -m json.tool "$TMPDIR/settings.new"` checks the same. Show the user the file's path
   and the diff, or the whole copy when FILE is new.
7. Wait for a clear yes, then save: `cp "$TMPDIR/settings.new" FILE`. Without a yes, save nothing,
   since the hook would run in every session that reads the file. If you may not write that file,
   give the user the diff and the `cp` command, and let them run it.
8. Do the extra step the printed text names, if there is one. Codex, for one, runs a new hook only
   after the user trusts it in `/hooks`.
9. Check it. Run the check by hand that the printed text gives: it prints one line of JSON with
   `hint: write:` in it. Then, in a new session, run the failing command the printed text names
   and look for a line that starts with `hint:` beside the error. When you cannot start a session
   yourself, ask the user to.

Done when the check by hand exits 0 and prints `hint: write:`, and the failing command shows a
`hint:` line beside its error in a new session. If that last check is the user's to make, say so
in your report rather than calling the hook tested.

## Which agent

| You run in | NAME for `throwline setup` | The hook it adds |
| --- | --- | --- |
| Claude Code | `claude` | `PostToolUseFailure`, matcher `Bash` |
| OpenAI Codex CLI | `codex` | `PostToolUse`, matcher `Bash`; trusted in `/hooks` |
| Grok Build Agents Window, formerly Cursor | `grok-build` (or `cursor`) | `postToolUseFailure`, matcher `Shell` |
| GitHub Copilot CLI, or its cloud agent | `copilot` | `postToolUseFailure` |
| An agent that reads Agent Plugins packages | `agent-plugins` | `PostToolUse` on the shell tool |
| Your own script, wrapper or CI step | `plain` | none; your script sends JSON to `throwline hook plain` |

`throwline setup` with no name lists the names it knows. Every adapter except `plain` is written
from its vendor's documentation and has not yet been run on a real install; the printed text says
so in its `Status:` line. Treat a missing hint in that agent as something to report, not as proof
that no row exists.

An agent with no usable hook gets the same hints in two other ways: the `fix-failed-shell-commands`
skill, which asks `throwline why` or reads the table, and a short note in the project's
`AGENTS.md`. `docs/agents.md` lists those agents and gives the note.

## What the printed text looks like

From `throwline setup claude`, run in this repository (the middle part):

```text
Put this in one settings file: .claude/settings.json in the project (shared),
.claude/settings.local.json (only you), or ~/.claude/settings.json (every project).
If the file already has a "hooks" object, add the "PostToolUseFailure" entry to it.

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

The command checks for throwline first: without it on PATH, the hook does nothing,
quietly and with status 0.
```

Copy the command as printed. Its first part keeps a shared settings file quiet for everyone who
does not have the program. Its check by hand printed this, exit 0:

```text
{"hookSpecificOutput":{"hookEventName":"PostToolUseFailure","additionalContext":"hint: write: cd into the repository, or git -C DIR ARGS; git init only for a new project | cause: No .git was found here or in any parent folder. [throwline git-not-a-repo]"}}
```

And step 6, on a project file that held only a permission rule, with the copy kept beside it as
`settings.new`, showed this diff:

```text
--- .claude/settings.json	2026-12-19 05:11:36
+++ settings.new	2026-12-19 05:11:36
@@ -1,5 +1,19 @@
 {
   "permissions": {
     "allow": ["Bash(make check)"]
+  },
+  "hooks": {
+    "PostToolUseFailure": [
+      {
+        "matcher": "Bash",
+        "hooks": [
+          {
+            "type": "command",
+            "command": "command -v throwline >/dev/null 2>&1 || exit 0; exec throwline hook claude",
+            "timeout": 10
+          }
+        ]
+      }
+    ]
   }
 }
```

## Plugin or settings block

The repository is also a Claude Code plugin and an Agent Plugins package; their hooks
(`hooks/hooks.json` and `hooks.json`) do the same and stay silent when throwline is not on PATH.
Use the plugin or the settings block, not both, or the hint shows twice. Before adding a block,
search the files `throwline setup` named for one that is there already:

```sh
grep -s -l 'throwline hook' ~/.claude/settings.json .claude/settings.json .claude/settings.local.json
```

It prints the name of each file that has the hook already; no output means none has it. Go by the
output, not the exit status, since `-s` hides the messages for missing files but grep still exits
2 for them.

## When no hint appears

- The check by hand prints nothing: run `throwline version`. When that works, give the check
  exactly as printed, since the adapter answers only to its own agent's JSON.
- The check works but the agent shows nothing:
  - The session started before the change. Start a new one.
  - The agent may run hooks with a shorter PATH than your shell, as apps started from a desktop
    often do. The check at the start of the command then finds no program and ends the hook
    quietly. In a settings file that is yours alone, make the whole command the full path that
    `command -v throwline` prints, followed by `hook NAME`. Not in a shared file: that path holds
    only on this machine.
  - The command did not fail, or no row knows its error. Use the failing command the printed text
    names, which has a row.
  - Codex runs only hooks the user has trusted in `/hooks`. Copilot's docs do not say whether a
    command that exits non-zero counts as a failed tool call.
- Still nothing: tell the user which agent and version, and what the check by hand printed, so the
  adapter can be fixed.

## Undo

Remove the entry you added, which the diff from step 6 shows; nothing else was changed. To remove
the program too, delete the file that `command -v throwline` prints.

## What to copy

| For | Copy |
| --- | --- |
| A ready settings block per agent | `examples/hooks/claude/settings.json`, `examples/hooks/codex/hooks.json`, `examples/hooks/grok-build/hooks.json`, `examples/hooks/copilot/throwline.json`, `examples/hooks/agent-plugins/hooks.json` |
| The plugin's own hooks | `hooks/hooks.json` (Claude Code), `hooks.json` (Agent Plugins) |
| Each agent's event, settings file, check and status | `docs/agents.md` |
| Hints by hand, without a hook | the `fix-failed-shell-commands` skill |
