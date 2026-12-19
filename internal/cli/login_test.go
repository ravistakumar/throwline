package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// gitRow names git in every field, so a check that treated the login name git as private would
// drop it.
const gitRow = `== git-not-a-repo
tool: git
os: any
seen: not a git repository
cause: git runs only inside a git repository.
write: git init first, or cd into the repository
fails:
    git status
works:
    git init -q && git status
`

// TestLoginNameChangesNothing runs why and lint as the login names git and runner and wants the
// same output and exit status from both: what throwline says must not depend on who runs it.
func TestLoginNameChangesNothing(t *testing.T) {
	realRows, _ := filepath.Abs("../../hints")
	cases := []struct {
		name    string
		builtin fs.FS
		stdin   string
		args    []string
	}{
		{"why on a row that names git", fstest.MapFS{"git.hints": {Data: []byte(gitRow)}},
			"fatal: not a git repository (or any of the parent directories): .git\n",
			[]string{"why", "--cmd", "git status", "--exit", "128"}},
		{"lint of a row that names git", fstest.MapFS{"git.hints": {Data: []byte(gitRow)}}, "", []string{"lint"}},
		{"lint of the real rows", os.DirFS(realRows), "", []string{"lint"}},
	}
	logins := []map[string]string{
		{"USER": "git", "LOGNAME": "git"},
		{"USER": "runner", "LOGNAME": "runner"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got []*result
			for _, env := range logins {
				e, res, done := testEnv(c.stdin, env)
				e.Builtin = c.builtin
				res.code = Main(c.args, e)
				got = append(got, done())
			}
			git, runner := got[0], got[1]
			if git.code != runner.code || git.all != runner.all {
				t.Errorf("as git: exit %d\n%s\nas runner: exit %d\n%s", git.code, git.all, runner.code, runner.all)
			}
			if c.args[0] == "why" && (git.code != exitOK || lastLine(git.stdout) == "") {
				t.Errorf("why as git: exit %d, %q", git.code, git.all)
			}
			// The real rows are only compared: other changes may make them fail lint for both.
			if c.args[0] == "lint" && c.name != "lint of the real rows" && git.code != exitOK {
				t.Errorf("lint as git: exit %d\n%s", git.code, git.all)
			}
		})
	}
}
