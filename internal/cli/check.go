package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/ravistakumar/throwline/internal/gen"
	"github.com/ravistakumar/throwline/internal/plural"
	"github.com/ravistakumar/throwline/internal/replay"
	"github.com/ravistakumar/throwline/internal/row"
)

// readRows reads the row files named in paths, or the compiled-in ones when paths is empty, and
// lints them together. A path that cannot be read, or that holds no row file, is a usage error.
func (e *Env) readRows(name string, paths []string) ([]*row.Row, []row.Problem, int, bool) {
	var files []row.File
	var err error
	if len(paths) == 0 {
		files, err = e.builtinFiles()
	} else {
		files, err = row.FromPaths(paths)
	}
	if err != nil {
		return nil, nil, e.usageError(name, "name .hints files, or folders that hold them; %v", err), false
	}
	if len(files) == 0 {
		return nil, nil, e.usageError(name, "name .hints files, or folders that hold them; %v holds none", paths), false
	}
	rows, problems := row.Read(files)
	return rows, problems, 0, true
}

// lint checks row files. Exit: 0 clean; 1 a row is wrong; 2 usage.
func lint(e *Env, args []string) int {
	fs := flags("lint")
	pos, code, done := e.parseOrRefuse("lint", fs, args)
	if done {
		return code
	}
	rows, problems, code, ok := e.readRows("lint", pos)
	if !ok {
		return code
	}
	for _, p := range problems {
		fmt.Fprintln(e.Stdout, p.Error())
	}
	files := make(map[string]bool)
	for _, r := range rows {
		files[r.File] = true
	}
	summary := fmt.Sprintf("lint: %s in %s, %s", plural.Count(len(rows), "row"), plural.Count(len(files), "file"), plural.Count(len(problems), "problem"))
	if len(problems) > 0 {
		fmt.Fprintln(e.Stdout, "FAILED: "+summary)
		return exitNo
	}
	fmt.Fprintln(e.Stdout, summary)
	return exitOK
}

// replayCmd proves rows on this machine. Exit: 0 all passed and the skips agree with the pins;
// 1 a row is wrong; 2 usage; 3 could not tell.
func replayCmd(e *Env, args []string) int {
	fs := flags("replay")
	skips := fs.String("skips", "", "the pin file: \"ID<TAB>reason\" for a row that must skip, \"? ID<TAB>reason\" for one that may (default replay/skips-OS.txt when it exists)")
	only := fs.String("only", "", "replay only the row with this ID")
	asJSON := fs.Bool("json", false, "print the report as one JSON document")
	pos, code, done := e.parseOrRefuse("replay", fs, args)
	if done {
		return code
	}
	pinFile := *skips
	if pinFile == "" {
		pinFile = filepath.Join("replay", "skips-"+e.GOOS+".txt")
	}
	pins := replay.Pins{}
	data, err := os.ReadFile(pinFile)
	switch {
	case err == nil:
		if pins, err = replay.ReadPins(pinFile, data); err != nil {
			return e.usageError("replay", "%v", err)
		}
	case *skips != "" || !errors.Is(err, os.ErrNotExist):
		return e.usageError("replay", "name a pin file that exists with --skips; %v", err)
	}
	rows, problems, code, ok := e.readRows("replay", pos)
	if !ok {
		return code
	}
	if *only != "" && findRow(rows, *only) == nil {
		return e.usageError("replay", "name a row ID with --only; run throwline rows to list them; no row has the ID %q", *only)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	rep := replay.Run(ctx, rows, problems, replay.Options{
		OS:      e.GOOS,
		Pins:    pins,
		PinFile: pinFile,
		Only:    *only,
		Full:    len(pos) == 0 && *only == "",
	})
	if ctx.Err() != nil {
		fmt.Fprintln(e.Stderr, "throwline replay: run it again to the end; it was interrupted")
		fmt.Fprintln(e.Stdout, "FAILED: replay: interrupted")
		return exitUnsure
	}
	if *asJSON {
		if err := rep.WriteJSON(e.Stdout); err != nil {
			return e.usageError("replay", "%v", err)
		}
	} else {
		rep.WriteText(e.Stdout)
	}
	return rep.Exit()
}

// genCmd writes the files made from the compiled-in rows under DIR, or checks them.
// Exit: 0 written or current; 1 stale, or a compiled-in row is wrong; 2 usage.
func genCmd(e *Env, args []string) int {
	fs := flags("gen")
	out := fs.String("out", "", "the repository root to write under")
	check := fs.Bool("check", false, "write nothing; fail when a file is missing or differs")
	pos, code, done := e.parseOrRefuse("gen", fs, args)
	if done {
		return code
	}
	if *out == "" || len(pos) > 0 {
		return e.usageError("gen", "name the repository root with --out, as in throwline gen --out .")
	}
	rows, problems, code, ok := e.readRows("gen", nil)
	if !ok {
		return code
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(e.Stderr, p.Error())
		}
		fmt.Fprintf(e.Stderr, "FAILED: gen: fix the rows first (throwline lint); %s\n", plural.Count(len(problems), "problem"))
		return exitNo
	}
	files := gen.Files(rows)
	if *check {
		stale, err := gen.Stale(*out, files)
		if err != nil {
			return e.usageError("gen", "name a folder that can be read with --out; %v", err)
		}
		for _, p := range stale {
			fmt.Fprintf(e.Stdout, "run make gen (throwline gen --out %s) to refresh %s; it is missing or out of date\n", *out, p)
		}
		if len(stale) > 0 {
			fmt.Fprintf(e.Stdout, "FAILED: gen: %d of %s %s stale\n", len(stale), plural.Count(len(files), "file"), isAre(len(stale)))
			return exitNo
		}
		fmt.Fprintf(e.Stdout, "gen: %s %s current\n", plural.Count(len(files), "file"), isAre(len(files)))
		return exitOK
	}
	if err := gen.Write(*out, files); err != nil {
		return e.usageError("gen", "name a folder that can be written with --out; %v", err)
	}
	fmt.Fprintf(e.Stdout, "gen: wrote %s under %s\n", plural.Count(len(files), "file"), *out)
	return exitOK
}

// isAre returns the verb for a count of n things.
func isAre(n int) string {
	if n == 1 {
		return "is"
	}
	return "are"
}
