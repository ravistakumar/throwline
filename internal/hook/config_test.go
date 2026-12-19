package hook

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/ravistakumar/throwline/internal/match"
)

// root is the repository root, relative to this package.
const root = "../../"

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(root + path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// configs lists, per agent, the config Setup prints and the ready file that holds the same text.
var configs = []struct{ agent, config, file string }{
	{"claude", claudeConfig, "examples/hooks/claude/settings.json"},
	{"codex", codexConfig, "examples/hooks/codex/hooks.json"},
	{"grok-build", grokBuildConfig, "examples/hooks/grok-build/hooks.json"},
	{"copilot", copilotConfig, "examples/hooks/copilot/throwline.json"},
	{"agent-plugins", agentPluginsConfig, "examples/hooks/agent-plugins/hooks.json"},
	{"agent-plugins", agentPluginsConfig, "hooks.json"},
}

var hookName = regexp.MustCompile(`throwline hook ([a-z-]+)`)

func TestConfigsMatchTheirFiles(t *testing.T) {
	docs := string(readFile(t, "docs/agents.md"))
	for _, c := range configs {
		if !strings.Contains(docs, "```json\n"+c.config+"```\n") {
			t.Errorf("docs/agents.md does not show the %s config as setup prints it", c.agent)
		}
		t.Run(c.file, func(t *testing.T) {
			if got := string(readFile(t, c.file)); got != c.config {
				t.Errorf("%s differs from what throwline setup %s prints:\n%s\nwant:\n%s", c.file, c.agent, got, c.config)
			}
			if !json.Valid([]byte(c.config)) {
				t.Error("the config is not JSON")
			}
			a, _ := Lookup(c.agent)
			if !strings.Contains(a.Setup(), "\n"+c.config+"\n") {
				t.Errorf("throwline setup %s does not print the config on lines of its own", c.agent)
			}
			m := hookName.FindStringSubmatch(c.config)
			if m == nil || m[1] != c.agent {
				t.Errorf("the config calls %q, want throwline hook %s", m, c.agent)
			}
		})
	}
}

// TestSetupText checks what every agent's setup prints: the file it belongs in, the status, that
// nothing was edited, and a sample payload that this adapter reads as a failed git status.
func TestSetupText(t *testing.T) {
	files := map[string][]string{
		"claude":        {".claude/settings.json", "~/.claude/settings.json"},
		"codex":         {"~/.codex/hooks.json", ".codex/hooks.json", "/hooks"},
		"grok-build":    {".cursor/hooks.json", "~/.cursor/hooks.json"},
		"copilot":       {".github/hooks/throwline.json", "~/.copilot/hooks/throwline.json"},
		"agent-plugins": {"hooks.json", "plugin.json"},
	}
	sample := regexp.MustCompile(`(?m)^    printf '%s\\n' '(.*)' \| throwline hook ([a-z-]+)$`)
	for agent, paths := range files {
		t.Run(agent, func(t *testing.T) {
			a, _ := Lookup(agent)
			s := a.Setup()
			for _, p := range append(paths, "Status: "+status+".", "Nothing was edited.\n") {
				if !strings.Contains(s, p) {
					t.Errorf("setup does not say %q", p)
				}
			}
			if !strings.HasSuffix(s, "Nothing was edited.\n") {
				t.Error("setup does not end by saying nothing was edited")
			}
			m := sample.FindStringSubmatch(s)
			if m == nil || m[2] != agent {
				t.Fatalf("no check by hand for throwline hook %s in:\n%s", agent, s)
			}
			var got match.Input
			old := hinter
			t.Cleanup(func() { hinter = old })
			Use(func(in match.Input) string { got = in; return "hint: x" })
			if a.Reply([]byte(m[1]), "linux") == nil {
				t.Errorf("the sample payload gives no reply: %s", m[1])
			}
			wantExit := agent != "grok-build" && agent != "copilot"
			if got.Command != "git status" || !strings.HasPrefix(got.Output, "fatal: not a git repository") ||
				got.ExitKnown != wantExit || (wantExit && got.Exit != 128) {
				t.Errorf("the sample payload was read as %+v", got)
			}
		})
	}
}

// pluginHook is one hook handler in a plugin file: a shell command line, or a program and its
// arguments.
type pluginHook struct {
	Type    string   `json:"type"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Timeout int      `json:"timeout"`
}

func TestClaudePluginFiles(t *testing.T) {
	var hooks struct {
		Hooks map[string][]struct {
			Matcher string       `json:"matcher"`
			Hooks   []pluginHook `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(readFile(t, "hooks/hooks.json"), &hooks); err != nil {
		t.Fatal(err)
	}
	groups := hooks.Hooks["PostToolUseFailure"]
	if len(hooks.Hooks) != 1 || len(groups) != 1 || groups[0].Matcher != "Bash" || len(groups[0].Hooks) != 1 {
		t.Fatalf("hooks/hooks.json: want one PostToolUseFailure entry with matcher Bash, got %+v", hooks)
	}
	h := groups[0].Hooks[0]
	if h.Type != "command" || !strings.HasSuffix(h.Command, "exec throwline hook claude") || h.Timeout <= 0 {
		t.Errorf("hooks/hooks.json handler %+v", h)
	}

	var manifest, market struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		License string `json:"license"`
		Owner   struct {
			Name string `json:"name"`
		} `json:"owner"`
		Plugins []struct {
			Name   string `json:"name"`
			Source string `json:"source"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(readFile(t, ".claude-plugin/plugin.json"), &manifest); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(readFile(t, ".claude-plugin/marketplace.json"), &market); err != nil {
		t.Fatal(err)
	}
	// Claude Code refuses plugin names that start with claude- or anthropic-.
	if manifest.Name != "throwline" || manifest.License != "Apache-2.0" || manifest.Version == "" {
		t.Errorf(".claude-plugin/plugin.json: %+v", manifest)
	}
	if market.Name == "" || market.Owner.Name == "" || len(market.Plugins) != 1 ||
		market.Plugins[0].Name != manifest.Name || market.Plugins[0].Source != "./" {
		t.Errorf(".claude-plugin/marketplace.json: %+v", market)
	}
}

func TestAgentPluginsFiles(t *testing.T) {
	var manifest struct {
		Schema  string `json:"$schema"`
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(readFile(t, "plugin.json"), &manifest); err != nil {
		t.Fatal(err)
	}
	var claude struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(readFile(t, ".claude-plugin/plugin.json"), &claude); err != nil {
		t.Fatal(err)
	}
	if manifest.Schema != "https://agent-plugins.org/schemas/1.1.0/plugin.schema.json" || manifest.Name != "throwline" ||
		manifest.Version != claude.Version {
		t.Errorf("plugin.json: %+v; the version must equal .claude-plugin/plugin.json's %q", manifest, claude.Version)
	}
	var hooks struct {
		Hooks map[string][]pluginHook `json:"hooks"`
	}
	if err := json.Unmarshal(readFile(t, "hooks.json"), &hooks); err != nil {
		t.Fatal(err)
	}
	h := hooks.Hooks["PostToolUse"]
	if len(hooks.Hooks) != 1 || len(h) != 1 || h[0].Command != "sh" || len(h[0].Args) != 2 || h[0].Args[0] != "-c" {
		t.Errorf("hooks.json: want one PostToolUse handler that runs sh -c, got %+v", hooks)
	}
}

// hookArgv returns the one hook command in a config file as an argument vector, the way an agent
// starts it: a handler with "command" and "args" names a program (Agent Plugins); a "command" or
// "bash" string is a command line for the shell (Claude Code, Codex, Grok Build, Copilot).
func hookArgv(t *testing.T, data []byte) []string {
	t.Helper()
	var doc any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var found [][]string
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if args, ok := v["args"].([]any); ok {
				argv := []string{"/bin/" + v["command"].(string)}
				for _, a := range args {
					argv = append(argv, a.(string))
				}
				found = append(found, argv)
				return
			}
			for _, k := range []string{"command", "bash"} {
				if line, ok := v[k].(string); ok && strings.Contains(line, "throwline hook") {
					found = append(found, []string{"/bin/sh", "-c", line})
				}
			}
			for _, e := range v {
				walk(e)
			}
		case []any:
			for _, e := range v {
				walk(e)
			}
		}
	}
	walk(doc)
	if len(found) != 1 {
		t.Fatalf("want one hook command, found %q", found)
	}
	return found[0]
}

// hookCommands returns, by file, the hook command of every config throwline ships or prints and
// the agent it calls.
func hookCommands(t *testing.T) map[string]struct {
	agent string
	argv  []string
} {
	out := map[string]struct {
		agent string
		argv  []string
	}{}
	add := func(name string, data []byte) {
		argv := hookArgv(t, data)
		m := hookName.FindStringSubmatch(argv[len(argv)-1])
		if m == nil {
			t.Fatalf("%s: no throwline hook NAME in %q", name, argv)
		}
		out[name] = struct {
			agent string
			argv  []string
		}{m[1], argv}
	}
	for _, c := range configs {
		add("setup "+c.agent+" / "+c.file, []byte(c.config))
	}
	add("hooks/hooks.json", readFile(t, "hooks/hooks.json"))
	return out
}

// TestHooksWithoutTheProgram backs the promise that every hook throwline ships or prints does
// nothing, quietly and with status 0, when throwline is not on PATH, so that a settings file shared
// by a team does not fail for someone who has not installed it.
func TestHooksWithoutTheProgram(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the hooks run sh")
	}
	empty := t.TempDir()
	for file, h := range hookCommands(t) {
		cmd := exec.Command(h.argv[0], h.argv[1:]...)
		cmd.Env = []string{"PATH=" + empty}
		cmd.Stdin = strings.NewReader(`{"tool_name":"Bash"}`)
		var out, errOut bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errOut
		if err := cmd.Run(); err != nil || out.Len() != 0 || errOut.Len() != 0 {
			t.Errorf("%s without throwline: %v, stdout %q, stderr %q", file, err, out.String(), errOut.String())
		}
	}
}

// TestHooksCallTheProgram puts a stand-in throwline on PATH and checks that each hook calls it
// with its own adapter name and passes the payload on stdin.
func TestHooksCallTheProgram(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the hooks run sh")
	}
	dir := t.TempDir()
	fake := "#!/bin/sh\necho \"args: $*\"\nwhile IFS= read -r line; do echo \"stdin: $line\"; done\n"
	if err := os.WriteFile(filepath.Join(dir, "throwline"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	for file, h := range hookCommands(t) {
		cmd := exec.Command(h.argv[0], h.argv[1:]...)
		cmd.Env = []string{"PATH=" + dir}
		cmd.Stdin = strings.NewReader("{\"payload\":1}\n")
		out, err := cmd.Output()
		if want := "args: hook " + h.agent + "\nstdin: {\"payload\":1}\n"; err != nil || string(out) != want {
			t.Errorf("%s: %v, stdout %q, want %q", file, err, out, want)
		}
	}
}

// TestPlainByHandRunsInZsh runs the by-hand line that setup plain prints in sh and in zsh. zsh, the
// macOS default shell, makes $status read-only, so a line that assigns it fails there.
func TestPlainByHandRunsInZsh(t *testing.T) {
	for _, name := range Names() {
		a, _ := Lookup(name)
		if strings.Contains(a.Setup(), "status=") {
			t.Errorf("setup %s assigns status, which zsh refuses", name)
		}
	}
	var line string
	for _, l := range strings.Split(plain{}.Setup(), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "out=$(CMD") {
			line = strings.TrimSpace(l)
		}
	}
	if line == "" {
		t.Fatal("setup plain prints no by-hand line")
	}
	script := strings.Replace(line, "CMD", "false", 1) + `; echo "$rc"`
	for _, shell := range []string{"sh", "zsh"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			t.Logf("%s not found; not run", shell)
			continue
		}
		out, err := exec.Command(path, "-c", script).CombinedOutput()
		if err != nil || string(out) != "1\n" {
			t.Errorf("%s -c %q: %v, output %q, want 1", shell, script, err, out)
		}
	}
}
