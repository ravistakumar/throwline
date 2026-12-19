package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/ravistakumar/throwline/internal/hook"
	"github.com/ravistakumar/throwline/internal/match"
)

// why prints the hint for the output in FILE or on stdin.
// Exit: 0 a hint was printed; 1 no hint, and nothing is printed; 2 usage.
func why(e *Env, args []string) int {
	fs := flags("why")
	cmd := fs.String("cmd", "", "the command that failed (leave out when unknown)")
	exit := fs.String("exit", "", "its exit status (leave out when unknown)")
	goos := fs.String("os", e.GOOS, "the system it ran on: darwin or linux")
	asJSON := fs.Bool("json", false, "print the row as one JSON document")
	pos, code, done := e.parseOrRefuse("why", fs, args)
	if done {
		return code
	}
	if len(pos) > 1 {
		return e.usageError("why", "name at most one FILE, or pipe the output on stdin; got %d", len(pos))
	}
	in := match.Input{Command: *cmd, OS: *goos}
	if *exit != "" {
		n, err := strconv.Atoi(*exit)
		if err != nil {
			return e.usageError("why", "give --exit a whole number, such as 1; %q is not one", *exit)
		}
		in.Exit, in.ExitKnown = n, true
	}
	if set(fs, "os") && *goos != "darwin" && *goos != "linux" {
		return e.usageError("why", "give --os darwin or linux; %q is not one", *goos)
	}
	output, err := e.readInput(pos)
	if err != nil {
		return e.usageError("why", "name a file that exists, or pipe the output on stdin; %v", err)
	}
	in.Output = output

	r := match.Match(e.rowsForUse(), in)
	if r == nil {
		return exitNo
	}
	if *asJSON {
		writeJSON(e.Stdout, r.Export())
	} else {
		fmt.Fprintln(e.Stdout, r.Hint())
	}
	return exitOK
}

// readInput reads the file named in pos, or stdin when there is none or it is "-".
func (e *Env) readInput(pos []string) (string, error) {
	if len(pos) == 1 && pos[0] != "-" {
		data, err := os.ReadFile(pos[0])
		return string(data), err
	}
	data, err := io.ReadAll(e.Stdin)
	return string(data), err
}

// hookCmd answers one hook call from an agent. Exit: always 0, whatever happens.
func hookCmd(e *Env, args []string) (code int) {
	defer func() {
		if v := recover(); v != nil {
			fmt.Fprintf(e.Stderr, "throwline: report this bug; hook stopped on an internal error and gave no hint: %v\n", v)
		}
		code = exitOK
	}()
	if len(args) != 1 {
		fmt.Fprintf(e.Stderr, "throwline: name one agent, as in throwline hook plain; no hint was given\n")
		return exitOK
	}
	rows := e.rowsForUse()
	hook.Use(func(in match.Input) string {
		if r := match.Match(rows, in); r != nil {
			return r.Hint()
		}
		return ""
	})
	hook.Run(args[0], e.Stdin, e.Stdout, e.Stderr, e.GOOS)
	return exitOK
}

// set reports whether the flag name was given on the command line.
func set(fs *flag.FlagSet, name string) bool {
	found := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}

func writeJSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
