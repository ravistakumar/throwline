package row

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ravistakumar/throwline/internal/plural"
)

type keyKind int

const (
	manyValues keyKind = iota // the key may appear any number of times
	oneValue                  // the key may appear once, with a value on its line
	oneBlock                  // the key may appear once, followed by an indented block
)

var keys = map[string]keyKind{
	"tool":    manyValues,
	"os":      oneValue,
	"seen":    manyValues,
	"seen-re": manyValues,
	"cmd-re":  manyValues,
	"shell":   oneValue,
	"needs":   manyValues,
	"cause":   oneValue,
	"write":   oneValue,
	"ref":     manyValues,
	"fails":   oneBlock,
	"works":   oneBlock,
	"not":     manyValues,
}

// keyOrder lists the keys in the order the format documents them, for messages.
const keyOrder = "tool, os, seen, seen-re, cmd-re, shell, needs, cause, write, ref, fails, works, not"

// Shells lists the values the shell key accepts.
var Shells = []string{"sh", "bash", "zsh", "dash"}

var (
	idRe  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	keyRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

const indent = "    "

// Parse reads one row file and checks each row on its own (see Lint for checks across rows).
//
// The format: "== ID" starts a row. "key: value" sets a key; the value is the rest of the line, raw.
// "key:" alone starts a block of lines indented by four spaces. Lines starting with # and blank lines
// between keys are ignored.
//
// Parse returns every row it found, including rows with problems; Clean drops those.
func Parse(file string, data []byte) ([]*Row, []Problem) {
	p := &parser{file: file}
	text := strings.TrimSuffix(string(data), "\n")
	if text != "" {
		p.lines = strings.Split(text, "\n")
	}
	sawCR, sawBadUTF8 := false, false
	for i, raw := range p.lines {
		n := i + 1
		line, hadCR := strings.CutSuffix(raw, "\r")
		p.lines[i] = line
		p.line(n, line)
		if (hadCR || strings.Contains(line, "\r")) && !sawCR {
			sawCR = true
			p.problem(n, CodeCRLF, "save the file with LF line ends; it has carriage returns (CRLF)")
		}
		if !utf8.ValidString(line) && !sawBadUTF8 {
			sawBadUTF8 = true
			p.problem(n, CodeUTF8, "save the file as UTF-8; this line holds bytes that are not UTF-8")
		}
	}
	p.endRow()
	return p.rows, p.problems
}

type parser struct {
	file     string
	lines    []string
	rows     []*Row
	problems []Problem

	cur    *Row // the row being read, or nil before the first header
	curEnd int  // the last line that belongs to cur

	inBlock   bool
	blockKey  string
	blockLine int
	blockKeep bool // false when the block follows a bad key and is read only to skip it
	block     []string
}

// problem records a problem at line n, belonging to the current row if there is one.
func (p *parser) problem(n int, code, msg string) {
	if p.cur != nil {
		p.problems = append(p.problems, ForRow(p.cur, n, code, msg))
		return
	}
	p.problems = append(p.problems, Problem{Code: code, File: p.file, Line: n, Msg: msg})
}

func (p *parser) line(n int, s string) {
	if p.inBlock {
		if p.blockLineOK(n, s) {
			return
		}
		p.endBlock()
	}
	switch {
	case strings.TrimSpace(s) == "", s[0] == '#':
		return
	case s[0] == ' ' || s[0] == '\t':
		if strings.Contains(leading(s), "\t") {
			p.problem(n, CodeTab, "remove the tab at the start of this line; keys start at the left edge and block lines are indented by four spaces")
			return
		}
		p.problem(n, CodeIndent, `move this line under "fails:" or "works:", or remove its indentation; only block lines are indented`)
	case strings.HasPrefix(s, "=="):
		p.header(n, s)
	default:
		p.keyLine(n, s)
	}
}

// blockLineOK takes line n into the open block and reports whether it belonged there.
func (p *parser) blockLineOK(n int, s string) bool {
	switch {
	case strings.TrimSpace(s) == "":
		p.block = append(p.block, "")
		return true
	case strings.HasPrefix(s, indent):
		p.block = append(p.block, s[len(indent):])
	case s[0] == ' ' || s[0] == '\t':
		lead := leading(s)
		if strings.Contains(lead, "\t") {
			p.problem(n, CodeTab, "indent block lines with four spaces, not tabs")
		} else {
			p.problem(n, CodeIndent, fmt.Sprintf("indent block lines by exactly four spaces; this line has %d", len(lead)))
		}
		p.block = append(p.block, s[len(lead):])
	default:
		return false
	}
	if p.cur != nil {
		p.curEnd = n
	}
	return true
}

func leading(s string) string { return s[:len(s)-len(strings.TrimLeft(s, " \t"))] }

func (p *parser) header(n int, s string) {
	p.endRow()
	r := &Row{File: p.file, Line: n, Shell: "sh", lines: map[string]int{}}
	p.rows = append(p.rows, r)
	p.cur, p.curEnd = r, n
	id, ok := strings.CutPrefix(s, "== ")
	if !ok {
		r.ID = strings.TrimSpace(strings.TrimLeft(s, "="))
		p.problem(n, CodeSyntax, `write the row header as "== ID", two equals signs and one space`)
		return
	}
	r.ID = id
	if !ValidID(id) {
		p.problem(n, CodeID, fmt.Sprintf("use an ID of lowercase letters and digits in words joined by single hyphens, at most %d bytes; %q is not one", MaxID, id))
	}
}

func (p *parser) keyLine(n int, s string) {
	key, rest, found := strings.Cut(s, ":")
	switch {
	case !found || !keyRe.MatchString(key):
		p.problem(n, CodeSyntax, `write "key: value", "key:" over lines indented by four spaces, "== ID", or a # comment; this line is none of these`)
		return
	case rest != "" && rest[0] != ' ':
		p.problem(n, CodeSyntax, fmt.Sprintf("put one space after %q, as in %q", key+":", key+": VALUE"))
		return
	}
	isBlock := rest == ""
	if p.cur == nil {
		p.problem(n, CodeOrphan, `start a row with "== ID" above this line; every key belongs to a row`)
		p.skipBlock(isBlock, key, n)
		return
	}
	p.curEnd = n
	kind, known := keys[key]
	if !known {
		p.problem(n, CodeKey, fmt.Sprintf("use one of the keys %s; %q is not a key", keyOrder, key))
		p.skipBlock(isBlock, key, n)
		return
	}
	if first, dup := p.cur.lines[key]; dup && kind != manyValues {
		p.problem(n, CodeDupKey, fmt.Sprintf("keep one %q; this row already has one at line %d", key+":", first))
		p.skipBlock(isBlock, key, n)
		return
	}
	if _, ok := p.cur.lines[key]; !ok {
		p.cur.lines[key] = n
	}
	switch {
	case kind == oneBlock && !isBlock:
		p.problem(n, CodeBlock, fmt.Sprintf("put the %s script on the lines below %q, each indented by four spaces, not on the same line", key, key+":"))
	case kind == oneBlock:
		p.openBlock(key, n, true)
	case isBlock:
		p.problem(n, CodeBlock, fmt.Sprintf("write %s on one line, as %q; only fails and works take a block", key, key+": VALUE"))
		p.skipBlock(true, key, n)
	default:
		p.value(n, key, rest[1:])
	}
}

func (p *parser) skipBlock(isBlock bool, key string, n int) {
	if isBlock {
		p.openBlock(key, n, false)
	}
}

func (p *parser) openBlock(key string, n int, keep bool) {
	p.inBlock, p.blockKey, p.blockLine, p.blockKeep, p.block = true, key, n, keep, nil
}

func (p *parser) endBlock() {
	p.inBlock = false
	if !p.blockKeep || p.cur == nil {
		return
	}
	lines := p.block
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		p.problem(p.blockLine, CodeEmpty, fmt.Sprintf("add the %s script on the lines below %q, indented by four spaces; the block is empty", p.blockKey, p.blockKey+":"))
		return
	}
	script := strings.Join(lines, "\n")
	if p.blockKey == "fails" {
		p.cur.Fails = script
	} else {
		p.cur.Works = script
	}
}

func (p *parser) value(n int, key, v string) {
	r := p.cur
	if strings.TrimSpace(v) == "" {
		p.problem(n, CodeEmpty, fmt.Sprintf("give %s a value after %q; it is empty", key, key+": "))
		return
	}
	if strings.TrimRight(v, " \t") != v {
		p.problem(n, CodeSpace, fmt.Sprintf("remove the white space at the end of the %s line; values are taken as written, so it would count", key))
	}
	switch key {
	case "tool", "needs":
		if strings.ContainsAny(v, " \t/") {
			p.problem(n, CodeProgram, fmt.Sprintf("write one program name per %s line, without a directory; %q is not one", key, v))
			return
		}
		if key == "tool" {
			r.Tools = append(r.Tools, v)
		} else {
			r.Needs = append(r.Needs, v)
		}
	case "os":
		f := strings.Fields(v)
		if !validOS(f) {
			p.problem(n, CodeOS, fmt.Sprintf(`write os as darwin, linux, any, or "darwin linux"; %q is not one`, v))
			return
		}
		r.OS = f
	case "shell":
		if !slices.Contains(Shells, v) {
			p.problem(n, CodeShell, fmt.Sprintf("use shell sh, bash, zsh or dash; %q is not one", v))
			return
		}
		r.Shell = v
	case "seen":
		r.Seen = append(r.Seen, v)
	case "seen-re", "cmd-re":
		re, err := regexp.Compile(v)
		if err != nil {
			p.problem(n, CodeRegex, fmt.Sprintf("write %s as an RE2 regular expression that compiles; %v", key, err))
			return
		}
		if key == "seen-re" {
			r.SeenRe = append(r.SeenRe, re)
		} else {
			r.CmdRe = append(r.CmdRe, re)
		}
	case "cause", "write":
		if i := unprintable(v); i >= 0 {
			p.problem(n, CodeText, fmt.Sprintf("write %s as one line of printable text; byte %d is a control or unprintable character", key, i))
			return
		}
		if key == "cause" {
			r.Cause = v
		} else {
			r.Write = v
		}
	case "ref":
		r.Refs = append(r.Refs, v)
	case "not":
		r.Not = append(r.Not, v)
	}
}

// ValidID reports whether id follows the ID rule: lowercase letters and digits in words joined by
// single hyphens, at most MaxID bytes.
func ValidID(id string) bool { return len(id) <= MaxID && idRe.MatchString(id) }

func validOS(f []string) bool {
	switch len(f) {
	case 1:
		return f[0] == "any" || f[0] == "darwin" || f[0] == "linux"
	case 2:
		return (f[0] == "darwin" && f[1] == "linux") || (f[0] == "linux" && f[1] == "darwin")
	}
	return false
}

// unprintable returns the byte offset of the first rune in s that is not printable, or -1.
func unprintable(s string) int {
	for i, r := range s {
		if r == utf8.RuneError || !unicode.IsPrint(r) {
			return i
		}
	}
	return -1
}

func (p *parser) endRow() {
	if p.inBlock {
		p.endBlock()
	}
	r := p.cur
	if r == nil {
		return
	}
	r.Source = strings.Join(p.lines[r.Line-1:p.curEnd], "\n")
	required := []struct{ key, msg string }{
		{"tool", `add a "tool:" line naming the program that fails; every row needs one`},
		{"os", `add an "os:" line (darwin, linux or any); every row needs one`},
		{"cause", `add a "cause:" line, one true sentence; every row needs one`},
		{"write", `add a "write:" line saying what to write instead; every row needs one`},
		{"fails", `add a "fails:" block whose last line is the failing command; every row needs one`},
		{"works", `add a "works:" block whose last line is the fixed command; every row needs one`},
	}
	for _, k := range required {
		if _, ok := r.lines[k.key]; !ok {
			p.problem(r.Line, CodeMissing, k.msg)
		}
	}
	_, hasSeen := r.lines["seen"]
	_, hasSeenRe := r.lines["seen-re"]
	if !hasSeen && !hasSeenRe {
		p.problem(r.Line, CodeNoSeen, `add a "seen:" line with text copied from the real output, or a "seen-re:" line; a row needs at least one`)
	}
	if r.Write != "" && r.Cause != "" {
		if n := len(r.Hint()); n > MaxHint {
			p.problem(r.KeyLine("write"), CodeBudget, fmt.Sprintf("shorten write or cause by %s; the hint line is %d bytes and may have at most %d", plural.Count(n-MaxHint, "byte"), n, MaxHint))
		}
	}
	p.cur = nil
}
