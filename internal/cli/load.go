package cli

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/ravistakumar/throwline/internal/row"
)

// builtinDir is the folder name compiled-in row files carry in messages and in the order of preference.
const builtinDir = "hints"

// genericAccounts are login names shared by many machines, so they are no one's private name.
var genericAccounts = map[string]bool{
	"root": true, "runner": true, "admin": true, "user": true, "ubuntu": true, "debian": true,
	"vagrant": true, "nobody": true, "build": true, "builder": true, "ci": true, "docker": true,
	"node": true, "app": true, "ec2-user": true, "codespace": true, "vscode": true, "gitpod": true,
}

// privateWords returns the local login name, which no row may hold, unless it is a generic one.
func (e *Env) privateWords() []string {
	var out []string
	for _, k := range []string{"USER", "LOGNAME"} {
		name := e.Getenv(k)
		if len(name) >= 3 && !genericAccounts[strings.ToLower(name)] && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// builtinFiles returns the compiled-in row files.
func (e *Env) builtinFiles() ([]row.File, error) {
	if e.Builtin == nil {
		return nil, nil
	}
	return row.FromFS(e.Builtin, builtinDir)
}

// rowsForUse returns the rows why, hook, rows and show work with: the compiled-in rows, then the
// rows in the folders named in THROWLINE_ROWS. An extra file with any problem is left out, with
// one line on stderr. Compiled-in rows with a problem are left out silently; lint reports them.
func (e *Env) rowsForUse() []*row.Row {
	files, _ := e.builtinFiles()
	extra := make(map[string]bool)
	for _, dir := range strings.Split(e.Getenv("THROWLINE_ROWS"), ":") {
		if dir == "" {
			continue
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			fmt.Fprintf(e.Stderr, "throwline: name folders in THROWLINE_ROWS; %q is not a folder, so it was left out\n", dir)
			continue
		}
		found, err := row.FromPaths([]string{dir})
		if err != nil {
			fmt.Fprintf(e.Stderr, "throwline: fix the folder %q in THROWLINE_ROWS; %v, so it was left out\n", dir, err)
			continue
		}
		for _, f := range found {
			extra[f.Name] = true
		}
		files = append(files, found...)
	}
	rows, problems := row.Read(files, e.privateWords())
	count := make(map[string]int)
	first := make(map[string]row.Problem)
	for _, p := range problems {
		if extra[p.File] {
			if count[p.File] == 0 {
				first[p.File] = p
			}
			count[p.File]++
		}
	}
	for _, f := range files {
		if n := count[f.Name]; n > 0 {
			fmt.Fprintf(e.Stderr, "throwline: run throwline lint %s and fix it; its rows were left out (%d problems, the first: %s)\n", f.Name, n, first[f.Name].Error())
		}
	}
	var out []*row.Row
	for _, r := range row.Clean(rows, problems) {
		if count[r.File] == 0 {
			out = append(out, r)
		}
	}
	return out
}

// findRow returns the row with the given ID, or nil.
func findRow(rows []*row.Row, id string) *row.Row {
	for _, r := range rows {
		if r.ID == id {
			return r
		}
	}
	return nil
}
