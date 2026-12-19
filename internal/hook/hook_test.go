package hook

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ravistakumar/throwline/internal/match"
	"github.com/ravistakumar/throwline/internal/row"
)

// useControlRows makes Hint answer from the control rows in testdata (a cat row for any system and
// a copy of the sed row for macOS), for the length of the test.
func useControlRows(t *testing.T) {
	t.Helper()
	var rows []*row.Row
	for _, name := range []string{"control.hints", "sed-darwin.hints"} {
		data, err := os.ReadFile("../../testdata/control/" + name)
		if err != nil {
			t.Fatal(err)
		}
		parsed, problems := row.Parse(name, data)
		if len(problems) != 0 {
			t.Fatal(problems)
		}
		rows = append(rows, parsed...)
	}
	old := hinter
	t.Cleanup(func() { hinter = old })
	Use(func(in match.Input) string {
		if r := match.Match(rows, in); r != nil {
			return r.Hint()
		}
		return ""
	})
}

func run(name, payload string) (stdout, stderr string) {
	return runOn("linux", name, payload)
}

func runOn(goos, name, payload string) (stdout, stderr string) {
	var out, errOut bytes.Buffer
	Run(name, strings.NewReader(payload), &out, &errOut, goos)
	return out.String(), errOut.String()
}

func TestPlain(t *testing.T) {
	useControlRows(t)
	hint := "hint: write: create FILE first, then cat FILE | cause: The file does not exist yet. [throwline control-cat-missing]\n"
	output := `"cat: missing.txt: No such file or directory\n"`
	tests := []struct {
		name, payload, want string
	}{
		{"failure with a hint", `{"command": "cat missing.txt", "output": ` + output + `, "exit": 1}`, hint},
		{"exit status unknown", `{"command": "cat missing.txt", "output": ` + output + `}`, hint},
		{"exit 0", `{"command": "cat missing.txt", "output": ` + output + `, "exit": 0}`, ""},
		{"no row fits", `{"command": "cat missing.txt", "output": "cat: x: Is a directory", "exit": 1}`, ""},
		{"not JSON", `cat: missing.txt: No such file or directory`, ""},
		{"wrong type", `{"command": 7, "output": ` + output + `, "exit": 1}`, ""},
		// Exit 0 in each accepted form gives no hint; an exit that cannot be read leaves the
		// status unknown, so the hint comes from the text alone.
		{"exit 1.0", `{"command": "cat missing.txt", "output": ` + output + `, "exit": 1.0}`, hint},
		{"exit as a string", `{"command": "cat missing.txt", "output": ` + output + `, "exit": "1"}`, hint},
		{"exit 0.0", `{"command": "cat missing.txt", "output": ` + output + `, "exit": 0.0}`, ""},
		{"exit 0 as a string", `{"command": "cat missing.txt", "output": ` + output + `, "exit": "0"}`, ""},
		{"exit 0.5 is unknown, not 0", `{"command": "cat missing.txt", "output": ` + output + `, "exit": 0.5}`, hint},
		{"exit null is unknown, not 0", `{"command": "cat missing.txt", "output": ` + output + `, "exit": null}`, hint},
		{"exit true is unknown", `{"command": "cat missing.txt", "output": ` + output + `, "exit": true}`, hint},
		{"exit as words is unknown", `{"command": "cat missing.txt", "output": ` + output + `, "exit": "zero"}`, hint},
		{"exit as an object is unknown", `{"command": "cat missing.txt", "output": ` + output + `, "exit": {"code": 0}}`, hint},
		{"empty", ``, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := run("plain", tt.payload)
			if got != tt.want {
				t.Errorf("reply %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunUnknownName(t *testing.T) {
	out, errOut := run("no-such-agent", `{}`)
	if out != "" {
		t.Errorf("stdout %q, want nothing", out)
	}
	if !strings.HasPrefix(errOut, "throwline: use one of the hook names") || !strings.Contains(errOut, "plain") {
		t.Errorf("stderr %q", errOut)
	}
}

type panics struct{}

func (panics) Name() string                    { return "test-panics" }
func (panics) Reply(_ []byte, _ string) []byte { panic("boom") }
func (panics) Setup() string                   { return "" }

func TestRunRecoversFromAPanic(t *testing.T) {
	Register(panics{})
	defer delete(registry, "test-panics")
	out, errOut := run("test-panics", `{}`)
	if out != "" || !strings.Contains(errOut, "boom") {
		t.Errorf("stdout %q, stderr %q", out, errOut)
	}
}

func TestRegistry(t *testing.T) {
	if a, ok := Lookup("plain"); !ok || a.Name() != "plain" {
		t.Fatal("plain is not registered")
	}
	if !slices.Contains(Names(), "plain") || !slices.IsSorted(Names()) {
		t.Errorf("Names() = %q", Names())
	}
	defer func() {
		if recover() == nil {
			t.Error("registering plain twice did not panic")
		}
	}()
	Register(plain{})
}

func TestPlainSetup(t *testing.T) {
	s := plain{}.Setup()
	if !strings.Contains(s, "throwline hook plain") || !strings.Contains(s, "throwline why") {
		t.Errorf("Setup() = %q", s)
	}
}
