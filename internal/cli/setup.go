package cli

import (
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/ravistakumar/throwline/internal/hook"
)

// setup prints the configuration to add for an agent and where it goes. It edits nothing.
// Exit: 0; 2 usage.
func setup(e *Env, args []string) int {
	fs := flags("setup")
	pos, code, done := e.parseOrRefuse("setup", fs, args)
	if done {
		return code
	}
	names := strings.Join(hook.Names(), ", ")
	if len(pos) != 1 {
		return e.usageError("setup", "name one agent: %s", names)
	}
	a, ok := hook.Lookup(pos[0])
	if !ok {
		return e.usageError("setup", "name one of the agents %s; %q is not one", names, pos[0])
	}
	fmt.Fprint(e.Stdout, a.Setup())
	return exitOK
}

// version prints the module version from the build information, or "dev". Exit: 0.
func version(e *Env, args []string) int {
	v := "dev"
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		v = bi.Main.Version
	}
	fmt.Fprintln(e.Stdout, "throwline "+v)
	return exitOK
}
