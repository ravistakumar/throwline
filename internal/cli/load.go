package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/ravistakumar/throwline/internal/plural"
	"github.com/ravistakumar/throwline/internal/row"
)

// builtinDir is the folder name compiled-in row files carry in messages and in the order of preference.
const builtinDir = "hints"

// builtinFiles returns the compiled-in row files.
func (e *Env) builtinFiles() ([]row.File, error) {
	if e.Builtin == nil {
		return nil, nil
	}
	return row.FromFS(e.Builtin, builtinDir)
}

// extraFiles returns the row files in the folders named in THROWLINE_ROWS. A name that is not a
// readable folder is left out, with one line on stderr.
func (e *Env) extraFiles() []row.File {
	var files []row.File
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
		files = append(files, found...)
	}
	return files
}

// rowsForUse returns the rows why, hook, rows and show work with: the compiled-in rows, then the
// rows in the folders named in THROWLINE_ROWS. An extra file with any problem is left out, and
// stderr says why. Compiled-in rows with a problem are left out silently; lint reports them.
func (e *Env) rowsForUse() []*row.Row {
	builtin, _ := e.builtinFiles()
	extra := e.extraFiles()
	isExtra := make(map[string]bool, len(extra))
	for _, f := range extra {
		isExtra[f.Name] = true
	}
	files := append(builtin, extra...)
	rows, problems := row.Read(files)
	left := e.reportExtraProblems(files, rows, problems, isExtra)
	var out []*row.Row
	for _, r := range row.Clean(rows, problems) {
		if !left[r.File] {
			out = append(out, r)
		}
	}
	return out
}

// reportExtraProblems writes the problems of the extra files to stderr and returns the files to
// leave out. throwline lint FILE finds a problem inside one file, but not an ID that is also used
// in another file, so such a clash gets a line of its own that names where the ID is used.
func (e *Env) reportExtraProblems(files []row.File, rows []*row.Row, problems []row.Problem, extra map[string]bool) map[string]bool {
	firstUse := make(map[string]*row.Row)
	for _, r := range rows {
		if _, ok := firstUse[r.ID]; !ok && r.ID != "" {
			firstUse[r.ID] = r
		}
	}
	clashes := make(map[string][]string)
	inFile := make(map[string][]row.Problem)
	for _, p := range problems {
		if !extra[p.File] {
			continue
		}
		if f := firstUse[p.ID]; p.Code == row.CodeDupID && f != nil && f.File != p.File {
			with := "a built-in row"
			if extra[f.File] {
				with = fmt.Sprintf("the row at %s:%d", f.File, f.Line)
			}
			clashes[p.File] = append(clashes[p.File], fmt.Sprintf(
				"throwline: rename the row %s in %s; its ID clashes with %s, so the rows in %s were left out", p.ID, p.File, with, p.File))
			continue
		}
		inFile[p.File] = append(inFile[p.File], p)
	}
	left := make(map[string]bool)
	for _, f := range files {
		for _, line := range clashes[f.Name] {
			fmt.Fprintln(e.Stderr, line)
			left[f.Name] = true
		}
		if ps := inFile[f.Name]; len(ps) > 0 {
			fmt.Fprintf(e.Stderr, "throwline: run throwline lint %s and fix it; its rows were left out (%s, the first: %s)\n",
				f.Name, plural.Count(len(ps), "problem"), ps[0].Error())
			left[f.Name] = true
		}
	}
	return left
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
