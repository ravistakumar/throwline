// Package replay proves rows against the real tools on this machine.
//
// For each row it runs the fails script and checks that it fails and that the matcher picks this
// row; runs the works script and checks that it exits 0 and draws no hint; and checks that no "not"
// text selects the row. A row whose programs are missing is skipped, and the skipped rows must be
// exactly the ones pinned for this system.
package replay

import (
	"context"
	"fmt"
	"maps"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/ravistakumar/throwline/internal/match"
	"github.com/ravistakumar/throwline/internal/row"
)

// DefaultTimeout is how long one script may run.
const DefaultTimeout = 20 * time.Second

// Problem codes for rows that fail replay, and for a replay that cannot tell.
const (
	CodeFailsPassed = "E-REPLAY-FAILS-PASSED" // the fails script exited 0
	CodeFailsMissed = "E-REPLAY-FAILS-MISSED" // the failing output did not select the row
	CodeFailsOther  = "E-REPLAY-FAILS-OTHER"  // the failing output selected another row
	CodeWorksFailed = "E-REPLAY-WORKS-FAILED" // the works script did not exit 0
	CodeWorksHint   = "E-REPLAY-WORKS-HINT"   // the works output drew a hint
	CodeNotSelects  = "E-REPLAY-NOT-SELECTS"  // a not text selects the row
	CodeTimeout     = "E-REPLAY-TIMEOUT"      // a script ran past the time limit
	CodeRun         = "E-REPLAY-RUN"          // a script could not be run at all
	CodeUnpinned    = "E-REPLAY-UNPINNED"     // a row was skipped but is not pinned
	CodeStalePin    = "E-REPLAY-STALE-PIN"    // a pinned row was not skipped
	CodeNoRows      = "E-REPLAY-NO-ROWS"      // there was nothing to replay
)

// Options control one replay.
type Options struct {
	OS      string        // this machine's operating system, as in runtime.GOOS
	Pins    Pins          // the rows that may be skipped here, with the reason
	PinFile string        // where Pins came from, for messages; "" when there is no pin file
	Only    string        // when set, replay only the row with this ID
	Full    bool          // the rows are the whole table, so a pin for an ID that is no row is stale
	Timeout time.Duration // the limit for one script; DefaultTimeout when 0
}

// Status is the outcome of one row.
type Status string

// The outcomes of one row.
const (
	Pass Status = "pass"
	Skip Status = "skip"
	Fail Status = "fail"
)

// Result is what happened to one row.
type Result struct {
	Row         *row.Row      `json:"-"`
	ID          string        `json:"id"`
	File        string        `json:"file"`
	Line        int           `json:"line"`
	Status      Status        `json:"status"`
	Missing     []string      `json:"missing,omitempty"`  // the programs not found, for a skipped row
	Pinned      bool          `json:"pinned,omitempty"`   // a skipped row has a pin line
	Optional    bool          `json:"optional,omitempty"` // and that line says it may skip ("? ID")
	Pin         string        `json:"pin,omitempty"`      // the pinned reason, for a skipped row
	Problems    []row.Problem `json:"problems,omitempty"`
	FailsOutput string        `json:"fails_output,omitempty"` // shown when fails went wrong
	WorksOutput string        `json:"works_output,omitempty"` // shown when works went wrong
}

// Stale is a pin that did not match a skipped row.
type Stale struct {
	ID  string `json:"id"`
	Why string `json:"why"`
}

// Report is the outcome of a replay.
type Report struct {
	OS       string
	PinFile  string
	Results  []Result
	Problems []row.Problem // problems found when reading the rows that belong to no row
	Unpinned []string      // rows skipped without a pin line; counted in neither Skipped nor Optional
	Stale    []Stale       // pins that are wrong: a must-skip row that ran, or a pin for no row here
	Rows     int           // rows considered: for this system, or with a problem
	Passed   int
	Skipped  int // rows skipped as a plain pin line requires
	Optional int // rows skipped as a "? ID" pin line allows
	Failed   int
}

// Run replays rows. problems are those found when the rows were read (see row.Read): a row with a
// problem fails without being run, and a problem outside any row fails the replay. The matcher
// chooses among the rows that have no problem.
func Run(ctx context.Context, rows []*row.Row, problems []row.Problem, opt Options) *Report {
	if opt.Timeout == 0 {
		opt.Timeout = DefaultTimeout
	}
	rep := &Report{OS: opt.OS, PinFile: opt.PinFile}
	byRow := make(map[*row.Row][]row.Problem)
	for _, p := range problems {
		if r := p.Row(); r != nil {
			byRow[r] = append(byRow[r], p)
		} else {
			rep.Problems = append(rep.Problems, p)
		}
	}
	pool := row.Clean(rows, problems)
	considered := make(map[string]bool)
	for _, r := range rows {
		if opt.Only != "" && r.ID != opt.Only {
			continue
		}
		bad := byRow[r]
		if len(bad) == 0 && !r.Covers(opt.OS) {
			continue
		}
		considered[r.ID] = true
		res := Result{Row: r, ID: r.ID, File: r.File, Line: r.Line, Status: Fail, Problems: bad}
		if len(bad) == 0 {
			res = replayRow(ctx, r, pool, opt)
		}
		rep.add(res)
	}
	rep.comparePins(opt, considered, rows)
	return rep
}

func (rep *Report) add(res Result) {
	rep.Results = append(rep.Results, res)
	rep.Rows++
	switch res.Status {
	case Pass:
		rep.Passed++
	case Skip:
		switch {
		case res.Optional:
			rep.Optional++
		case res.Pinned:
			rep.Skipped++
		}
	case Fail:
		rep.Failed++
	}
}

// comparePins records skips that are not pinned and pins that skipped nothing.
func (rep *Report) comparePins(opt Options, considered map[string]bool, rows []*row.Row) {
	skipped := make(map[string]bool)
	for _, res := range rep.Results {
		if res.Status == Skip {
			skipped[res.ID] = true
			if !res.Pinned {
				rep.Unpinned = append(rep.Unpinned, res.ID)
			}
		}
	}
	exists := make(map[string]bool)
	for _, r := range rows {
		exists[r.ID] = true
	}
	for _, id := range slices.Sorted(maps.Keys(opt.Pins)) {
		switch {
		case skipped[id]:
		case considered[id] && opt.Pins[id].Optional:
			// It may skip; here its programs were found and it replayed.
		case considered[id]:
			rep.Stale = append(rep.Stale, Stale{id, fmt.Sprintf(`it must be skipped, but it was replayed (write "? %s" if it may run where its programs are found)`, id)})
		case !opt.Full:
			// A partial replay says nothing about rows it did not consider.
		case !exists[id]:
			rep.Stale = append(rep.Stale, Stale{id, "no row has that ID"})
		default:
			rep.Stale = append(rep.Stale, Stale{id, "that row is not for " + opt.OS})
		}
	}
}

// Exit returns the exit status for the replay: 0 all replayed rows pass and the skips agree with
// the pins; 1 a row is wrong; 3 could not tell (no rows, a skip without a pin, or a must-skip pin
// for a row that replayed or that is not here).
func (rep *Report) Exit() int {
	switch {
	case rep.Failed > 0 || len(rep.Problems) > 0:
		return 1
	case rep.Rows == 0 || len(rep.Unpinned) > 0 || len(rep.Stale) > 0:
		return 3
	}
	return 0
}

func replayRow(ctx context.Context, r *row.Row, pool []*row.Row, opt Options) Result {
	res := Result{Row: r, ID: r.ID, File: r.File, Line: r.Line}
	for _, prog := range r.Programs() {
		if _, err := exec.LookPath(prog); err != nil {
			res.Missing = append(res.Missing, prog)
		}
	}
	if len(res.Missing) > 0 {
		pin, pinned := opt.Pins[r.ID]
		res.Status, res.Pinned, res.Optional, res.Pin = Skip, pinned, pin.Optional, pin.Reason
		return res
	}
	fail := func(key, code, msg string) {
		res.Problems = append(res.Problems, row.ForRow(r, r.KeyLine(key), code, msg))
	}

	f := runScript(ctx, "", r.Shell, r.Fails, opt.Timeout)
	switch {
	case f.err != nil:
		fail("fails", CodeRun, "make sure the shell can run the fails script; "+f.err.Error())
	case f.timedOut:
		fail("fails", CodeTimeout, fmt.Sprintf("make fails finish within %v; it was stopped after %v", opt.Timeout, opt.Timeout))
	case f.exit == 0:
		fail("fails", CodeFailsPassed, "make the last line of fails a command that fails; fails exited 0")
		res.FailsOutput = f.output
	default:
		in := match.Input{Command: r.FailingCommand(), Output: f.output, Exit: f.exit, ExitKnown: true, OS: opt.OS}
		switch got := match.Match(pool, in); {
		case got == nil:
			fail("fails", CodeFailsMissed, "copy seen from the output below and check cmd-re and tool; the failing output did not select this row: "+match.Explain(r, in))
			res.FailsOutput = f.output
		case got != r:
			fail("fails", CodeFailsOther, fmt.Sprintf("make this row more specific than %s, or merge the two; the failing output selected %s (%s:%d) instead", got.ID, got.ID, got.File, got.Line))
			res.FailsOutput = f.output
		}
	}

	w := runScript(ctx, "", r.Shell, r.Works, opt.Timeout)
	switch {
	case w.err != nil:
		fail("works", CodeRun, "make sure the shell can run the works script; "+w.err.Error())
	case w.timedOut:
		fail("works", CodeTimeout, fmt.Sprintf("make works finish within %v; it was stopped after %v", opt.Timeout, opt.Timeout))
	case w.exit != 0:
		fail("works", CodeWorksFailed, fmt.Sprintf("fix works so it exits 0, without weakening it; works exited %d", w.exit))
		res.WorksOutput = w.output
	default:
		in := match.Input{Command: r.FixedCommand(), Output: w.output, OS: opt.OS}
		if got := match.Match(pool, in); got != nil {
			fail("works", CodeWorksHint, fmt.Sprintf("make seen or cmd-re more specific; the output of works drew the hint of %s", got.ID))
			res.WorksOutput = w.output
		}
	}

	for _, text := range r.Not {
		in := match.Input{Command: r.FailingCommand(), Output: text, OS: opt.OS}
		if match.Explain(r, in) == "" {
			fail("not", CodeNotSelects, fmt.Sprintf("make seen or cmd-re more specific; the not text %q selects this row", text))
		}
	}

	res.Status = Pass
	if len(res.Problems) > 0 {
		res.Status = Fail
	}
	return res
}

// skipReason describes why a row was skipped, for the report.
func skipReason(res Result) string {
	s := "needs " + strings.Join(res.Missing, ", ")
	switch {
	case res.Optional:
		s += "; may skip: " + res.Pin
	case res.Pinned:
		s += "; pinned: " + res.Pin
	default:
		s += "; not pinned"
	}
	return s
}
