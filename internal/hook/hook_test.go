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

// useControlRows makes Hint answer from the control row in testdata, for the length of the test.
func useControlRows(t *testing.T) {
	t.Helper()
	data, err := os.ReadFile("../../testdata/control/control.hints")
	if err != nil {
		t.Fatal(err)
	}
	rows, problems := row.Parse("control.hints", data)
	if len(problems) != 0 {
		t.Fatal(problems)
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
	var out, errOut bytes.Buffer
	Run(name, strings.NewReader(payload), &out, &errOut, "linux")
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
