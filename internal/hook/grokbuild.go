package hook

func init() {
	Register(grokBuild{})
	Register(alias{grokBuild{}, "cursor"})
}

// grokBuild is the adapter for the Grok Build Agents Window, the agent that was Cursor; "cursor"
// is a second name for it. It answers the postToolUseFailure event for the Shell tool.
//
// The payload carries the command and an error_message (the command's stderr), but no exit status;
// the event itself says the command failed. Only failure_type "error" gets a hint: a timeout or a
// denied permission is not a command's own error. The reply is {"additional_context": HINT}.
// Source: docs.grok.com/build/agents-window/hooks and the Cursor forum thread on
// postToolUseFailure, read 2026-12-19.
type grokBuild struct{}

func (grokBuild) Name() string { return "grok-build" }

func (grokBuild) Reply(payload []byte, goos string) []byte {
	var p struct {
		Event string `json:"hook_event_name"`
		Tool  string `json:"tool_name"`
		Input struct {
			Command string `json:"command"`
		} `json:"tool_input"`
		Error       string `json:"error_message"`
		FailureType string `json:"failure_type"`
		Interrupt   bool   `json:"is_interrupt"`
	}
	if !decode(payload, &p) || p.Event != "postToolUseFailure" || p.Tool != "Shell" || p.Input.Command == "" ||
		p.FailureType != "error" || p.Interrupt {
		return nil
	}
	h := hintFor(p.Input.Command, p.Error, nil, goos)
	if h == "" {
		return nil
	}
	return snakeReply(h)
}

// grokBuildConfig is the hooks file for Grok Build. examples/hooks/grok-build/hooks.json holds the
// same text.
const grokBuildConfig = `{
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
`

func (grokBuild) Setup() string {
	return setupText(setupInfo{
		name:  "grok-build",
		agent: "Grok Build Agents Window (formerly Cursor; \"cursor\" is another name for this adapter)",
		event: "postToolUseFailure, matcher Shell; the hint goes back as additional_context",
		where: `Put this in .cursor/hooks.json in the project, or in ~/.cursor/hooks.json for every
project. If the file already has a "hooks" object, add the "postToolUseFailure" entry to it.`,
		config: grokBuildConfig,
		notes: `Grok Build also reads Claude Code settings files, but not their PostToolUseFailure hooks,
so this file is needed even where the Claude Code hook is set up. The Grok Build terminal UI
documents no way for a hook to add context, so it gets no hint from this hook. The check for the
program is shell syntax, and Grok Build's docs do not say whether the command runs through a
shell; if it does not, use "command": "throwline hook grok-build" instead.`,
		payload: `{"hook_event_name":"postToolUseFailure","tool_name":"Shell","tool_input":{"command":"git status"},"error_message":"fatal: not a git repository (or any of the parent directories): .git","failure_type":"error"}`,
	})
}
