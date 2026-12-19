package hook

import (
	"encoding/json"

	"github.com/ravistakumar/throwline/internal/match"
)

func init() { Register(plain{}) }

// plain is the adapter for any program that can send a small JSON object after a command fails:
// {"command": "...", "output": "...", "exit": 1}. The reply is the hint line as text.
type plain struct{}

func (plain) Name() string { return "plain" }

func (plain) Reply(payload []byte, goos string) []byte {
	var p struct {
		Command string `json:"command"`
		Output  string `json:"output"`
		Exit    *int   `json:"exit"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil
	}
	in := match.Input{Command: p.Command, Output: p.Output, OS: goos}
	if p.Exit != nil {
		in.Exit, in.ExitKnown = *p.Exit, true
	}
	h := Hint(in)
	if h == "" {
		return nil
	}
	return []byte(h + "\n")
}

func (plain) Setup() string {
	return `plain: for any program that can run a command after a shell command fails.

Send one JSON object on stdin to "throwline hook plain":

    {"command": "sed -i 's/a/b/' f.txt", "output": "...", "exit": 1}

It prints the hint line, or nothing, and always exits 0. "exit" may be left out
when it is not known; "command" may be empty.

By hand, in a shell, no configuration is needed:

    out=$(CMD 2>&1); status=$?
    printf '%s\n' "$out" | throwline why --cmd 'CMD' --exit "$status"

Nothing was edited.
`
}
