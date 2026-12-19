// Package plural writes counts in messages: "1 row", "0 rows", "2 rows".
package plural

import "strconv"

// Count returns n followed by noun, with an "s" added unless n is 1. It suits the regular nouns
// throwline prints, such as row, file, problem, byte and line.
func Count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}
