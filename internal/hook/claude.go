package hook

import (
	"regexp"
	"strconv"
	"strings"
)

func init() { Register(claude{}) }

// claude is the adapter for Claude Code. It answers the PostToolUseFailure event for the Bash tool.
//
// Claude Code puts the exit status and the output in one "error" string: a first line
// "Exit code N", then stdout and stderr together. A failure without that line (Claude Code could
// not start the shell) and an interrupted call get no hint. The reply carries the hint in
// hookSpecificOutput.additionalContext, which Claude Code places next to the tool result.
// Source: code.claude.com/docs/en/hooks, read 2026-12-19.
type claude struct{}

func (claude) Name() string { return "claude" }

var claudeExitLine = regexp.MustCompile(`^Exit code (-?[0-9]+)$`)

func (claude) Reply(payload []byte, goos string) []byte {
	var p struct {
		Event string `json:"hook_event_name"`
		Tool  string `json:"tool_name"`
		Input struct {
			Command string `json:"command"`
		} `json:"tool_input"`
		Error     string `json:"error"`
		Interrupt bool   `json:"is_interrupt"`
	}
	if !decode(payload, &p) || p.Event != "PostToolUseFailure" || p.Tool != "Bash" || p.Input.Command == "" || p.Interrupt {
		return nil
	}
	first, output, _ := strings.Cut(p.Error, "\n")
	m := claudeExitLine.FindStringSubmatch(strings.TrimRight(first, " \r"))
	if m == nil {
		return nil
	}
	exit, err := strconv.Atoi(m[1])
	if err != nil {
		return nil
	}
	h := hintFor(p.Input.Command, output, &exit, goos)
	if h == "" {
		return nil
	}
	return contextReply("PostToolUseFailure", h)
}

// claudeConfig is the block for a Claude Code settings file. examples/hooks/claude/settings.json
// holds the same text; a test keeps them equal.
const claudeConfig = `{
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
`

func (claude) Setup() string {
	return setupText(setupInfo{
		name:  "claude",
		agent: "Claude Code",
		event: "PostToolUseFailure, matcher Bash; the hint goes back as hookSpecificOutput.additionalContext",
		where: `Put this in one settings file: .claude/settings.json in the project (shared),
.claude/settings.local.json (only you), or ~/.claude/settings.json (every project).
If the file already has a "hooks" object, add the "PostToolUseFailure" entry to it.`,
		config: claudeConfig,
		notes: `The throwline repository is also a Claude Code plugin that carries the same hook and does
nothing when throwline is not on PATH. Use the plugin or this block, not both, or the hint
shows twice.`,
		payload: `{"hook_event_name":"PostToolUseFailure","tool_name":"Bash","tool_input":{"command":"git status"},"error":"Exit code 128\nfatal: not a git repository (or any of the parent directories): .git"}`,
	})
}
