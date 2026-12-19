// Package hook connects throwline to coding agents.
//
// An agent harness runs "throwline hook NAME" after a shell command and sends a payload in its
// own format on stdin. The Adapter registered under NAME reads that payload, asks Hint for the
// hint, and returns the reply in the format the agent reads back into its context. Run always
// succeeds: a hook must never block or break the agent it serves.
package hook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/ravistakumar/throwline/internal/match"
)

// maxPayload is the most bytes Run reads from a hook payload. A longer payload is cut there, no
// longer parses as JSON, and so gets no reply. It is a variable only so that a test can lower it.
var maxPayload int64 = 64 << 20

// Adapter translates one agent's hook payload into a hint, and the hint into that agent's reply.
type Adapter interface {
	// Name is the agent's name on the command line, as in "throwline hook NAME".
	Name() string
	// Reply returns what to print for payload, or nil for nothing. goos is "darwin" or "linux".
	// It should return nil for a payload it cannot read; Run recovers if it panics.
	Reply(payload []byte, goos string) []byte
	// Setup returns the configuration to add for this agent and where it goes. It edits nothing.
	Setup() string
}

var registry = map[string]Adapter{}

// Register adds an adapter. It panics on an empty or repeated name, which is a mistake in the code.
func Register(a Adapter) {
	name := a.Name()
	if name == "" {
		panic("hook: adapter with an empty name")
	}
	if _, dup := registry[name]; dup {
		panic("hook: two adapters named " + name)
	}
	registry[name] = a
}

// alias is an adapter registered under a second name, such as cursor for grok-build.
type alias struct {
	Adapter
	name string
}

func (a alias) Name() string { return a.name }

// Lookup returns the adapter registered under name.
func Lookup(name string) (Adapter, bool) {
	a, ok := registry[name]
	return a, ok
}

// Names returns the names of the registered adapters, sorted.
func Names() []string {
	return slices.Sorted(maps.Keys(registry))
}

// A Hinter returns the hint line for one finished command, or "" when there is none.
type Hinter func(match.Input) string

var hinter Hinter = func(match.Input) string { return "" }

// Use sets the Hinter that Hint calls. The command-line program calls it once, before Run,
// with the rows it loaded.
func Use(h Hinter) { hinter = h }

// Hint returns the hint line for in, or "" when there is none. Adapters call it from Reply.
func Hint(in match.Input) string { return hinter(in) }

// hintFor returns the hint line for one finished command, or "". exit is nil when the status is
// not known.
func hintFor(command, output string, exit *int, goos string) string {
	in := match.Input{Command: command, Output: output, OS: goos}
	if exit != nil {
		in.Exit, in.ExitKnown = *exit, true
	}
	return Hint(in)
}

// decode reads payload into v and reports whether it was one JSON value of the right shape.
func decode(payload []byte, v any) bool {
	return json.Unmarshal(payload, v) == nil
}

// jsonLine returns v as one line of JSON and a newline. It leaves <, > and & as they are, so a hint
// such as "2>&1" reads the same in the agent's context as on a terminal.
func jsonLine(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil
	}
	return b.Bytes()
}

// contextReply is the reply shape Claude Code and Codex read: the hint goes to the model as
// additional context for the event named.
func contextReply(event, hint string) []byte {
	type specific struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
	}
	return jsonLine(struct {
		HookSpecificOutput specific `json:"hookSpecificOutput"`
	}{specific{event, hint}})
}

// snakeReply is the reply shape Grok Build and Agent Plugins read.
func snakeReply(hint string) []byte {
	return jsonLine(struct {
		AdditionalContext string `json:"additional_context"`
	}{hint})
}

// Run answers one hook call: it reads the payload from stdin and writes the reply of the adapter
// named name, if any, to stdout. It never fails. An unknown name or an adapter that panics gives
// no reply and one line on stderr. A payload an adapter cannot read gives no reply and no line.
func Run(name string, stdin io.Reader, stdout, stderr io.Writer, goos string) {
	defer func() {
		if v := recover(); v != nil {
			fmt.Fprintf(stderr, "throwline: report this bug; hook %s stopped on an internal error and gave no hint: %v\n", name, v)
		}
	}()
	a, ok := Lookup(name)
	if !ok {
		fmt.Fprintf(stderr, "throwline: use one of the hook names %s; %q is not one, so no hint was given\n", strings.Join(Names(), ", "), name)
		return
	}
	payload, err := io.ReadAll(io.LimitReader(stdin, maxPayload))
	if err != nil {
		return
	}
	if reply := a.Reply(payload, goos); len(reply) > 0 {
		_, _ = stdout.Write(reply)
	}
}
