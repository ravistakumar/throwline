package match

import (
	"path"
	"regexp"
	"strings"
	"unicode"
)

var assignmentRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// Words returns the command words of a command line. It splits the line on white space and on
// ; | & ( ) and newlines, drops VAR=value words at the start of each command, trims quote marks
// and backquotes from each word, and keeps each word's base name. So "LC_ALL=C /usr/bin/sed -i x"
// gives sed, -i and x.
func Words(command string) []string {
	var words []string
	var word strings.Builder
	atStart := true // no word yet in the current command except VAR=value words
	flush := func() {
		if word.Len() == 0 {
			return
		}
		w := word.String()
		word.Reset()
		if atStart && assignmentRe.MatchString(w) {
			return
		}
		atStart = false
		if w = strings.Trim(w, "'\"`"); w != "" {
			words = append(words, path.Base(w))
		}
	}
	for _, r := range command {
		switch {
		case r == '\n' || strings.ContainsRune(";|&()", r):
			flush()
			atStart = true
		case unicode.IsSpace(r):
			flush()
		default:
			word.WriteRune(r)
		}
	}
	flush()
	return words
}
