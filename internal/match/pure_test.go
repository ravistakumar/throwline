package match

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// neverAllowed are packages the matcher may not depend on at all, directly or through others:
// they run programs, catch signals or reach the network.
func neverAllowed(pkg string) bool {
	return pkg == "os/exec" || pkg == "os/signal" || pkg == "net" || strings.HasPrefix(pkg, "net/") ||
		pkg == "crypto/tls" || strings.HasPrefix(pkg, "vendor/golang.org/x/net/")
}

// notImported are packages no file of the matcher's own module packages may import itself.
var notImported = map[string]bool{"syscall": true, "unsafe": true, "io/ioutil": true, "runtime": true}

// fileReading are packages that read the disk. Only internal/row/files.go may import them, and
// only its functions readers may use them.
var fileReading = map[string]bool{"os": true, "io/fs": true, "path/filepath": true}

// readers are the functions in internal/row/files.go that read files. The matcher never calls them.
var readers = map[string]bool{"FromFS": true, "FromPaths": true}

// TestPure checks that the matcher cannot run a program, use the network or read a file:
//
//  1. Its full dependency set (go list -deps) holds no os/exec, os/signal, net, package under net/,
//     or crypto/tls.
//  2. No file of the module packages it is built from (internal/match, internal/row,
//     internal/plural) imports syscall, unsafe, io/ioutil or runtime, and only
//     internal/row/files.go imports os, io/fs or path/filepath.
//  3. In internal/row those three packages are used only inside FromFS and FromPaths; no other row
//     code calls those two, and the matcher's code does not name them.
//
// os, io/fs and syscall are in the full dependency set anyway, because fmt imports os and os
// imports syscall, so the test checks who imports and uses them instead of their presence.
func TestPure(t *testing.T) {
	out := goList(t, "-deps", "-f", "{{.ImportPath}}|{{.Standard}}|{{.Dir}}|{{join .GoFiles \",\"}}", ".")
	var own int
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Split(line, "|")
		pkg, standard, dir, files := f[0], f[1] == "true", f[2], strings.Split(f[3], ",")
		if neverAllowed(pkg) {
			t.Errorf("the matcher depends on %s", pkg)
		}
		if standard {
			continue
		}
		own++
		for _, name := range files {
			checkFile(t, pkg, filepath.Join(dir, name))
		}
	}
	if own != 3 {
		t.Errorf("found %d module packages in the matcher's dependencies, want 3 (match, row, plural): the test is not looking in the right place or a package was added\n%s", own, out)
	}
}

// checkFile applies rules 2 and 3 to one source file of package pkg.
func checkFile(t *testing.T, pkg, path string) {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	inRow := strings.HasSuffix(pkg, "/internal/row")
	name := filepath.Base(path)
	reading := make(map[string]bool) // local names of the file-reading imports
	for _, imp := range parsed.Imports {
		p, _ := strconv.Unquote(imp.Path.Value)
		if notImported[p] || neverAllowed(p) {
			t.Errorf("%s imports %s", path, p)
		}
		if fileReading[p] {
			if !inRow || name != "files.go" {
				t.Errorf("%s imports %s; only internal/row/files.go may read files", path, p)
			}
			local := filepath.Base(p)
			if imp.Name != nil {
				local = imp.Name.Name
			}
			reading[local] = true
		}
	}
	for _, decl := range parsed.Decls {
		fn, _ := decl.(*ast.FuncDecl)
		inReader := fn != nil && fn.Recv == nil && readers[fn.Name.Name] && inRow
		ast.Inspect(decl, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if x, ok := n.X.(*ast.Ident); ok && reading[x.Name] && !inReader {
					t.Errorf("%s uses %s.%s outside FromFS and FromPaths", path, x.Name, n.Sel.Name)
				}
				if readers[n.Sel.Name] {
					t.Errorf("%s names %s, which reads files", path, n.Sel.Name)
				}
			case *ast.Ident:
				if readers[n.Name] && inRow && (fn == nil || n != fn.Name) {
					t.Errorf("%s calls %s, which reads files", path, n.Name)
				}
			}
			return true
		})
	}
}

// goList runs go list with args in this package's folder and returns its output.
func goList(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"list"}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return string(out)
}
