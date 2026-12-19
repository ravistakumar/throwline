// Command throwline prints one short, tested hint when a shell command fails: what to write
// instead, and why. Run "throwline help" for the commands.
package main

import (
	"os"
	"runtime"

	"github.com/ravistakumar/throwline/hints"
	"github.com/ravistakumar/throwline/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], cli.Env{
		Stdin:   os.Stdin,
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		Getenv:  os.Getenv,
		GOOS:    runtime.GOOS,
		Builtin: hints.Files,
	}))
}
