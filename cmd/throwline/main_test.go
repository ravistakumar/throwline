package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// networkPackage reports whether pkg could reach the network.
func networkPackage(pkg string) bool {
	return pkg == "net" || strings.HasPrefix(pkg, "net/") || pkg == "crypto/tls" ||
		strings.HasPrefix(pkg, "vendor/golang.org/x/net/")
}

// TestNoNetworkPackages fails if the program, as built for macOS or Linux, depends on net, any
// package under net/, or crypto/tls, directly or through another package (go list -deps). It is
// what backs the promise that throwline works locally only.
func TestNoNetworkPackages(t *testing.T) {
	for _, goos := range []string{"darwin", "linux"} {
		cmd := exec.Command("go", "list", "-deps", ".")
		cmd.Env = append(os.Environ(), "GOOS="+goos)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("GOOS=%s go list -deps: %v\n%s", goos, err, stderr.String())
		}
		deps := strings.Fields(string(out))
		for _, pkg := range deps {
			if networkPackage(pkg) {
				t.Errorf("GOOS=%s: the program depends on %s", goos, pkg)
			}
		}
		// The list must be the program's: it holds the matcher, the hook adapters and os/exec,
		// which replay uses. An empty or wrong list must not pass.
		for _, want := range []string{"os/exec", "github.com/ravistakumar/throwline/internal/match", "github.com/ravistakumar/throwline/internal/hook"} {
			if !strings.Contains(" "+strings.Join(deps, " ")+" ", " "+want+" ") {
				t.Errorf("GOOS=%s: %s is not in the list; the test is not looking at the program", goos, want)
			}
		}
	}
}
