package row

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
)

// File is the name and contents of one row file.
type File struct {
	Name string
	Data []byte
}

// Read parses each file in order and lints all their rows together (see Lint for private).
// Problems come sorted by file, in the order given, then by line.
func Read(files []File, private []string) ([]*Row, []Problem) {
	var rows []*Row
	var problems []Problem
	order := make(map[string]int, len(files))
	for i, f := range files {
		if _, ok := order[f.Name]; !ok {
			order[f.Name] = i
		}
		r, p := Parse(f.Name, f.Data)
		rows = append(rows, r...)
		problems = append(problems, p...)
	}
	problems = append(problems, Lint(rows, private)...)
	sort.SliceStable(problems, func(i, j int) bool {
		a, b := problems[i], problems[j]
		if order[a.File] != order[b.File] {
			return order[a.File] < order[b.File]
		}
		return a.Line < b.Line
	})
	return rows, problems
}

// FromFS returns the *.hints files at the top of fsys, sorted by name. Each is named dir/name.
func FromFS(fsys fs.FS, dir string) ([]File, error) {
	names, err := fs.Glob(fsys, "*.hints")
	if err != nil {
		return nil, err
	}
	files := make([]File, 0, len(names))
	for _, n := range names {
		data, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Name: path.Join(dir, n), Data: data})
	}
	return files, nil
}

// FromPaths reads the named files, and every *.hints file directly inside each named directory
// (sorted by name). Files are named by the path given.
func FromPaths(paths []string) ([]File, error) {
	var files []File
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		names := []string{p}
		if info.IsDir() {
			if names, err = filepath.Glob(filepath.Join(p, "*.hints")); err != nil {
				return nil, err
			}
		}
		for _, n := range names {
			data, err := os.ReadFile(n)
			if err != nil {
				return nil, err
			}
			files = append(files, File{Name: n, Data: data})
		}
	}
	return files, nil
}
