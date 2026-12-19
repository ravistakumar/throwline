// Package match chooses the one row, if any, whose hint fits a failed command.
//
// The matcher is pure: it reads no files, runs no programs and reads no environment.
// It works only on the Input it is given.
package match

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ravistakumar/throwline/internal/row"
)

// HalfWindow is how much of the start and of the end of the output the matcher reads.
const HalfWindow = 32 << 10

// Input is what the matcher knows about one finished command.
type Input struct {
	Command   string // the command line; empty when unknown
	Output    string // stdout and stderr together
	Exit      int    // the exit status; used only when ExitKnown
	ExitKnown bool
	OS        string // "darwin" or "linux"
}

// Match returns the row whose hint fits in, or nil when none does or the command exited 0.
// When several rows fit, it prefers rows with cmd-re, then the longest seen texts in total,
// then the first file name, then the first row in the file.
func Match(rows []*row.Row, in Input) *row.Row {
	c := Candidates(rows, in)
	if len(c) == 0 {
		return nil
	}
	return c[0]
}

// Candidates returns every row that fits in, best first, in the order Match prefers.
func Candidates(rows []*row.Row, in Input) []*row.Row {
	p := prepare(in)
	var out []*row.Row
	for _, r := range rows {
		if p.explain(r) == "" {
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, compare)
	return out
}

// Explain says why r does not fit in, or returns "" when it does. Replay uses it to tell a row's
// author what to change.
func Explain(r *row.Row, in Input) string {
	p := prepare(in)
	return p.explain(r)
}

// Cut returns output whole when it is at most 64 KiB; otherwise its first 32 KiB, a newline and its
// last 32 KiB. The newline keeps a seen text from matching across the gap.
func Cut(output string) string {
	if len(output) <= 2*HalfWindow {
		return output
	}
	return output[:HalfWindow] + "\n" + output[len(output)-HalfWindow:]
}

type prepared struct {
	in      Input
	command string // the command, or "" when unknown
	output  string
	words   []string
}

func prepare(in Input) prepared {
	cmd := in.Command
	if strings.TrimSpace(cmd) == "" {
		cmd = ""
	}
	return prepared{in: in, command: cmd, output: Cut(in.Output), words: Words(cmd)}
}

func (p *prepared) explain(r *row.Row) string {
	if p.in.ExitKnown && p.in.Exit == 0 {
		return "the command exited 0"
	}
	if !r.Covers(p.in.OS) {
		return fmt.Sprintf("the row is for os %q, and this is %q", strings.Join(r.OS, " "), p.in.OS)
	}
	for _, s := range r.Seen {
		if !strings.Contains(p.output, s) {
			return fmt.Sprintf("seen %q does not occur in the output", s)
		}
	}
	for _, re := range r.SeenRe {
		if !re.MatchString(p.output) {
			return fmt.Sprintf("seen-re %q does not match the output", re)
		}
	}
	if len(r.CmdRe) > 0 && p.command == "" {
		return "the row has cmd-re, and the command is unknown"
	}
	for _, re := range r.CmdRe {
		if !re.MatchString(p.command) {
			return fmt.Sprintf("cmd-re %q does not match the command %q", re, p.command)
		}
	}
	if p.command != "" && !r.HasShellTool() && !slices.ContainsFunc(r.Tools, p.isWord) {
		return fmt.Sprintf("no tool of the row (%s) is a command word of %q", strings.Join(r.Tools, ", "), p.command)
	}
	return ""
}

func (p *prepared) isWord(tool string) bool { return slices.Contains(p.words, tool) }

// compare orders rows best first: cmd-re before none, longer seen texts, file name, then row order.
func compare(a, b *row.Row) int {
	if ac, bc := len(a.CmdRe) > 0, len(b.CmdRe) > 0; ac != bc {
		if ac {
			return -1
		}
		return 1
	}
	if al, bl := a.SeenLen(), b.SeenLen(); al != bl {
		return bl - al
	}
	if a.File != b.File {
		return strings.Compare(a.File, b.File)
	}
	return a.Line - b.Line
}
