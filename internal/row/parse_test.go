package row

import (
	"slices"
	"strings"
	"testing"
)

const seedRow = `# sed: rows for failures of sed.

== sed-inplace-suffix
tool: sed
os: darwin
seen: invalid command code
cmd-re: (^|\s)-i(\s|$)
cause: BSD sed (macOS) reads the argument after -i as the backup suffix.
write: sed -i '' 's/a/b/' FILE
ref: man sed, option -i
fails:
    printf 'a\n' > f.txt
    sed -i 's/a/b/' f.txt
works:
    printf 'a\n' > f.txt
    sed -i '' 's/a/b/' f.txt
not: sed: 1: "s/a/b": unterminated substitute pattern
`

func TestParseSeedRow(t *testing.T) {
	rows, problems := Parse("hints/sed.hints", []byte(seedRow))
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	r := rows[0]
	check := func(name, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	check("ID", r.ID, "sed-inplace-suffix")
	check("File", r.File, "hints/sed.hints")
	check("Cause", r.Cause, "BSD sed (macOS) reads the argument after -i as the backup suffix.")
	check("Write", r.Write, `sed -i '' 's/a/b/' FILE`)
	check("Shell", r.Shell, "sh")
	check("Fails", r.Fails, "printf 'a\\n' > f.txt\nsed -i 's/a/b/' f.txt")
	check("Works", r.Works, "printf 'a\\n' > f.txt\nsed -i '' 's/a/b/' f.txt")
	check("FailingCommand", r.FailingCommand(), "sed -i 's/a/b/' f.txt")
	check("FixedCommand", r.FixedCommand(), "sed -i '' 's/a/b/' f.txt")
	if r.Line != 3 {
		t.Errorf("Line = %d, want 3", r.Line)
	}
	if !slices.Equal(r.Tools, []string{"sed"}) || !slices.Equal(r.OS, []string{"darwin"}) {
		t.Errorf("Tools = %q, OS = %q", r.Tools, r.OS)
	}
	if !slices.Equal(r.Seen, []string{"invalid command code"}) {
		t.Errorf("Seen = %q", r.Seen)
	}
	if len(r.CmdRe) != 1 || r.CmdRe[0].String() != `(^|\s)-i(\s|$)` {
		t.Errorf("CmdRe = %v", r.CmdRe)
	}
	if !slices.Equal(r.Refs, []string{"man sed, option -i"}) {
		t.Errorf("Refs = %q", r.Refs)
	}
	if !slices.Equal(r.Not, []string{`sed: 1: "s/a/b": unterminated substitute pattern`}) {
		t.Errorf("Not = %q", r.Not)
	}
	if !strings.HasPrefix(r.Source, "== sed-inplace-suffix\n") || !strings.HasSuffix(r.Source, "unterminated substitute pattern") {
		t.Errorf("Source = %q", r.Source)
	}
}

func TestHint(t *testing.T) {
	rows, _ := Parse("x.hints", []byte(seedRow))
	want := `hint: write: sed -i '' 's/a/b/' FILE | cause: BSD sed (macOS) reads the argument after -i as the backup suffix. [throwline sed-inplace-suffix]`
	if got := rows[0].Hint(); got != want {
		t.Errorf("Hint() =\n%s\nwant\n%s", got, want)
	}
}

func TestCovers(t *testing.T) {
	tests := []struct {
		os   []string
		goos string
		want bool
	}{
		{[]string{"any"}, "darwin", true},
		{[]string{"any"}, "linux", true},
		{[]string{"darwin"}, "darwin", true},
		{[]string{"darwin"}, "linux", false},
		{[]string{"darwin", "linux"}, "linux", true},
		{[]string{"linux"}, "", false},
	}
	for _, tt := range tests {
		r := &Row{OS: tt.os}
		if got := r.Covers(tt.goos); got != tt.want {
			t.Errorf("Covers(%q) with os %q = %v, want %v", tt.goos, tt.os, got, tt.want)
		}
	}
}

func TestBlocks(t *testing.T) {
	src := "== block-row\n" +
		"tool: sh\n" +
		"os: any\n" +
		"seen: x\n" +
		"cause: c.\n" +
		"write: w\n" +
		"fails:\n" +
		"    if true; then\n" +
		"        echo nested\n" +
		"    fi\n" +
		"\n" +
		"    printf 'a\\tb\\n'\n" +
		"    \tcat <<EOF\n" +
		"    false\n" +
		"\n" +
		"\n" +
		"works:\n" +
		"    true\n" +
		"    \n"
	rows, problems := Parse("b.hints", []byte(src))
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	wantFails := "if true; then\n    echo nested\nfi\n\nprintf 'a\\tb\\n'\n\tcat <<EOF\nfalse"
	if got := rows[0].Fails; got != wantFails {
		t.Errorf("Fails = %q, want %q", got, wantFails)
	}
	if got := rows[0].Works; got != "true" {
		t.Errorf("Works = %q, want %q", got, "true")
	}
	if got := rows[0].FailingCommand(); got != "false" {
		t.Errorf("FailingCommand = %q", got)
	}
}

func TestPrograms(t *testing.T) {
	tests := []struct {
		name, lines string
		want        []string
	}{
		{"tools and the shell when there are no needs", "tool: sed\ntool: gsed\ntool: shell\nshell: bash\n", []string{"sed", "gsed", "bash"}},
		{"the default shell", "tool: sed\n", []string{"sed", "sh"}},
		{"needs replace the tools", "tool: python\ntool: python3\nneeds: python3\n", []string{"python3", "sh"}},
		{"the shell is always needed", "tool: sed\nshell: zsh\nneeds: git\nneeds: git\n", []string{"git", "zsh"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := strings.Replace(seedRow, "tool: sed\n", tt.lines, 1)
			rows, problems := Parse("p.hints", []byte(src))
			if len(problems) != 0 {
				t.Fatalf("problems: %v", problems)
			}
			if got := rows[0].Programs(); !slices.Equal(got, tt.want) {
				t.Errorf("Programs() = %q, want %q", got, tt.want)
			}
		})
	}
}

// valid is a complete row; the problem cases below change one thing in it.
const valid = `== good-row
tool: cat
os: any
seen: No such file or directory
cause: The file does not exist.
write: create FILE first
fails:
    cat missing.txt
works:
    : > missing.txt
    cat missing.txt
`

func TestParseProblems(t *testing.T) {
	long := strings.Repeat("x", 150)
	tests := []struct {
		name string
		src  string
		code string
		line int
	}{
		{"unknown key", strings.Replace(valid, "os: any", "os: any\ncolour: red", 1), CodeKey, 4},
		{"key before any row", "tool: cat\n" + valid, CodeOrphan, 1},
		{"tab indentation in block", strings.Replace(valid, "    cat missing.txt\nworks", "\tcat missing.txt\nworks", 1), CodeTab, 8},
		{"tab before a key", strings.Replace(valid, "os: any", "\tos: any", 1), CodeTab, 3},
		{"two-space indentation", strings.Replace(valid, "    cat missing.txt\nworks", "  cat missing.txt\nworks", 1), CodeIndent, 8},
		{"duplicate single key", strings.Replace(valid, "os: any", "os: any\nos: linux", 1), CodeDupKey, 4},
		{"duplicate block", valid + "fails:\n    false\n", CodeDupKey, 12},
		{"bad id", strings.Replace(valid, "good-row", "Good_Row", 1), CodeID, 1},
		{"id too long", strings.Replace(valid, "good-row", strings.Repeat("a", 49), 1), CodeID, 1},
		{"header without space", strings.Replace(valid, "== good-row", "==good-row", 1), CodeSyntax, 1},
		{"line that is not a key", strings.Replace(valid, "os: any", "os any", 1), CodeSyntax, 3},
		{"no space after colon", strings.Replace(valid, "os: any", "os:any", 1), CodeSyntax, 3},
		{"missing write", strings.Replace(valid, "write: create FILE first\n", "", 1), CodeMissing, 1},
		{"missing works", strings.Replace(valid, "works:\n    : > missing.txt\n    cat missing.txt\n", "", 1), CodeMissing, 1},
		{"no seen", strings.Replace(valid, "seen: No such file or directory\n", "", 1), CodeNoSeen, 1},
		{"bad os", strings.Replace(valid, "os: any", "os: macos", 1), CodeOS, 3},
		{"any with another os", strings.Replace(valid, "os: any", "os: any linux", 1), CodeOS, 3},
		{"bad shell", strings.Replace(valid, "os: any", "os: any\nshell: fish", 1), CodeShell, 4},
		{"bad seen-re", strings.Replace(valid, "os: any", "os: any\nseen-re: (", 1), CodeRegex, 4},
		{"bad cmd-re", strings.Replace(valid, "os: any", "os: any\ncmd-re: [a-", 1), CodeRegex, 4},
		{"over budget", strings.Replace(valid, "The file does not exist.", long, 1), CodeBudget, 6},
		{"control character in cause", strings.Replace(valid, "does not", "does\x07not", 1), CodeText, 5},
		{"tab in write", strings.Replace(valid, "create FILE", "create\tFILE", 1), CodeText, 6},
		{"inline fails", strings.Replace(valid, "fails:\n    cat missing.txt\n", "fails: cat missing.txt\n", 1), CodeBlock, 7},
		{"cause as a block", strings.Replace(valid, "cause: The file does not exist.\n", "cause:\n    The file does not exist.\n", 1), CodeBlock, 5},
		{"empty block", strings.Replace(valid, "fails:\n    cat missing.txt\n", "fails:\n\n", 1), CodeEmpty, 7},
		{"empty value", strings.Replace(valid, "seen: No such file or directory", "seen: ", 1), CodeEmpty, 4},
		{"trailing space", strings.Replace(valid, "seen: No such file or directory", "seen: No such file ", 1), CodeSpace, 4},
		{"tool with a space", strings.Replace(valid, "tool: cat", "tool: cat dog", 1), CodeProgram, 2},
		{"tool with a slash", strings.Replace(valid, "tool: cat", "tool: /bin/cat", 1), CodeProgram, 2},
		{"crlf line ends", strings.ReplaceAll(valid, "\n", "\r\n"), CodeCRLF, 1},
		{"invalid utf-8", strings.Replace(valid, "does not", "does \xff not", 1), CodeUTF8, 5},
		{"indented line outside a block", strings.Replace(valid, "os: any", "    os: any", 1), CodeIndent, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, problems := Parse("t.hints", []byte(tt.src))
			for _, p := range problems {
				if p.Code == tt.code && p.Line == tt.line {
					return
				}
			}
			t.Errorf("want %s at line %d; got %v", tt.code, tt.line, problems)
		})
	}
}

func TestValidRowHasNoProblems(t *testing.T) {
	rows, problems := Parse("t.hints", []byte(valid))
	if len(problems) != 0 || len(rows) != 1 {
		t.Fatalf("rows %d, problems %v", len(rows), problems)
	}
}

func TestProblemMessage(t *testing.T) {
	src := strings.Replace(valid, "The file does not exist.", strings.Repeat("x", 150), 1)
	_, problems := Parse("hints/cat.hints", []byte(src))
	if len(problems) != 1 {
		t.Fatalf("problems: %v", problems)
	}
	msg := problems[0].Error()
	first, _, _ := strings.Cut(msg, ". ")
	for _, want := range []string{"hints/cat.hints:6:", "good-row", "shorten"} {
		if !strings.Contains(first, want) {
			t.Errorf("first sentence of %q lacks %q", msg, want)
		}
	}
	if !strings.HasSuffix(msg, "["+CodeBudget+"]") {
		t.Errorf("message %q does not end with its code", msg)
	}
}

func TestCommentsAndBlankLinesBetweenRows(t *testing.T) {
	two := valid + "\n# a comment\n\n" + strings.Replace(valid, "good-row", "second-row", 1)
	rows, problems := Parse("t.hints", []byte(two))
	if len(problems) != 0 || len(rows) != 2 {
		t.Fatalf("rows %d, problems %v", len(rows), problems)
	}
	if rows[1].ID != "second-row" || rows[1].Line != 15 {
		t.Errorf("second row = %s at line %d", rows[1].ID, rows[1].Line)
	}
	if strings.Contains(rows[0].Source, "# a comment") {
		t.Errorf("first row's source took the comment after it: %q", rows[0].Source)
	}
}
