package hook

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
)

// exitStatus is an exit status read from JSON. Programs send it as an integer (1), as a number
// with no fraction (1.0), or as a string of digits ("1"). Any other value, null included, leaves
// the status unknown without failing the decode, so the rest of the payload is still used.
type exitStatus struct {
	n     int
	known bool
}

// UnmarshalJSON reads one of the accepted forms and never returns an error.
func (e *exitStatus) UnmarshalJSON(data []byte) error {
	*e = exitStatus{}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var f float64
	if json.Unmarshal(data, &f) == nil {
		if f == math.Trunc(f) && math.Abs(f) <= math.MaxInt32 {
			e.n, e.known = int(f), true
		}
		return nil
	}
	var s string
	if json.Unmarshal(data, &s) == nil && allDigits(s) {
		if n, err := strconv.Atoi(s); err == nil && n <= math.MaxInt32 {
			e.n, e.known = n, true
		}
	}
	return nil
}

// status returns the exit status, or nil when it is not known.
func (e exitStatus) status() *int {
	if !e.known {
		return nil
	}
	n := e.n
	return &n
}

// allDigits reports whether s is one or more ASCII digits and nothing else.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
