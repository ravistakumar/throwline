package match

import (
	"go/parser"
	"go/token"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ravistakumar/throwline/internal/row"
)

// The real output of `sed -i 's/a/b/' f.txt` on macOS: the message has a line break inside it.
const macSedOutput = "sed: 1: \"f.txt\n\": invalid command code f\n"

const sedRow = `== sed-inplace-suffix
tool: sed
os: darwin
seen: invalid command code
cmd-re: (^|\s)-i(\s|$)
cause: BSD sed (macOS) reads the argument after -i as the backup suffix.
write: sed -i '' 's/a/b/' FILE
fails:
    printf 'a\n' > f.txt
    sed -i 's/a/b/' f.txt
works:
    printf 'a\n' > f.txt
    sed -i '' 's/a/b/' f.txt
`

// tableRows is a small table built to test the order of preference.
const tableRows = `== cat-missing
tool: cat
os: any
seen: No such file or directory
cause: c.
write: w
fails:
    cat x
works:
    true

== cat-missing-dir
tool: cat
os: any
seen: No such file or directory
seen: dir/
cause: c.
write: w
fails:
    cat dir/x
works:
    true

== cat-missing-flag
tool: cat
os: any
seen: No such
cmd-re: -n
cause: c.
write: w
fails:
    cat -n x
works:
    true

== shell-not-found
tool: shell
os: any
seen-re: command not found|not found
cause: c.
write: w
fails:
    nosuchprogram
works:
    true

== cat-missing-again
tool: cat
os: linux
seen: No such file or directory
cause: c.
write: w
fails:
    cat x
works:
    true
`

func mustRows(t *testing.T, name, src string) []*row.Row {
	t.Helper()
	rows, problems := row.Parse(name, []byte(src))
	if len(problems) != 0 {
		t.Fatalf("fixture rows have problems: %v", problems)
	}
	return rows
}

func id(r *row.Row) string {
	if r == nil {
		return ""
	}
	return r.ID
}

func TestMatch(t *testing.T) {
	rows := append(mustRows(t, "hints/sed.hints", sedRow), mustRows(t, "hints/table.hints", tableRows)...)
	sedCmd := "sed -i 's/a/b/' f.txt"
	tests := []struct {
		name string
		in   Input
		want string
	}{
		{"macOS sed output with a line break", Input{Command: sedCmd, Output: macSedOutput, Exit: 1, ExitKnown: true, OS: "darwin"}, "sed-inplace-suffix"},
		{"exit status unknown", Input{Command: sedCmd, Output: macSedOutput, OS: "darwin"}, "sed-inplace-suffix"},
		{"exit 0 gives no hint", Input{Command: sedCmd, Output: macSedOutput, Exit: 0, ExitKnown: true, OS: "darwin"}, ""},
		{"wrong os", Input{Command: sedCmd, Output: macSedOutput, Exit: 1, ExitKnown: true, OS: "linux"}, ""},
		{"unknown command and a row with cmd-re", Input{Output: macSedOutput, Exit: 1, ExitKnown: true, OS: "darwin"}, ""},
		{"cmd-re does not match", Input{Command: "sed 's/a/b/' f.txt", Output: macSedOutput, Exit: 1, ExitKnown: true, OS: "darwin"}, ""},
		{"tool is not a command word", Input{Command: "gsed -i 's/a/b/' f.txt", Output: macSedOutput, Exit: 1, ExitKnown: true, OS: "darwin"}, ""},
		{"tool behind a path and an assignment", Input{Command: "LC_ALL=C /usr/bin/sed -i 's/a/b/' f.txt", Output: macSedOutput, Exit: 1, ExitKnown: true, OS: "darwin"}, "sed-inplace-suffix"},
		{"near miss output", Input{Command: sedCmd, Output: `sed: 1: "s/a/b": unterminated substitute pattern`, Exit: 1, ExitKnown: true, OS: "darwin"}, ""},
		{"no output", Input{Command: sedCmd, Exit: 1, ExitKnown: true, OS: "darwin"}, ""},
		{"cmd-re row before rows without", Input{Command: "cat -n dir/x", Output: "cat: dir/x: No such file or directory", Exit: 1, ExitKnown: true, OS: "darwin"}, "cat-missing-flag"},
		{"longer seen texts first", Input{Command: "cat dir/x", Output: "cat: dir/x: No such file or directory", Exit: 1, ExitKnown: true, OS: "darwin"}, "cat-missing-dir"},
		{"then row order", Input{Command: "cat x", Output: "cat: x: No such file or directory", Exit: 1, ExitKnown: true, OS: "linux"}, "cat-missing"},
		{"unknown command keeps rows without cmd-re", Input{Output: "cat: x: No such file or directory", Exit: 1, ExitKnown: true, OS: "darwin"}, "cat-missing"},
		{"shell rows ignore command words", Input{Command: "nosuchprogram --flag", Output: "zsh: command not found: nosuchprogram", Exit: 127, ExitKnown: true, OS: "darwin"}, "shell-not-found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := id(Match(rows, tt.in)); got != tt.want {
				t.Errorf("Match = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMatchFileOrder(t *testing.T) {
	one := `== in-b
tool: cat
os: any
seen: oops
cause: c.
write: w
fails:
    cat x
works:
    true
`
	b := mustRows(t, "hints/b.hints", one)
	a := mustRows(t, "hints/a.hints", strings.Replace(one, "in-b", "in-a", 1))
	in := Input{Command: "cat x", Output: "oops", OS: "linux"}
	if got := id(Match(append(b, a...), in)); got != "in-a" {
		t.Errorf("Match = %q, want the row from the first file name", got)
	}
}

func TestOutputWindow(t *testing.T) {
	rows := mustRows(t, "hints/table.hints", tableRows)
	pad := strings.Repeat("x", 40<<10)
	in := Input{Command: "cat x", OS: "linux", Exit: 1, ExitKnown: true}

	in.Output = pad + "cat: x: No such file or directory" + pad
	if got := id(Match(rows, in)); got != "" {
		t.Errorf("text outside the window matched %q", got)
	}
	in.Output = pad + pad + "cat: x: No such file or directory"
	if got := id(Match(rows, in)); got != "cat-missing" {
		t.Errorf("text in the last 32 KiB: Match = %q", got)
	}
}

func TestCut(t *testing.T) {
	short := strings.Repeat("a", 2*HalfWindow)
	if Cut(short) != short {
		t.Error("Cut changed output of exactly 64 KiB")
	}
	long := strings.Repeat("h", HalfWindow) + strings.Repeat("m", 10) + strings.Repeat("t", HalfWindow)
	want := strings.Repeat("h", HalfWindow) + "\n" + strings.Repeat("t", HalfWindow)
	if got := Cut(long); got != want {
		t.Errorf("Cut kept %d bytes, want the first and last 32 KiB with a newline between", len(got))
	}
	if Cut(Cut(long)) != Cut(long) {
		t.Error("Cut is not idempotent")
	}
}

func TestWords(t *testing.T) {
	tests := []struct{ cmd, want string }{
		{"sed -i x", "sed -i x"},
		{"LC_ALL=C /usr/bin/sed -i x", "sed -i x"},
		{"cd dir && FOO=1 BAR=2 make all", "cd dir make all"},
		{"(cd x; git status)|grep -q y", "cd x git status grep -q y"},
		{`echo "$(git rev-parse HEAD)"`, "echo $ git rev-parse HEAD"},
		{"'./run.sh' a", "run.sh a"},
		{"make CC=/usr/bin/gcc", "make gcc"},
		{"true\nPATH=/x/sed ls", "true ls"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := strings.Join(Words(tt.cmd), " "); got != tt.want {
			t.Errorf("Words(%q) = %q, want %q", tt.cmd, got, tt.want)
		}
	}
}

func TestExplain(t *testing.T) {
	rows := mustRows(t, "hints/sed.hints", sedRow)
	in := Input{Command: "sed -i 's/a/b/' f.txt", Output: "something else", Exit: 1, ExitKnown: true, OS: "darwin"}
	if got := Explain(rows[0], in); !strings.Contains(got, `"invalid command code"`) {
		t.Errorf("Explain = %q, want it to name the missing seen text", got)
	}
	in.Output = macSedOutput
	if got := Explain(rows[0], in); got != "" {
		t.Errorf("Explain = %q for a fitting row", got)
	}
}

// TestProperties checks, over many random inputs, that the matcher gives one row or none, gives none on
// exit 0, gives the first candidate, and does not depend on the order of the rows it is given.
func TestProperties(t *testing.T) {
	rows := append(mustRows(t, "hints/sed.hints", sedRow), mustRows(t, "hints/table.hints", tableRows)...)
	pieces := []string{"No such file or directory", "dir/", "No such", "invalid command code", "not found",
		"command not found", "\n", "sed: 1: ", "ok", "error: ", "x"}
	cmds := []string{"", "cat x", "cat -n dir/x", "sed -i 's/a/b/' f.txt", "nosuchprogram", "LC_ALL=C cat -n y", "echo hi"}
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range 5000 {
		var out strings.Builder
		for range rng.IntN(5) {
			out.WriteString(pieces[rng.IntN(len(pieces))])
		}
		in := Input{
			Command:   cmds[rng.IntN(len(cmds))],
			Output:    out.String(),
			Exit:      rng.IntN(3),
			ExitKnown: rng.IntN(2) == 0,
			OS:        []string{"darwin", "linux"}[rng.IntN(2)],
		}
		got := Match(rows, in)
		cands := Candidates(rows, in)
		if in.ExitKnown && in.Exit == 0 && (got != nil || len(cands) != 0) {
			t.Fatalf("case %d: exit 0 gave %q", i, id(got))
		}
		if (got == nil) != (len(cands) == 0) || (got != nil && got != cands[0]) {
			t.Fatalf("case %d: Match = %q, candidates %d", i, id(got), len(cands))
		}
		if got != nil && Explain(got, in) != "" {
			t.Fatalf("case %d: chose %q but Explain says %q", i, got.ID, Explain(got, in))
		}
		shuffled := slices.Clone(rows)
		rng.Shuffle(len(shuffled), func(a, b int) { shuffled[a], shuffled[b] = shuffled[b], shuffled[a] })
		if again := Match(shuffled, in); again != got {
			t.Fatalf("case %d: order of rows changed the result from %q to %q", i, id(got), id(again))
		}
	}
}

// TestPure checks that the matcher's own code cannot touch files, processes, the network or the environment.
func TestPure(t *testing.T) {
	banned := []string{"os", "os/exec", "io/fs", "io/ioutil", "net", "net/http", "syscall", "unsafe", "runtime"}
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range parsed.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if slices.Contains(banned, path) {
				t.Errorf("%s imports %s; the matcher must stay pure", f, path)
			}
		}
	}
	if len(files) < 2 {
		t.Fatalf("found %d source files; the test is not looking in the right place", len(files))
	}
}
