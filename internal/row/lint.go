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
// hold an absolute home path or an e-mail address (other than at example.com and other reserved
// domains). Lint looks only at the rows, never at the machine it runs on, so every machine gets
// the same answer for the same rows.
func Lint(rows []*Row) []Problem {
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
		out = append(out, privacy(r)...)
	}
	return out
}

func privacy(r *Row) []Problem {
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
