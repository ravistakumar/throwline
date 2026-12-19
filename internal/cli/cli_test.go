package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

const controlHint = "hint: write: create FILE first, then cat FILE | cause: The file does not exist yet. [throwline control-cat-missing]"

const catOutput = "cat: missing.txt: No such file or directory\n"

// controlDir is absolute so that tests that change the working folder still find it.
var controlDir, _ = filepath.Abs("../../testdata/control")

type result struct {
	code   int
	stdout string
	stderr string
	all    string // stdout and stderr in the order they were written
}

// both writes to its own buffer and to a shared one, so tests can see the order of all output.
type both struct{ own, all *bytes.Buffer }

func (b both) Write(p []byte) (int, error) {
	b.own.Write(p)
	return b.all.Write(p)
}

// testEnv runs commands against the control rows in testdata as the compiled-in table.
func testEnv(stdin string, env map[string]string) (Env, *result, func() *result) {
	var out, errOut, all bytes.Buffer
	e := Env{
		Stdin:   strings.NewReader(stdin),
		Stdout:  both{&out, &all},
		Stderr:  both{&errOut, &all},
		Getenv:  func(k string) string { return env[k] },
		GOOS:    runtime.GOOS,
		Builtin: os.DirFS(controlDir),
	}
	res := &result{}
	return e, res, func() *result {
		res.stdout, res.stderr, res.all = out.String(), errOut.String(), all.String()
		return res
	}
}

func run(t *testing.T, stdin string, args ...string) *result {
	t.Helper()
	return runEnv(t, stdin, nil, args...)
}

func runEnv(t *testing.T, stdin string, env map[string]string, args ...string) *result {
	t.Helper()
	e, res, done := testEnv(stdin, env)
	res.code = Main(args, e)
	return done()
}

var passWords = regexp.MustCompile(`(?i)\b(ok|pass|passed|passes|success|succeeded|clean|current|0 problems|0 failed|all good)\b`)

// readsLikePass reports whether a last line could be mistaken for a pass.
func readsLikePass(line string) bool {
	return !strings.HasPrefix(line, "FAILED") && passWords.MatchString(line)
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	return lines[len(lines)-1]
}

func TestExitStatuses(t *testing.T) {
	gen := t.TempDir()
	empty := t.TempDir()
	tests := []struct {
		name  string
		stdin string
		args  []string
		code  int
	}{
		{"why with a hint", catOutput, []string{"why", "--cmd", "cat missing.txt", "--exit", "1"}, 0},
		{"why without a hint", "all fine\n", []string{"why", "--cmd", "cat x", "--exit", "1"}, 1},
		{"why after exit 0", catOutput, []string{"why", "--cmd", "cat missing.txt", "--exit", "0"}, 1},
		{"why with a bad exit", catOutput, []string{"why", "--exit", "one"}, 2},
		{"why with a bad os", catOutput, []string{"why", "--os", "plan9"}, 2},
		{"why with two files", "", []string{"why", "a", "b"}, 2},
		{"why with a missing file", "", []string{"why", "no-such-file"}, 2},
		{"why with an unknown flag", "", []string{"why", "--colour"}, 2},
		{"hook plain", `{"command":"cat missing.txt","output":"` + strings.TrimSpace(catOutput) + `","exit":1}`, []string{"hook", "plain"}, 0},
		{"hook unknown agent", "{}", []string{"hook", "no-such-agent"}, 0},
		{"hook without an agent", "{}", []string{"hook"}, 0},
		{"hook with bad JSON", "not json", []string{"hook", "plain"}, 0},
		{"rows", "", []string{"rows"}, 0},
		{"rows with an argument", "", []string{"rows", "extra"}, 2},
		{"show a row", "", []string{"show", "control-cat-missing"}, 0},
		{"show an unknown row", "", []string{"show", "no-such-row"}, 1},
		{"show without an ID", "", []string{"show"}, 2},
		{"lint the compiled-in rows", "", []string{"lint"}, 0},
		{"lint a wrong row", "", []string{"lint", "../../testdata/must-fail/unknown-key.hints"}, 1},
		{"lint a missing path", "", []string{"lint", "no-such-path"}, 2},
		{"lint a folder without rows", "", []string{"lint", empty}, 2},
		{"replay the control row", "", []string{"replay", "../../testdata/control/control.hints"}, 0},
		{"replay a wrong row", "", []string{"replay", "../../testdata/must-fail/fails-passes.hints"}, 1},
		{"replay an unpinned skip", "", []string{"replay", "../../testdata/must-fail/unpinned-skip.hints"}, 3},
		{"replay a stale pin", "", []string{"replay", "--skips", "../../testdata/must-fail/pinned-not-skipped.skips", "../../testdata/must-fail/pinned-not-skipped.hints"}, 3},
		{"replay an unknown ID", "", []string{"replay", "--only", "no-such-row"}, 2},
		{"replay with a missing pin file", "", []string{"replay", "--skips", "no-such-file"}, 2},
		{"gen without --out", "", []string{"gen"}, 2},
		{"gen", "", []string{"gen", "--out", gen}, 0},
		{"gen --check of a stale folder", "", []string{"gen", "--out", empty, "--check"}, 1},
		{"setup plain", "", []string{"setup", "plain"}, 0},
		{"setup claude", "", []string{"setup", "claude"}, 0},
		{"setup codex", "", []string{"setup", "codex"}, 0},
		{"setup grok-build", "", []string{"setup", "grok-build"}, 0},
		{"setup cursor", "", []string{"setup", "cursor"}, 0},
		{"setup copilot", "", []string{"setup", "copilot"}, 0},
		{"setup agent-plugins", "", []string{"setup", "agent-plugins"}, 0},
		{"setup an unknown agent", "", []string{"setup", "no-such-agent"}, 2},
		{"setup without an agent", "", []string{"setup"}, 2},
		{"setup with two agents", "", []string{"setup", "claude", "codex"}, 2},
		{"hook claude with bad JSON", "{", []string{"hook", "claude"}, 0},
		{"hook codex with bad JSON", "{", []string{"hook", "codex"}, 0},
		{"hook grok-build with bad JSON", "{", []string{"hook", "grok-build"}, 0},
		{"hook copilot with bad JSON", "{", []string{"hook", "copilot"}, 0},
		{"hook agent-plugins with bad JSON", "{", []string{"hook", "agent-plugins"}, 0},
		{"version", "", []string{"version"}, 0},
		{"help", "", []string{"help"}, 0},
		{"why -h", "", []string{"why", "-h"}, 0},
		{"no command", "", nil, 2},
		{"unknown command", "", []string{"explain"}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(t, tt.stdin, tt.args...)
			if r.code != tt.code {
				t.Fatalf("exit %d, want %d\nstdout:\n%s\nstderr:\n%s", r.code, tt.code, r.stdout, r.stderr)
			}
			if r.code != 0 && readsLikePass(lastLine(r.all)) {
				t.Errorf("exit %d, but the last line reads like a pass: %q", r.code, lastLine(r.all))
			}
			if r.code == 2 && !strings.HasPrefix(r.stderr, "throwline") {
				t.Errorf("a usage error must say what to do on stderr; stderr %q", r.stderr)
			}
		})
	}
}

func TestWhy(t *testing.T) {
	r := run(t, catOutput, "why", "--cmd", "cat missing.txt", "--exit", "1")
	if r.stdout != controlHint+"\n" || r.stderr != "" {
		t.Errorf("stdout %q, stderr %q", r.stdout, r.stderr)
	}
	// Promise P1: no row, or exit 0, prints nothing at all, also with --json.
	for _, args := range [][]string{
		{"why", "--cmd", "cat x", "--exit", "1"},
		{"why", "--cmd", "cat missing.txt", "--exit", "0"},
		{"why", "--json", "--cmd", "cat missing.txt", "--exit", "0"},
	} {
		stdin := catOutput
		if args[2] == "cat x" {
			stdin = "fine\n"
		}
		if r := run(t, stdin, args...); r.all != "" || r.code != 1 {
			t.Errorf("%q printed %q, exit %d", args, r.all, r.code)
		}
	}
}

// TestWhyReadsDevNull guards against taking /dev/null, a character device, for a terminal.
func TestWhyReadsDevNull(t *testing.T) {
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	e, res, done := testEnv("", nil)
	e.Stdin = null
	res.code = Main([]string{"why", "--cmd", "cat x", "--exit", "0"}, e)
	if r := done(); r.code != 1 || r.all != "" {
		t.Errorf("exit %d, output %q; want exit 1 and nothing printed", r.code, r.all)
	}
}

func TestWhyFileAndFlagsInAnyOrder(t *testing.T) {
	file := filepath.Join(t.TempDir(), "out.txt")
	if err := os.WriteFile(file, []byte(catOutput), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, "", "why", file, "--cmd", "cat missing.txt")
	if r.code != 0 || r.stdout != controlHint+"\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
}

func TestWhyJSON(t *testing.T) {
	r := run(t, catOutput, "why", "--json", "--cmd", "cat missing.txt")
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &doc); err != nil {
		t.Fatalf("not one JSON document: %v\n%s", err, r.stdout)
	}
	if doc["id"] != "control-cat-missing" || doc["hint"] != controlHint {
		t.Errorf("document %v", doc)
	}
}

func TestRowsAndShow(t *testing.T) {
	r := run(t, "", "rows")
	if !strings.Contains(r.stdout, "control-cat-missing") {
		t.Errorf("rows: %q", r.stdout)
	}
	r = run(t, "", "rows", "--tool", "sed")
	if strings.Contains(r.stdout, "control-cat-missing") || !strings.Contains(r.stdout, "control-sed-inplace-suffix") {
		t.Errorf("rows --tool sed: %q", r.stdout)
	}
	r = run(t, "", "rows", "--json")
	var doc []map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &doc); err != nil || len(doc) != 2 {
		t.Errorf("rows --json: %v, %d rows", err, len(doc))
	}
	r = run(t, "", "show", "control-cat-missing")
	if !strings.HasPrefix(r.stdout, "== control-cat-missing\ntool: cat\n") || !strings.HasSuffix(r.stdout, "Permission denied\n") {
		t.Errorf("show: %q", r.stdout)
	}
}

func TestLintOutput(t *testing.T) {
	r := run(t, "", "lint", "../../testdata/must-fail")
	for _, code := range []string{"E-ROW-BUDGET", "E-ROW-DUP-ID", "E-ROW-KEY"} {
		if !strings.Contains(r.stdout, code) {
			t.Errorf("lint of the must-fail folder lacks %s:\n%s", code, r.stdout)
		}
	}
	if !strings.HasPrefix(lastLine(r.stdout), "FAILED: lint: ") {
		t.Errorf("last line %q", lastLine(r.stdout))
	}
	r = run(t, "", "lint")
	if lastLine(r.stdout) != "lint: 2 rows in 2 files, 0 problems" {
		t.Errorf("last line %q", lastLine(r.stdout))
	}
	// One of each is written in the singular.
	r = run(t, "", "lint", "../../testdata/must-fail/over-budget.hints")
	if lastLine(r.stdout) != "FAILED: lint: 1 row in 1 file, 1 problem" {
		t.Errorf("last line %q", lastLine(r.stdout))
	}
}

func TestReplayWithOptionalPins(t *testing.T) {
	r := run(t, "", "replay", "--skips", "../../testdata/pins/optional.skips", "../../testdata/must-fail/unpinned-skip.hints", "../../testdata/control/control.hints")
	if want := "replay: 2 rows, 1 passed, 0 skipped (pinned), 1 skipped (optional), 0 failed"; r.code != 0 || lastLine(r.stdout) != want {
		t.Errorf("exit %d, last line %q, want %q\n%s", r.code, lastLine(r.stdout), want, r.all)
	}
}

func TestReplayJSONIsOneDocument(t *testing.T) {
	r := run(t, "", "replay", "--json", "../../testdata/control/control.hints")
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &doc); err != nil || r.code != 0 {
		t.Errorf("exit %d, %v\n%s", r.code, err, r.stdout)
	}
}

func TestGenCheck(t *testing.T) {
	dir := t.TempDir()
	if r := run(t, "", "gen", "--out", dir); r.code != 0 {
		t.Fatalf("gen: %d %s", r.code, r.stderr)
	}
	if r := run(t, "", "gen", "--out", dir, "--check"); r.code != 0 {
		t.Errorf("gen --check right after gen: %d\n%s%s", r.code, r.stdout, r.stderr)
	}
	page := filepath.Join(dir, "docs", "hints", "control.md")
	if err := os.WriteFile(page, []byte("edited"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, "", "gen", "--out", dir, "--check")
	if r.code != 1 || !strings.Contains(r.all, "docs/hints/control.md") {
		t.Errorf("gen --check after an edit: %d\n%s", r.code, r.all)
	}
}

func TestExtraRows(t *testing.T) {
	good := t.TempDir()
	row := "== extra-cat-dir\ntool: cat\nos: any\nseen: Is a directory\ncause: c.\nwrite: cat FILE, not DIR\nfails:\n    cat .\nworks:\n    true\n"
	if err := os.WriteFile(filepath.Join(good, "extra.hints"), []byte(row), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "bad.hints"), []byte(strings.Replace(row, "extra-cat-dir", "extra-bad", 1)+"colour: red\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"THROWLINE_ROWS": good + ":" + bad}
	r := runEnv(t, "cat: .: Is a directory\n", env, "why", "--cmd", "cat .")
	if !strings.Contains(r.stdout, "[throwline extra-cat-dir]") {
		t.Errorf("extra row not used: %q %q", r.stdout, r.stderr)
	}
	if n := strings.Count(r.stderr, "\n"); n != 1 || !strings.Contains(r.stderr, "bad.hints") {
		t.Errorf("want one stderr line about bad.hints, got %q", r.stderr)
	}
	r = runEnv(t, "", env, "rows")
	if strings.Contains(r.stdout, "extra-bad") {
		t.Error("a row file with a problem was used")
	}
}

func TestRowsAreNotTakenFromTheWorkingFolder(t *testing.T) {
	dir := t.TempDir()
	planted := "== planted-row\ntool: cat\nos: any\nseen: Is a directory\ncause: c.\nwrite: planted text\nfails:\n    cat .\nworks:\n    true\n"
	for _, p := range []string{"planted.hints", "hints/planted.hints", ".throwline/planted.hints"} {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(planted), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	r := run(t, "cat: .: Is a directory\n", "why", "--cmd", "cat .")
	if strings.Contains(r.all, "planted") {
		t.Errorf("a row file in the working folder was used: %q", r.all)
	}
}

// TestWhyAndHookWriteNothing backs promise P5: why and hook write no files.
func TestWhyAndHookWriteNothing(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	env := map[string]string{"HOME": dir, "TMPDIR": dir}
	runEnv(t, catOutput, env, "why", "--cmd", "cat missing.txt")
	runEnv(t, `{"command":"cat missing.txt","output":"cat: missing.txt: No such file or directory","exit":1}`, env, "hook", "plain")
	runEnv(t, "x", env, "hook", "no-such-agent")
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("why or hook wrote %d files", len(left))
	}
}

func TestHookPlain(t *testing.T) {
	r := run(t, `{"command":"cat missing.txt","output":"cat: missing.txt: No such file or directory","exit":1}`, "hook", "plain")
	if r.stdout != controlHint+"\n" {
		t.Errorf("stdout %q, stderr %q", r.stdout, r.stderr)
	}
}

// agents are the names throwline setup and throwline hook take, other than plain.
var agents = []string{"claude", "codex", "grok-build", "cursor", "copilot", "agent-plugins"}

// TestSetupEveryAgent: setup prints the config and the file it belongs in, says it edited nothing,
// and writes no file, in the working folder or in HOME.
func TestSetupEveryAgent(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	env := map[string]string{"HOME": dir, "TMPDIR": dir}
	for _, agent := range append(agents, "plain") {
		r := runEnv(t, "", env, "setup", agent)
		if r.code != 0 || r.stderr != "" || !strings.HasSuffix(r.stdout, "Nothing was edited.\n") {
			t.Errorf("setup %s: exit %d, stderr %q, stdout ends %q", agent, r.code, r.stderr, lastLine(r.stdout))
		}
		if !strings.Contains(r.stdout, "throwline hook ") {
			t.Errorf("setup %s does not show the hook command", agent)
		}
		if agent != "plain" && !strings.Contains(r.stdout, ".json") {
			t.Errorf("setup %s does not name the file the config belongs in", agent)
		}
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("setup wrote %d files", len(left))
	}
	r := run(t, "", "setup", "nosuch")
	for _, agent := range append(agents, "plain") {
		if !strings.Contains(r.stderr, agent) {
			t.Errorf("the refusal of an unknown agent does not list %s: %q", agent, r.stderr)
		}
	}
}

// TestHookEveryAgent sends each agent's failure payload for the control cat row through the whole
// command line, and checks that the reply holds the hint and that hook writes no file (P5).
func TestHookEveryAgent(t *testing.T) {
	out := `"` + strings.TrimSpace(catOutput) + `"`
	payloads := map[string]string{
		"claude":        `{"hook_event_name":"PostToolUseFailure","tool_name":"Bash","tool_input":{"command":"cat missing.txt"},"error":"Exit code 1\n` + strings.TrimSpace(catOutput) + `"}`,
		"codex":         `{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"cat missing.txt"},"tool_response":{"exit_code":1,"output":` + out + `}}`,
		"grok-build":    `{"hook_event_name":"postToolUseFailure","tool_name":"Shell","tool_input":{"command":"cat missing.txt"},"error_message":` + out + `,"failure_type":"error"}`,
		"copilot":       `{"toolName":"bash","toolArgs":{"command":"cat missing.txt"},"error":` + out + `}`,
		"agent-plugins": `{"tool_profile":{"name":"shell","input":{"command":"cat missing.txt"},"result":{"output":` + out + `,"exit_code":1}}}`,
	}
	payloads["cursor"] = payloads["grok-build"]
	dir := t.TempDir()
	t.Chdir(dir)
	env := map[string]string{"HOME": dir, "TMPDIR": dir}
	for _, agent := range agents {
		r := runEnv(t, payloads[agent], env, "hook", agent)
		if r.code != 0 || r.stderr != "" || !json.Valid([]byte(r.stdout)) || !strings.Contains(r.stdout, controlHint) {
			t.Errorf("hook %s: exit %d, stdout %q, stderr %q", agent, r.code, r.stdout, r.stderr)
		}
		// The same payload with exit status 0, or with no row that fits, prints nothing.
		quiet := strings.NewReplacer("Exit code 1", "Exit code 0", `"exit_code":1`, `"exit_code":0`, "No such file", "Is a directory").Replace(payloads[agent])
		if r := runEnv(t, quiet, env, "hook", agent); r.code != 0 || r.all != "" {
			t.Errorf("hook %s with nothing to say: exit %d, printed %q", agent, r.code, r.all)
		}
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("hook wrote %d files", len(left))
	}
}

func TestVersion(t *testing.T) {
	r := run(t, "", "version")
	if !regexp.MustCompile(`^throwline (dev|v\S+)\n$`).MatchString(r.stdout) {
		t.Errorf("version printed %q", r.stdout)
	}
}

func TestHelpNamesEveryCommand(t *testing.T) {
	r := run(t, "", "help")
	for _, c := range []string{"why", "hook", "rows", "show", "lint", "replay", "gen", "setup", "version", "THROWLINE_ROWS"} {
		if !strings.Contains(r.stdout, c) {
			t.Errorf("help does not mention %s", c)
		}
	}
}
