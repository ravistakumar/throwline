//go:build !unix

package replay

import "os/exec"

// throwline supports macOS and Linux; elsewhere replay stops only the shell itself.

func ownProcessGroup(*exec.Cmd) {}

func killProcessGroup(*exec.Cmd) {}
