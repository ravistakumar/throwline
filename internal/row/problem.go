package row

import "strconv"

// Problem codes. They are stable: scripts and tests may rely on them.
const (
	CodeSyntax  = "E-ROW-SYNTAX"  // a line that is not a header, key, block line or comment
	CodeID      = "E-ROW-ID"      // a row ID that breaks the ID rule
	CodeDupID   = "E-ROW-DUP-ID"  // a row ID used twice
	CodeKey     = "E-ROW-KEY"     // an unknown key
	CodeOrphan  = "E-ROW-ORPHAN"  // a key before the first row
	CodeTab     = "E-ROW-TAB"     // a tab used as indentation
	CodeIndent  = "E-ROW-INDENT"  // an indented line that is not a four-space block line
	CodeDupKey  = "E-ROW-DUP-KEY" // a single-valued key written twice
	CodeMissing = "E-ROW-MISSING" // a required key left out
	CodeNoSeen  = "E-ROW-NO-SEEN" // a row with neither seen nor seen-re
	CodeOS      = "E-ROW-OS"      // a bad os value
	CodeShell   = "E-ROW-SHELL"   // a bad shell value
	CodeRegex   = "E-ROW-REGEX"   // a seen-re or cmd-re that does not compile
	CodeBudget  = "E-ROW-BUDGET"  // a hint line over 200 bytes
	CodeText    = "E-ROW-TEXT"    // control or unprintable characters in cause or write
	CodeBlock   = "E-ROW-BLOCK"   // a block key written inline, or a single-line key written as a block
	CodeEmpty   = "E-ROW-EMPTY"   // an empty value or block
	CodeSpace   = "E-ROW-SPACE"   // trailing white space after a value
	CodeProgram = "E-ROW-PROGRAM" // a tool or needs value that is not one program name
	CodeCRLF    = "E-ROW-CRLF"    // a carriage return in the file
	CodeUTF8    = "E-ROW-UTF8"    // bytes that are not UTF-8
	CodePrivate = "E-ROW-PRIVATE" // a home path, e-mail address or user name
)

// A Problem is one thing wrong with a row file. Msg starts with what to write instead.
type Problem struct {
	Code string `json:"code"`
	File string `json:"file"`
	Line int    `json:"line"`
	ID   string `json:"id,omitempty"` // empty when the problem is outside any row
	Msg  string `json:"message"`

	row *Row // the row the problem belongs to, nil when outside any row
}

// Error returns the problem as one line: file, line, row, then what to do, then the code.
func (p Problem) Error() string {
	where := p.File + ":" + strconv.Itoa(p.Line) + ": "
	if p.ID != "" {
		where += "row " + p.ID + ": "
	} else {
		where += "outside any row: "
	}
	return where + p.Msg + " [" + p.Code + "]"
}

// Row returns the row the problem belongs to, or nil when it is outside any row.
func (p Problem) Row() *Row { return p.row }

// ForRow returns a problem that belongs to r, located at line (or at r's header when line is 0).
func ForRow(r *Row, line int, code, msg string) Problem {
	if line == 0 {
		line = r.Line
	}
	return Problem{Code: code, File: r.File, Line: line, ID: r.ID, Msg: msg, row: r}
}

// Clean returns the rows that have no problem, in their original order.
func Clean(rows []*Row, problems []Problem) []*Row {
	bad := make(map[*Row]bool)
	for _, p := range problems {
		if p.row != nil {
			bad[p.row] = true
		}
	}
	out := make([]*Row, 0, len(rows))
	for _, r := range rows {
		if !bad[r] {
			out = append(out, r)
		}
	}
	return out
}
