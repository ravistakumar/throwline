package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeRows writes one row file named name in a new folder and returns the folder.
func writeRows(t *testing.T, name, data string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// extraRow is a valid row; its ID is replaced to make clashes.
const extraRow = "== extra-cat-dir\ntool: cat\nos: any\nseen: Is a directory\ncause: c.\nwrite: cat FILE, not DIR\nfails:\n    cat .\nworks:\n    true\n"

// TestExtraRowClashesWithABuiltinRow: lint of the extra file alone finds nothing, so the message
// must name the clash instead of sending the reader to lint.
func TestExtraRowClashesWithABuiltinRow(t *testing.T) {
	dir := writeRows(t, "mine.hints", strings.Replace(extraRow, "extra-cat-dir", "control-cat-missing", 1))
	file := filepath.Join(dir, "mine.hints")
	if r := run(t, "", "lint", file); r.code != 0 {
		t.Fatalf("lint of the file alone: exit %d\n%s", r.code, r.all)
	}
	r := runEnv(t, catOutput, map[string]string{"THROWLINE_ROWS": dir}, "why", "--cmd", "cat missing.txt")
	want := "throwline: rename the row control-cat-missing in " + file + "; its ID clashes with a built-in row, so the rows in " + file + " were left out\n"
	if r.stderr != want {
		t.Errorf("stderr %q\nwant   %q", r.stderr, want)
	}
	if r.code != 0 || r.stdout != controlHint+"\n" {
		t.Errorf("the built-in row must still answer: exit %d, %q", r.code, r.stdout)
	}
}

// TestExtraRowsClashWithEachOther: two extra files with the same ID; the second is left out, and
// the message names where the ID is used first.
func TestExtraRowsClashWithEachOther(t *testing.T) {
	a := writeRows(t, "a.hints", extraRow)
	b := writeRows(t, "b.hints", extraRow)
	r := runEnv(t, "cat: .: Is a directory\n", map[string]string{"THROWLINE_ROWS": a + ":" + b}, "why", "--cmd", "cat .")
	fileA, fileB := filepath.Join(a, "a.hints"), filepath.Join(b, "b.hints")
	want := "throwline: rename the row extra-cat-dir in " + fileB + "; its ID clashes with the row at " + fileA + ":1, so the rows in " + fileB + " were left out\n"
	if r.stderr != want {
		t.Errorf("stderr %q\nwant   %q", r.stderr, want)
	}
	if !strings.Contains(r.stdout, "[throwline extra-cat-dir]") {
		t.Errorf("the first file's row must still answer: %q", r.stdout)
	}
}

// TestExtraFileWithTwoKindsOfProblem: a clash and a problem inside the file give one line each.
func TestExtraFileWithTwoKindsOfProblem(t *testing.T) {
	data := strings.Replace(extraRow, "extra-cat-dir", "control-cat-missing", 1) +
		strings.Replace(extraRow, "extra-cat-dir", "extra-two", 1) + "colour: red\n"
	dir := writeRows(t, "mine.hints", data)
	r := runEnv(t, "", map[string]string{"THROWLINE_ROWS": dir}, "rows")
	lines := strings.Split(strings.TrimSpace(r.stderr), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "clashes with a built-in row") ||
		!strings.Contains(lines[1], "run throwline lint "+filepath.Join(dir, "mine.hints")) || !strings.Contains(lines[1], "(1 problem, the first: ") {
		t.Errorf("stderr:\n%s", r.stderr)
	}
	if strings.Contains(r.stdout, "extra-two") {
		t.Error("a row file with a problem was used")
	}
}
