package hook

import (
	"encoding/json"
	"testing"
)

func TestExitStatus(t *testing.T) {
	tests := []struct {
		json  string
		n     int
		known bool
	}{
		{`1`, 1, true},
		{`0`, 0, true},
		{`128`, 128, true},
		{`-1`, -1, true},
		{`1.0`, 1, true},
		{`1e0`, 1, true},
		{`"1"`, 1, true},
		{`"0"`, 0, true},
		{`"127"`, 127, true},
		{`1.5`, 0, false},
		{`1e300`, 0, false},
		{`null`, 0, false},
		{`true`, 0, false},
		{`""`, 0, false},
		{`"-1"`, 0, false},
		{`" 1"`, 0, false},
		{`"1.0"`, 0, false},
		{`"99999999999999999999"`, 0, false},
		{`[1]`, 0, false},
		{`{"code": 1}`, 0, false},
	}
	for _, tt := range tests {
		var p struct {
			Exit exitStatus `json:"exit"`
		}
		if err := json.Unmarshal([]byte(`{"exit": `+tt.json+`}`), &p); err != nil {
			t.Errorf("%s: the payload was dropped: %v", tt.json, err)
			continue
		}
		if p.Exit.known != tt.known || p.Exit.n != tt.n {
			t.Errorf("%s: got %d known=%v, want %d known=%v", tt.json, p.Exit.n, p.Exit.known, tt.n, tt.known)
		}
		if got := p.Exit.status(); (got != nil) != tt.known || (got != nil && *got != tt.n) {
			t.Errorf("%s: status() = %v", tt.json, got)
		}
	}
	// Left out, the status is unknown.
	var p struct {
		Exit exitStatus `json:"exit"`
	}
	if err := json.Unmarshal([]byte(`{}`), &p); err != nil || p.Exit.status() != nil {
		t.Errorf("no exit key: %v, %v", err, p.Exit.status())
	}
}
