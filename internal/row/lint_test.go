package row

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLintDuplicateIDAcrossFiles(t *testing.T) {
	rows, problems := Read([]File{
		{Name: "hints/a.hints", Data: []byte(valid)},
		{Name: "hints/b.hints", Data: []byte(valid)},
	}, nil)
	if len(rows) != 2 {
		t.Fatalf("got %d rows", len(rows))
	}
	if len(problems) != 1 {
		t.Fatalf("problems: %v", problems)
	}
	p := problems[0]
	if p.Code != CodeDupID || p.File != "hints/b.hints" || p.Line != 1 || !strings.Contains(p.Msg, "hints/a.hints:1") {
		t.Errorf("got %v", p)
	}
	if clean := Clean(rows, problems); len(clean) != 1 || clean[0].File != "hints/a.hints" {
		t.Errorf("Clean kept %v", clean)
	}
}

func TestLintPrivacy(t *testing.T) {
	// The private texts are put together at run time, so that this file holds no home path or
	// e-mail address itself.
	at := "@"
	tests := []struct {
		name    string
		line    string
		private []string
		bad     bool
	}{
		{"mac home path", "seen: cannot open /" + "Users/someone/x", nil, true},
		{"linux home path", "ref: see /" + "home/someone/notes", nil, true},
		{"relative path", "seen: cannot open ./x", nil, false},
		{"e-mail address", "ref: write to someone" + at + "mail.example.co", nil, true},
		{"e-mail at example.com", "ref: write to someone" + at + "example.com", nil, false},
		{"git ssh address", "not: git" + at + "github.com: Permission denied (publickey)", nil, true},
		{"package version is no e-mail", "not: npm error left-pad@1.3.0 not found", nil, false},
		{"user name as a word", "not: drwxr-xr-x  2 Someone  staff", []string{"someone"}, true},
		{"user name inside a word", "not: somebody wrote it", []string{"some"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := strings.Replace(valid, "os: any\n", "os: any\n"+tt.line+"\n", 1)
			rows, problems := Parse("t.hints", []byte(src))
			if len(problems) != 0 {
				t.Fatalf("parse problems: %v", problems)
			}
			got := Lint(rows, tt.private)
			if tt.bad && (len(got) != 1 || got[0].Code != CodePrivate || got[0].Line != 4) {
				t.Errorf("want one %s at line 4, got %v", CodePrivate, got)
			}
			if !tt.bad && len(got) != 0 {
				t.Errorf("want no problem, got %v", got)
			}
		})
	}
}

func TestReadSortsProblemsByFileThenLine(t *testing.T) {
	bad := strings.Replace(valid, "os: any", "os: macos", 1)
	_, problems := Read([]File{
		{Name: "z.hints", Data: []byte(bad)},
		{Name: "a.hints", Data: []byte(strings.Replace(bad, "good-row", "other-row", 1))},
	}, nil)
	if len(problems) != 2 || problems[0].File != "z.hints" || problems[1].File != "a.hints" {
		t.Errorf("problems not in file order: %v", problems)
	}
}

func TestFromFSAndFromPaths(t *testing.T) {
	fsys := fstest.MapFS{
		"b.hints":   {Data: []byte("# b\n")},
		"a.hints":   {Data: []byte("# a\n")},
		"notes.txt": {Data: []byte("not a row file")},
	}
	files, err := FromFS(fsys, "hints")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files[0].Name != "hints/a.hints" || files[1].Name != "hints/b.hints" {
		t.Errorf("FromFS = %v", files)
	}

	dir := t.TempDir()
	for name, data := range map[string]string{"y.hints": "# y\n", "x.hints": "# x\n", "readme.md": "# r\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err = FromPaths([]string{dir, filepath.Join(dir, "readme.md")})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, filepath.Base(f.Name))
	}
	if got := strings.Join(names, " "); got != "x.hints y.hints readme.md" {
		t.Errorf("FromPaths read %s", got)
	}
	if _, err := FromPaths([]string{filepath.Join(dir, "missing")}); err == nil {
		t.Error("FromPaths of a missing path gave no error")
	}
}
