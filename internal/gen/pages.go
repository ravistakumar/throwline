package gen

import (
	"fmt"
	"strings"

	"github.com/ravistakumar/throwline/internal/plural"
	"github.com/ravistakumar/throwline/internal/row"
)

// about follows the title of every page under docs/hints, for a reader who arrived from a search:
// what throwline is, with a link to the README (relative to docs/hints), how to install it, and how
// to ask it.
const about = "[throwline](../../README.md) prints one short, tested hint when a coding agent's shell command fails.\n\n" +
	"Install it with `go install github.com/ravistakumar/throwline/cmd/throwline@latest`, " +
	"then ask it with `throwline why --cmd 'CMD' --exit N`, the failed command's output on stdin.\n\n"

// toolPage is docs/hints/<tool>.md: a table of the rows from one file, then one section per row
// with the seen text verbatim, the examples and the exact hint line, so that a search for an error
// message finds the page.
func toolPage(file, tool string, rows []*row.Row) []byte {
	var b strings.Builder
	b.WriteString(generatedBy(file))
	fmt.Fprintf(&b, "# Hints for %s failures\n\n", tool)
	b.WriteString(about)
	fmt.Fprintf(&b, "When a command fails with the text in the Seen column, throwline prints that row's hint: what to\n")
	fmt.Fprintf(&b, "write instead, and why. `throwline replay` proves each row by running its failing and its fixed\n")
	fmt.Fprintf(&b, "example against the real tool. The rows live in [%s](../../%s).\n\n", file, file)

	b.WriteString("| Seen | Cause | Write | Row | OS |\n| --- | --- | --- | --- | --- |\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "| %s | %s | %s | [%s](#%s) | %s |\n",
			cell(seenCell(r)), cell(prose(r.Cause)), cell(codeSpan(r.Write)), r.ID, r.ID, osLabel(r))
	}
	for _, r := range rows {
		b.WriteString("\n")
		rowSection(&b, r)
	}
	return []byte(b.String())
}

func rowSection(b *strings.Builder, r *row.Row) {
	fmt.Fprintf(b, "## %s\n\n", r.ID)
	if len(r.Seen) > 0 {
		b.WriteString("Seen in the output:\n\n")
		fence(b, "text", strings.Join(r.Seen, "\n"))
	}
	for _, re := range r.SeenRe {
		fmt.Fprintf(b, "Output matches the regular expression %s.\n\n", codeSpan(re.String()))
	}
	for _, re := range r.CmdRe {
		fmt.Fprintf(b, "Only when the command matches %s.\n\n", codeSpan(re.String()))
	}
	fmt.Fprintf(b, "Cause: %s\n\n", prose(r.Cause))
	b.WriteString("Write instead:\n\n")
	fence(b, "text", r.Write)
	fmt.Fprintf(b, "Tool: %s. Systems: %s.", strings.Join(r.Tools, ", "), osLabel(r))
	if len(r.Refs) > 0 {
		fmt.Fprintf(b, " Reference: %s.", prose(strings.Join(r.Refs, "; ")))
	}
	b.WriteString("\n\nFails:\n\n")
	fence(b, r.Shell, r.Fails)
	b.WriteString("Works:\n\n")
	fence(b, r.Shell, r.Works)
	b.WriteString("The hint line:\n\n")
	fence(b, "text", r.Hint())
}

func seenCell(r *row.Row) string {
	var parts []string
	for _, s := range r.Seen {
		parts = append(parts, codeSpan(s))
	}
	for _, re := range r.SeenRe {
		parts = append(parts, "matches "+codeSpan(re.String()))
	}
	return strings.Join(parts, "<br>")
}

// index is docs/hints/README.md: one line per row file.
func index(rows []*row.Row) []byte {
	var b strings.Builder
	b.WriteString(generatedBy("hints/*.hints"))
	b.WriteString("# Failure hints by tool\n\n")
	b.WriteString(about)
	b.WriteString("Each page lists the failures throwline knows for one tool: the text seen in the output, the cause,\n")
	b.WriteString("and what to write instead. The same rows are in [hints.json](../hints.json) for programs.\n\n")
	b.WriteString("| Tool | Rows | macOS | Linux |\n| --- | --- | --- | --- |\n")
	for _, g := range groups(rows) {
		var mac, linux int
		for _, r := range g.rows {
			if r.Covers("darwin") {
				mac++
			}
			if r.Covers("linux") {
				linux++
			}
		}
		fmt.Fprintf(&b, "| [%s](%s.md) | %d | %d | %d |\n", g.tool, g.tool, len(g.rows), mac, linux)
	}
	fmt.Fprintf(&b, "\n%s in all.\n", plural.Count(len(rows), "row"))
	return []byte(b.String())
}

// systemTable is the table of every row that applies on one system, for the skill to search.
func systemTable(goos, name string, rows []*row.Row) []byte {
	var b strings.Builder
	b.WriteString(generatedBy("hints/*.hints"))
	fmt.Fprintf(&b, "# Failure hints for %s\n\n", name)
	fmt.Fprintf(&b, "Every row throwline applies on %s. Find the row whose Seen text is in the error output and whose\n", name)
	b.WriteString("tool you ran, then do what its Write column says. The whole row, with its failing and fixed\n")
	b.WriteString("examples, is under its ID in the repository's docs/hints pages; if throwline is installed,\n")
	b.WriteString("`throwline show ID` prints it.\n\n")
	b.WriteString("| Tool | Seen | Write | Cause | Row |\n| --- | --- | --- | --- | --- |\n")
	n := 0
	for _, r := range rows {
		if !r.Covers(goos) {
			continue
		}
		n++
		seen := seenCell(r)
		for _, re := range r.CmdRe {
			seen += "<br>command matches " + codeSpan(re.String())
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
			cell(strings.Join(r.Tools, ", ")), cell(seen), cell(codeSpan(r.Write)), cell(prose(r.Cause)), r.ID)
	}
	fmt.Fprintf(&b, "\n%s.\n", plural.Count(n, "row"))
	return []byte(b.String())
}

// codeSpan returns s as a Markdown code span that shows it exactly, whatever backquotes it holds.
func codeSpan(s string) string {
	ticks := strings.Repeat("`", longestRun(s, '`')+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") || (strings.HasPrefix(s, " ") && strings.HasSuffix(s, " ")) {
		s = " " + s + " "
	}
	return ticks + s + ticks
}

// fence writes s as a fenced code block that cannot be closed early by backquotes inside it.
func fence(b *strings.Builder, lang, s string) {
	ticks := strings.Repeat("`", max(3, longestRun(s, '`')+1))
	fmt.Fprintf(b, "%s%s\n%s\n%s\n\n", ticks, lang, s, ticks)
}

func longestRun(s string, c byte) int {
	best, run := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			run++
			best = max(best, run)
		} else {
			run = 0
		}
	}
	return best
}

// cell makes s safe inside a table cell: a | would end the cell.
func cell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

// prose escapes the characters that Markdown would read as markup in running text.
func prose(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune("\\`*<>[]", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
