package hook

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The fixtures below follow the payloads in each agent's documentation, read 2026-12-19; each
// names its source. Their command and output are a real failure on macOS, sed -i 's/a/b/' f.txt,
// with the output copied from a run, line break and all. Every adapter is checked for: a failing
// sed command gives the hint; status 0, a tool that is not the shell, truncated JSON and a missing
// field give nothing; a huge output still gives the hint.

const (
	sedCommand = `sed -i 's/a/b/' f.txt`
	sedOutput  = "sed: 1: \"f.txt\n\": invalid command code f\n"
	sedHint    = "hint: write: sed -i '' 's/a/b/' FILE | cause: BSD sed (macOS) reads the argument after -i as the backup suffix. [throwline control-sed-inplace-suffix]"
	catOutput  = "cat: missing.txt: No such file or directory\n"
	catHint    = "hint: write: create FILE first, then cat FILE | cause: The file does not exist yet. [throwline control-cat-missing]"
)

// huge is more than 5 MiB of output with the sed error at its very end.
var huge = strings.Repeat(strings.Repeat("x", 79)+"\n", 70000) + sedOutput

// q returns s as a JSON string.
func q(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func truncated(payload string) string { return payload[:len(payload)/2] }

// oddExits are exit values in the forms exitStatus accepts (1.0, "1") or leaves unknown (null, "x").
var oddExits = []string{"1.0", `"1"`, "null", `"x"`}

// strayExits is for adapters whose payload has no exit field: a stray "exit_code" key of each odd
// form must neither break the payload nor be read, so the reply stays want.
func strayExits(payload, want string) []adapterCase {
	var cases []adapterCase
	for _, v := range oddExits {
		cases = append(cases, adapterCase{"stray exit_code " + v, strings.Replace(payload, "{", `{"exit_code": `+v+`, `, 1), want})
	}
	return cases
}

type adapterCase struct{ name, payload, want string }

// checkAdapter runs each case through Run under the adapter's name, as "throwline hook NAME" does,
// on macOS, and compares the reply byte for byte.
func checkAdapter(t *testing.T, adapter string, cases []adapterCase) {
	t.Helper()
	useControlRows(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, errOut := runOn("darwin", adapter, c.payload)
			if got != c.want {
				t.Errorf("reply %q\nwant  %q", got, c.want)
			}
			if errOut != "" {
				t.Errorf("stderr %q, want nothing", errOut)
			}
			if got != "" && (!json.Valid([]byte(got)) || strings.Count(got, "\n") != 1 || !strings.HasSuffix(got, "}\n")) {
				t.Errorf("reply %q is not one line of JSON", got)
			}
		})
	}
}

func contextWant(event, hint string) string {
	return `{"hookSpecificOutput":{"hookEventName":"` + event + `","additionalContext":` + q(hint) + "}}\n"
}

func snakeWant(hint string) string { return `{"additional_context":` + q(hint) + "}\n" }

func TestReplyShapes(t *testing.T) {
	// Written out once by hand, so that a change in key names or order cannot hide in a helper.
	want := `{"hookSpecificOutput":{"hookEventName":"PostToolUseFailure","additionalContext":"hint: write: sed -i '' 's/a/b/' FILE | cause: BSD sed (macOS) reads the argument after -i as the backup suffix. [throwline control-sed-inplace-suffix]"}}` + "\n"
	if got := string(contextReply("PostToolUseFailure", sedHint)); got != want || got != contextWant("PostToolUseFailure", sedHint) {
		t.Errorf("contextReply = %q", got)
	}
	if got := string(snakeReply("a")); got != `{"additional_context":"a"}`+"\n" {
		t.Errorf("snakeReply = %q", got)
	}
	if got := string(jsonLine(map[string]string{"k": "cmd 2>&1 <in >out"})); got != `{"k":"cmd 2>&1 <in >out"}`+"\n" {
		t.Errorf("jsonLine escaped shell characters: %q", got)
	}
}

// claudePayload follows the PostToolUseFailure input example in the Claude Code hooks reference
// (code.claude.com/docs/en/hooks), plus the common fields the same page lists.
func claudePayload(command, errorText string) string {
	return `{
  "session_id": "abc123",
  "transcript_path": "/home/dev/.claude/projects/demo/abc123.jsonl",
  "cwd": "/home/dev/demo",
  "permission_mode": "default",
  "hook_event_name": "PostToolUseFailure",
  "tool_name": "Bash",
  "tool_input": { "command": ` + q(command) + `, "description": "Replace a with b" },
  "tool_use_id": "toolu_01ABC123",
  "error": ` + q(errorText) + `,
  "is_interrupt": false,
  "duration_ms": 4187
}`
}

func TestClaude(t *testing.T) {
	failed := claudePayload(sedCommand, "Exit code 1\n"+sedOutput)
	want := contextWant("PostToolUseFailure", sedHint)
	checkAdapter(t, "claude", append([]adapterCase{
		{"failing sed", failed, want},
		{"huge output", claudePayload(sedCommand, "Exit code 1\n"+huge), want},
		{"status 0", claudePayload(sedCommand, "Exit code 0\n"+sedOutput), ""},
		// Same page: a Read call that failed; the tool is not Bash.
		{"not the shell", `{"hook_event_name":"PostToolUseFailure","tool_name":"Read","tool_input":{"file_path":"f.txt"},"error":` + q("Exit code 1\n"+sedOutput) + `}`, ""},
		{"truncated JSON", truncated(failed), ""},
		{"missing error", `{"hook_event_name":"PostToolUseFailure","tool_name":"Bash","tool_input":{"command":` + q(sedCommand) + `}}`, ""},
		{"missing tool_input", `{"hook_event_name":"PostToolUseFailure","tool_name":"Bash","error":` + q("Exit code 1\n"+sedOutput) + `}`, ""},
		{"missing event", strings.Replace(failed, `"hook_event_name": "PostToolUseFailure",`, "", 1), ""},
		{"another event", strings.Replace(failed, `"PostToolUseFailure"`, `"PostToolUse"`, 1), ""},
		// Same page: "a bare failure message with no exit-code line" when the shell could not start.
		{"no exit code line", claudePayload(sedCommand, sedOutput), ""},
		{"interrupted", strings.Replace(failed, `"is_interrupt": false`, `"is_interrupt": true`, 1), ""},
		{"command of the wrong type", strings.Replace(failed, q(sedCommand), "7", 1), ""},
		{"exit code line with a CR", claudePayload(sedCommand, "Exit code 1\r\n"+sedOutput), want},
		{"empty", "", ""},
	}, strayExits(failed, want)...))
}

// codexPayload follows the PostToolUse input fields in the Codex hooks docs
// (learn.chatgpt.com/codex/hooks.md) and the required fields of the generated input schema
// (github.com/openai/codex, codex-rs/hooks/schema/generated/post-tool-use.command.input.schema.json).
// The docs type tool_response as any JSON value, so response is one of the forms the adapter reads.
func codexPayload(tool, command, response string) string {
	return `{
  "session_id": "0199a7c2-demo",
  "transcript_path": "/home/dev/.codex/sessions/demo.jsonl",
  "cwd": "/home/dev/demo",
  "hook_event_name": "PostToolUse",
  "model": "demo-model",
  "permission_mode": "default",
  "turn_id": "turn-1",
  "tool_name": ` + q(tool) + `,
  "tool_use_id": "call_demo",
  "tool_input": { "command": ` + q(command) + ` },
  "tool_response": ` + response + `
}`
}

func TestCodex(t *testing.T) {
	object := `{"exit_code": 1, "output": ` + q(sedOutput) + `}`
	failed := codexPayload("Bash", sedCommand, object)
	want := contextWant("PostToolUse", sedHint)
	checkAdapter(t, "codex", []adapterCase{
		{"failing sed, object", failed, want},
		{"failing sed, metadata", codexPayload("Bash", sedCommand, `{"output": `+q(sedOutput)+`, "metadata": {"exit_code": 1, "duration_seconds": 0.1}}`), want},
		{"failing sed, stdout and stderr", codexPayload("Bash", sedCommand, `{"exit_code": 1, "stdout": "", "stderr": `+q(sedOutput)+`, "aggregated_output": null}`), want},
		{"failing sed, object in a string", codexPayload("Bash", sedCommand, q(object)), want},
		{"failing sed, text", codexPayload("Bash", sedCommand, q("Exit code: 1\nWall time: 0.1 seconds\nOutput:\n"+sedOutput)), want},
		{"failing sed, text with the status later", codexPayload("Bash", sedCommand, q("Wall time: 0.1 seconds\nProcess exited with code 1\nOutput:\n"+sedOutput)), want},
		{"failing sed, text without an Output line", codexPayload("Bash", sedCommand, q("Exit code 1\n"+sedOutput)), want},
		{"huge output", codexPayload("Bash", sedCommand, `{"exit_code": 1, "output": `+q(huge)+`}`), want},
		{"status 0", codexPayload("Bash", sedCommand, `{"exit_code": 0, "output": `+q(sedOutput)+`}`), ""},
		{"status 0, text", codexPayload("Bash", sedCommand, q("Exit code: 0\nWall time: 0.1 seconds\nOutput:\n"+sedOutput)), ""},
		{"no status, text", codexPayload("Bash", sedCommand, q(sedOutput)), ""},
		{"no status, object", codexPayload("Bash", sedCommand, `{"output": `+q(sedOutput)+`}`), ""},
		{"status only inside the output", codexPayload("Bash", sedCommand, q("Wall time: 0.1 seconds\nOutput:\nExit code: 1\n"+sedOutput)), ""},
		{"status 1.0", codexPayload("Bash", sedCommand, `{"exit_code": 1.0, "output": `+q(sedOutput)+`}`), want},
		{`status "1"`, codexPayload("Bash", sedCommand, `{"exit_code": "1", "output": `+q(sedOutput)+`}`), want},
		{"status null", codexPayload("Bash", sedCommand, `{"exit_code": null, "output": `+q(sedOutput)+`}`), ""},
		{`status "x"`, codexPayload("Bash", sedCommand, `{"exit_code": "x", "output": `+q(sedOutput)+`}`), ""},
		{"status 0.0", codexPayload("Bash", sedCommand, `{"exit_code": 0.0, "output": `+q(sedOutput)+`}`), ""},
		{`status null, metadata "1"`, codexPayload("Bash", sedCommand, `{"exit_code": null, "metadata": {"exit_code": "1"}, "output": `+q(sedOutput)+`}`), want},
		// Same docs: apply_patch also uses tool_input.command and also fires PostToolUse.
		{"not the shell", codexPayload("apply_patch", "*** Begin Patch\n*** End Patch", object), ""},
		{"truncated JSON", truncated(failed), ""},
		{"missing tool_response", strings.Replace(failed, `"tool_response": `+object, `"tool_use_id2": "x"`, 1), ""},
		{"missing tool_input", strings.Replace(failed, `"tool_input": { "command": `+q(sedCommand)+` },`, "", 1), ""},
		{"another event", strings.Replace(failed, `"PostToolUse"`, `"PreToolUse"`, 1), ""},
		{"empty", "", ""},
	})
}

// grokPayload follows the postToolUseFailure input in the Grok Build hooks docs
// (docs.grok.com/build/agents-window/hooks), plus the common fields the same page lists.
// error_message holds the command's stderr, as a forum test of a failed Shell call found
// (forum.cursor.com, thread "let postToolUseFailure inject additionalContext").
func grokPayload(tool, command, message, failureType string) string {
	return `{
  "conversation_id": "conv-demo",
  "generation_id": "gen-demo",
  "model": "demo-model",
  "hook_event_name": "postToolUseFailure",
  "cursor_version": "3.17.8",
  "workspace_roots": ["/home/dev/demo"],
  "user_email": null,
  "transcript_path": null,
  "tool_name": ` + q(tool) + `,
  "tool_input": { "command": ` + q(command) + ` },
  "tool_use_id": "tool-demo",
  "cwd": "/home/dev/demo",
  "error_message": ` + q(message) + `,
  "failure_type": ` + q(failureType) + `,
  "duration": 412,
  "is_interrupt": false
}`
}

func TestGrokBuild(t *testing.T) {
	failed := grokPayload("Shell", sedCommand, sedOutput, "error")
	want := snakeWant(sedHint)
	cases := []adapterCase{
		{"failing sed", failed, want},
		{"huge output", grokPayload("Shell", sedCommand, huge, "error"), want},
		// Same page: postToolUse for Shell, with tool_output a JSON string; it fires after status 0.
		{"status 0", `{"hook_event_name":"postToolUse","tool_name":"Shell","tool_input":{"command":"npm test"},"tool_output":"{\"exitCode\":0,\"stdout\":\"All tests passed\"}","duration":5432}`, ""},
		{"timeout", grokPayload("Shell", sedCommand, sedOutput, "timeout"), ""},
		{"permission denied", grokPayload("Shell", sedCommand, sedOutput, "permission_denied"), ""},
		{"not the shell", grokPayload("Read", sedCommand, sedOutput, "error"), ""},
		{"truncated JSON", truncated(failed), ""},
		{"missing failure_type", strings.Replace(failed, `"failure_type": "error",`, "", 1), ""},
		{"missing tool_input", strings.Replace(failed, `"tool_input": { "command": `+q(sedCommand)+` },`, "", 1), ""},
		{"interrupted", strings.Replace(failed, `"is_interrupt": false`, `"is_interrupt": true`, 1), ""},
		// The Grok Build terminal UI sends camelCase fields and reads no context; it gets nothing.
		{"terminal UI payload", `{"hookEventName":"PostToolUseFailure","toolName":"Shell","toolInput":{"command":` + q(sedCommand) + `}}`, ""},
		{"empty", "", ""},
	}
	cases = append(cases, strayExits(failed, want)...)
	for _, name := range []string{"grok-build", "cursor"} {
		t.Run(name, func(t *testing.T) { checkAdapter(t, name, cases) })
	}
}

// copilotPayload follows the postToolUseFailure input in the Copilot CLI hooks reference
// (docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference). The page names
// toolArgs but not its encoding, so args is an object or the same object as a JSON string.
func copilotPayload(tool, args, errorText string) string {
	return `{
  "sessionId": "session-demo",
  "timestamp": 1766102400000,
  "cwd": "/home/dev/demo",
  "toolName": ` + q(tool) + `,
  "toolArgs": ` + args + `,
  "error": ` + q(errorText) + `
}`
}

func TestCopilot(t *testing.T) {
	args := `{"command": ` + q(sedCommand) + `, "description": "Replace a with b"}`
	failed := copilotPayload("bash", args, sedOutput)
	want := `{"additionalContext":` + q(sedHint) + "}\n"
	checkAdapter(t, "copilot", append([]adapterCase{
		{"failing sed, toolArgs an object", failed, want},
		{"failing sed, toolArgs a string", copilotPayload("bash", q(args), sedOutput), want},
		{"huge output", copilotPayload("bash", args, huge), want},
		// Same page: postToolUse carries toolResult with resultType "success" and no error.
		{"status 0", `{"sessionId":"session-demo","timestamp":1766102400000,"cwd":"/home/dev/demo","toolName":"bash","toolArgs":` + args + `,"toolResult":{"resultType":"success","textResultForLlm":"done"}}`, ""},
		{"not the shell", copilotPayload("view", `{"path": "f.txt"}`, sedOutput), ""},
		{"powershell", copilotPayload("powershell", args, sedOutput), ""},
		{"truncated JSON", truncated(failed), ""},
		{"missing toolArgs", strings.Replace(failed, `"toolArgs": `+args+`,`, "", 1), ""},
		{"toolArgs without a command", copilotPayload("bash", `{"description": "x"}`, sedOutput), ""},
		{"error of the wrong type", strings.Replace(failed, q(sedOutput), "1", 1), ""},
		{"empty", "", ""},
	}, strayExits(failed, want)...))
}

// pluginPayload follows the PostToolUse input of the Agent Plugins spec 1.1.0
// (agent-plugins.org/specification): the shell tool profile, whose result is {"output",
// "exit_code"}. The field that holds the command was not recorded when the spec was read;
// "input" is the adapter's first guess, and the tests below also try "arguments" and a string.
func pluginPayload(profile, input, output string, exit int) string {
	return `{
  "tool_profile": {
    "name": ` + q(profile) + `,
    "input": ` + input + `,
    "result": { "output": ` + q(output) + `, "exit_code": ` + strconv.Itoa(exit) + ` }
  }
}`
}

func TestAgentPlugins(t *testing.T) {
	input := `{"command": ` + q(sedCommand) + `}`
	failed := pluginPayload("shell", input, sedOutput, 1)
	want := snakeWant(sedHint)
	checkAdapter(t, "agent-plugins", []adapterCase{
		{"failing sed", failed, want},
		{"huge output", pluginPayload("shell", input, huge, 1), want},
		{"status 0", pluginPayload("shell", input, sedOutput, 0), ""},
		{"status 1.0", strings.Replace(failed, `"exit_code": 1 }`, `"exit_code": 1.0 }`, 1), want},
		{`status "1"`, strings.Replace(failed, `"exit_code": 1 }`, `"exit_code": "1" }`, 1), want},
		{"status null", strings.Replace(failed, `"exit_code": 1 }`, `"exit_code": null }`, 1), ""},
		{`status "x"`, strings.Replace(failed, `"exit_code": 1 }`, `"exit_code": "x" }`, 1), ""},
		{"status 0.0", strings.Replace(failed, `"exit_code": 1 }`, `"exit_code": 0.0 }`, 1), ""},
		{"not the shell", pluginPayload("file_edit", input, sedOutput, 1), ""},
		{"truncated JSON", truncated(failed), ""},
		{"missing exit_code", strings.Replace(failed, `, "exit_code": 1`, "", 1), ""},
		{"missing result", `{"tool_profile":{"name":"shell","input":` + input + `}}`, ""},
		{"command in arguments", strings.Replace(failed, `"input":`, `"arguments":`, 1), want},
		{"command as a string", pluginPayload("shell", q(sedCommand), sedOutput, 1), want},
		// With no command, rows without cmd-re still match on the output; the sed row needs one.
		{"no command, row without cmd-re", `{"tool_profile":{"name":"shell","result":{"output":` + q(catOutput) + `,"exit_code":1}}}`, snakeWant(catHint)},
		{"no command, row with cmd-re", `{"tool_profile":{"name":"shell","result":{"output":` + q(sedOutput) + `,"exit_code":1}}}`, ""},
		{"empty", "", ""},
	})
}

func TestRunCutsALongPayload(t *testing.T) {
	useControlRows(t)
	payload := claudePayload(sedCommand, "Exit code 1\n"+sedOutput)
	old := maxPayload
	t.Cleanup(func() { maxPayload = old })
	maxPayload = int64(len(payload))
	if out, _ := runOn("darwin", "claude", payload); out == "" {
		t.Fatal("a payload of exactly the limit gave no reply")
	}
	maxPayload = int64(len(payload)) - 1
	if out, errOut := runOn("darwin", "claude", payload); out != "" || errOut != "" {
		t.Errorf("a payload over the limit gave stdout %q, stderr %q", out, errOut)
	}
}

func TestEveryAgentIsRegistered(t *testing.T) {
	for _, name := range []string{"agent-plugins", "claude", "codex", "copilot", "cursor", "grok-build", "plain"} {
		a, ok := Lookup(name)
		if !ok || a.Name() != name {
			t.Errorf("%s is not registered under its name", name)
		}
		if !slices.Contains(Names(), name) {
			t.Errorf("Names() lacks %s", name)
		}
	}
	cursor, _ := Lookup("cursor")
	grok, _ := Lookup("grok-build")
	if cursor.Setup() != grok.Setup() {
		t.Error("cursor and grok-build print different setups")
	}
}
