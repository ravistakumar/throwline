// Package row reads and checks throwline row files (hints/*.hints).
//
// A row says: when a command fails with this text, write this instead, because of this cause.
// The format is plain text; see Parse.
package row

import (
	"regexp"
	"slices"
	"strings"
)

// MaxHint is the most bytes a hint line may have.
const MaxHint = 200

// MaxID is the most bytes a row ID may have.
const MaxID = 48

// ShellTool is the tool value for errors printed by the shell itself; it turns off the command filter.
const ShellTool = "shell"

// Row is one hint: the failure it recognises, its cause, what to write instead, and the scripts that prove it.
type Row struct {
	ID     string
	File   string // the file the row came from, as it was named when read
	Line   int    // the line of the row's "== ID" header
	Tools  []string
	OS     []string // "any", or one or both of "darwin" and "linux"
	Seen   []string // literal texts that must all occur in the output
	SeenRe []*regexp.Regexp
	CmdRe  []*regexp.Regexp
	Shell  string // the shell that runs the scripts; "sh" when the row does not say
	Needs  []string
	Cause  string
	Write  string
	Refs   []string
	Fails  string // the failing script, dedented, without a trailing newline
	Works  string // the fixed script, dedented, without a trailing newline
	Not    []string
	Source string // the row as written, from its header to its last line

	lines map[string]int // the first line of each key, for messages
}

// Hint returns the line throwline prints for this row.
func (r *Row) Hint() string {
	return "hint: write: " + r.Write + " | cause: " + r.Cause + " [throwline " + r.ID + "]"
}

// Covers reports whether the row applies on the operating system goos ("darwin" or "linux").
func (r *Row) Covers(goos string) bool {
	for _, o := range r.OS {
		if o == "any" || o == goos {
			return true
		}
	}
	return false
}

// FailingCommand returns the last non-blank line of the fails script.
func (r *Row) FailingCommand() string { return lastLine(r.Fails) }

// FixedCommand returns the last non-blank line of the works script.
func (r *Row) FixedCommand() string { return lastLine(r.Works) }

// SeenLen returns the total length in bytes of the row's seen texts. The matcher prefers longer ones.
func (r *Row) SeenLen() int {
	n := 0
	for _, s := range r.Seen {
		n += len(s)
	}
	return n
}

// HasShellTool reports whether one of the row's tools is "shell".
func (r *Row) HasShellTool() bool { return slices.Contains(r.Tools, ShellTool) }

// Programs returns the programs a replay of this row needs: its needs when it has any, else its
// tools (except "shell"); and always its shell. A row lists needs when a tool it names, such as
// python, may be missing where the replay runs.
func (r *Row) Programs() []string {
	var out []string
	add := func(p string) {
		if p != "" && p != ShellTool && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	progs := r.Tools
	if len(r.Needs) > 0 {
		progs = r.Needs
	}
	for _, p := range progs {
		add(p)
	}
	add(r.Shell)
	return out
}

// KeyLine returns the line where key first appears in the row, or the header line when it does not.
func (r *Row) KeyLine(key string) int {
	if n, ok := r.lines[key]; ok {
		return n
	}
	return r.Line
}

func lastLine(script string) string {
	lines := strings.Split(script, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if s := strings.TrimSpace(lines[i]); s != "" {
			return s
		}
	}
	return ""
}
