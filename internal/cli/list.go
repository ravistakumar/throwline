package cli

import (
	"fmt"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/ravistakumar/throwline/internal/row"
)

// rowsCmd lists the rows. Exit: 0; 2 usage.
func rowsCmd(e *Env, args []string) int {
	fs := flags("rows")
	tool := fs.String("tool", "", "list only the rows for this program")
	asJSON := fs.Bool("json", false, "print the rows as one JSON array")
	pos, code, done := e.parseOrRefuse("rows", fs, args)
	if done {
		return code
	}
	if len(pos) > 0 {
		return e.usageError("rows", "use --tool to choose rows; rows takes no other argument, got %q", pos[0])
	}
	var rows []*row.Row
	for _, r := range e.rowsForUse() {
		if *tool == "" || slices.Contains(r.Tools, *tool) {
			rows = append(rows, r)
		}
	}
	if *asJSON {
		out := make([]row.Export, 0, len(rows))
		for _, r := range rows {
			out = append(out, r.Export())
		}
		writeJSON(e.Stdout, out)
		return exitOK
	}
	tw := tabwriter.NewWriter(e.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tTOOL\tOS\tWRITE")
	for _, r := range rows {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.ID, strings.Join(r.Tools, ","), strings.Join(r.OS, ","), r.Write)
	}
	_ = tw.Flush()
	return exitOK
}

// show prints one row as it is written in its file. Exit: 0; 1 unknown ID; 2 usage.
func show(e *Env, args []string) int {
	fs := flags("show")
	pos, code, done := e.parseOrRefuse("show", fs, args)
	if done {
		return code
	}
	if len(pos) != 1 {
		return e.usageError("show", "name one row ID, as in throwline show sed-inplace-suffix; run throwline rows to list them")
	}
	r := findRow(e.rowsForUse(), pos[0])
	if r == nil {
		fmt.Fprintf(e.Stderr, "throwline show: run throwline rows to list the IDs; no row has the ID %q\n", pos[0])
		return exitNo
	}
	fmt.Fprintln(e.Stdout, r.Source)
	return exitOK
}
