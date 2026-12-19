package hook

import "encoding/json"

func init() { Register(copilot{}) }

// copilot is the adapter for the GitHub Copilot CLI and the Copilot cloud agent. It answers the
// postToolUseFailure event for the bash tool.
//
// The payload carries toolName, toolArgs (the command is toolArgs.command) and error, a string; it
// has no exit status, and the event itself says the call failed. That event takes no matcher, so
// the adapter checks the tool name itself. The reply is {"additionalContext": HINT}.
// Source: docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference and
// docs.github.com/en/copilot/reference/hooks-configuration, read 2026-12-19.
//
// The docs do not say whether a bash command that exits non-zero fires postToolUseFailure, nor
// whether additionalContext is read when the hook exits 0. Both wait on a real install.
type copilot struct{}

func (copilot) Name() string { return "copilot" }

func (copilot) Reply(payload []byte, goos string) []byte {
	var p struct {
		Tool  string          `json:"toolName"`
		Args  json.RawMessage `json:"toolArgs"`
		Error *string         `json:"error"`
	}
	if !decode(payload, &p) || p.Tool != "bash" || p.Error == nil {
		return nil
	}
	command := copilotCommand(p.Args)
	if command == "" {
		return nil
	}
	h := hintFor(command, *p.Error, nil, goos)
	if h == "" {
		return nil
	}
	return jsonLine(struct {
		AdditionalContext string `json:"additionalContext"`
	}{h})
}

// copilotCommand returns toolArgs.command, or "". The docs name the field but not its encoding, so
// toolArgs may be an object or the same object encoded as a JSON string.
func copilotCommand(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		raw = json.RawMessage(s)
	}
	var a struct {
		Command string `json:"command"`
	}
	if json.Unmarshal(raw, &a) != nil {
		return ""
	}
	return a.Command
}

// copilotConfig is the hooks file for Copilot. examples/hooks/copilot/throwline.json holds the
// same text.
const copilotConfig = `{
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
`

func (copilot) Setup() string {
	return setupText(setupInfo{
		name:  "copilot",
		agent: "GitHub Copilot CLI and Copilot cloud agent",
		event: "postToolUseFailure, tool bash; the hint goes back as additionalContext",
		where: `Save this as .github/hooks/throwline.json in the repository (read by the Copilot CLI and
the cloud agent), or as ~/.copilot/hooks/throwline.json for every project with the CLI.`,
		config: copilotConfig,
		notes: `The cloud agent runs the hook only where the throwline program is installed in its
environment. Copilot's docs do not say whether a bash command that exits non-zero counts as a
failed tool call; if it does not, this hook never fires.`,
		payload: `{"toolName":"bash","toolArgs":{"command":"git status"},"error":"fatal: not a git repository (or any of the parent directories): .git"}`,
	})
}
