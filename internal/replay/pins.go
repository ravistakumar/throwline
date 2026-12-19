package replay

import (
	"fmt"
	"strings"

	"github.com/ravistakumar/throwline/internal/row"
)

// Pin is one line of a pin file: why a row may not run on this system.
type Pin struct {
	Reason   string
	Optional bool // "? ID": the row may skip; otherwise it must skip
}

// Pins maps row IDs to their pins.
type Pins map[string]Pin

// ReadPins parses a pin file. Each line is "ID<TAB>reason", meaning the row must be skipped here,
// or "? ID<TAB>reason", meaning it may be skipped: it replays where its programs are found and
// skips without error where they are not. Lines starting with # and blank lines are ignored.
func ReadPins(name string, data []byte) (Pins, error) {
	pins := Pins{}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rest, optional := strings.CutPrefix(line, "? ")
		id, reason, ok := strings.Cut(rest, "\t")
		if !ok || !row.ValidID(id) || strings.TrimSpace(reason) == "" {
			return nil, fmt.Errorf(`%s:%d: write each pin as the row ID, a tab and the reason, with "? " in front when the row may run where its programs are found`, name, i+1)
		}
		if _, dup := pins[id]; dup {
			return nil, fmt.Errorf("%s:%d: keep one pin for %s; it is pinned twice", name, i+1, id)
		}
		pins[id] = Pin{Reason: reason, Optional: optional}
	}
	return pins, nil
}
