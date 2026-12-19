package hook

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

func init() { Register(codex{}) }

// codex is the adapter for the OpenAI Codex CLI. Codex has no failure event: PostToolUse runs after
// every Bash command, also after one that exited 0. So the adapter gives a hint only when it finds
// an exit status in tool_response and that status is not 0. The reply carries the hint in
// hookSpecificOutput.additionalContext, which Codex adds as developer context.
// Source: learn.chatgpt.com/codex/hooks.md and the generated post-tool-use schemas in
// github.com/openai/codex, read 2026-12-19.
//
// The docs type tool_response as any JSON value and do not say where the exit status is. The
// forms codexResult reads are a guess until a real install shows the shape.
type codex struct{}

func (codex) Name() string { return "codex" }

func (codex) Reply(payload []byte, goos string) []byte {
	var p struct {
		Event string `json:"hook_event_name"`
		Tool  string `json:"tool_name"`
		Input struct {
			Command string `json:"command"`
		} `json:"tool_input"`
		Response json.RawMessage `json:"tool_response"`
	}
	if !decode(payload, &p) || p.Event != "PostToolUse" || p.Tool != "Bash" || p.Input.Command == "" {
		return nil
	}
	output, exit, ok := codexResult(p.Response)
	if !ok || exit == 0 {
		return nil
	}
	h := hintFor(p.Input.Command, output, &exit, goos)
	if h == "" {
		return nil
	}
	return contextReply("PostToolUse", h)
}

// codexResult finds the output and the exit status in a Bash tool_response. It reads:
//
//   - an object with "exit_code", or "metadata": {"exit_code"}, and the output in "output",
//     "aggregated_output", or "stdout" and "stderr"; the status may be 1, 1.0 or "1", and any
//     other value leaves it unknown (see exitStatus);
//   - the same object encoded as a JSON string;
//   - text whose header (the lines before a line "Output:", or else the first line) holds a line
//     "Exit code: N", "Exit code N" or "Process exited with code N"; the output is the text after
//     the "Output:" line, or after the first line.
//
// ok is false when none of these is found, or the status is unknown.
func codexResult(raw json.RawMessage) (output string, exit int, ok bool) {
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return codexObject(raw)
	}
	if t := strings.TrimSpace(text); strings.HasPrefix(t, "{") {
		return codexObject([]byte(t))
	}
	header, output, found := strings.Cut(text, "\nOutput:\n")
	if !found {
		header, output, _ = strings.Cut(text, "\n")
	}
	m := codexExitLine.FindStringSubmatch(header)
	if m == nil {
		return "", 0, false
	}
	exit, err := strconv.Atoi(m[1])
	if err != nil {
		return "", 0, false
	}
	return output, exit, true
}

var codexExitLine = regexp.MustCompile(`(?m)^(?:Exit code:? |Process exited with code )(-?[0-9]+)\r?$`)

func codexObject(raw []byte) (output string, exit int, ok bool) {
	var r struct {
		ExitCode exitStatus `json:"exit_code"`
		Metadata struct {
			ExitCode exitStatus `json:"exit_code"`
		} `json:"metadata"`
		Output     *string `json:"output"`
		Aggregated *string `json:"aggregated_output"`
		Stdout     string  `json:"stdout"`
		Stderr     string  `json:"stderr"`
	}
	if json.Unmarshal(raw, &r) != nil {
		return "", 0, false
	}
	code := r.ExitCode.status()
	if code == nil {
		code = r.Metadata.ExitCode.status()
	}
	if code == nil {
		return "", 0, false
	}
	switch {
	case r.Output != nil:
		output = *r.Output
	case r.Aggregated != nil:
		output = *r.Aggregated
	case r.Stdout != "" && r.Stderr != "":
		output = r.Stdout + "\n" + r.Stderr
	default:
		output = r.Stdout + r.Stderr
	}
	return output, *code, true
}

// codexConfig is the hooks file for Codex. examples/hooks/codex/hooks.json holds the same text.
const codexConfig = `{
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
`

func (codex) Setup() string {
	return setupText(setupInfo{
		name:  "codex",
		agent: "OpenAI Codex CLI",
		event: "PostToolUse, matcher Bash; the hint goes back as hookSpecificOutput.additionalContext",
		where: `Put this in ~/.codex/hooks.json (or $CODEX_HOME/hooks.json) for every project, or in
.codex/hooks.json in a trusted project. If the file already has a "hooks" object, add the
"PostToolUse" entry to it.`,
		config: codexConfig,
		notes: `Codex runs a new or changed hook only after you trust it: open /hooks in Codex and trust
this one. Codex calls the hook after every Bash command; throwline answers only when the tool
response shows an exit status other than 0. Where Codex keeps that status is not in its docs,
so this adapter reads the likely forms; if it never gives a hint, open an issue that shows the
shape of tool_response, with any private text taken out.`,
		payload: `{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"git status"},"tool_response":{"exit_code":128,"output":"fatal: not a git repository (or any of the parent directories): .git"}}`,
	})
}
