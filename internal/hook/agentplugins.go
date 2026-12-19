package hook

import "encoding/json"

func init() { Register(agentPlugins{}) }

// agentPlugins is the adapter for the portable Agent Plugins hooks (spec 1.1.0), which several
// agents read from a package's root hooks.json. It answers the PostToolUse event for the shell
// tool profile.
//
// PostToolUse runs after every completed call, failed or not. The shell profile's result is
// {"output": TEXT, "exit_code": N}, so the adapter gives a hint only when exit_code is known
// (1, 1.0 or "1"; see exitStatus) and is not 0. The reply is {"additional_context": HINT}; an empty stdout means no opinion.
// Source: agent-plugins.org/specification (spec 1.1.0), read 2026-12-19.
//
// The field that holds the command was not recorded when the spec was read. The adapter reads it
// from tool_profile.input or tool_profile.arguments, as an object with "command" or as a plain
// string. Without a command, the command is unknown, and rows that need one do not match.
type agentPlugins struct{}

func (agentPlugins) Name() string { return "agent-plugins" }

func (agentPlugins) Reply(payload []byte, goos string) []byte {
	var p struct {
		Profile struct {
			Name      string          `json:"name"`
			Input     json.RawMessage `json:"input"`
			Arguments json.RawMessage `json:"arguments"`
			Result    struct {
				Output   *string    `json:"output"`
				ExitCode exitStatus `json:"exit_code"`
			} `json:"result"`
		} `json:"tool_profile"`
	}
	if !decode(payload, &p) || p.Profile.Name != "shell" || p.Profile.Result.Output == nil {
		return nil
	}
	exit := p.Profile.Result.ExitCode.status()
	if exit == nil {
		return nil
	}
	command := profileCommand(p.Profile.Input)
	if command == "" {
		command = profileCommand(p.Profile.Arguments)
	}
	h := hintFor(command, *p.Profile.Result.Output, exit, goos)
	if h == "" {
		return nil
	}
	return snakeReply(h)
}

// profileCommand returns the command in raw, which may be {"command": "..."} or a string, or "".
func profileCommand(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var o struct {
		Command string `json:"command"`
	}
	if json.Unmarshal(raw, &o) == nil {
		return o.Command
	}
	return ""
}

// agentPluginsConfig is the portable hooks file. The repository's own hooks.json, at its root, and
// examples/hooks/agent-plugins/hooks.json hold the same text. The handler's command must be one
// executable, so it runs sh, which does nothing, quietly and with status 0, when throwline is not
// on PATH.
const agentPluginsConfig = `{
  "hooks": {
    "PostToolUse": [
      {
        "command": "sh",
        "args": ["-c", "command -v throwline >/dev/null 2>&1 || exit 0; exec throwline hook agent-plugins"]
      }
    ]
  }
}
`

func (agentPlugins) Setup() string {
	return setupText(setupInfo{
		name:  "agent-plugins",
		agent: "Agent Plugins, the portable package format (spec 1.1.0) read by several agents",
		event: "PostToolUse on the shell tool profile; the hint goes back as additional_context",
		where: `The throwline repository is itself an Agent Plugins package, with plugin.json and hooks.json
at its root; install it with your agent's plugin command. To add the hook to a package of your
own, save this as hooks.json at the package root, next to its plugin.json:`,
		config: agentPluginsConfig,
		notes: `A handler's command must be one program, so the hook runs sh. Which agents run portable
hooks today varies; check your agent's plugin docs.`,
		payload: `{"tool_profile":{"name":"shell","input":{"command":"git status"},"result":{"output":"fatal: not a git repository (or any of the parent directories): .git","exit_code":128}}}`,
	})
}
