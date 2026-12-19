package row

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	homePathRe = regexp.MustCompile(`/(?:Users|home)/[A-Za-z0-9._-]+`)
	emailRe    = regexp.MustCompile(`[A-Za-z0-9._%+-]+@((?:[A-Za-z0-9-]+\.)+[A-Za-z]{2,})\b`)
)

// Lint checks rows read from one or more files as one set: every ID must be unique, and no row may
// hold an absolute home path, an e-mail address (other than at example.com and other reserved
// domains), or any of the private words, such as the local user name, as a whole word.
func Lint(rows []*Row, private []string) []Problem {
	var out []Problem
	first := make(map[string]*Row)
	for _, r := range rows {
		if r.ID != "" {
			if f, ok := first[r.ID]; ok {
				out = append(out, ForRow(r, 0, CodeDupID, fmt.Sprintf("rename this row; the ID %s is already used at %s:%d", r.ID, f.File, f.Line)))
			} else {
				first[r.ID] = r
			}
		}
		out = append(out, privacy(r, private)...)
	}
	return out
}

func privacy(r *Row, private []string) []Problem {
	var out []Problem
	for i, line := range strings.Split(r.Source, "\n") {
		n := r.Line + i
		if m := homePathRe.FindString(line); m != "" {
			out = append(out, ForRow(r, n, CodePrivate, fmt.Sprintf("replace the home path %q with a relative path or a placeholder such as DIR; rows must not name a home folder", m)))
		}
		for _, m := range emailRe.FindAllStringSubmatch(line, -1) {
			if !reservedDomain(m[1]) {
				out = append(out, ForRow(r, n, CodePrivate, fmt.Sprintf("replace the e-mail address %q with one at example.com; rows must not hold real addresses", m[0])))
				break
			}
		}
		for _, w := range private {
			if containsWord(line, w) {
				out = append(out, ForRow(r, n, CodePrivate, fmt.Sprintf("remove the user name %q; rows must not name a local user", w)))
			}
		}
	}
	return out
}

// reservedDomain reports whether domain is reserved for examples (RFC 2606), so an address there is not real.
func reservedDomain(domain string) bool {
	d := strings.ToLower(domain)
	switch d {
	case "example.com", "example.org", "example.net":
		return true
	}
	for _, suffix := range []string{".example.com", ".example.org", ".example.net", ".example", ".invalid", ".test", ".localhost"} {
		if strings.HasSuffix(d, suffix) {
			return true
		}
	}
	return false
}

// containsWord reports whether w occurs in s, ignoring case, with no letter, digit or underscore on either side.
func containsWord(s, w string) bool {
	if w == "" {
		return false
	}
	ls, lw := strings.ToLower(s), strings.ToLower(w)
	for from := 0; ; {
		i := strings.Index(ls[from:], lw)
		if i < 0 {
			return false
		}
		start, end := from+i, from+i+len(lw)
		if (start == 0 || !wordByte(ls[start-1])) && (end == len(ls) || !wordByte(ls[end])) {
			return true
		}
		from = start + 1
	}
}

func wordByte(b byte) bool {
	return b == '_' || ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z') || ('0' <= b && b <= '9')
}
