package replay

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/ravistakumar/throwline/internal/plural"
	"github.com/ravistakumar/throwline/internal/row"
)

// excerptLines is how many lines of a script's output a failure shows.
const excerptLines = 20

// Summary returns the last line of the report. It starts with "FAILED: " when the exit status is not 0.
func (rep *Report) Summary() string {
	s := fmt.Sprintf("replay: %s, %d passed, %d skipped (pinned), %d skipped (optional), %d failed",
		plural.Count(rep.Rows, "row"), rep.Passed, rep.Skipped, rep.Optional, rep.Failed)
	if rep.Exit() != 0 {
		s = "FAILED: " + s
	}
	return s
}

// Messages returns the lines that say why the replay could not tell, remedy first: skips without
// a pin line, must-skip pins that did not skip, and an empty table.
func (rep *Report) Messages() []string {
	var out []string
	file := rep.PinFile
	if file == "" {
		file = "a pin file for " + rep.OS
	}
	for _, id := range rep.Unpinned {
		missing := rep.missing(id)
		out = append(out, fmt.Sprintf("add the line \"%s<TAB>REASON\" (or \"? %s<TAB>REASON\" if other machines have it) to %s, or install %s; %s was skipped because %s %s missing and it is not pinned [%s]",
			id, id, file, missing, id, missing, isAre(missing), CodeUnpinned))
	}
	for _, s := range rep.Stale {
		out = append(out, fmt.Sprintf("remove %s from %s; %s [%s]", s.ID, file, s.Why, CodeStalePin))
	}
	if rep.Rows == 0 && len(rep.Problems) == 0 {
		out = append(out, fmt.Sprintf("name a .hints file that has rows for %s; there are no rows to replay [%s]", rep.OS, CodeNoRows))
	}
	return out
}

func (rep *Report) missing(id string) string {
	for _, res := range rep.Results {
		if res.ID == id {
			return strings.Join(res.Missing, ", ")
		}
	}
	return ""
}

func isAre(list string) string {
	if strings.Contains(list, ", ") {
		return "are"
	}
	return "is"
}

// WriteText writes one line per row, the details of each failure, and the summary as the last line.
func (rep *Report) WriteText(w io.Writer) {
	for _, res := range rep.Results {
		switch res.Status {
		case Pass:
			fmt.Fprintf(w, "pass  %s\n", res.ID)
		case Skip:
			fmt.Fprintf(w, "skip  %s  %s\n", res.ID, skipReason(res))
		case Fail:
			fmt.Fprintf(w, "FAIL  %s\n", res.ID)
			for _, p := range res.Problems {
				fmt.Fprintf(w, "      %s\n", p.Error())
			}
			writeExcerpt(w, "fails", res.FailsOutput)
			writeExcerpt(w, "works", res.WorksOutput)
		}
	}
	for _, p := range rep.Problems {
		fmt.Fprintf(w, "FAIL  %s\n", p.Error())
	}
	for _, m := range rep.Messages() {
		fmt.Fprintln(w, m)
	}
	fmt.Fprintln(w, rep.Summary())
}

func writeExcerpt(w io.Writer, script, output string) {
	if output == "" {
		return
	}
	fmt.Fprintf(w, "      output of %s:\n", script)
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	for i, line := range lines {
		if i == excerptLines {
			fmt.Fprintf(w, "        | ... %s more\n", plural.Count(len(lines)-i, "line"))
			break
		}
		fmt.Fprintf(w, "        | %s\n", line)
	}
}

// WriteJSON writes the report as one JSON document.
func (rep *Report) WriteJSON(w io.Writer) error {
	doc := struct {
		OS       string        `json:"os"`
		PinFile  string        `json:"pin_file,omitempty"`
		Rows     int           `json:"rows"`
		Passed   int           `json:"passed"`
		Skipped  int           `json:"skipped"`
		Optional int           `json:"skipped_optional"`
		Failed   int           `json:"failed"`
		Exit     int           `json:"exit"`
		Results  []Result      `json:"results"`
		Problems []row.Problem `json:"problems"`
		Unpinned []string      `json:"unpinned"`
		Stale    []Stale       `json:"stale"`
		Messages []string      `json:"messages"`
		Summary  string        `json:"summary"`
	}{rep.OS, rep.PinFile, rep.Rows, rep.Passed, rep.Skipped, rep.Optional, rep.Failed, rep.Exit(),
		orEmpty(rep.Results), orEmpty(rep.Problems), orEmpty(rep.Unpinned), orEmpty(rep.Stale),
		orEmpty(rep.Messages()), rep.Summary()}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
