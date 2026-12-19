// Package cli is the throwline command line: it reads the arguments, runs one command and returns
// its exit status. Every refusal says what to do first, errors go to stderr, and on a non-zero exit
// the last line never reads like a pass.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

// Exit statuses shared by the commands. Each command documents which it uses.
const (
	exitOK     = 0 // done; for why, a hint was printed
	exitNo     = 1 // no hint, a row is wrong, an unknown ID, or stale files
	exitUsage  = 2 // the command line was wrong
	exitUnsure = 3 // replay could not tell
)

// Env is everything a command may use from outside the program.
type Env struct {
	Stdin   io.Reader
	Stdout  io.Writer
	Stderr  io.Writer
	Getenv  func(string) string
	GOOS    string // the operating system, as in runtime.GOOS
	Builtin fs.FS  // the compiled-in row files
}

type command struct {
	name    string
	usage   string
	summary string
	run     func(e *Env, args []string) int
}

var commands []command

func init() {
	commands = []command{
		{"why", "why [--cmd C] [--exit N] [--os OS] [--json] [FILE]", "print the hint for failed output read from FILE or stdin", why},
		{"hook", "hook AGENT", "answer an agent's hook call on stdin; always exits 0", hookCmd},
		{"rows", "rows [--tool T] [--json]", "list the rows", rowsCmd},
		{"show", "show ID", "print one row as written", show},
		{"lint", "lint [PATH...]", "check row files (default: the compiled-in rows)", lint},
		{"replay", "replay [--skips FILE] [--only ID] [--json] [PATH...]", "prove rows against the real tools on this machine", replayCmd},
		{"gen", "gen --out DIR [--check]", "write the docs and tables made from the rows, or check them", genCmd},
		{"setup", "setup AGENT", "print the configuration to add for an agent; edits nothing", setup},
		{"version", "version", "print the version", version},
	}
}

// Main runs one command line (without the program name) and returns its exit status.
func Main(args []string, e Env) int {
	if len(args) == 0 {
		fmt.Fprintf(e.Stderr, "throwline: name a command (%s); run throwline help for more\n", strings.Join(commandNames(), ", "))
		return exitUsage
	}
	switch args[0] {
	case "help", "-h", "-help", "--help":
		writeHelp(e.Stdout)
		return exitOK
	}
	for _, c := range commands {
		if c.name == args[0] {
			return c.run(&e, args[1:])
		}
	}
	fmt.Fprintf(e.Stderr, "throwline: use one of the commands %s; %q is not one\n", strings.Join(commandNames(), ", "), args[0])
	return exitUsage
}

func commandNames() []string {
	names := make([]string, len(commands))
	for i, c := range commands {
		names[i] = c.name
	}
	return names
}

func writeHelp(w io.Writer) {
	fmt.Fprint(w, "throwline prints one short, tested hint when a shell command fails: what to write instead, and why.\n\nUsage:\n")
	for _, c := range commands {
		fmt.Fprintf(w, "  throwline %-55s %s\n", c.usage, c.summary)
	}
	fmt.Fprint(w, `
Exit status of why: 0 a hint was printed, 1 no hint (nothing is printed), 2 usage.
Exit status of replay: 0 every replayed row passed and the skips agree with the pin file, 1 a row
is wrong, 2 usage, 3 could not tell. In the pin file, "ID<TAB>reason" says a row must be skipped on
this system and "? ID<TAB>reason" says it may be (it runs where its programs are found).

Extra rows are read only from the folders named in THROWLINE_ROWS (separated by colons), never
from the working folder. They must pass lint, or they are left out with one line on stderr.
`)
}

// usageError prints a usage refusal for command name, remedy first, and returns exitUsage.
func (e *Env) usageError(name, format string, args ...any) int {
	fmt.Fprintf(e.Stderr, "throwline %s: %s\n", name, fmt.Sprintf(format, args...))
	return exitUsage
}

// flags returns a flag set for command name that prints nothing itself.
func flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	return fs
}

// parse parses args with fs, allowing flags after positional arguments, and returns the positional
// arguments. "--" ends the flags. It returns flag.ErrHelp for -h.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if used := len(args) - len(rest); used > 0 && args[used-1] == "--" {
			return append(pos, rest...), nil
		}
		if len(rest) == 0 {
			return pos, nil
		}
		pos, args = append(pos, rest[0]), rest[1:]
	}
}

// parseOrRefuse parses args for command c. When it returns done, the command should return code:
// help was printed, or the flags were wrong.
func (e *Env) parseOrRefuse(c string, fs *flag.FlagSet, args []string) (pos []string, code int, done bool) {
	pos, err := parse(fs, args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		e.commandHelp(c, fs)
		return nil, exitOK, true
	case err != nil:
		var names []string
		fs.VisitAll(func(f *flag.Flag) { names = append(names, "--"+f.Name) })
		return nil, e.usageError(c, "use the flags %s; %v", strings.Join(names, ", "), err), true
	}
	return pos, 0, false
}

func (e *Env) commandHelp(name string, fs *flag.FlagSet) {
	for _, c := range commands {
		if c.name == name {
			fmt.Fprintf(e.Stdout, "throwline %s\n  %s\n", c.usage, c.summary)
		}
	}
	fs.VisitAll(func(f *flag.Flag) {
		fmt.Fprintf(e.Stdout, "  --%-8s %s\n", f.Name, f.Usage)
	})
}
