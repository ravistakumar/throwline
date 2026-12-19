package replay

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ravistakumar/throwline/internal/match"
	"github.com/ravistakumar/throwline/internal/row"
)

func load(t *testing.T, paths ...string) ([]*row.Row, []row.Problem) {
	t.Helper()
	files, err := row.FromPaths(paths)
	if err != nil {
		t.Fatal(err)
	}
	return row.Read(files)
}

func pins(t *testing.T, path string) Pins {
	t.Helper()
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := ReadPins(path, data)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func replayText(t *testing.T, opt Options, paths ...string) (*Report, string) {
	t.Helper()
	rows, problems := load(t, paths...)
	if opt.OS == "" {
		opt.OS = runtime.GOOS
	}
	rep := Run(context.Background(), rows, problems, opt)
	var out bytes.Buffer
	rep.WriteText(&out)
	return rep, out.String()
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	return lines[len(lines)-1]
}

func TestControlRowPasses(t *testing.T) {
	rep, out := replayText(t, Options{}, "../../testdata/control/control.hints")
	if rep.Exit() != 0 || rep.Passed != 1 {
		t.Fatalf("exit %d, passed %d\n%s", rep.Exit(), rep.Passed, out)
	}
	if got, want := lastLine(out), "replay: 1 row, 1 passed, 0 skipped (pinned), 0 skipped (optional), 0 failed"; got != want {
		t.Errorf("last line %q, want %q", got, want)
	}
}

func TestSeedRowPassesOnMacOS(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the seed row is for macOS")
	}
	rep, out := replayText(t, Options{}, "../../testdata/control/sed-darwin.hints")
	if rep.Exit() != 0 || rep.Passed != 1 {
		t.Fatalf("exit %d\n%s", rep.Exit(), out)
	}
}

var mustFailCodes = []string{
	CodeFailsPassed, CodeFailsMissed, CodeFailsOther, CodeWorksFailed, CodeWorksHint, CodeNotSelects,
	CodeTimeout, CodeRun, CodeUnpinned, CodeStalePin, CodeNoRows,
	row.CodeBudget, row.CodeDupID, row.CodeKey,
}

// TestMustFail replays each must-fail fixture and checks that it is refused with its own message
// and no other.
func TestMustFail(t *testing.T) {
	tests := []struct {
		file    string
		pins    string
		timeout time.Duration
		exit    int
		code    string
		say     string
	}{
		{"fails-passes.hints", "", 0, 1, CodeFailsPassed, "fails exited 0"},
		{"works-fails.hints", "", 0, 1, CodeWorksFailed, "works exited 1"},
		{"seen-absent.hints", "", 0, 1, CodeFailsMissed, `seen "No such file or folder" does not occur in the output`},
		{"over-budget.hints", "", 0, 1, row.CodeBudget, "shorten write or cause"},
		{"duplicate-id.hints", "", 0, 1, row.CodeDupID, "already used at"},
		{"unknown-key.hints", "", 0, 1, row.CodeKey, `"severity" is not a key`},
		{"unpinned-skip.hints", "", 0, 3, CodeUnpinned, "throwline-test-no-such-program is missing"},
		{"pinned-not-skipped.hints", "pinned-not-skipped.skips", 0, 3, CodeStalePin, "it was replayed"},
		{"not-selects.hints", "", 0, 1, CodeNotSelects, "cat: other.txt: No such file or directory"},
		{"works-draws-hint.hints", "", 0, 1, CodeWorksHint, "drew the hint of mf-works-draws-hint"},
		{"timeout.hints", "", 300 * time.Millisecond, 1, CodeTimeout, "stopped after 300ms"},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			dir := "../../testdata/must-fail/"
			opt := Options{Timeout: tt.timeout}
			if tt.pins != "" {
				opt.Pins, opt.PinFile = pins(t, dir+tt.pins), tt.pins
			}
			rep, out := replayText(t, opt, dir+tt.file)
			if rep.Exit() != tt.exit {
				t.Errorf("exit %d, want %d\n%s", rep.Exit(), tt.exit, out)
			}
			if !strings.Contains(out, "["+tt.code+"]") || !strings.Contains(out, tt.say) {
				t.Errorf("output lacks [%s] or %q:\n%s", tt.code, tt.say, out)
			}
			for _, other := range mustFailCodes {
				if other != tt.code && strings.Contains(out, "["+other+"]") {
					t.Errorf("output also has [%s]; each fixture must be refused for its own reason:\n%s", other, out)
				}
			}
			if !strings.HasPrefix(lastLine(out), "FAILED: replay: ") {
				t.Errorf("last line %q does not start with FAILED", lastLine(out))
			}
		})
	}
}

func TestNoRows(t *testing.T) {
	rep := Run(context.Background(), nil, nil, Options{OS: runtime.GOOS})
	var out bytes.Buffer
	rep.WriteText(&out)
	if rep.Exit() != 3 || !strings.Contains(out.String(), "there are no rows") {
		t.Errorf("exit %d:\n%s", rep.Exit(), out.String())
	}
	if got := lastLine(out.String()); got != "FAILED: replay: 0 rows, 0 passed, 0 skipped (pinned), 0 skipped (optional), 0 failed" {
		t.Errorf("last line %q", got)
	}
}

func TestRowsForAnotherSystemAreNotReplayed(t *testing.T) {
	// The fixture is an os: darwin row, so on every host the other system is linux.
	other := "linux"
	rows, problems := load(t, "../../testdata/control/sed-darwin.hints")
	rep := Run(context.Background(), rows, problems, Options{OS: other})
	if rep.Rows != 0 || rep.Exit() != 3 {
		t.Errorf("rows %d, exit %d", rep.Rows, rep.Exit())
	}
}

// TestPins covers the three kinds of skip: a must-skip pin, a may-skip pin, and no pin.
func TestPins(t *testing.T) {
	both := []string{"../../testdata/must-fail/unpinned-skip.hints", "../../testdata/control/control.hints"}
	tests := []struct {
		name    string
		pins    Pins
		full    bool
		exit    int
		last    string
		say     string
		notCode string
	}{
		{"must skip, and it skips", Pins{"mf-unpinned-skip": {Reason: "the program does not exist"}}, false, 0,
			"replay: 2 rows, 1 passed, 1 skipped (pinned), 0 skipped (optional), 0 failed", "pinned: the program does not exist", CodeStalePin},
		{"must skip, but it runs", Pins{"mf-unpinned-skip": {Reason: "x"}, "control-cat-missing": {Reason: "pretend"}}, false, 3,
			"FAILED: replay: 2 rows, 1 passed, 1 skipped (pinned), 0 skipped (optional), 0 failed", `write "? control-cat-missing"`, CodeUnpinned},
		{"may skip, and it skips", Pins{"mf-unpinned-skip": {Reason: "only some machines", Optional: true}}, false, 0,
			"replay: 2 rows, 1 passed, 0 skipped (pinned), 1 skipped (optional), 0 failed", "may skip: only some machines", CodeStalePin},
		{"may skip, and it runs", Pins{"mf-unpinned-skip": {Reason: "x", Optional: true}, "control-cat-missing": {Reason: "y", Optional: true}}, false, 0,
			"replay: 2 rows, 1 passed, 0 skipped (pinned), 1 skipped (optional), 0 failed", "pass  control-cat-missing", CodeStalePin},
		{"no pin, and it skips", nil, false, 3,
			"FAILED: replay: 2 rows, 1 passed, 0 skipped (pinned), 0 skipped (optional), 0 failed", "it is not pinned", CodeStalePin},
		{"may-skip pin for no row, in a full run", Pins{"mf-unpinned-skip": {Reason: "x", Optional: true}, "no-such-row": {Reason: "gone", Optional: true}}, true, 3,
			"FAILED: replay: 2 rows, 1 passed, 0 skipped (pinned), 1 skipped (optional), 0 failed", "no row has that ID", CodeUnpinned},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep, out := replayText(t, Options{Pins: tt.pins, PinFile: "skips.txt", Full: tt.full}, both...)
			if rep.Exit() != tt.exit || lastLine(out) != tt.last || !strings.Contains(out, tt.say) {
				t.Errorf("exit %d, want %d; want %q and the last line %q:\n%s", rep.Exit(), tt.exit, tt.say, tt.last, out)
			}
			if strings.Contains(out, "["+tt.notCode+"]") {
				t.Errorf("output has [%s]:\n%s", tt.notCode, out)
			}
		})
	}
}

func TestOnlyIgnoresPinsForOtherRows(t *testing.T) {
	opt := Options{Pins: Pins{"mf-unpinned-skip": {Reason: "x"}}, PinFile: "skips.txt", Only: "control-cat-missing"}
	rep, out := replayText(t, opt, "../../testdata/must-fail/unpinned-skip.hints", "../../testdata/control/control.hints")
	if rep.Exit() != 0 || rep.Rows != 1 {
		t.Errorf("exit %d, rows %d:\n%s", rep.Exit(), rep.Rows, out)
	}
}

func TestPinFilesInTestdata(t *testing.T) {
	for _, c := range []struct{ pins, last string }{
		{"optional.skips", "replay: 2 rows, 1 passed, 0 skipped (pinned), 1 skipped (optional), 0 failed"},
		{"required.skips", "replay: 2 rows, 1 passed, 1 skipped (pinned), 0 skipped (optional), 0 failed"},
	} {
		opt := Options{Pins: pins(t, "../../testdata/pins/"+c.pins), PinFile: c.pins}
		rep, out := replayText(t, opt, "../../testdata/must-fail/unpinned-skip.hints", "../../testdata/control/control.hints")
		if rep.Exit() != 0 || lastLine(out) != c.last {
			t.Errorf("%s: exit %d:\n%s", c.pins, rep.Exit(), out)
		}
	}
}

func TestFailedRowBeatsCouldNotTell(t *testing.T) {
	rep, out := replayText(t, Options{}, "../../testdata/must-fail/unpinned-skip.hints", "../../testdata/must-fail/works-fails.hints")
	if rep.Exit() != 1 {
		t.Errorf("exit %d, want 1 when a row is wrong and a skip is unpinned\n%s", rep.Exit(), out)
	}
}

func TestJSON(t *testing.T) {
	rows, problems := load(t, "../../testdata/control/control.hints", "../../testdata/must-fail/fails-passes.hints")
	rep := Run(context.Background(), rows, problems, Options{OS: runtime.GOOS})
	var out bytes.Buffer
	if err := rep.WriteJSON(&out); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Rows, Passed, Failed, Exit int
		Summary                    string
		Results                    []struct {
			ID       string
			Status   string
			Problems []struct{ Code string }
		}
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("not one JSON document: %v\n%s", err, out.String())
	}
	if doc.Rows != 2 || doc.Passed != 1 || doc.Failed != 1 || doc.Exit != 1 || !strings.HasPrefix(doc.Summary, "FAILED: ") {
		t.Errorf("document: %+v", doc)
	}
	if len(doc.Results) != 2 || doc.Results[1].Status != "fail" || len(doc.Results[1].Problems) != 1 || doc.Results[1].Problems[0].Code != CodeFailsPassed {
		t.Errorf("results: %+v", doc.Results)
	}
}

func TestReadPins(t *testing.T) {
	good := "# comment\n\nrow-a\tno docker here\n? row-b\tdocker only on some machines\n"
	p, err := ReadPins("skips.txt", []byte(good))
	want := Pins{"row-a": {Reason: "no docker here"}, "row-b": {Reason: "docker only on some machines", Optional: true}}
	if err != nil || len(p) != 2 || p["row-a"] != want["row-a"] || p["row-b"] != want["row-b"] {
		t.Errorf("ReadPins = %v, %v", p, err)
	}
	for _, bad := range []string{"row-a no tab\n", "row-a\t\n", "\treason\n", "row-a\tx\nrow-a\ty\n", "?row-a\tx\n", "? \tx\n", "row-a\tx\n? row-a\ty\n"} {
		if _, err := ReadPins("skips.txt", []byte(bad)); err == nil || !strings.Contains(err.Error(), "skips.txt:") {
			t.Errorf("ReadPins(%q) error = %v, want one naming the file and line", bad, err)
		}
	}
}

// TestScriptEnvironment checks that a script sees the environment SPEC 7 lists and nothing else from ours.
func TestScriptEnvironment(t *testing.T) {
	t.Setenv("THROWLINE_SECRET", "must not leak")
	t.Setenv("RUSTUP_HOME", "")
	t.Setenv("CARGO_HOME", "")
	t.Setenv("HOME", t.TempDir()) // a home without .rustup or .cargo
	res := runScript(context.Background(), t.TempDir(), "sh", "env", time.Minute)
	if res.err != nil || res.exit != 0 {
		t.Fatalf("env: %v, exit %d", res.err, res.exit)
	}
	want := []string{"PATH", "HOME", "LC_ALL", "LANG", "TERM", "NO_COLOR", "GIT_CONFIG_GLOBAL", "GIT_CONFIG_NOSYSTEM", "TMPDIR"}
	shellOwn := []string{"PWD", "OLDPWD", "SHLVL", "_"}
	got := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(res.output), "\n") {
		k, v, _ := strings.Cut(line, "=")
		got[k] = v
	}
	for _, k := range want {
		if _, ok := got[k]; !ok {
			t.Errorf("script lacks %s", k)
		}
	}
	for k := range got {
		if !slices.Contains(want, k) && !slices.Contains(shellOwn, k) {
			t.Errorf("script sees %s, which replay must not pass on", k)
		}
	}
	fixed := map[string]string{"LC_ALL": "C", "LANG": "C", "TERM": "dumb", "NO_COLOR": "1", "GIT_CONFIG_GLOBAL": "/dev/null", "GIT_CONFIG_NOSYSTEM": "1", "PATH": os.Getenv("PATH")}
	for k, v := range fixed {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if !strings.HasSuffix(got["HOME"], "/home") || !strings.HasSuffix(got["TMPDIR"], "/tmp") {
		t.Errorf("HOME %q, TMPDIR %q; want the root's home/ and tmp/", got["HOME"], got["TMPDIR"])
	}
}

func TestRustEnv(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.Mkdir(filepath.Join(home, ".cargo"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RUSTUP_HOME", "")
	t.Setenv("CARGO_HOME", "")
	if got, want := rustEnv(), []string{"CARGO_HOME=" + filepath.Join(home, ".cargo")}; !slices.Equal(got, want) {
		t.Errorf("with only ~/.cargo: %q, want %q", got, want)
	}
	t.Setenv("RUSTUP_HOME", "/opt/rustup")
	t.Setenv("CARGO_HOME", "/opt/cargo")
	if got, want := rustEnv(), []string{"RUSTUP_HOME=/opt/rustup", "CARGO_HOME=/opt/cargo"}; !slices.Equal(got, want) {
		t.Errorf("when set: %q, want %q", got, want)
	}
	res := runScript(context.Background(), t.TempDir(), "sh", `printf '%s %s' "$RUSTUP_HOME" "$CARGO_HOME"`, time.Minute)
	if res.output != "/opt/rustup /opt/cargo" {
		t.Errorf("script saw %q", res.output)
	}
}

func TestScriptFolders(t *testing.T) {
	parent := t.TempDir()
	script := `[ "$(ls -A ..)" = "$(printf 'home\nscript\ntmp\nwork')" ] &&
[ "$(cd "$HOME" && pwd -P)" = "$(cd ../home && pwd -P)" ] &&
[ "$(cd "$TMPDIR" && pwd -P)" = "$(cd ../tmp && pwd -P)" ] &&
[ "$(basename "$(pwd -P)")" = work ] &&
[ -z "$(ls -A)" ] && [ -z "$(ls -A "$HOME")" ] && [ -z "$(ls -A "$TMPDIR")" ] &&
mkdir locked && chmod 000 locked`
	res := runScript(context.Background(), parent, "sh", script, time.Minute)
	if res.err != nil || res.exit != 0 {
		t.Fatalf("the folders are not a fresh root with empty work/, home/ and tmp/: exit %d, %v\n%s", res.exit, res.err, res.output)
	}
	if left, _ := os.ReadDir(parent); len(left) != 0 {
		t.Errorf("replay left %d entries behind, even with a locked folder", len(left))
	}
}

func TestScriptTimeLimit(t *testing.T) {
	start := time.Now()
	res := runScript(context.Background(), t.TempDir(), "sh", "sleep 30", 200*time.Millisecond)
	if !res.timedOut || time.Since(start) > 10*time.Second {
		t.Errorf("timedOut %v after %v", res.timedOut, time.Since(start))
	}
	start = time.Now()
	res = runScript(context.Background(), t.TempDir(), "sh", "sleep 30 &\necho started", 20*time.Second)
	if res.timedOut || res.exit != 0 || time.Since(start) > 10*time.Second || !strings.Contains(res.output, "started") {
		t.Errorf("a background child held the replay: exit %d, timedOut %v, %v", res.exit, res.timedOut, time.Since(start))
	}
}

func TestCaptureKeepsWhatTheMatcherReads(t *testing.T) {
	for _, n := range []int{0, 10, match.HalfWindow, 2 * match.HalfWindow, 2*match.HalfWindow + 1, 5 * match.HalfWindow} {
		full := make([]byte, n)
		for i := range full {
			full[i] = byte('a' + i%26)
		}
		var c capture
		for rest := full; len(rest) > 0; {
			k := min(len(rest), 7000)
			c.Write(rest[:k])
			rest = rest[k:]
		}
		if c.String() != match.Cut(string(full)) {
			t.Errorf("size %d: capture differs from match.Cut", n)
		}
	}
}

func TestDefaultTimeoutIsTwentySeconds(t *testing.T) {
	if DefaultTimeout != 20*time.Second {
		t.Errorf("DefaultTimeout = %v", DefaultTimeout)
	}
}
